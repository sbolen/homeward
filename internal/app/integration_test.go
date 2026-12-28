package app_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sbolen/homeward/internal/app"
	"github.com/sbolen/homeward/internal/archive"
	"github.com/sbolen/homeward/internal/fakeamazon"
	"github.com/sbolen/homeward/internal/store"
)

const testCookies = "session-id=SUPERSECRET; ubid-main=SUPERSECRET2; at-main=SUPERSECRET3"

type testEnv struct {
	t         *testing.T
	app       *app.App
	api       *httptest.Server
	fake      *fakeamazon.Server
	fakeSrv   *httptest.Server
	handler   *atomic.Value // http.Handler
	dataDir   string
	photosDir string
	client    *http.Client
	st        *store.Store
}

func newTestEnv(t *testing.T, fakeOpts fakeamazon.Options) *testEnv {
	t.Helper()
	return newTestEnvWithConfig(t, fakeOpts, nil)
}

func newTestEnvWithConfig(t *testing.T, fakeOpts fakeamazon.Options, configure func(*app.Config)) *testEnv {
	t.Helper()
	if fakeOpts.PhotoMax == 0 && fakeOpts.PhotoMin == 0 {
		fakeOpts.PhotoMin, fakeOpts.PhotoMax = 150, 500
	}
	if fakeOpts.VideoMax == 0 && fakeOpts.VideoMin == 0 {
		fakeOpts.VideoMin, fakeOpts.VideoMax = 250, 700
	}
	fake := fakeamazon.New(fakeOpts)
	var handler atomic.Value
	handler.Store(http.Handler(fake.Handler()))
	fakeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.Load().(http.Handler).ServeHTTP(w, r)
	}))
	t.Cleanup(fakeSrv.Close)

	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	photosDir := filepath.Join(root, "photos")
	st, err := store.Open(filepath.Join(dataDir, "homeward.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	cfg := app.Config{
		DataDir:       dataDir,
		PhotosDir:     photosDir,
		Version:       "test",
		AmazonAPIBase: fakeSrv.URL,
		DownloadBase:  fakeSrv.URL,
		RequestDelay:  0,
	}
	if configure != nil {
		configure(&cfg)
	}
	application, err := app.New(cfg, st)
	if err != nil {
		st.Close()
		t.Fatalf("new app: %v", err)
	}
	apiSrv := httptest.NewServer(application.Handler(nil))
	env := &testEnv{
		t:         t,
		app:       application,
		api:       apiSrv,
		fake:      fake,
		fakeSrv:   fakeSrv,
		handler:   &handler,
		dataDir:   dataDir,
		photosDir: photosDir,
		client:    apiSrv.Client(),
		st:        st,
	}
	t.Cleanup(func() {
		apiSrv.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = application.Close(ctx)
	})
	return env
}

func (e *testEnv) swapFake(f *fakeamazon.Server) {
	e.fake = f
	e.handler.Store(http.Handler(f.Handler()))
}

func (e *testEnv) do(method, path string, body any, headers ...map[string]string) (int, []byte) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.api.URL+path, reader)
	if err != nil {
		e.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, h := range headers {
		for k, v := range h {
			req.Header[k] = []string{v}
		}
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

// doWithHeader is like do but also returns response headers, for download
// endpoints such as the manifest export.
func (e *testEnv) doWithHeader(method, path string) (int, http.Header, []byte) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.api.URL+path, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Clone(), raw
}

func (e *testEnv) state() app.StateResponse {
	e.t.Helper()
	status, raw := e.do(http.MethodGet, "/api/state", nil)
	if status != http.StatusOK {
		e.t.Fatalf("state returned %d: %s", status, raw)
	}
	var state app.StateResponse
	if err := json.Unmarshal(raw, &state); err != nil {
		e.t.Fatalf("decode state: %v", err)
	}
	return state
}

func (e *testEnv) waitFor(what string, timeout time.Duration, pred func(app.StateResponse) bool) app.StateResponse {
	e.t.Helper()
	deadline := time.Now().Add(timeout)
	var last app.StateResponse
	for time.Now().Before(deadline) {
		last = e.state()
		if pred(last) {
			return last
		}
		time.Sleep(20 * time.Millisecond)
	}
	e.t.Fatalf("timed out waiting for %s; last state: job=%s catalog=%d/%d scan=%v", what, last.Download.Status, last.Catalog.DoneItems, last.Catalog.Total, last.Catalog.Scanning)
	return last
}

func (e *testEnv) connect() app.StateResponse {
	e.t.Helper()
	status, raw := e.do(http.MethodPost, "/api/connection", map[string]string{"site": "com", "cookies": testCookies})
	if status != http.StatusOK {
		e.t.Fatalf("connect returned %d: %s", status, raw)
	}
	var state app.StateResponse
	if err := json.Unmarshal(raw, &state); err != nil {
		e.t.Fatal(err)
	}
	return state
}

func (e *testEnv) scanAndWait() app.StateResponse {
	e.t.Helper()
	status, raw := e.do(http.MethodPost, "/api/scan", map[string]any{})
	if status != http.StatusOK {
		e.t.Fatalf("scan returned %d: %s", status, raw)
	}
	return e.waitFor("scan to finish", 15*time.Second, func(s app.StateResponse) bool {
		return s.Catalog.Scanned && !s.Catalog.Scanning && s.Catalog.Scan.FinishedAt != nil
	})
}

func (e *testEnv) allItems() []store.Item {
	e.t.Helper()
	status, raw := e.do(http.MethodGet, "/api/items?limit=200", nil)
	if status != http.StatusOK {
		e.t.Fatalf("items returned %d: %s", status, raw)
	}
	var page struct {
		Items []store.Item `json:"items"`
		Total int          `json:"total"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		e.t.Fatal(err)
	}
	return page.Items
}

// verifyArchive checks every item against its file on disk, including size and
// MD5, and confirms no temporary downloads remain.
func (e *testEnv) verifyArchive(state app.StateResponse) {
	e.t.Helper()
	items := e.allItems()
	if len(items) != state.Catalog.Total {
		e.t.Fatalf("items endpoint returned %d, catalog has %d", len(items), state.Catalog.Total)
	}
	for _, it := range items {
		if it.Status != store.StatusDone {
			e.t.Errorf("item %s status = %s, want done", it.ID, it.Status)
			continue
		}
		full, err := archive.Resolve(e.photosDir, it.LocalPath)
		if err != nil {
			e.t.Errorf("item %s path %q: %v", it.ID, it.LocalPath, err)
			continue
		}
		st, err := os.Stat(full)
		if err != nil {
			e.t.Errorf("item %s missing file %s: %v", it.ID, it.LocalPath, err)
			continue
		}
		if st.Size() != it.Size {
			e.t.Errorf("item %s size = %d, want %d", it.ID, st.Size(), it.Size)
		}
		if it.MD5 != "" {
			sum, err := archive.MD5File(full)
			if err != nil || !strings.EqualFold(sum, it.MD5) {
				e.t.Errorf("item %s md5 = %q, want %q (err %v)", it.ID, sum, it.MD5, err)
			}
		}
	}
	parts, _ := filepath.Glob(filepath.Join(e.photosDir, ".homeward", "parts", "*.part"))
	if len(parts) != 0 {
		e.t.Errorf("temporary part files remain: %v", parts)
	}
}

func TestConnectScanDownloadAndVerify(t *testing.T) {
	// Every fourth synthetic node omits MD5 so both verification levels are
	// exercised end to end: 27 nodes with MD5 and 9 size-only nodes.
	env := newTestEnv(t, fakeamazon.Options{Count: 36, Seed: 4, NoMD5Every: 4})

	initial := env.state()
	if initial.Connection.Connected || initial.Catalog.Scanned {
		t.Fatalf("unexpected initial state: %+v", initial.Connection)
	}

	// Bad cookie input is rejected with a helpful error.
	status, raw := env.do(http.MethodPost, "/api/connection", map[string]string{"site": "com", "cookies": "session-id=only"})
	if status != http.StatusBadRequest || !strings.Contains(string(raw), "ubid-main") {
		t.Fatalf("bad cookies: status=%d body=%s", status, raw)
	}

	connected := env.connect()
	if !connected.Connection.Connected || connected.Connection.Host != "amazon.com" {
		t.Fatalf("connection info: %+v", connected.Connection)
	}
	sessPath := filepath.Join(env.dataDir, "session.json")
	info, err := os.Stat(sessPath)
	if err != nil {
		t.Fatalf("session file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("session file mode = %o, want 600", perm)
	}

	// The browser-visible state must never contain cookie values.
	_, stateBody := env.do(http.MethodGet, "/api/state", nil)
	if strings.Contains(string(stateBody), "SUPERSECRET") {
		t.Fatal("state payload leaked cookie values")
	}

	// A manifest is only available once a catalog exists.
	if status, raw := env.do(http.MethodGet, "/api/manifest?format=json", nil); status != http.StatusConflict {
		t.Fatalf("manifest before scan: status=%d body=%s", status, raw)
	}

	scanned := env.scanAndWait()
	if scanned.Catalog.Total != 36 || scanned.Catalog.Complete != true || len(scanned.Catalog.Warnings) != 0 {
		t.Fatalf("unexpected catalog: %+v", scanned.Catalog)
	}
	if scanned.Catalog.Photos+scanned.Catalog.Videos != 36 {
		t.Fatalf("kind counts do not add up: %+v", scanned.Catalog)
	}
	if scanned.Download.Status != "idle" {
		t.Fatalf("download status after scan = %s", scanned.Download.Status)
	}

	status, raw = env.do(http.MethodPost, "/api/download/start", map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("start download: %d %s", status, raw)
	}
	done := env.waitFor("download complete", 30*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "complete"
	})
	if done.Download.DoneItems != 36 || done.Download.FailedItems != 0 || done.Download.DoneBytes != done.Catalog.TotalBytes {
		t.Fatalf("unexpected completion: %+v", done.Download)
	}
	if done.Catalog.DoneItems != 36 || done.Catalog.FailedItems != 0 {
		t.Fatalf("catalog after download: %+v", done.Catalog)
	}
	const wantMD5, wantSizeOnly = 27, 9
	if done.Download.MD5VerifiedItems != wantMD5 || done.Download.SizeOnlyItems != wantSizeOnly {
		t.Fatalf("job verification counts: md5=%d size-only=%d, want %d/%d", done.Download.MD5VerifiedItems, done.Download.SizeOnlyItems, wantMD5, wantSizeOnly)
	}
	if done.Catalog.MD5VerifiedItems != wantMD5 || done.Catalog.SizeOnlyItems != wantSizeOnly {
		t.Fatalf("catalog verification counts: md5=%d size-only=%d, want %d/%d", done.Catalog.MD5VerifiedItems, done.Catalog.SizeOnlyItems, wantMD5, wantSizeOnly)
	}
	env.verifyArchive(done)

	// Each item reports the verification level implied by its remote digest.
	items := env.allItems()
	md5Items, sizeOnlyItems := 0, 0
	for _, it := range items {
		switch {
		case it.MD5 != "":
			md5Items++
			if it.Status != store.StatusDone || it.VerificationLevel != store.VerificationSizeAndMD5 {
				t.Fatalf("item with MD5 has status=%s level=%q", it.Status, it.VerificationLevel)
			}
		default:
			sizeOnlyItems++
			if it.Status != store.StatusDone || it.VerificationLevel != store.VerificationSizeOnly {
				t.Fatalf("item without MD5 has status=%s level=%q", it.Status, it.VerificationLevel)
			}
		}
	}
	if md5Items != wantMD5 || sizeOnlyItems != wantSizeOnly {
		t.Fatalf("item digest coverage: md5=%d size-only=%d", md5Items, sizeOnlyItems)
	}

	// The manifest includes verification level, coverage, and no credentials.
	status, headers, manifestBody := env.doWithHeader(http.MethodGet, "/api/manifest?format=json")
	if status != http.StatusOK {
		t.Fatalf("manifest json: status=%d body=%s", status, manifestBody)
	}
	if cd := headers.Get("Content-Disposition"); !strings.Contains(cd, `filename="homeward-manifest.json"`) {
		t.Fatalf("manifest Content-Disposition = %q", cd)
	}
	if strings.Contains(string(manifestBody), "SUPERSECRET") {
		t.Fatal("manifest leaked cookie values")
	}
	var manifest app.Manifest
	if err := json.Unmarshal(manifestBody, &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if manifest.SchemaVersion != app.ManifestSchemaVersion || manifest.Generator != "homeward" {
		t.Fatalf("manifest header: %+v", manifest)
	}
	if manifest.Archive.SavedItems != 36 || manifest.Archive.MD5VerifiedItems != wantMD5 || manifest.Archive.SizeOnlyItems != wantSizeOnly {
		t.Fatalf("manifest archive counts: %+v", manifest.Archive)
	}
	if len(manifest.Items) != 36 {
		t.Fatalf("manifest items = %d, want 36", len(manifest.Items))
	}
	for _, mi := range manifest.Items {
		if mi.Checksum != nil && mi.VerificationLevel != store.VerificationSizeAndMD5 {
			t.Fatalf("manifest item with checksum has level %q", mi.VerificationLevel)
		}
		if mi.Checksum == nil && mi.VerificationLevel != store.VerificationSizeOnly {
			t.Fatalf("manifest item without checksum has level %q", mi.VerificationLevel)
		}
	}
	// Disconnecting later does not break manifest export, but here the
	// marketplace is recorded while the account is connected.
	if manifest.Source.Provider != "amazon" || manifest.Source.Marketplace != "amazon.com" {
		t.Fatalf("manifest source: %+v", manifest.Source)
	}
	status, headers, csvBody := env.doWithHeader(http.MethodGet, "/api/manifest?format=csv")
	if status != http.StatusOK {
		t.Fatalf("manifest csv: status=%d body=%s", status, csvBody)
	}
	if ct := headers.Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("manifest csv content type = %q", ct)
	}
	rows, err := csv.NewReader(bytes.NewReader(csvBody)).ReadAll()
	if err != nil {
		t.Fatalf("parse manifest csv: %v", err)
	}
	if len(rows) != 37 {
		t.Fatalf("csv rows = %d, want 37 (header + 36 items)", len(rows))
	}
	headerIndex := map[string]int{}
	for i, name := range rows[0] {
		headerIndex[name] = i
	}
	for _, col := range []string{"verification_level", "checksum_algorithm", "checksum_value", "size_bytes", "status"} {
		if _, ok := headerIndex[col]; !ok {
			t.Fatalf("csv missing column %q: %v", col, rows[0])
		}
	}
	csvMD5, csvSizeOnly := 0, 0
	for _, row := range rows[1:] {
		switch row[headerIndex["verification_level"]] {
		case store.VerificationSizeAndMD5:
			csvMD5++
		case store.VerificationSizeOnly:
			csvSizeOnly++
		default:
			t.Fatalf("csv row has unknown verification level %q", row[headerIndex["verification_level"]])
		}
	}
	if csvMD5 != wantMD5 || csvSizeOnly != wantSizeOnly {
		t.Fatalf("csv verification counts: md5=%d size-only=%d", csvMD5, csvSizeOnly)
	}
	if status, _ := env.do(http.MethodGet, "/api/manifest?format=xml", nil); status != http.StatusBadRequest {
		t.Fatalf("unsupported manifest format status = %d, want 400", status)
	}

	entries, _ := os.ReadDir(env.photosDir)
	visibleFiles := 0
	var walk func(dir string)
	walk = func(dir string) {
		children, _ := os.ReadDir(dir)
		for _, child := range children {
			if child.IsDir() {
				if child.Name() == ".homeward" {
					continue
				}
				walk(filepath.Join(dir, child.Name()))
			} else {
				visibleFiles++
			}
		}
	}
	walk(env.photosDir)
	if visibleFiles != 36 {
		t.Fatalf("archive has %d visible files, want 36 (top-level entries: %d)", visibleFiles, len(entries))
	}

	if len(done.Runs) != 1 || done.Runs[0].Status != "complete" || done.Runs[0].DoneItems != 36 {
		t.Fatalf("unexpected runs: %+v", done.Runs)
	}
	if done.Runs[0].MD5VerifiedItems != wantMD5 || done.Runs[0].SizeOnlyItems != wantSizeOnly {
		t.Fatalf("run verification counts: %+v", done.Runs[0])
	}

	// Starting again with nothing left must be refused cleanly.
	status, raw = env.do(http.MethodPost, "/api/download/start", map[string]any{})
	if status != http.StatusConflict || !strings.Contains(string(raw), "already saved") {
		t.Fatalf("second start: status=%d body=%s", status, raw)
	}

	// A rescan keeps completed files marked done.
	again := env.scanAndWait()
	if again.Catalog.DoneItems != 36 || again.Catalog.DoneBytes != again.Catalog.TotalBytes {
		t.Fatalf("rescan lost saved state: %+v", again.Catalog)
	}
	if again.Catalog.MD5VerifiedItems != wantMD5 || again.Catalog.SizeOnlyItems != wantSizeOnly {
		t.Fatalf("rescan changed verification coverage: %+v", again.Catalog)
	}
	env.verifyArchive(again)

	// Settings and CSRF guard.
	status, raw = env.do(http.MethodPost, "/api/settings", map[string]int{"concurrency": 5})
	if status != http.StatusOK || !strings.Contains(string(raw), `"concurrency":5`) {
		t.Fatalf("settings update: %d %s", status, raw)
	}
	status, _ = env.do(http.MethodPost, "/api/settings", map[string]int{"concurrency": 99})
	if status != http.StatusBadRequest {
		t.Fatalf("invalid concurrency status = %d", status)
	}
	status, _ = env.do(http.MethodPost, "/api/settings", map[string]int{"concurrency": 2}, map[string]string{"Origin": "https://evil.example"})
	if status != http.StatusForbidden {
		t.Fatalf("cross-origin mutation status = %d, want 403", status)
	}
	status, _ = env.do(http.MethodPost, "/api/settings", map[string]int{"concurrency": 2}, map[string]string{"Origin": env.api.URL})
	if status != http.StatusOK {
		t.Fatalf("same-origin mutation status = %d, want 200", status)
	}

	// Disconnect removes the session file but keeps archive and catalog.
	status, raw = env.do(http.MethodDelete, "/api/connection", nil)
	if status != http.StatusOK {
		t.Fatalf("disconnect: %d %s", status, raw)
	}
	var afterDisconnect app.StateResponse
	_ = json.Unmarshal(raw, &afterDisconnect)
	if afterDisconnect.Connection.Connected || !afterDisconnect.Catalog.Scanned || afterDisconnect.Catalog.DoneItems != 36 {
		t.Fatalf("state after disconnect: connection=%+v catalog done=%d", afterDisconnect.Connection, afterDisconnect.Catalog.DoneItems)
	}
	if _, err := os.Stat(sessPath); !os.IsNotExist(err) {
		t.Fatalf("session file still exists after disconnect: %v", err)
	}
}

func TestPauseResumeAndStop(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{
		Count: 14, Seed: 9,
		PhotoMin: 180_000, PhotoMax: 180_000,
		VideoMin: 220_000, VideoMax: 220_000,
		ChunkDelay: 12 * time.Millisecond,
	})
	env.connect()
	env.scanAndWait()
	if status, raw := env.do(http.MethodPost, "/api/settings", map[string]int{"concurrency": 1}); status != http.StatusOK {
		t.Fatalf("set concurrency: %d %s", status, raw)
	}
	if status, raw := env.do(http.MethodPost, "/api/download/start", map[string]any{}); status != http.StatusOK {
		t.Fatalf("start: %d %s", status, raw)
	}
	env.waitFor("an active transfer", 10*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "downloading" && len(s.Download.Active) > 0 && s.Download.Active[0].BytesDone > 0
	})
	if status, raw := env.do(http.MethodPost, "/api/download/pause", map[string]any{}); status != http.StatusOK {
		t.Fatalf("pause: %d %s", status, raw)
	}
	paused := env.waitFor("paused state", 5*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "paused" && len(s.Download.Active) == 0
	})
	time.Sleep(350 * time.Millisecond)
	still := env.state()
	if still.Download.Status != "paused" || still.Download.DoneItems != paused.Download.DoneItems {
		t.Fatalf("work continued while paused: before=%+v after=%+v", paused.Download, still.Download)
	}
	if len(still.Download.Active) != 0 {
		t.Fatalf("active transfers while paused: %+v", still.Download.Active)
	}
	// Pausing again is a conflict.
	if status, _ := env.do(http.MethodPost, "/api/download/pause", map[string]any{}); status != http.StatusConflict {
		t.Fatalf("second pause status = %d, want 409", status)
	}

	if status, raw := env.do(http.MethodPost, "/api/download/resume", map[string]any{}); status != http.StatusOK {
		t.Fatalf("resume: %d %s", status, raw)
	}
	env.waitFor("completion after resume", 25*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "complete" && s.Download.DoneItems == 14 && s.Download.FailedItems == 0
	})
	final := env.state()
	env.verifyArchive(final)

	// Stop and restart in a fresh environment.
	t.Run("stop keeps finished files and restart completes", func(t *testing.T) {
		env2 := newTestEnv(t, fakeamazon.Options{
			Count: 14, Seed: 13,
			PhotoMin: 180_000, PhotoMax: 180_000,
			VideoMin: 220_000, VideoMax: 220_000,
			ChunkDelay: 12 * time.Millisecond,
		})
		env2.connect()
		env2.scanAndWait()
		env2.do(http.MethodPost, "/api/settings", map[string]int{"concurrency": 1})
		if status, raw := env2.do(http.MethodPost, "/api/download/start", map[string]any{}); status != http.StatusOK {
			t.Fatalf("start: %d %s", status, raw)
		}
		env2.waitFor("an active transfer", 10*time.Second, func(s app.StateResponse) bool {
			return s.Download.Status == "downloading" && len(s.Download.Active) > 0 && s.Download.DoneItems >= 1
		})
		if status, raw := env2.do(http.MethodPost, "/api/download/stop", map[string]any{}); status != http.StatusOK {
			t.Fatalf("stop: %d %s", status, raw)
		}
		stopped := env2.waitFor("stopped state", 5*time.Second, func(s app.StateResponse) bool {
			return s.Download.Status == "idle"
		})
		if stopped.Catalog.DoneItems == 0 || stopped.Catalog.DoneItems >= 14 {
			t.Fatalf("unexpected partial count after stop: %d", stopped.Catalog.DoneItems)
		}
		if len(stopped.Runs) == 0 || stopped.Runs[0].Status != "stopped" {
			t.Fatalf("unexpected runs after stop: %+v", stopped.Runs)
		}
		if status, raw := env2.do(http.MethodPost, "/api/download/start", map[string]any{}); status != http.StatusOK {
			t.Fatalf("restart: %d %s", status, raw)
		}
		env2.waitFor("restart completion", 25*time.Second, func(s app.StateResponse) bool {
			return s.Download.Status == "complete" && s.Download.DoneItems == 14 && s.Download.FailedItems == 0
		})
		env2.verifyArchive(env2.state())
	})
}

func TestAuthExpiryAndFailedItemRetry(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{Count: 8, Seed: 21})
	env.connect()
	env.scanAndWait()

	// Make Amazon reject the session after a successful scan.
	env.fake.SetUnauthorized(true)
	env.do(http.MethodPost, "/api/download/start", map[string]any{})
	expired := env.waitFor("auth_required", 10*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "auth_required"
	})
	if !strings.Contains(strings.ToLower(expired.Download.Error), "session expired") {
		t.Fatalf("unexpected auth error: %q", expired.Download.Error)
	}
	if expired.Catalog.DoneItems != 0 {
		t.Fatalf("unexpected saved items after auth failure: %d", expired.Catalog.DoneItems)
	}
	// Reconnecting clears the failed job while keeping the catalog; retrying succeeds.
	env.fake.SetUnauthorized(false)
	reconnected := env.connect()
	if reconnected.Download.Status != "idle" || reconnected.Catalog.Total != 8 || !reconnected.Catalog.Scanned {
		t.Fatalf("state after reconnect: job=%s catalog=%d", reconnected.Download.Status, reconnected.Catalog.Total)
	}
	env.do(http.MethodPost, "/api/download/start", map[string]any{})
	env.waitFor("completion after reconnect", 15*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "complete" && s.Download.DoneItems == 8 && s.Download.FailedItems == 0
	})
	env.verifyArchive(env.state())

	t.Run("failed files can be retried", func(t *testing.T) {
		env2 := newTestEnv(t, fakeamazon.Options{Count: 6, Seed: 33, DownloadFail: 100, FailStatus: http.StatusBadRequest})
		env2.connect()
		env2.scanAndWait()
		env2.do(http.MethodPost, "/api/download/start", map[string]any{})
		failed := env2.waitFor("run with failures", 15*time.Second, func(s app.StateResponse) bool {
			return s.Download.Status == "complete" && s.Download.FailedItems == 6
		})
		if failed.Download.DoneItems != 0 || failed.Catalog.FailedItems != 6 || failed.Catalog.DoneItems != 0 {
			t.Fatalf("unexpected failed state: job=%+v catalog failed=%d done=%d", failed.Download, failed.Catalog.FailedItems, failed.Catalog.DoneItems)
		}
		if len(failed.Runs) == 0 || failed.Runs[0].Status != "partial" {
			t.Fatalf("run status: %+v", failed.Runs)
		}
		env2.fake.FailNextDownloads(0, 0)
		if status, raw := env2.do(http.MethodPost, "/api/download/start", map[string]any{}); status != http.StatusOK {
			t.Fatalf("retry start: %d %s", status, raw)
		}
		env2.waitFor("retry completion", 15*time.Second, func(s app.StateResponse) bool {
			return s.Download.Status == "complete" && s.Download.DoneItems == 6 && s.Download.FailedItems == 0
		})
		env2.verifyArchive(env2.state())
	})
}

func TestConnectingDifferentAccountClearsCatalog(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{Count: 10, Seed: 41})
	env.connect()
	env.scanAndWait()
	if state := env.state(); state.Catalog.Total != 10 {
		t.Fatalf("catalog total = %d", state.Catalog.Total)
	}

	second := fakeamazon.New(fakeamazon.Options{Count: 4, Seed: 42, OwnerID: "owner-two", PhotoMin: 150, PhotoMax: 500, VideoMin: 250, VideoMax: 700})
	env.swapFake(second)
	after := env.connect()
	if after.Catalog.Total != 0 || after.Catalog.Scanned {
		t.Fatalf("catalog was not cleared for a different account: %+v", after.Catalog)
	}
	found := false
	for _, ev := range after.Events {
		if strings.Contains(ev.Message, "different Amazon account") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected an account-switch event, got %+v", after.Events)
	}
	scanned := env.scanAndWait()
	if scanned.Catalog.Total != 4 {
		t.Fatalf("new account catalog total = %d, want 4", scanned.Catalog.Total)
	}
}

func TestFileCollisionIsNonDestructive(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{Count: 3, Seed: 55})
	env.connect()
	scanned := env.scanAndWait()
	items := env.allItems()
	// Plant a different file where the first download wants to land.
	var target store.Item
	for _, it := range items {
		target = it
		break
	}
	dest, err := archive.Resolve(env.photosDir, target.LocalPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("something irreplaceable"), 0o644); err != nil {
		t.Fatal(err)
	}
	env.do(http.MethodPost, "/api/download/start", map[string]any{})
	env.waitFor("completion", 15*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "complete" && s.Download.DoneItems == scanned.Catalog.Total && s.Download.FailedItems == 0
	})
	raw, err := os.ReadFile(dest)
	if err != nil || string(raw) != "something irreplaceable" {
		t.Fatalf("existing file was modified: %q err=%v", raw, err)
	}
	env.verifyArchive(env.state())
	// The collision item should have been filed under a numbered sibling.
	renamed := false
	for _, it := range env.allItems() {
		if it.ID == target.ID && it.LocalPath != target.LocalPath && strings.Contains(it.LocalPath, " (2)") {
			renamed = true
		}
	}
	if !renamed {
		t.Fatalf("colliding item did not receive a numbered sibling path: %+v", env.allItems())
	}
}

func TestVerifyAndRepairArchive(t *testing.T) {
	// 8 items, every fourth without MD5: 6 hash-verifiable, 2 size-only.
	env := newTestEnv(t, fakeamazon.Options{Count: 8, Seed: 77, NoMD5Every: 4})
	env.connect()
	env.scanAndWait()

	if status, raw := env.do(http.MethodPost, "/api/download/start", map[string]any{}); status != http.StatusOK {
		t.Fatalf("download start: %d %s", status, raw)
	}
	env.waitFor("initial download", 20*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "complete" && s.Download.DoneItems == 8
	})

	runVerify := func() app.StateResponse {
		t.Helper()
		if status, raw := env.do(http.MethodPost, "/api/verify", map[string]any{}); status != http.StatusOK {
			t.Fatalf("verify start: %d %s", status, raw)
		}
		return env.waitFor("verification complete", 15*time.Second, func(s app.StateResponse) bool {
			return s.Verify.Status == app.VerifyComplete && s.Verify.Checked == 8
		})
	}

	// A clean archive verifies with size-only items counted separately.
	clean := runVerify()
	if clean.Verify.Healthy != 6 || clean.Verify.SizeOnly != 2 || clean.Verify.Missing != 0 || clean.Verify.WrongSize != 0 || clean.Verify.ChecksumMismatch != 0 {
		t.Fatalf("clean verify counts: %+v", clean.Verify)
	}
	if len(clean.Verify.Issues) != 0 || clean.Verify.IssuesTruncated {
		t.Fatalf("clean verify issues: %+v", clean.Verify)
	}

	// Damage three hash-verifiable files in distinct ways.
	items := env.allItems()
	var md5Items []store.Item
	for _, it := range items {
		if it.MD5 != "" {
			md5Items = append(md5Items, it)
		}
	}
	if len(md5Items) != 6 {
		t.Fatalf("expected 6 items with MD5, got %d", len(md5Items))
	}
	missingItem, truncatedItem, corruptItem := md5Items[0], md5Items[1], md5Items[2]
	resolve := func(it store.Item) string {
		t.Helper()
		full, err := archive.Resolve(env.photosDir, it.LocalPath)
		if err != nil {
			t.Fatal(err)
		}
		return full
	}
	truncatedPath := resolve(truncatedItem)
	corruptPath := resolve(corruptItem)
	missingPath := resolve(missingItem)
	if err := os.Remove(missingPath); err != nil {
		t.Fatalf("delete for missing case: %v", err)
	}
	if err := os.Truncate(truncatedPath, truncatedItem.Size-1); err != nil {
		t.Fatalf("truncate for wrong-size case: %v", err)
	}
	f, err := os.OpenFile(corruptPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open for corruption case: %v", err)
	}
	var first [1]byte
	if _, err := f.ReadAt(first[:], 0); err != nil {
		f.Close()
		t.Fatalf("read for corruption case: %v", err)
	}
	first[0] ^= 0xff
	if _, err := f.WriteAt(first[:], 0); err != nil {
		f.Close()
		t.Fatalf("write for corruption case: %v", err)
	}
	f.Close()

	damaged := runVerify()
	if damaged.Verify.Healthy != 3 || damaged.Verify.SizeOnly != 2 {
		t.Fatalf("damaged verify healthy/size-only counts: %+v", damaged.Verify)
	}
	if damaged.Verify.Missing != 1 || damaged.Verify.WrongSize != 1 || damaged.Verify.ChecksumMismatch != 1 {
		t.Fatalf("damaged verify issue counts: %+v", damaged.Verify)
	}
	if len(damaged.Verify.Issues) != 3 {
		t.Fatalf("damaged verify issues = %+v", damaged.Verify.Issues)
	}
	kinds := map[string]string{}
	for _, issue := range damaged.Verify.Issues {
		kinds[issue.ID] = issue.Kind
	}
	if kinds[missingItem.ID] != "missing" || kinds[truncatedItem.ID] != "wrong_size" || kinds[corruptItem.ID] != "checksum_mismatch" {
		t.Fatalf("issue classification: %+v", kinds)
	}

	// Requeue only the three damaged items. Healthy and size-only files stay saved.
	status, raw := env.do(http.MethodPost, "/api/verify/repair", map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("repair: %d %s", status, raw)
	}
	var afterRepair app.StateResponse
	if err := json.Unmarshal(raw, &afterRepair); err != nil {
		t.Fatal(err)
	}
	if afterRepair.Verify.Status != app.VerifyIdle {
		t.Fatalf("verify state after repair = %s, want idle", afterRepair.Verify.Status)
	}
	if afterRepair.Catalog.DoneItems != 5 || afterRepair.Catalog.PendingItems != 3 || afterRepair.Catalog.FailedItems != 0 {
		t.Fatalf("catalog after requeue: %+v", afterRepair.Catalog)
	}

	// Downloading again repairs the three files without touching the others.
	if status, raw := env.do(http.MethodPost, "/api/download/start", map[string]any{}); status != http.StatusOK {
		t.Fatalf("repair download start: %d %s", status, raw)
	}
	env.waitFor("repair download", 20*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == "complete" && s.Download.DoneItems == 8 && s.Download.FailedItems == 0
	})
	env.verifyArchive(env.state())

	finalItems := map[string]store.Item{}
	for _, it := range env.allItems() {
		finalItems[it.ID] = it
	}
	// The missing file is restored in place under its original path.
	if got := finalItems[missingItem.ID]; got.LocalPath != missingItem.LocalPath || got.Status != store.StatusDone {
		t.Fatalf("missing item was not restored in place: %+v", got)
	}
	// Existing damaged files are never overwritten; repairs use numbered siblings.
	for _, original := range []store.Item{truncatedItem, corruptItem} {
		got := finalItems[original.ID]
		if got.Status != store.StatusDone || got.LocalPath == original.LocalPath || !strings.Contains(got.LocalPath, " (2)") {
			t.Fatalf("damaged item was not repaired via a numbered sibling: original=%+v final=%+v", original, got)
		}
		if _, err := os.Stat(resolve(original)); err != nil {
			t.Fatalf("original damaged file should remain in place for %s: %v", original.LocalPath, err)
		}
	}

	// A second verify run now reports a clean archive again.
	final := runVerify()
	if final.Verify.Healthy != 6 || final.Verify.SizeOnly != 2 || final.Verify.Missing != 0 || final.Verify.WrongSize != 0 || final.Verify.ChecksumMismatch != 0 {
		t.Fatalf("final verify counts: %+v", final.Verify)
	}

	// With no current verify report, repair is refused cleanly.
	if status, _ := env.do(http.MethodPost, "/api/verify/repair", map[string]any{}); status != http.StatusConflict {
		t.Fatalf("repair with no verify report status = %d, want 409", status)
	}
}

func TestSecurityHeaders(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{Count: 2})
	status, headers, _ := env.doWithHeader(http.MethodGet, "/api/health")
	if status != http.StatusOK {
		t.Fatalf("health status = %d", status)
	}
	csp := headers.Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'self'", "connect-src 'self'", "frame-ancestors 'none'", "base-uri 'none'"} {
		if !strings.Contains(csp, want) {
			t.Fatalf("CSP %q missing %q", csp, want)
		}
	}
	if got := headers.Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options = %q, want DENY", got)
	}
	if got := headers.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

func TestStartDownloadStopsWhenDestinationIsTooSmall(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{Count: 2})
	env.connect()
	huge := int64(1) << 60
	items := []store.CatalogItem{{
		ID: "huge", Name: "huge.jpg", ContentType: "image/jpeg", MediaKind: "photo",
		Size: huge, MD5: "aaa", ContentDate: "2024-01-01T00:00:00.000Z",
		CreatedDate: "2024-01-01T00:00:00.000Z", LocalPath: "2024/01/huge.jpg",
	}}
	meta := store.CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 1, Found: 1, Complete: true}
	if err := env.st.ReplaceCatalog(context.Background(), items, meta); err != nil {
		t.Fatalf("seed catalog: %v", err)
	}
	status, raw := env.do(http.MethodPost, "/api/download/start", map[string]any{})
	if status != http.StatusConflict || !strings.Contains(string(raw), "Not enough free space") {
		t.Fatalf("start without enough space: status=%d body=%s", status, raw)
	}
	state := env.state()
	if state.Download.Status != app.JobIdle || len(state.Runs) != 0 {
		t.Fatalf("run started despite low space: status=%s runs=%d", state.Download.Status, len(state.Runs))
	}
	var visible []string
	_ = filepath.Walk(env.photosDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() && !strings.Contains(filepath.ToSlash(path), "/.homeward/") {
			visible = append(visible, path)
		}
		return nil
	})
	if len(visible) != 0 {
		t.Fatalf("files written despite low space: %v", visible)
	}
}

func TestScanCapturesAmazonMetadata(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{Count: 12, Seed: 33, WithMetadata: true})
	env.connect()
	scanned := env.scanAndWait()
	if !scanned.Catalog.Complete || len(scanned.Catalog.Warnings) != 0 {
		t.Fatalf("scan should be complete without warnings: complete=%v warnings=%v", scanned.Catalog.Complete, scanned.Catalog.Warnings)
	}
	if scanned.Catalog.Folders != 3 {
		t.Fatalf("folders = %d, want 3", scanned.Catalog.Folders)
	}
	if len(scanned.Catalog.Albums) != 3 {
		t.Fatalf("albums = %+v, want 3", scanned.Catalog.Albums)
	}
	albums := map[string]store.AlbumSummary{}
	for _, a := range scanned.Catalog.Albums {
		albums[a.Name] = a
	}
	if a := albums["Best of 2024"]; a.KnownItems != 5 || a.TotalItems != 5 || a.Description != "Favorites from the year" {
		t.Fatalf("Best of 2024 summary: %+v", a)
	}
	if a := albums["Italy"]; a.KnownItems != 5 || a.TotalItems != 5 {
		t.Fatalf("Italy summary: %+v", a)
	}
	if a := albums["Family"]; a.KnownItems != 3 || a.TotalItems != 4 || a.Description != "Close to home" {
		t.Fatalf("Family summary should keep the external member in total only: %+v", a)
	}

	items := env.allItems()
	favorites, described := 0, 0
	for _, it := range items {
		if it.Favorite {
			favorites++
		}
		if it.Description != "" {
			described++
		}
	}
	if len(items) != 12 || favorites != 3 || described != 4 {
		t.Fatalf("item metadata counts: items=%d favorites=%d described=%d", len(items), favorites, described)
	}

	// Album filtering returns the known catalog members.
	albumCounts := map[string]int{}
	for _, albumID := range []string{"album-best-2024", "album-italy", "album-family"} {
		status, raw := env.do(http.MethodGet, "/api/items?album="+albumID+"&limit=200", nil)
		if status != http.StatusOK {
			t.Fatalf("album filter %s: %d %s", albumID, status, raw)
		}
		var page struct {
			Total int `json:"total"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Fatal(err)
		}
		albumCounts[albumID] = page.Total
	}
	if albumCounts["album-best-2024"] != 5 || albumCounts["album-italy"] != 5 || albumCounts["album-family"] != 3 {
		t.Fatalf("album filter counts: %+v", albumCounts)
	}

	// The manifest records album/folder membership, descriptions, and favorites.
	status, _, manifestBody := env.doWithHeader(http.MethodGet, "/api/manifest?format=json")
	if status != http.StatusOK {
		t.Fatalf("manifest: %d %s", status, manifestBody)
	}
	var manifest app.Manifest
	if err := json.Unmarshal(manifestBody, &manifest); err != nil {
		t.Fatal(err)
	}
	var bothAlbums, folderTrips, folderItaly, favoriteWithDescription int
	totalAlbumLinks, favoriteCount, describedCount, folderedCount := 0, 0, 0, 0
	for _, mi := range manifest.Items {
		totalAlbumLinks += len(mi.Albums)
		if mi.Favorite {
			favoriteCount++
		}
		if mi.Description != "" {
			describedCount++
		}
		if len(mi.Folders) > 0 {
			folderedCount++
		}
		albumNames := map[string]bool{}
		for _, a := range mi.Albums {
			albumNames[a.Name] = true
		}
		folderNames := map[string]bool{}
		for _, f := range mi.Folders {
			folderNames[f] = true
		}
		if albumNames["Best of 2024"] && albumNames["Italy"] {
			bothAlbums++
			if mi.Favorite && mi.Description != "" {
				favoriteWithDescription++
			}
		}
		if folderNames["Trips"] {
			folderTrips++
		}
		if folderNames["Trips / Italy 2024"] {
			folderItaly++
		}
	}
	if len(manifest.Items) != 12 || totalAlbumLinks != 13 {
		t.Fatalf("manifest album links: items=%d links=%d", len(manifest.Items), totalAlbumLinks)
	}
	if bothAlbums != 3 || favoriteWithDescription == 0 {
		t.Fatalf("expected overlapping album membership and a described favorite: both=%d favoriteWithDescription=%d", bothAlbums, favoriteWithDescription)
	}
	if favoriteCount != 3 || describedCount != 4 || folderedCount != 9 || folderTrips != 3 || folderItaly != 4 {
		t.Fatalf("manifest metadata counts: favorites=%d described=%d foldered=%d trips=%d italy=%d", favoriteCount, describedCount, folderedCount, folderTrips, folderItaly)
	}

	status, _, csvBody := env.doWithHeader(http.MethodGet, "/api/manifest?format=csv")
	if status != http.StatusOK {
		t.Fatalf("manifest csv: %d %s", status, csvBody)
	}
	rows, err := csv.NewReader(bytes.NewReader(csvBody)).ReadAll()
	if err != nil {
		t.Fatalf("parse manifest csv: %v", err)
	}
	if len(rows) != 13 {
		t.Fatalf("csv rows = %d, want 13", len(rows))
	}
	csvColumns := map[string]int{}
	for i, name := range rows[0] {
		csvColumns[name] = i
	}
	for _, col := range []string{"description", "favorite", "folders", "albums"} {
		if _, ok := csvColumns[col]; !ok {
			t.Fatalf("csv missing metadata column %q: %v", col, rows[0])
		}
	}

	// Downloading creates one file per item even though albums overlap.
	if status, raw := env.do(http.MethodPost, "/api/download/start", map[string]any{}); status != http.StatusOK {
		t.Fatalf("download start: %d %s", status, raw)
	}
	env.waitFor("download with metadata", 25*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == app.JobComplete && s.Download.DoneItems == 12 && s.Download.FailedItems == 0
	})
	env.verifyArchive(env.state())
	if visible := countVisibleFiles(env.photosDir); visible != 12 {
		t.Fatalf("visible files = %d, want 12; overlapping albums must not duplicate downloads", visible)
	}

	// A rescan keeps saved files, metadata, and non-duplicated memberships.
	again := env.scanAndWait()
	if again.Catalog.DoneItems != 12 || len(again.Catalog.Albums) != 3 || again.Catalog.Folders != 3 {
		t.Fatalf("rescan lost state or metadata: done=%d albums=%d folders=%d", again.Catalog.DoneItems, len(again.Catalog.Albums), again.Catalog.Folders)
	}
	if visible := countVisibleFiles(env.photosDir); visible != 12 {
		t.Fatalf("rescan duplicated files: %d", visible)
	}
	env.verifyArchive(env.state())
}

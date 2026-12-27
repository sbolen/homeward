package app_test

import (
	"bytes"
	"context"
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
}

func newTestEnv(t *testing.T, fakeOpts fakeamazon.Options) *testEnv {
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
	application, err := app.New(app.Config{
		DataDir:       dataDir,
		PhotosDir:     photosDir,
		Version:       "test",
		AmazonAPIBase: fakeSrv.URL,
		DownloadBase:  fakeSrv.URL,
		RequestDelay:  0,
	}, st)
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
		sum, err := archive.MD5File(full)
		if err != nil || !strings.EqualFold(sum, it.MD5) {
			e.t.Errorf("item %s md5 = %q, want %q (err %v)", it.ID, sum, it.MD5, err)
		}
	}
	parts, _ := filepath.Glob(filepath.Join(e.photosDir, ".homeward", "parts", "*.part"))
	if len(parts) != 0 {
		e.t.Errorf("temporary part files remain: %v", parts)
	}
}

func TestConnectScanDownloadAndVerify(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{Count: 36, Seed: 4})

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
	env.verifyArchive(done)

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

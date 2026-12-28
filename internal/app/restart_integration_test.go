package app_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sbolen/homeward/internal/app"
	"github.com/sbolen/homeward/internal/archive"
	"github.com/sbolen/homeward/internal/fakeamazon"
	"github.com/sbolen/homeward/internal/store"
)

func restartCleanEnv(extra ...string) []string {
	env := make([]string, 0, len(os.Environ())+len(extra))
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "HOMEWARD_") {
			env = append(env, kv)
		}
	}
	return append(env, extra...)
}

func restartFreeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

func restartBuildBinary(t *testing.T, dir string) string {
	t.Helper()
	bin := filepath.Join(dir, "homeward")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/homeward")
	cmd.Dir = "../.."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build homeward binary: %v\n%s", err, out)
	}
	return bin
}

func restartStart(t *testing.T, bin, addr, dataDir, photosDir, fakeURL, logPath string) *exec.Cmd {
	t.Helper()
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("open server log: %v", err)
	}
	cmd := exec.Command(bin)
	cmd.Env = restartCleanEnv(
		"HOMEWARD_ADDR="+addr,
		"HOMEWARD_DATA_DIR="+dataDir,
		"HOMEWARD_PHOTOS_DIR="+photosDir,
		"HOMEWARD_AMAZON_API_BASE="+fakeURL,
		"HOMEWARD_DOWNLOAD_BASE="+fakeURL,
		"HOMEWARD_REQUEST_DELAY=0",
	)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		logFile.Close()
		t.Fatalf("start homeward: %v", err)
	}
	// The child now owns a duplicate of the descriptor.
	logFile.Close()
	return cmd
}

func restartWaitHealthy(t *testing.T, base, logPath string, timeout time.Duration) {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := client.Get(base + "/api/health")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		lastErr = err
		time.Sleep(75 * time.Millisecond)
	}
	logBytes, _ := os.ReadFile(logPath)
	t.Fatalf("homeward at %s did not become healthy: %v\n%s", base, lastErr, logBytes)
}

func restartState(t *testing.T, client *http.Client, base string) app.StateResponse {
	t.Helper()
	resp, err := client.Get(base + "/api/state")
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("state returned %d: %s", resp.StatusCode, body)
	}
	var state app.StateResponse
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	return state
}

func restartPost(t *testing.T, client *http.Client, base, path string, body any) (int, []byte) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, base+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, out
}

func restartWaitFor(t *testing.T, client *http.Client, base, what string, timeout time.Duration, pred func(app.StateResponse) bool) app.StateResponse {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last app.StateResponse
	for time.Now().Before(deadline) {
		last = restartState(t, client, base)
		if pred(last) {
			return last
		}
		time.Sleep(80 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s; last download=%s done=%d active=%d", what, last.Download.Status, last.Download.DoneItems, len(last.Download.Active))
	return last
}

func countVisibleFiles(root string) int {
	count := 0
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".homeward" {
				return filepath.SkipDir
			}
			return nil
		}
		count++
		return nil
	})
	return count
}

func countPartFiles(root string) int {
	parts, _ := filepath.Glob(filepath.Join(root, ".homeward", "parts", "*.part"))
	return len(parts)
}

// TestAbruptRestartRecovery builds the real server binary, kills it with
// SIGKILL during an active transfer, restarts it against the same data and
// archive directories, and proves that recovery finishes cleanly.
func TestAbruptRestartRecovery(t *testing.T) {
	fake := fakeamazon.New(fakeamazon.Options{
		Count: 12, Seed: 91,
		PhotoMin: 3_000_000, PhotoMax: 3_000_000,
		VideoMin: 3_500_000, VideoMax: 3_500_000,
		ChunkDelay: 12 * time.Millisecond,
	})
	fakeSrv := httptest.NewServer(fake.Handler())
	defer fakeSrv.Close()

	tmp := t.TempDir()
	bin := restartBuildBinary(t, tmp)
	dataDir := filepath.Join(tmp, "data")
	photosDir := filepath.Join(tmp, "photos")
	logPath := filepath.Join(tmp, "homeward.log")
	addr := restartFreeAddr(t)
	base := "http://" + addr

	var proc *exec.Cmd
	killProc := func() {
		if proc != nil && proc.Process != nil {
			_ = proc.Process.Kill()
			_, _ = proc.Process.Wait()
		}
		proc = nil
	}
	t.Cleanup(killProc)

	proc = restartStart(t, bin, addr, dataDir, photosDir, fakeSrv.URL, logPath)
	restartWaitHealthy(t, base, logPath, 10*time.Second)
	client := &http.Client{Timeout: 20 * time.Second}

	if status, raw := restartPost(t, client, base, "/api/connection", map[string]string{"site": "com", "cookies": testCookies}); status != http.StatusOK {
		t.Fatalf("connect: %d %s", status, raw)
	}
	if status, raw := restartPost(t, client, base, "/api/scan", map[string]any{}); status != http.StatusOK {
		t.Fatalf("scan: %d %s", status, raw)
	}
	scanned := restartWaitFor(t, client, base, "initial scan", 15*time.Second, func(s app.StateResponse) bool {
		return s.Catalog.Scanned && !s.Catalog.Scanning && s.Catalog.Scan.FinishedAt != nil
	})
	if scanned.Catalog.Total != 12 {
		t.Fatalf("scan total = %d, want 12", scanned.Catalog.Total)
	}
	if status, raw := restartPost(t, client, base, "/api/settings", map[string]int{"concurrency": 1}); status != http.StatusOK {
		t.Fatalf("set concurrency: %d %s", status, raw)
	}
	if status, raw := restartPost(t, client, base, "/api/download/start", map[string]any{}); status != http.StatusOK {
		t.Fatalf("start download: %d %s", status, raw)
	}

	// Kill the process while one transfer is partially written and at least two
	// earlier files have already been finalized.
	mid := restartWaitFor(t, client, base, "mid-transfer state", 20*time.Second, func(s app.StateResponse) bool {
		if s.Download.Status != "downloading" || s.Download.DoneItems < 2 || len(s.Download.Active) == 0 {
			return false
		}
		a := s.Download.Active[0]
		return a.BytesDone > 0 && a.BytesDone < a.Size
	})
	killProc()

	if parts := countPartFiles(photosDir); parts < 1 {
		t.Fatalf("expected at least one .part file after SIGKILL, found %d", parts)
	}
	if visible := countVisibleFiles(photosDir); visible < 2 {
		t.Fatalf("expected finalized files to survive SIGKILL, found %d", visible)
	}

	// Restart the server against the same state and archive directories.
	proc = restartStart(t, bin, addr, dataDir, photosDir, fakeSrv.URL, logPath)
	restartWaitHealthy(t, base, logPath, 10*time.Second)
	after := restartState(t, client, base)
	if !after.Connection.Connected {
		t.Fatal("server did not restore the saved connection")
	}
	if !after.Catalog.Scanned || after.Catalog.Total != 12 {
		t.Fatalf("catalog after restart: %+v", after.Catalog)
	}
	if after.Catalog.FailedItems != 0 {
		t.Fatalf("failed items after restart = %d, want 0", after.Catalog.FailedItems)
	}
	if after.Catalog.DoneItems < 2 || after.Catalog.DoneItems >= 12 {
		t.Fatalf("saved items after restart = %d, want a partial count", after.Catalog.DoneItems)
	}
	if after.Catalog.DoneItems < mid.Download.DoneItems {
		t.Fatalf("saved items after restart = %d, fewer than the %d reported before the kill", after.Catalog.DoneItems, mid.Download.DoneItems)
	}
	if after.Catalog.PendingItems != 12-after.Catalog.DoneItems {
		t.Fatalf("pending = %d, done = %d, want pending = 12 - done", after.Catalog.PendingItems, after.Catalog.DoneItems)
	}
	if after.Download.Status != app.JobIdle {
		t.Fatalf("download status after restart = %s, want idle", after.Download.Status)
	}
	if len(after.Runs) < 1 {
		t.Fatalf("expected the interrupted run in the history, got %+v", after.Runs)
	}
	interrupted := after.Runs[0]
	if interrupted.Status != "interrupted" {
		t.Fatalf("newest run status = %s, want interrupted", interrupted.Status)
	}
	if !strings.Contains(interrupted.Error, "server stopped") {
		t.Fatalf("interrupted run error = %q", interrupted.Error)
	}
	if interrupted.DoneItems != after.Catalog.DoneItems || interrupted.DoneItems < 2 {
		t.Fatalf("interrupted run counters = done %d, want %d", interrupted.DoneItems, after.Catalog.DoneItems)
	}
	if interrupted.MD5VerifiedItems != interrupted.DoneItems || interrupted.SizeOnlyItems != 0 {
		t.Fatalf("interrupted run verification counters: %+v", interrupted)
	}
	if interrupted.Bytes <= 0 {
		t.Fatalf("interrupted run bytes = %d, want > 0", interrupted.Bytes)
	}
	foundNotice := false
	for _, ev := range after.Events {
		if strings.Contains(ev.Message, "interrupted run") {
			foundNotice = true
			break
		}
	}
	if !foundNotice {
		t.Fatalf("activity feed is missing the interrupted-run notice: %+v", after.Events)
	}
	if parts := countPartFiles(photosDir); parts < 1 {
		t.Fatalf("partial file was not preserved across restart: %d parts", parts)
	}
	// Each of the pre-crash files is present and no .part was promoted to a final name.
	if visible := countVisibleFiles(photosDir); visible != after.Catalog.DoneItems {
		t.Fatalf("visible files = %d, saved items = %d; a partial file may have a final name", visible, after.Catalog.DoneItems)
	}

	// Resume and let the queue finish.
	if status, raw := restartPost(t, client, base, "/api/download/start", map[string]any{}); status != http.StatusOK {
		t.Fatalf("resume after restart: %d %s", status, raw)
	}
	final := restartWaitFor(t, client, base, "completion after restart", 40*time.Second, func(s app.StateResponse) bool {
		return s.Download.Status == app.JobComplete && s.Download.DoneItems == 12 && s.Download.FailedItems == 0
	})
	if final.Catalog.DoneItems != 12 || final.Catalog.PendingItems != 0 || final.Catalog.FailedItems != 0 {
		t.Fatalf("final catalog: %+v", final.Catalog)
	}
	if final.Catalog.MD5VerifiedItems != 12 || final.Catalog.SizeOnlyItems != 0 {
		t.Fatalf("final verification counts: %+v", final.Catalog)
	}
	if countPartFiles(photosDir) != 0 {
		t.Fatal("partial files remain after recovery completed")
	}
	if visible := countVisibleFiles(photosDir); visible != 12 {
		t.Fatalf("visible files = %d, want 12 (duplicates or leftovers present)", visible)
	}
	if len(final.Runs) < 2 || final.Runs[0].Status != "complete" || final.Runs[0].DoneItems != 12 || final.Runs[1].Status != "interrupted" {
		t.Fatalf("run history after recovery: %+v", final.Runs)
	}

	// Every file on disk matches the catalog, and paths are unique.
	resp, err := client.Get(base + "/api/items?status=done&limit=200")
	if err != nil {
		t.Fatalf("get items: %v", err)
	}
	var page struct {
		Items []store.Item `json:"items"`
		Total int          `json:"total"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		resp.Body.Close()
		t.Fatalf("decode items: %v", err)
	}
	resp.Body.Close()
	if page.Total != 12 || len(page.Items) != 12 {
		t.Fatalf("items after recovery: total=%d items=%d", page.Total, len(page.Items))
	}
	seenPaths := map[string]bool{}
	for _, it := range page.Items {
		if it.Status != store.StatusDone || it.VerificationLevel != store.VerificationSizeAndMD5 {
			t.Fatalf("item not done with MD5 verification: %+v", it)
		}
		if seenPaths[it.LocalPath] {
			t.Fatalf("duplicate final path in catalog: %s", it.LocalPath)
		}
		seenPaths[it.LocalPath] = true
		full, err := archive.Resolve(photosDir, it.LocalPath)
		if err != nil {
			t.Fatalf("resolve %s: %v", it.LocalPath, err)
		}
		info, err := os.Stat(full)
		if err != nil {
			t.Fatalf("stat %s: %v", it.LocalPath, err)
		}
		if info.Size() != it.Size {
			t.Fatalf("%s size = %d, want %d", it.LocalPath, info.Size(), it.Size)
		}
		sum, err := archive.MD5File(full)
		if err != nil || !strings.EqualFold(sum, it.MD5) {
			t.Fatalf("%s md5 = %q, want %q (err %v)", it.LocalPath, sum, it.MD5, err)
		}
	}

	// The server log should show a clean second start, not repeated crashes.
	logBytes, _ := os.ReadFile(logPath)
	if !bytes.Contains(logBytes, []byte("Homeward restarted after an interrupted run")) {
		t.Fatalf("server log missing restart notice:\n%s", logBytes)
	}
}

package amazon_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/sbolen/homeward/internal/amazon"
	"github.com/sbolen/homeward/internal/fakeamazon"
)

func newTestClient(t *testing.T, fake *fakeamazon.Server, opts amazon.Options) (*amazon.Client, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(fake.Handler())
	t.Cleanup(ts.Close)
	site, _ := amazon.SiteByKey("com")
	cookies := map[string]string{"session-id": "test", "ubid-main": "test", "at-main": "test"}
	if opts.APIBase == "" {
		opts.APIBase = ts.URL
	}
	if opts.DownloadBase == "" {
		opts.DownloadBase = ts.URL
	}
	if opts.MaxRetries == 0 {
		opts.MaxRetries = 1
	}
	return amazon.NewClient(site, cookies, opts), ts
}

func TestResolveAndEnumerateWithDateWindowSplitting(t *testing.T) {
	fake := fakeamazon.New(fakeamazon.Options{
		Count: 74, Seed: 11,
		PhotoMin: 100, PhotoMax: 400,
		VideoMin: 300, VideoMax: 600,
	})
	client, _ := newTestClient(t, fake, amazon.Options{WindowThreshold: 8})
	ctx := context.Background()

	if err := client.Resolve(ctx); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if client.OwnerID() != "owner-demo" || client.AppID() != "demo-app-id" {
		t.Fatalf("unexpected identity: owner=%q app=%q", client.OwnerID(), client.AppID())
	}

	var lastFound int
	nodes, stats, err := client.Enumerate(ctx, func(found int, _ string) { lastFound = found })
	if err != nil {
		t.Fatalf("Enumerate: %v", err)
	}
	if len(nodes) != 74 || stats.Found != 74 || stats.TotalReported != 74 {
		t.Fatalf("got %d nodes, stats=%+v", len(nodes), stats)
	}
	if stats.Windows <= 1 {
		t.Fatalf("expected adaptive window splitting, got %d windows", stats.Windows)
	}
	if len(stats.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", stats.Warnings)
	}
	if lastFound != 74 {
		t.Fatalf("progress callback last value = %d, want 74", lastFound)
	}
	seen := map[string]bool{}
	for _, n := range nodes {
		if seen[n.ID] {
			t.Fatalf("duplicate node id %s", n.ID)
		}
		seen[n.ID] = true
		if n.MediaKind() != "photo" && n.MediaKind() != "video" {
			t.Fatalf("unexpected media kind %q for %s (%s)", n.MediaKind(), n.ID, n.ContentProperties.ContentType)
		}
	}
}

func TestLoadLibraryMetadata(t *testing.T) {
	ctx := context.Background()
	fake := fakeamazon.New(fakeamazon.Options{
		Count: 12, Seed: 3, WithMetadata: true,
		PhotoMin: 100, PhotoMax: 200, VideoMin: 100, VideoMax: 200,
	})
	client, _ := newTestClient(t, fake, amazon.Options{})
	if err := client.Resolve(ctx); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	meta, warnings, err := client.LoadLibraryMetadata(ctx)
	if err != nil {
		t.Fatalf("LoadLibraryMetadata: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(meta.Folders) != 3 {
		t.Fatalf("folders = %d, want 3: %+v", len(meta.Folders), meta.Folders)
	}
	folders := map[string]amazon.Folder{}
	for _, f := range meta.Folders {
		folders[f.ID] = f
	}
	if folders["folder-trips"].Name != "Trips" || len(folders["folder-trips"].Parents) != 1 || folders["folder-trips"].Parents[0] != "root" {
		t.Fatalf("unexpected Trips folder: %+v", folders["folder-trips"])
	}
	if folders["folder-italy"].Name != "Italy 2024" || folders["folder-italy"].Parents[0] != "folder-trips" {
		t.Fatalf("unexpected Italy folder: %+v", folders["folder-italy"])
	}
	if folders["folder-family"].Name != "Family" {
		t.Fatalf("unexpected Family folder: %+v", folders["folder-family"])
	}

	if len(meta.Albums) != 3 {
		t.Fatalf("albums = %d, want 3: %+v", len(meta.Albums), meta.Albums)
	}
	albums := map[string]amazon.Album{}
	for _, a := range meta.Albums {
		albums[a.Name] = a
	}
	if a := albums["Best of 2024"]; a.Description != "Favorites from the year" || len(a.ItemIDs) != 5 {
		t.Fatalf("unexpected Best of 2024: %+v", a)
	}
	if a := albums["Italy"]; len(a.ItemIDs) != 5 {
		t.Fatalf("unexpected Italy album: %+v", a)
	}
	if a := albums["Family"]; len(a.ItemIDs) != 4 || a.Description != "Close to home" {
		t.Fatalf("unexpected Family album: %+v", a)
	}
	foundExternal := false
	for _, id := range albums["Family"].ItemIDs {
		if id == "external-node" {
			foundExternal = true
		}
	}
	if !foundExternal {
		t.Fatalf("Family album should keep the external member id: %+v", albums["Family"].ItemIDs)
	}
	// Two albums can share members.
	best := map[string]bool{}
	for _, id := range albums["Best of 2024"].ItemIDs {
		best[id] = true
	}
	shared := 0
	for _, id := range albums["Italy"].ItemIDs {
		if best[id] {
			shared++
		}
	}
	if shared == 0 {
		t.Fatal("expected overlapping members between Best of 2024 and Italy")
	}

	// Without metadata the same endpoints return empty collections cleanly.
	plain, _ := newTestClient(t, fakeamazon.New(fakeamazon.Options{Count: 4, PhotoMin: 100, PhotoMax: 200, VideoMin: 100, VideoMax: 200}), amazon.Options{})
	if err := plain.Resolve(ctx); err != nil {
		t.Fatal(err)
	}
	emptyMeta, emptyWarnings, err := plain.LoadLibraryMetadata(ctx)
	if err != nil || len(emptyWarnings) != 0 || len(emptyMeta.Folders) != 0 || len(emptyMeta.Albums) != 0 {
		t.Fatalf("empty metadata: meta=%+v warnings=%v err=%v", emptyMeta, emptyWarnings, err)
	}
}

func TestSearchAuthFailureIsRecognised(t *testing.T) {
	fake := fakeamazon.New(fakeamazon.Options{Count: 4, PhotoMin: 100, PhotoMax: 200, VideoMin: 100, VideoMax: 200})
	client, _ := newTestClient(t, fake, amazon.Options{})
	ctx := context.Background()
	if err := client.Resolve(ctx); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	fake.SetUnauthorized(true)
	_, err := client.SearchPage(ctx, "type:(PHOTOS OR VIDEOS)", 0, 1)
	if !amazon.IsAuthError(err) {
		t.Fatalf("expected auth error, got %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "rejected") {
		t.Fatalf("unexpected auth error text: %v", err)
	}
}

func TestOpenDownloadSupportsRange(t *testing.T) {
	fake := fakeamazon.New(fakeamazon.Options{Count: 4, Seed: 2, PhotoMin: 100, PhotoMax: 200, VideoMin: 100, VideoMax: 200})
	client, _ := newTestClient(t, fake, amazon.Options{})
	ctx := context.Background()
	if err := client.Resolve(ctx); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	resp, err := client.SearchPage(ctx, "type:(PHOTOS OR VIDEOS)", 0, 10)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	node := resp.Data[0]
	full, err := client.OpenDownload(ctx, node.ID, 0)
	if err != nil {
		t.Fatalf("full download: %v", err)
	}
	fullBody, _ := io.ReadAll(full.Body)
	full.Body.Close()
	if int64(len(fullBody)) != node.ContentProperties.Size {
		t.Fatalf("full size = %d, want %d", len(fullBody), node.ContentProperties.Size)
	}

	partial, err := client.OpenDownload(ctx, node.ID, 10)
	if err != nil {
		t.Fatalf("range download: %v", err)
	}
	partBody, _ := io.ReadAll(partial.Body)
	partial.Body.Close()
	if partial.StatusCode != http.StatusPartialContent {
		t.Fatalf("range status = %d, want 206", partial.StatusCode)
	}
	if string(partBody) != string(fullBody[10:]) {
		t.Fatalf("range body does not match suffix")
	}
	if !strings.HasPrefix(partial.Header.Get("Content-Range"), "bytes 10-") {
		t.Fatalf("unexpected Content-Range %q", partial.Header.Get("Content-Range"))
	}
}

type headerRecorder struct {
	mu      sync.Mutex
	headers http.Header
	called  bool
}

func (h *headerRecorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	h.called = true
	h.headers = r.Header.Clone()
	h.mu.Unlock()
	_, _ = w.Write([]byte("redirected-content"))
}

func TestRedirectsOutsideAmazonDropCredentials(t *testing.T) {
	rec := &headerRecorder{}
	target := httptest.NewServer(rec)
	defer target.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/signed-object", http.StatusFound)
	}))
	defer redirector.Close()

	site, _ := amazon.SiteByKey("com")
	client := amazon.NewClient(site, map[string]string{"session-id": "secret", "ubid-main": "u", "at-main": "a"}, amazon.Options{
		DownloadBase: redirector.URL,
		AppID:        "app",
		OwnerID:      "owner",
		MaxRetries:   1,
	})
	resp, err := client.OpenDownload(context.Background(), "node-1", 0)
	if err != nil {
		t.Fatalf("OpenDownload: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "redirected-content" {
		t.Fatalf("unexpected body %q", body)
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if !rec.called {
		t.Fatal("target was not reached")
	}
	for _, name := range []string{"Cookie", "X-Amzn-Sessionid", "X-Amz-Clouddrive-Appid", "X-Requested-With"} {
		if v := rec.headers.Get(name); v != "" {
			t.Errorf("target received leaked %s header: %q", name, v)
		}
	}
}

func TestErrorsFromAmazonAreTyped(t *testing.T) {
	fake := fakeamazon.New(fakeamazon.Options{Count: 4, PhotoMin: 100, PhotoMax: 200, VideoMin: 100, VideoMax: 200, DownloadFail: 1, FailStatus: http.StatusServiceUnavailable})
	client, _ := newTestClient(t, fake, amazon.Options{MaxRetries: 1})
	ctx := context.Background()
	if err := client.Resolve(ctx); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	resp, err := client.SearchPage(ctx, "type:(PHOTOS OR VIDEOS)", 0, 10)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	_, err = client.OpenDownload(ctx, resp.Data[0].ID, 0)
	var he *amazon.HTTPError
	if !errors.As(err, &he) || he.Status != http.StatusServiceUnavailable {
		t.Fatalf("expected typed 503 error, got %v", err)
	}
}

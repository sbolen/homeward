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

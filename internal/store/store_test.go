package store

import (
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func sampleCatalog() []CatalogItem {
	return []CatalogItem{
		{ID: "a", Name: "a.jpg", ContentType: "image/jpeg", MediaKind: "photo", Size: 100, MD5: "aaa", ContentDate: "2024-05-01T00:00:00.000Z", CreatedDate: "2024-05-02T00:00:00.000Z", LocalPath: "2024/05/a.jpg"},
		{ID: "b", Name: "b.mp4", ContentType: "video/mp4", MediaKind: "video", Size: 200, MD5: "bbb", ContentDate: "2023-01-01T00:00:00.000Z", CreatedDate: "2023-01-02T00:00:00.000Z", LocalPath: "2023/01/b.mp4"},
		{ID: "c", Name: "c.png", ContentType: "image/png", MediaKind: "photo", Size: 300, MD5: "ccc", ContentDate: "", CreatedDate: "2025-02-03T00:00:00.000Z", LocalPath: "2025/02/c.png"},
	}
}

func TestVerificationLevelsAcrossDoneRescanAndRuns(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	items := []CatalogItem{
		{ID: "with-md5", Name: "with.jpg", ContentType: "image/jpeg", MediaKind: "photo", Size: 100, MD5: "abc", ContentDate: "2024-01-01T00:00:00.000Z", CreatedDate: "2024-01-01T00:00:00.000Z", LocalPath: "2024/01/with.jpg"},
		{ID: "no-md5", Name: "without.jpg", ContentType: "image/jpeg", MediaKind: "photo", Size: 200, MD5: "", ContentDate: "2024-01-02T00:00:00.000Z", CreatedDate: "2024-01-02T00:00:00.000Z", LocalPath: "2024/01/without.jpg"},
		{ID: "gains-md5", Name: "gains.jpg", ContentType: "image/jpeg", MediaKind: "photo", Size: 300, MD5: "", ContentDate: "2024-01-03T00:00:00.000Z", CreatedDate: "2024-01-03T00:00:00.000Z", LocalPath: "2024/01/gains.jpg"},
	}
	if err := s.ReplaceCatalog(ctx, items, CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}); err != nil {
		t.Fatal(err)
	}
	_ = s.MarkDone(ctx, "with-md5", "2024/01/with.jpg", 100)
	_ = s.MarkDone(ctx, "no-md5", "2024/01/without.jpg", 200)
	_ = s.MarkDone(ctx, "gains-md5", "2024/01/gains.jpg", 300)

	done, total, err := s.ListItems(ctx, ItemFilter{Status: "done"})
	if err != nil || total != 3 {
		t.Fatalf("ListItems: total=%d err=%v", total, err)
	}
	levels := map[string]string{}
	for _, it := range done {
		levels[it.ID] = it.VerificationLevel
	}
	if levels["with-md5"] != VerificationSizeAndMD5 {
		t.Errorf("with-md5 level = %q, want %q", levels["with-md5"], VerificationSizeAndMD5)
	}
	if levels["no-md5"] != VerificationSizeOnly || levels["gains-md5"] != VerificationSizeOnly {
		t.Errorf("size-only levels = %q / %q", levels["no-md5"], levels["gains-md5"])
	}

	sum, err := s.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sum.MD5VerifiedItems != 1 || sum.SizeOnlyItems != 2 || sum.DoneItems != 3 {
		t.Fatalf("summary verification counts: %+v", sum)
	}

	runID, err := s.StartRun(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.FinishRun(ctx, runID, "stopped", 3, 0, 600, ""); err != nil {
		t.Fatal(err)
	}
	runs, err := s.RecentRuns(ctx, 5)
	if err != nil || len(runs) != 1 {
		t.Fatalf("runs: %+v err=%v", runs, err)
	}
	if runs[0].MD5VerifiedItems != 1 || runs[0].SizeOnlyItems != 2 {
		t.Fatalf("run verification counts: %+v", runs[0])
	}

	// An unchanged rescan preserves the recorded verification levels.
	if err := s.ReplaceCatalog(ctx, items, CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}); err != nil {
		t.Fatal(err)
	}
	again, _, _ := s.ListItems(ctx, ItemFilter{})
	for _, it := range again {
		if it.Status != StatusDone || it.VerificationLevel != levels[it.ID] {
			t.Fatalf("rescan changed verification state for %s: %+v", it.ID, it)
		}
	}

	// If Amazon later supplies an MD5 for a previously size-only item, it
	// returns to pending so the file can be verified against the digest.
	updated := append([]CatalogItem(nil), items...)
	updated[2].MD5 = "newdigest"
	if err := s.ReplaceCatalog(ctx, updated, CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}); err != nil {
		t.Fatal(err)
	}
	recheck, _, _ := s.ListItems(ctx, ItemFilter{Query: "gains.jpg"})
	if len(recheck) != 1 || recheck[0].Status != StatusPending || recheck[0].VerificationLevel != "" {
		t.Fatalf("item gaining an MD5 was not reset: %+v", recheck)
	}
	sum, _ = s.Summary(ctx)
	if sum.MD5VerifiedItems != 1 || sum.SizeOnlyItems != 1 || sum.DoneItems != 2 {
		t.Fatalf("summary after MD5 gain: %+v", sum)
	}
}

func TestOpenMigratesVerificationColumns(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")
	u := &url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	raw, err := sql.Open("sqlite", u.String())
	if err != nil {
		t.Fatal(err)
	}
	oldSchema := `
	CREATE TABLE items (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, content_type TEXT NOT NULL DEFAULT '',
		media_kind TEXT NOT NULL DEFAULT 'other', size INTEGER NOT NULL DEFAULT 0,
		md5 TEXT NOT NULL DEFAULT '', content_date TEXT NOT NULL DEFAULT '',
		created_date TEXT NOT NULL DEFAULT '', local_path TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'pending', downloaded_size INTEGER NOT NULL DEFAULT 0,
		error TEXT NOT NULL DEFAULT '', attempts INTEGER NOT NULL DEFAULT 0,
		in_catalog INTEGER NOT NULL DEFAULT 1, completed_at TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE runs (
		id INTEGER PRIMARY KEY AUTOINCREMENT, started_at TEXT NOT NULL,
		finished_at TEXT NOT NULL DEFAULT '', status TEXT NOT NULL,
		total_items INTEGER NOT NULL DEFAULT 0, done_items INTEGER NOT NULL DEFAULT 0,
		failed_items INTEGER NOT NULL DEFAULT 0, bytes INTEGER NOT NULL DEFAULT 0,
		error TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
	INSERT INTO settings (key, value) VALUES ('catalog_meta', '{"scannedAt":"2026-01-01T00:00:00Z","amazonTotal":3,"found":3,"complete":true}');
	INSERT INTO items (id, name, size, md5, local_path, status, in_catalog, completed_at) VALUES
		('old-md5', 'a.jpg', 10, 'abc', '2024/01/a.jpg', 'done', 1, '2026-01-01T00:00:00Z'),
		('old-size', 'b.jpg', 20, '', '2024/01/b.jpg', 'done', 1, '2026-01-01T00:00:00Z'),
		('old-pending', 'c.jpg', 30, 'def', '2024/01/c.jpg', 'pending', 1, '');
	INSERT INTO runs (started_at, finished_at, status, total_items, done_items, bytes) VALUES
		('2026-01-01T00:00:00Z', '2026-01-01T00:01:00Z', 'stopped', 3, 2, 30);
	`
	if _, err := raw.Exec(oldSchema); err != nil {
		t.Fatal(err)
	}
	raw.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open old database: %v", err)
	}
	defer s.Close()

	items, _, err := s.ListItems(ctx, ItemFilter{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, it := range items {
		got[it.ID] = it.VerificationLevel
	}
	if got["old-md5"] != VerificationSizeAndMD5 || got["old-size"] != VerificationSizeOnly || got["old-pending"] != "" {
		t.Fatalf("migrated verification levels: %+v", got)
	}
	sum, err := s.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sum.DoneItems != 2 || sum.MD5VerifiedItems != 1 || sum.SizeOnlyItems != 1 || sum.PendingItems != 1 {
		t.Fatalf("summary after migration: %+v", sum)
	}
	runs, err := s.RecentRuns(ctx, 5)
	if err != nil || len(runs) != 1 {
		t.Fatalf("runs after migration: %+v err=%v", runs, err)
	}
	if runs[0].MD5VerifiedItems != 0 || runs[0].SizeOnlyItems != 0 {
		t.Fatalf("old run columns not defaulted: %+v", runs[0])
	}
}

func TestReplaceCatalogSummaryAndPreservation(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	empty, err := s.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Scanned || empty.Total != 0 || empty.ByYear == nil {
		t.Fatalf("unexpected empty summary: %+v", empty)
	}

	meta := CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}
	if err := s.ReplaceCatalog(ctx, sampleCatalog(), meta); err != nil {
		t.Fatalf("ReplaceCatalog: %v", err)
	}
	if err := s.MarkDone(ctx, "a", "2024/05/a.jpg", 100); err != nil {
		t.Fatal(err)
	}

	sum, err := s.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !sum.Scanned || sum.Total != 3 || sum.Photos != 2 || sum.Videos != 1 || sum.TotalBytes != 600 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
	if sum.DoneItems != 1 || sum.DoneBytes != 100 || sum.PendingItems != 2 || sum.FailedItems != 0 {
		t.Fatalf("unexpected download counts: %+v", sum)
	}
	if len(sum.ByYear) != 3 || sum.ByYear[0].Year != "2025" || sum.ByYear[1].Year != "2024" || sum.ByYear[2].Year != "2023" {
		t.Fatalf("unexpected byYear order: %+v", sum.ByYear)
	}

	// Re-scan: a is unchanged and stays done; c changed size and returns to
	// pending; b disappeared; d is new.
	second := []CatalogItem{
		{ID: "a", Name: "a.jpg", ContentType: "image/jpeg", MediaKind: "photo", Size: 100, MD5: "aaa", ContentDate: "2024-05-01T00:00:00.000Z", CreatedDate: "2024-05-02T00:00:00.000Z", LocalPath: "2024/05/a.jpg"},
		{ID: "c", Name: "c.png", ContentType: "image/png", MediaKind: "photo", Size: 350, MD5: "ccc2", ContentDate: "", CreatedDate: "2025-02-03T00:00:00.000Z", LocalPath: "2025/02/c.png"},
		{ID: "d", Name: "d.heic", ContentType: "image/heic", MediaKind: "photo", Size: 50, MD5: "ddd", ContentDate: "2022-12-31T00:00:00.000Z", CreatedDate: "2023-01-01T00:00:00.000Z", LocalPath: "2022/12/d.heic"},
	}
	if err := s.ReplaceCatalog(ctx, second, CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}); err != nil {
		t.Fatalf("second ReplaceCatalog: %v", err)
	}
	items, total, err := s.ListItems(ctx, ItemFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 {
		t.Fatalf("total after rescan = %d, want 3", total)
	}
	byID := map[string]Item{}
	for _, it := range items {
		byID[it.ID] = it
	}
	if byID["a"].Status != StatusDone || byID["a"].LocalPath != "2024/05/a.jpg" || byID["a"].DownloadedSize != 100 {
		t.Fatalf("saved item was not preserved: %+v", byID["a"])
	}
	if _, ok := byID["b"]; ok {
		t.Fatal("removed item should not be in the active catalog")
	}
	if byID["c"].Status != StatusPending || byID["c"].DownloadedSize != 0 {
		t.Fatalf("changed item should return to pending: %+v", byID["c"])
	}
	if byID["d"].Status != StatusPending || !byID["d"].InCatalog {
		t.Fatalf("new item unexpected: %+v", byID["d"])
	}
}

func TestListItemsFiltersAndPaging(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if err := s.ReplaceCatalog(ctx, sampleCatalog(), CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}); err != nil {
		t.Fatal(err)
	}
	_ = s.MarkDone(ctx, "c", "2025/02/c.png", 300)
	_ = s.MarkFailed(ctx, "b", "boom")

	photos, total, err := s.ListItems(ctx, ItemFilter{Kind: "photo"})
	if err != nil || total != 2 || len(photos) != 2 {
		t.Fatalf("photo filter: total=%d items=%d err=%v", total, len(photos), err)
	}
	failed, total, err := s.ListItems(ctx, ItemFilter{Status: "failed"})
	if err != nil || total != 1 || failed[0].ID != "b" {
		t.Fatalf("failed filter: %+v total=%d err=%v", failed, total, err)
	}
	search, total, err := s.ListItems(ctx, ItemFilter{Query: "a.jp"})
	if err != nil || total != 1 || search[0].ID != "a" {
		t.Fatalf("search filter: %+v total=%d err=%v", search, total, err)
	}
	search, total, err = s.ListItems(ctx, ItemFilter{Query: "100%"})
	if err != nil || total != 0 {
		t.Fatalf("wildcard should be escaped: total=%d err=%v", total, err)
	}
	page, total, err := s.ListItems(ctx, ItemFilter{Limit: 2, Offset: 2})
	if err != nil || total != 3 || len(page) != 1 {
		t.Fatalf("paging: total=%d items=%d err=%v", total, len(page), err)
	}
}

func TestRunLifecycleQueueAndEvents(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if err := s.ReplaceCatalog(ctx, sampleCatalog(), CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}); err != nil {
		t.Fatal(err)
	}
	_ = s.MarkDone(ctx, "a", "2024/05/a.jpg", 100)

	runID, err := s.StartRun(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	// Newest effective date first: c (2025-02-03 upload fallback), then b.
	first, err := s.ClaimNextPending(ctx)
	if err != nil || first == nil || first.ID != "c" {
		t.Fatalf("first claim = %+v, err=%v", first, err)
	}
	if first.Status != StatusDownloading || first.Attempts != 1 {
		t.Fatalf("claimed item state: %+v", first)
	}
	if err := s.ReleaseItem(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	first, _ = s.ClaimNextPending(ctx)
	if first == nil || first.ID != "c" || first.Attempts != 2 {
		t.Fatalf("re-claim = %+v", first)
	}
	if err := s.MarkFailed(ctx, first.ID, "nope"); err != nil {
		t.Fatal(err)
	}
	second, _ := s.ClaimNextPending(ctx)
	if second == nil || second.ID != "b" {
		t.Fatalf("second claim = %+v", second)
	}
	if err := s.MarkDone(ctx, second.ID, second.LocalPath, second.Size); err != nil {
		t.Fatal(err)
	}
	third, _ := s.ClaimNextPending(ctx)
	if third != nil {
		t.Fatalf("expected queue empty, got %+v", third)
	}
	if err := s.FinishRun(ctx, runID, "partial", 2, 1, 300, ""); err != nil {
		t.Fatal(err)
	}
	runs, err := s.RecentRuns(ctx, 5)
	if err != nil || len(runs) != 1 || runs[0].Status != "partial" || runs[0].FailedItems != 1 || runs[0].DoneItems != 2 {
		t.Fatalf("runs: %+v err=%v", runs, err)
	}

	// A new run resets failed items and keeps done items out of the queue.
	if _, err := s.StartRun(ctx, 3); err != nil {
		t.Fatal(err)
	}
	again, _ := s.ClaimNextPending(ctx)
	if again == nil || again.ID != "c" || again.Attempts != 3 {
		t.Fatalf("retry claim = %+v", again)
	}

	_ = s.AddEvent(ctx, "info", "hello")
	_ = s.AddEvent(ctx, "success", "world")
	events, err := s.RecentEvents(ctx, 10)
	if err != nil || len(events) != 2 || events[0].Message != "world" || events[0].Level != "success" {
		t.Fatalf("events: %+v err=%v", events, err)
	}

	// Simulate a crash mid-download and verify recovery.
	interruptedRuns, err := s.ResetInterrupted(ctx)
	if err != nil || interruptedRuns != 1 {
		t.Fatalf("ResetInterrupted: runs=%d err=%v", interruptedRuns, err)
	}
	pending, _, _ := s.ListItems(ctx, ItemFilter{Status: "pending"})
	if len(pending) < 1 {
		t.Fatal("downloading item was not returned to pending")
	}
	runs, _ = s.RecentRuns(ctx, 5)
	if runs[0].Status != "interrupted" {
		t.Fatalf("running run was not marked interrupted: %+v", runs[0])
	}
	if runs[0].DoneItems != 2 || runs[0].MD5VerifiedItems != 2 || runs[0].Bytes != 300 {
		t.Fatalf("interrupted run counters are not accurate: %+v", runs[0])
	}

	if err := s.ClearLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	sum, _ := s.Summary(ctx)
	if sum.Scanned || sum.Total != 0 {
		t.Fatalf("library was not cleared: %+v", sum)
	}
}

func TestReplaceCatalogWithMetadataAndAlbumUpdates(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	items := []CatalogItem{
		{ID: "a", Name: "a.jpg", ContentType: "image/jpeg", MediaKind: "photo", Size: 100, MD5: "aaa", ContentDate: "2024-01-01T00:00:00.000Z", CreatedDate: "2024-01-01T00:00:00.000Z", LocalPath: "2024/01/a.jpg", Description: "Sunset over the lake", Favorite: true, ParentIDs: []string{"f-italy", "f-trips"}},
		{ID: "b", Name: "b.jpg", ContentType: "image/jpeg", MediaKind: "photo", Size: 200, MD5: "bbb", ContentDate: "2024-01-02T00:00:00.000Z", CreatedDate: "2024-01-02T00:00:00.000Z", LocalPath: "2024/01/b.jpg", Description: "At home", ParentIDs: []string{"f-family"}},
		{ID: "c", Name: "c.jpg", ContentType: "image/jpeg", MediaKind: "photo", Size: 300, MD5: "ccc", ContentDate: "2024-01-03T00:00:00.000Z", CreatedDate: "2024-01-03T00:00:00.000Z", LocalPath: "2024/01/c.jpg", ParentIDs: []string{"f-family", "f-unknown"}},
	}
	folders := []FolderRecord{
		{ID: "f-trips", Name: "Trips", Path: "Trips"},
		{ID: "f-italy", ParentID: "f-trips", Name: "Italy 2024", Path: "Trips / Italy 2024"},
		{ID: "f-family", Name: "Family", Path: "Family"},
		{ID: "f-orphan", Name: "Orphan", Path: "Orphan"},
	}
	albums := []AlbumRecord{
		{ID: "al-best", Name: "Best", Description: "Great shots"},
		{ID: "al-italy", Name: "Italy"},
		{ID: "al-family", Name: "Family"},
	}
	members := []AlbumMember{
		{AlbumID: "al-best", ItemID: "a", Position: 0},
		{AlbumID: "al-best", ItemID: "b", Position: 1},
		{AlbumID: "al-italy", ItemID: "a", Position: 0},
		{AlbumID: "al-italy", ItemID: "c", Position: 1},
		{AlbumID: "al-family", ItemID: "b", Position: 0},
		{AlbumID: "al-family", ItemID: "external-node", Position: 1},
	}
	meta := CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}
	if err := s.ReplaceCatalogWithMetadata(ctx, items, CatalogMetadata{Folders: folders, Albums: albums, AlbumMembers: members}, meta); err != nil {
		t.Fatalf("ReplaceCatalogWithMetadata: %v", err)
	}

	sum, err := s.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Folders != 4 || sum.Total != 3 {
		t.Fatalf("summary after metadata scan: %+v", sum)
	}
	albumList, err := s.Albums(ctx)
	if err != nil || len(albumList) != 3 {
		t.Fatalf("Albums: %+v err=%v", albumList, err)
	}
	byName := map[string]AlbumSummary{}
	for _, a := range albumList {
		byName[a.Name] = a
	}
	if byName["Best"].KnownItems != 2 || byName["Best"].TotalItems != 2 || byName["Best"].Description != "Great shots" {
		t.Fatalf("Best album: %+v", byName["Best"])
	}
	if byName["Family"].KnownItems != 1 || byName["Family"].TotalItems != 2 {
		t.Fatalf("Family album with external member: %+v", byName["Family"])
	}

	itemMeta, err := s.ItemMetadata(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := itemMeta["a"]; len(got.Folders) != 2 || got.Folders[0] != "Trips" || got.Folders[1] != "Trips / Italy 2024" || len(got.Albums) != 2 || got.Albums[0].Name != "Best" || got.Albums[1].Name != "Italy" {
		t.Fatalf("a metadata: %+v", got)
	}
	if got := itemMeta["c"]; len(got.Folders) != 1 || got.Folders[0] != "Family" {
		t.Fatalf("c metadata should ignore unknown folder and keep Family: %+v", got)
	}

	// Album filtering returns known catalog members only.
	filtered, total, err := s.ListItems(ctx, ItemFilter{AlbumID: "al-italy"})
	if err != nil || total != 2 || len(filtered) != 2 {
		t.Fatalf("album filter: total=%d items=%d err=%v", total, len(filtered), err)
	}
	filtered, total, _ = s.ListItems(ctx, ItemFilter{AlbumID: "al-family"})
	if total != 1 || len(filtered) != 1 || filtered[0].ID != "b" {
		t.Fatalf("family album filter should only include catalog item b: total=%d items=%+v", total, filtered)
	}
	all, _, _ := s.ListItems(ctx, ItemFilter{})
	for _, it := range all {
		if it.ID == "a" && (it.Description != "Sunset over the lake" || !it.Favorite) {
			t.Fatalf("item description/favorite not stored: %+v", it)
		}
	}

	// Save two items; a rescan with changed metadata updates memberships,
	// removes disappeared albums, and keeps saved item state.
	_ = s.MarkDone(ctx, "a", "2024/01/a.jpg", 100)
	_ = s.MarkDone(ctx, "c", "2024/01/c.jpg", 300)
	updatedItems := append([]CatalogItem(nil), items...)
	updatedItems[0].Description = "Updated description"
	updatedItems[0].Favorite = false
	updatedAlbums := []AlbumRecord{
		{ID: "al-best", Name: "Best Updated", Description: "Updated", CreatedDate: "2024-02-01T00:00:00.000Z", ModifiedDate: "2024-03-01T00:00:00.000Z"},
		{ID: "al-new", Name: "New album"},
	}
	updatedMembers := []AlbumMember{
		{AlbumID: "al-best", ItemID: "a", Position: 0},
		{AlbumID: "al-new", ItemID: "b", Position: 0},
		{AlbumID: "al-new", ItemID: "c", Position: 1},
	}
	updatedFolders := []FolderRecord{
		{ID: "f-trips", Name: "Trips", Path: "Trips"},
		{ID: "f-italy", ParentID: "f-trips", Name: "Italy 2024", Path: "Trips / Italy 2024"},
	}
	if err := s.ReplaceCatalogWithMetadata(ctx, updatedItems, CatalogMetadata{Folders: updatedFolders, Albums: updatedAlbums, AlbumMembers: updatedMembers}, CatalogMeta{ScannedAt: time.Now(), AmazonTotal: 3, Found: 3, Complete: true}); err != nil {
		t.Fatalf("second metadata scan: %v", err)
	}
	sum, _ = s.Summary(ctx)
	if sum.Total != 3 || sum.DoneItems != 2 || sum.Folders != 2 {
		t.Fatalf("summary after metadata rescan: %+v", sum)
	}
	albumList, _ = s.Albums(ctx)
	if len(albumList) != 2 || albumList[0].Name != "Best Updated" || albumList[1].Name != "New album" {
		t.Fatalf("albums after rescan: %+v", albumList)
	}
	itemMeta, _ = s.ItemMetadata(ctx)
	if got := itemMeta["a"]; len(got.Albums) != 1 || got.Albums[0].Name != "Best Updated" || len(got.Folders) != 2 {
		t.Fatalf("a metadata after rescan: %+v", got)
	}
	if got := itemMeta["c"]; len(got.Folders) != 0 || len(got.Albums) != 1 || got.Albums[0].Name != "New album" {
		t.Fatalf("c metadata after rescan: %+v", got)
	}
	rescanned, _, _ := s.ListItems(ctx, ItemFilter{})
	if len(rescanned) != 3 {
		t.Fatalf("item rows duplicated on rescan: %d", len(rescanned))
	}
	byID := map[string]Item{}
	for _, it := range rescanned {
		byID[it.ID] = it
	}
	if byID["a"].Status != StatusDone || byID["a"].Description != "Updated description" || byID["a"].Favorite {
		t.Fatalf("saved item a state/metadata after rescan: %+v", byID["a"])
	}
	if byID["c"].Status != StatusDone {
		t.Fatalf("saved item c lost done status: %+v", byID["c"])
	}
	// Old album ids no longer answer filters.
	if _, total, _ := s.ListItems(ctx, ItemFilter{AlbumID: "al-family"}); total != 0 {
		t.Fatalf("disappeared album still returns members: %d", total)
	}
}

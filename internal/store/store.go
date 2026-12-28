package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	StatusPending     = "pending"
	StatusDownloading = "downloading"
	StatusDone        = "done"
	StatusFailed      = "failed"
)

// Verification levels recorded for completed items.
const (
	VerificationNone       = ""
	VerificationSizeOnly   = "size-only"
	VerificationSizeAndMD5 = "size+md5"
)

// Item is one media node in the catalog plus its local archive state.
type Item struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	ContentType       string    `json:"contentType"`
	MediaKind         string    `json:"mediaKind"`
	Size              int64     `json:"size"`
	MD5               string    `json:"md5,omitempty"`
	ContentDate       string    `json:"contentDate"`
	CreatedDate       string    `json:"createdDate"`
	LocalPath         string    `json:"localPath"`
	Status            string    `json:"status"`
	DownloadedSize    int64     `json:"downloadedSize"`
	VerificationLevel string    `json:"verificationLevel"`
	Error             string    `json:"error,omitempty"`
	Attempts          int       `json:"attempts"`
	InCatalog         bool      `json:"inCatalog"`
	CompletedAt       time.Time `json:"completedAt,omitempty"`
}

// CatalogItem is the inventory metadata supplied by the scanner.
type CatalogItem struct {
	ID          string
	Name        string
	ContentType string
	MediaKind   string
	Size        int64
	MD5         string
	ContentDate string
	CreatedDate string
	LocalPath   string
}

// CatalogMeta records how a scan finished.
type CatalogMeta struct {
	ScannedAt   time.Time `json:"scannedAt"`
	AmazonTotal int       `json:"amazonTotal"`
	Found       int       `json:"found"`
	Warnings    []string  `json:"warnings,omitempty"`
	Complete    bool      `json:"complete"`
}

// YearSummary aggregates catalog items by archive year.
type YearSummary struct {
	Year  string `json:"year"`
	Items int    `json:"items"`
	Bytes int64  `json:"bytes"`
	Done  int    `json:"done"`
}

// Summary is the aggregate view of the current catalog.
type Summary struct {
	Scanned          bool          `json:"scanned"`
	ScannedAt        *time.Time    `json:"scannedAt,omitempty"`
	Total            int           `json:"total"`
	Photos           int           `json:"photos"`
	Videos           int           `json:"videos"`
	Other            int           `json:"other"`
	TotalBytes       int64         `json:"totalBytes"`
	DoneItems        int           `json:"doneItems"`
	DoneBytes        int64         `json:"doneBytes"`
	MD5VerifiedItems int           `json:"md5VerifiedItems"`
	SizeOnlyItems    int           `json:"sizeOnlyItems"`
	PendingItems     int           `json:"pendingItems"`
	FailedItems      int           `json:"failedItems"`
	ByYear           []YearSummary `json:"byYear"`
	AmazonTotal      int           `json:"amazonTotal"`
	Warnings         []string      `json:"warnings,omitempty"`
	Complete         bool          `json:"complete"`
}

// Run is one download session.
type Run struct {
	ID               int64      `json:"id"`
	StartedAt        time.Time  `json:"startedAt"`
	FinishedAt       *time.Time `json:"finishedAt,omitempty"`
	Status           string     `json:"status"`
	TotalItems       int        `json:"totalItems"`
	DoneItems        int        `json:"doneItems"`
	MD5VerifiedItems int        `json:"md5VerifiedItems"`
	SizeOnlyItems    int        `json:"sizeOnlyItems"`
	FailedItems      int        `json:"failedItems"`
	Bytes            int64      `json:"bytes"`
	Error            string     `json:"error,omitempty"`
}

// Event is a line in the activity feed.
type Event struct {
	ID      int64     `json:"id"`
	TS      time.Time `json:"ts"`
	Level   string    `json:"level"`
	Message string    `json:"message"`
}

// ItemFilter narrows the library table query.
type ItemFilter struct {
	Query  string
	Kind   string
	Status string
	Limit  int
	Offset int
}

// Store wraps the local SQLite state database.
type Store struct {
	db *sql.DB
}

// Open opens (and if necessary creates) the state database.
func Open(path string) (*Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	u := &url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	dsn := u.String() + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate state database: %w", err)
	}
	st := &Store{db: db}
	if err := st.migrate(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("upgrade state database: %w", err)
	}
	return st, nil
}

// migrate upgrades databases created by earlier Homeward versions in place.
// CREATE TABLE IF NOT EXISTS handles new databases; this adds columns that
// existing tables need and backfills derived data.
func (s *Store) migrate(ctx context.Context) error {
	columns, err := s.tableColumns(ctx, "items")
	if err != nil {
		return err
	}
	if !columns["verification_level"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE items ADD COLUMN verification_level TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	runColumns, err := s.tableColumns(ctx, "runs")
	if err != nil {
		return err
	}
	if !runColumns["md5_verified_items"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE runs ADD COLUMN md5_verified_items INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !runColumns["size_only_items"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE runs ADD COLUMN size_only_items INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	// Older databases only stored whether a file was done. Reconstruct the
	// verification level from the remote digest that was used at the time.
	if _, err := s.db.ExecContext(ctx, `
		UPDATE items
		SET verification_level = CASE WHEN md5 != '' THEN 'size+md5' ELSE 'size-only' END
		WHERE status = 'done' AND verification_level = ''`); err != nil {
		return err
	}
	return nil
}

func (s *Store) tableColumns(ctx context.Context, table string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(`+table+`)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]bool)
	for rows.Next() {
		var cid, notNull, pk int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS items (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	content_type TEXT NOT NULL DEFAULT '',
	media_kind TEXT NOT NULL DEFAULT 'other',
	size INTEGER NOT NULL DEFAULT 0,
	md5 TEXT NOT NULL DEFAULT '',
	content_date TEXT NOT NULL DEFAULT '',
	created_date TEXT NOT NULL DEFAULT '',
	local_path TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'pending',
	downloaded_size INTEGER NOT NULL DEFAULT 0,
	error TEXT NOT NULL DEFAULT '',
	attempts INTEGER NOT NULL DEFAULT 0,
	in_catalog INTEGER NOT NULL DEFAULT 1,
	completed_at TEXT NOT NULL DEFAULT '',
	verification_level TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_items_status ON items(status);
CREATE INDEX IF NOT EXISTS idx_items_catalog ON items(in_catalog, status);
CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	ts TEXT NOT NULL,
	level TEXT NOT NULL,
	message TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS runs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	started_at TEXT NOT NULL,
	finished_at TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	total_items INTEGER NOT NULL DEFAULT 0,
	done_items INTEGER NOT NULL DEFAULT 0,
	md5_verified_items INTEGER NOT NULL DEFAULT 0,
	size_only_items INTEGER NOT NULL DEFAULT 0,
	failed_items INTEGER NOT NULL DEFAULT 0,
	bytes INTEGER NOT NULL DEFAULT 0,
	error TEXT NOT NULL DEFAULT ''
);
`

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func parseTS(v string) time.Time {
	if v == "" {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339Nano, v)
	return t
}

// ReplaceCatalog swaps in a fresh inventory while preserving archive state
// for nodes that are already saved. Items that disappeared from Amazon stay
// on disk and in the database, but are marked outside the active catalog.
func (s *Store) ReplaceCatalog(ctx context.Context, items []CatalogItem, meta CatalogMeta) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	type prior struct {
		status            string
		localPath         string
		size              int64
		md5               string
		downloaded        int64
		completedAt       string
		verificationLevel string
	}
	priorRows, err := tx.QueryContext(ctx, `SELECT id, status, local_path, size, md5, downloaded_size, completed_at, verification_level FROM items`)
	if err != nil {
		return err
	}
	existing := make(map[string]prior)
	for priorRows.Next() {
		var p prior
		var id string
		if err := priorRows.Scan(&id, &p.status, &p.localPath, &p.size, &p.md5, &p.downloaded, &p.completedAt, &p.verificationLevel); err != nil {
			priorRows.Close()
			return err
		}
		existing[id] = p
	}
	if err := priorRows.Err(); err != nil {
		priorRows.Close()
		return err
	}
	priorRows.Close()

	if _, err := tx.ExecContext(ctx, `UPDATE items SET in_catalog = 0`); err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO items (id, name, content_type, media_kind, size, md5, content_date, created_date, local_path, status, downloaded_size, error, in_catalog, completed_at, verification_level)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', 1, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			content_type = excluded.content_type,
			media_kind = excluded.media_kind,
			size = excluded.size,
			md5 = excluded.md5,
			content_date = excluded.content_date,
			created_date = excluded.created_date,
			local_path = excluded.local_path,
			status = excluded.status,
			downloaded_size = excluded.downloaded_size,
			error = excluded.error,
			in_catalog = 1,
			completed_at = excluded.completed_at,
			verification_level = excluded.verification_level
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, it := range items {
		status := StatusPending
		localPath := it.LocalPath
		var downloaded int64
		completedAt := ""
		verificationLevel := VerificationNone
		if p, ok := existing[it.ID]; ok && p.status == StatusDone {
			// Reset a saved item only when its bytes changed or Amazon newly
			// supplied/changed an MD5. If Amazon stops reporting a digest, keep
			// the historical verification level rather than re-downloading.
			changed := p.size != it.Size || (it.MD5 != "" && !strings.EqualFold(p.md5, it.MD5))
			if !changed {
				status = StatusDone
				localPath = p.localPath
				downloaded = p.downloaded
				completedAt = p.completedAt
				verificationLevel = p.verificationLevel
				if verificationLevel == "" {
					verificationLevel = VerificationSizeOnly
					if p.md5 != "" {
						verificationLevel = VerificationSizeAndMD5
					}
				}
			}
		}
		if _, err := stmt.ExecContext(ctx, it.ID, it.Name, it.ContentType, it.MediaKind, it.Size, it.MD5, it.ContentDate, it.CreatedDate, localPath, status, downloaded, completedAt, verificationLevel); err != nil {
			return err
		}
	}

	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO settings(key, value) VALUES('catalog_meta', ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, string(metaJSON)); err != nil {
		return err
	}
	return tx.Commit()
}

// CatalogMeta returns the saved scan metadata. A zero value means no catalog.
func (s *Store) CatalogMeta(ctx context.Context) (CatalogMeta, error) {
	var meta CatalogMeta
	raw, err := s.GetSetting(ctx, "catalog_meta")
	if err != nil || raw == "" {
		return meta, err
	}
	if err := json.Unmarshal([]byte(raw), &meta); err != nil {
		return CatalogMeta{}, nil
	}
	return meta, nil
}

// Summary computes catalog counts, byte totals, and a per-year breakdown.
func (s *Store) Summary(ctx context.Context) (Summary, error) {
	var out Summary
	meta, err := s.CatalogMeta(ctx)
	if err != nil {
		return out, err
	}
	if meta.ScannedAt.IsZero() {
		out.ByYear = []YearSummary{}
		return out, nil
	}
	out.Scanned = true
	t := meta.ScannedAt
	out.ScannedAt = &t
	out.AmazonTotal = meta.AmazonTotal
	out.Warnings = meta.Warnings
	out.Complete = meta.Complete

	err = s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN media_kind = 'photo' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN media_kind = 'video' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN media_kind NOT IN ('photo','video') THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(size), 0),
			COALESCE(SUM(CASE WHEN status = 'done' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'done' THEN size ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'done' AND verification_level = 'size+md5' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'done' AND verification_level = 'size-only' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status IN ('pending','downloading') THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0)
		FROM items WHERE in_catalog = 1`).
		Scan(&out.Total, &out.Photos, &out.Videos, &out.Other, &out.TotalBytes, &out.DoneItems, &out.DoneBytes, &out.MD5VerifiedItems, &out.SizeOnlyItems, &out.PendingItems, &out.FailedItems)
	if err != nil {
		return out, err
	}

	const yearExpr = `CASE WHEN length(COALESCE(NULLIF(content_date, ''), created_date)) >= 4 AND substr(COALESCE(NULLIF(content_date, ''), created_date), 1, 4) GLOB '[0-9][0-9][0-9][0-9]' THEN substr(COALESCE(NULLIF(content_date, ''), created_date), 1, 4) ELSE 'Unknown' END`
	rows, err := s.db.QueryContext(ctx, `SELECT `+yearExpr+` AS y, COUNT(*), COALESCE(SUM(size),0), COALESCE(SUM(CASE WHEN status='done' THEN 1 ELSE 0 END),0) FROM items WHERE in_catalog = 1 GROUP BY y ORDER BY CASE WHEN y = 'Unknown' THEN 1 ELSE 0 END, y DESC`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	out.ByYear = []YearSummary{}
	for rows.Next() {
		var y YearSummary
		if err := rows.Scan(&y.Year, &y.Items, &y.Bytes, &y.Done); err != nil {
			return out, err
		}
		out.ByYear = append(out.ByYear, y)
	}
	return out, rows.Err()
}

// ListItems returns a page of catalog items for the library table.
func (s *Store) ListItems(ctx context.Context, f ItemFilter) ([]Item, int, error) {
	if f.Limit <= 0 {
		f.Limit = 25
	}
	if f.Limit > 200 {
		f.Limit = 200
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	var where []string
	var args []any
	where = append(where, "in_catalog = 1")
	if q := strings.TrimSpace(f.Query); q != "" {
		esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
		where = append(where, `name LIKE ? ESCAPE '\'`)
		args = append(args, "%"+esc+"%")
	}
	switch f.Kind {
	case "photo", "video", "other":
		where = append(where, "media_kind = ?")
		args = append(args, f.Kind)
	}
	switch f.Status {
	case "pending":
		where = append(where, "status IN ('pending','downloading')")
	case "done", "failed":
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	clause := " WHERE " + strings.Join(where, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM items"+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	queryArgs := append(append([]any{}, args...), f.Limit, f.Offset)
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, content_type, media_kind, size, md5, content_date, created_date, local_path, status, downloaded_size, error, attempts, in_catalog, completed_at, verification_level
		FROM items`+clause+`
		ORDER BY CASE WHEN COALESCE(NULLIF(content_date,''), created_date) = '' THEN 1 ELSE 0 END,
			COALESCE(NULLIF(content_date,''), created_date) DESC, id ASC
		LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	return items, total, rows.Err()
}

// AllCatalogItems returns every item in the active catalog ordered by path.
// It is used for manifest exports and is not paginated.
func (s *Store) AllCatalogItems(ctx context.Context) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, content_type, media_kind, size, md5, content_date, created_date, local_path, status, downloaded_size, error, attempts, in_catalog, completed_at, verification_level
		FROM items
		WHERE in_catalog = 1
		ORDER BY local_path ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// DoneItems returns every saved item in the active catalog, ordered by its
// archive path. Archive verification walks this list.
func (s *Store) DoneItems(ctx context.Context) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, content_type, media_kind, size, md5, content_date, created_date, local_path, status, downloaded_size, error, attempts, in_catalog, completed_at, verification_level
		FROM items
		WHERE in_catalog = 1 AND status = 'done'
		ORDER BY local_path ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// RequeueItems returns saved items to the download queue so a later run can
// fetch verified replacements. Healthy items are never part of the request.
// Existing files are left in place; the downloader files replacements under
// numbered sibling names when a damaged file already occupies the path.
func (s *Store) RequeueItems(ctx context.Context, ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `
		UPDATE items
		SET status = 'pending', verification_level = '', error = '', downloaded_size = 0, completed_at = ''
		WHERE id = ? AND in_catalog = 1 AND status = 'done'`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	total := 0
	for _, id := range ids {
		res, err := stmt.ExecContext(ctx, id)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		total += int(n)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return total, nil
}

// ClearLibrary removes the catalog and history, keeping settings. Used when a
// different Amazon account is connected.
func (s *Store) ClearLibrary(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM items`,
		`DELETE FROM runs`,
		`DELETE FROM events`,
		`DELETE FROM settings WHERE key = 'catalog_meta'`,
	} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ResetInterrupted recovers state left behind by a crash or shutdown. It
// returns the number of running runs that were marked interrupted.
func (s *Store) ResetInterrupted(ctx context.Context) (int64, error) {
	now := ts(time.Now())
	if _, err := s.db.ExecContext(ctx, `UPDATE items SET status = 'pending', verification_level = '' WHERE status = 'downloading'`); err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE runs
		SET status = 'interrupted',
			finished_at = ?,
			error = 'The server stopped before this run finished.',
			done_items = (SELECT COUNT(*) FROM items WHERE in_catalog = 1 AND status = 'done'),
			md5_verified_items = (SELECT COUNT(*) FROM items WHERE in_catalog = 1 AND status = 'done' AND verification_level = 'size+md5'),
			size_only_items = (SELECT COUNT(*) FROM items WHERE in_catalog = 1 AND status = 'done' AND verification_level = 'size-only'),
			bytes = (SELECT COALESCE(SUM(size), 0) FROM items WHERE in_catalog = 1 AND status = 'done')
		WHERE status = 'running'`, now)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// StartRun prepares a download session and records it in run history.
func (s *Store) StartRun(ctx context.Context, totalItems int) (int64, error) {
	if _, err := s.db.ExecContext(ctx, `UPDATE items SET status = 'pending', error = '', verification_level = '' WHERE in_catalog = 1 AND status IN ('failed','downloading')`); err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO runs(started_at, status, total_items) VALUES (?, 'running', ?)`, ts(time.Now()), totalItems)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// FinishRun updates a run's final counters, including the archive's
// verification coverage at the moment the run ends.
func (s *Store) FinishRun(ctx context.Context, id int64, status string, doneItems, failedItems int, bytes int64, errMsg string) error {
	var md5Verified, sizeOnly int
	if err := s.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN verification_level = 'size+md5' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN verification_level = 'size-only' THEN 1 ELSE 0 END), 0)
		FROM items WHERE in_catalog = 1 AND status = 'done'`).Scan(&md5Verified, &sizeOnly); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE runs SET finished_at = ?, status = ?, done_items = ?, md5_verified_items = ?, size_only_items = ?, failed_items = ?, bytes = ?, error = ? WHERE id = ?`,
		ts(time.Now()), status, doneItems, md5Verified, sizeOnly, failedItems, bytes, errMsg, id)
	return err
}

// RecentRuns returns the newest runs first.
func (s *Store) RecentRuns(ctx context.Context, limit int) ([]Run, error) {
	if limit <= 0 {
		limit = 8
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, started_at, finished_at, status, total_items, done_items, md5_verified_items, size_only_items, failed_items, bytes, error FROM runs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		var r Run
		var started, finished string
		if err := rows.Scan(&r.ID, &started, &finished, &r.Status, &r.TotalItems, &r.DoneItems, &r.MD5VerifiedItems, &r.SizeOnlyItems, &r.FailedItems, &r.Bytes, &r.Error); err != nil {
			return nil, err
		}
		r.StartedAt = parseTS(started)
		if finished != "" {
			t := parseTS(finished)
			r.FinishedAt = &t
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ClaimNextPending atomically marks and returns the next item to download.
func (s *Store) ClaimNextPending(ctx context.Context) (*Item, error) {
	row := s.db.QueryRowContext(ctx, `
		UPDATE items SET status = 'downloading', attempts = attempts + 1, error = '', verification_level = ''
		WHERE id = (
			SELECT id FROM items
			WHERE in_catalog = 1 AND status = 'pending'
			ORDER BY CASE WHEN COALESCE(NULLIF(content_date,''), created_date) = '' THEN 1 ELSE 0 END,
				COALESCE(NULLIF(content_date,''), created_date) DESC, id ASC
			LIMIT 1
		)
		AND status = 'pending'
		RETURNING id, name, content_type, media_kind, size, md5, content_date, created_date, local_path, status, downloaded_size, error, attempts, in_catalog, completed_at, verification_level`)
	it, err := scanItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &it, nil
}

type scanner interface{ Scan(...any) error }

func scanItem(row scanner) (Item, error) {
	var it Item
	var inCatalog int
	var completed string
	err := row.Scan(&it.ID, &it.Name, &it.ContentType, &it.MediaKind, &it.Size, &it.MD5, &it.ContentDate, &it.CreatedDate, &it.LocalPath, &it.Status, &it.DownloadedSize, &it.Error, &it.Attempts, &inCatalog, &completed, &it.VerificationLevel)
	it.InCatalog = inCatalog == 1
	it.CompletedAt = parseTS(completed)
	return it, err
}

// SetLocalPath records the final relative path chosen for an item.
func (s *Store) SetLocalPath(ctx context.Context, id, relPath string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE items SET local_path = ? WHERE id = ?`, relPath, id)
	return err
}

// MarkDone records a verified download. The verification level is derived
// from whether Amazon supplied an MD5 digest: a non-empty digest means the
// file was checked by size and MD5; an empty digest means size only.
func (s *Store) MarkDone(ctx context.Context, id, relPath string, size int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE items
		SET status = 'done', local_path = ?, downloaded_size = ?, error = '', completed_at = ?,
			verification_level = CASE WHEN md5 != '' THEN 'size+md5' ELSE 'size-only' END
		WHERE id = ?`,
		relPath, size, ts(time.Now()), id)
	return err
}

// MarkFailed records a failed download.
func (s *Store) MarkFailed(ctx context.Context, id, message string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE items SET status = 'failed', verification_level = '', error = ? WHERE id = ?`, message, id)
	return err
}

// ReleaseItem returns a claimed item to the queue after a pause or stop.
func (s *Store) ReleaseItem(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE items SET status = 'pending', verification_level = '' WHERE id = ? AND status = 'downloading'`, id)
	return err
}

// AddEvent appends an activity event and prunes very old ones.
func (s *Store) AddEvent(ctx context.Context, level, message string) error {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO events(ts, level, message) VALUES (?, ?, ?)`, ts(time.Now()), level, message); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM events WHERE id <= (SELECT COALESCE(MAX(id), 0) - 1000 FROM events)`)
	return err
}

// RecentEvents returns the newest events first.
func (s *Store) RecentEvents(ctx context.Context, limit int) ([]Event, error) {
	if limit <= 0 {
		limit = 80
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, ts, level, message FROM events ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var t string
		if err := rows.Scan(&e.ID, &t, &e.Level, &e.Message); err != nil {
			return nil, err
		}
		e.TS = parseTS(t)
		out = append(out, e)
	}
	return out, rows.Err()
}

// ClearEvents removes the activity feed.
func (s *Store) ClearEvents(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM events`)
	return err
}

// GetSetting reads a settings value, returning "" when the key is absent.
func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

// SetSetting writes a settings value.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

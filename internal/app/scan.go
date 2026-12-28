package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/sbolen/homeward/internal/amazon"
	"github.com/sbolen/homeward/internal/store"
)

// ScanInfo is the browser-facing state of the library inventory task.
type ScanInfo struct {
	Active     bool       `json:"active"`
	Found      int        `json:"found"`
	Note       string     `json:"note"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	Error      string     `json:"error,omitempty"`
}

// ScanState tracks one run of the library scanner.
type ScanState struct {
	mu         sync.Mutex
	active     bool
	found      int
	note       string
	startedAt  time.Time
	finishedAt time.Time
	lastErr    string
	cancel     context.CancelFunc
}

func (s *ScanState) Active() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active
}

func (s *ScanState) Cancel() {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *ScanState) snapshot() ScanInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := ScanInfo{Active: s.active, Found: s.found, Note: s.note, Error: s.lastErr}
	if !s.startedAt.IsZero() {
		t := s.startedAt
		out.StartedAt = &t
	}
	if !s.finishedAt.IsZero() {
		t := s.finishedAt
		out.FinishedAt = &t
	}
	return out
}

func (s *ScanState) progress(found int, note string) {
	s.mu.Lock()
	if found >= 0 {
		s.found = found
	}
	if note != "" {
		s.note = note
	}
	s.mu.Unlock()
}

func (s *ScanState) finish(found int, note string) {
	s.mu.Lock()
	s.active = false
	s.found = found
	if note != "" {
		s.note = note
	}
	s.finishedAt = time.Now()
	s.lastErr = ""
	s.cancel = nil
	s.mu.Unlock()
}

func (s *ScanState) fail(err error, canceled bool) {
	s.mu.Lock()
	s.active = false
	s.finishedAt = time.Now()
	s.cancel = nil
	if canceled {
		s.lastErr = ""
		s.note = "Count canceled"
	} else {
		s.lastErr = shortError(err, 300)
		s.note = "Count failed"
	}
	s.mu.Unlock()
}

// StartScan launches a full inventory of the connected account's library.
func (a *App) StartScan(ctx context.Context) error {
	a.mu.Lock()
	if a.session == nil || a.client == nil {
		a.mu.Unlock()
		return errConflict("Connect Amazon Photos before counting the library.")
	}
	if a.scan != nil && a.scan.Active() {
		a.mu.Unlock()
		return errConflict("A library count is already running.")
	}
	if a.job != nil && a.job.Active() {
		a.mu.Unlock()
		return errConflict("A download is running. Pause or stop it before counting the library again.")
	}
	if a.verify != nil && a.verify.running() {
		a.mu.Unlock()
		return errConflict("Archive verification is running. Wait for it to finish before counting the library again.")
	}
	scanCtx, cancel := context.WithCancel(context.Background())
	st := &ScanState{active: true, startedAt: time.Now(), note: "Counting the library", cancel: cancel}
	client := a.client
	a.scan = st
	a.job = nil
	a.verify = nil
	a.wg.Add(1)
	a.mu.Unlock()

	a.event("info", "Counting the library in adaptive date windows. Nothing is being downloaded.")
	go func() {
		defer a.wg.Done()
		defer cancel()
		a.runScan(scanCtx, st, client)
	}()
	return nil
}

// CancelScan stops an in-progress library scan.
func (a *App) CancelScan() error {
	a.mu.RLock()
	scan := a.scan
	a.mu.RUnlock()
	if scan == nil || !scan.Active() {
		return errConflict("No library count is running.")
	}
	scan.Cancel()
	return nil
}

func (a *App) runScan(ctx context.Context, st *ScanState, client *amazon.Client) {
	nodes, stats, err := client.Enumerate(ctx, st.progress)
	if err != nil {
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			st.fail(err, true)
			a.event("info", "Count canceled. Nothing changed.")
			return
		}
		st.fail(err, false)
		if amazon.IsAuthError(err) {
			a.event("error", "The Amazon session expired during the count. Reconnect to continue.")
		} else {
			a.event("error", "Count failed: "+shortError(err, 240))
		}
		return
	}
	if err := ctx.Err(); err != nil {
		st.fail(err, true)
		a.event("info", "Count canceled. Nothing changed.")
		return
	}

	st.progress(len(nodes), "Reading folders and albums")
	libraryMetadata, metadataWarnings, err := client.LoadLibraryMetadata(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			st.fail(err, true)
			a.event("info", "Count canceled. Nothing changed.")
			return
		}
		st.fail(err, false)
		if amazon.IsAuthError(err) {
			a.event("error", "The Amazon session expired during the count. Reconnect to continue.")
		} else {
			a.event("error", "Count failed while reading folders and albums: "+shortError(err, 240))
		}
		return
	}
	if err := ctx.Err(); err != nil {
		st.fail(err, true)
		a.event("info", "Count canceled. Nothing changed.")
		return
	}

	items := buildCatalogItems(nodes)
	var totalBytes int64
	for _, it := range items {
		totalBytes += it.Size
	}
	warnings := append(append([]string(nil), stats.Warnings...), metadataWarnings...)
	meta := store.CatalogMeta{
		ScannedAt:   time.Now(),
		AmazonTotal: stats.TotalReported,
		Found:       len(items),
		Warnings:    warnings,
		Complete:    len(items) >= stats.TotalReported && len(warnings) == 0,
	}
	if err := a.store.ReplaceCatalogWithMetadata(context.Background(), items, buildCatalogMetadata(libraryMetadata), meta); err != nil {
		st.fail(err, false)
		a.event("error", "Could not save the library catalog: "+shortError(err, 200))
		return
	}

	st.finish(len(items), "Library counted")
	if len(warnings) > 0 {
		a.event("warn", fmt.Sprintf("Count complete: %d items (%s), warnings: %d. Metadata: %d albums, %d folders.", len(items), humanBytes(totalBytes), len(warnings), len(libraryMetadata.Albums), len(libraryMetadata.Folders)))
	} else {
		a.event("success", fmt.Sprintf("Count complete: %d items (%s), matching Amazon's total. Metadata: %d albums, %d folders.", len(items), humanBytes(totalBytes), len(libraryMetadata.Albums), len(libraryMetadata.Folders)))
	}
}

func humanBytes(n int64) string {
	const unit = 1000
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit && exp < 5; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "kMGTPE"[exp])
}

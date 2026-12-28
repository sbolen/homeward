package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/sbolen/homeward/internal/archive"
	"github.com/sbolen/homeward/internal/store"
)

const (
	VerifyIdle     = "idle"
	VerifyRunning  = "running"
	VerifyComplete = "complete"
	VerifyCanceled = "canceled"
	VerifyError    = "error"
)

const verifyIssuePreviewLimit = 25

// VerifyIssue is one saved file that did not match the catalog.
type VerifyIssue struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	LocalPath     string `json:"localPath"`
	Kind          string `json:"kind"` // missing | wrong_size | checksum_mismatch
	SizeBytes     int64  `json:"sizeBytes"`
	ExpectedBytes int64  `json:"expectedBytes"`
}

// VerifySnapshot is the browser-facing state of archive verification.
type VerifySnapshot struct {
	Status           string        `json:"status"`
	StartedAt        *time.Time    `json:"startedAt,omitempty"`
	FinishedAt       *time.Time    `json:"finishedAt,omitempty"`
	Total            int           `json:"total"`
	Checked          int           `json:"checked"`
	Healthy          int           `json:"healthy"`
	SizeOnly         int           `json:"sizeOnly"`
	Missing          int           `json:"missing"`
	WrongSize        int           `json:"wrongSize"`
	ChecksumMismatch int           `json:"checksumMismatch"`
	Issues           []VerifyIssue `json:"issues"`
	IssuesTruncated  bool          `json:"issuesTruncated"`
	Error            string        `json:"error,omitempty"`
}

func idleVerifySnapshot() VerifySnapshot {
	return VerifySnapshot{Status: VerifyIdle, Issues: []VerifyIssue{}}
}

// VerifyState tracks one archive verification run.
type VerifyState struct {
	mu               sync.Mutex
	status           string
	startedAt        time.Time
	finishedAt       time.Time
	total            int
	checked          int
	healthy          int
	sizeOnly         int
	missing          int
	wrongSize        int
	checksumMismatch int
	issues           []VerifyIssue
	errMsg           string
	cancel           context.CancelFunc
}

func (v *VerifyState) running() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.status == VerifyRunning
}

func (v *VerifyState) cancelRun() {
	v.mu.Lock()
	cancel := v.cancel
	v.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (v *VerifyState) snapshot() VerifySnapshot {
	v.mu.Lock()
	defer v.mu.Unlock()
	out := VerifySnapshot{
		Status:           v.status,
		Total:            v.total,
		Checked:          v.checked,
		Healthy:          v.healthy,
		SizeOnly:         v.sizeOnly,
		Missing:          v.missing,
		WrongSize:        v.wrongSize,
		ChecksumMismatch: v.checksumMismatch,
		Issues:           []VerifyIssue{},
		IssuesTruncated:  len(v.issues) > verifyIssuePreviewLimit,
		Error:            v.errMsg,
	}
	if !v.startedAt.IsZero() {
		t := v.startedAt
		out.StartedAt = &t
	}
	if !v.finishedAt.IsZero() {
		t := v.finishedAt
		out.FinishedAt = &t
	}
	limit := min(len(v.issues), verifyIssuePreviewLimit)
	if limit > 0 {
		out.Issues = append(out.Issues, v.issues[:limit]...)
	}
	return out
}

func (v *VerifyState) record(issue *VerifyIssue, healthy, sizeOnly bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.checked++
	if healthy {
		v.healthy++
	}
	if sizeOnly {
		v.sizeOnly++
	}
	if issue == nil {
		return
	}
	v.issues = append(v.issues, *issue)
	switch issue.Kind {
	case "missing":
		v.missing++
	case "wrong_size":
		v.wrongSize++
	case "checksum_mismatch":
		v.checksumMismatch++
	}
}

func (v *VerifyState) finish(status string, err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.status != VerifyRunning {
		return
	}
	v.status = status
	v.finishedAt = time.Now()
	v.cancel = nil
	if err != nil {
		v.errMsg = shortError(err, 300)
	}
}

// repairCandidates returns the affected item ids if verification finished
// with repairable issues.
func (v *VerifyState) repairCandidates() (VerifySnapshot, []string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	ids := make([]string, 0, len(v.issues))
	if v.status == VerifyComplete {
		for _, issue := range v.issues {
			ids = append(ids, issue.ID)
		}
	}
	// Build a minimal snapshot without re-locking.
	snap := VerifySnapshot{Status: v.status, Issues: []VerifyIssue{}}
	if v.status == VerifyComplete {
		snap.Missing = v.missing
		snap.WrongSize = v.wrongSize
		snap.ChecksumMismatch = v.checksumMismatch
	}
	return snap, ids
}

// StartVerify begins a background walk over every saved item, checking size
// and (when Amazon reported one) MD5 against the catalog.
func (a *App) StartVerify(ctx context.Context) error {
	a.mu.Lock()
	if a.verify != nil && a.verify.running() {
		a.mu.Unlock()
		return errConflict("Archive verification is already running.")
	}
	if a.job != nil && a.job.Active() {
		a.mu.Unlock()
		return errConflict("A download is running. Pause or stop it before verifying the archive.")
	}
	if a.scan != nil && a.scan.Active() {
		a.mu.Unlock()
		return errConflict("A library scan is running. Wait for it to finish before verifying the archive.")
	}
	summary, err := a.store.Summary(ctx)
	if err != nil {
		a.mu.Unlock()
		return err
	}
	if !summary.Scanned {
		a.mu.Unlock()
		return errConflict("Count the library before verifying the archive.")
	}
	items, err := a.store.DoneItems(ctx)
	if err != nil {
		a.mu.Unlock()
		return err
	}
	if len(items) == 0 {
		a.mu.Unlock()
		return errConflict("No saved files to verify yet.")
	}

	verifyCtx, cancel := context.WithCancel(context.Background())
	st := &VerifyState{
		status:    VerifyRunning,
		startedAt: time.Now(),
		total:     len(items),
		issues:    make([]VerifyIssue, 0),
		cancel:    cancel,
	}
	a.verify = st
	a.wg.Add(1)
	a.mu.Unlock()

	a.event("info", fmt.Sprintf("Archive verification started for %d saved files.", len(items)))
	go func() {
		defer a.wg.Done()
		defer cancel()
		a.runVerify(verifyCtx, st, items)
	}()
	return nil
}

// CancelVerify stops an in-progress archive verification.
func (a *App) CancelVerify() error {
	a.mu.RLock()
	v := a.verify
	a.mu.RUnlock()
	if v == nil || !v.running() {
		return errConflict("No archive verification is running.")
	}
	v.cancelRun()
	return nil
}

// RepairArchive requeues every item flagged by the last completed verify run.
// Healthy files are untouched and existing damaged files are left on disk.
func (a *App) RepairArchive(ctx context.Context) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := a.verify
	if v == nil {
		return 0, errConflict("Run archive verification before repairing files.")
	}
	snap, ids := v.repairCandidates()
	if snap.Status == VerifyRunning {
		return 0, errConflict("Archive verification is still running.")
	}
	if snap.Status != VerifyComplete {
		return 0, errConflict("Run archive verification again before repairing files.")
	}
	if len(ids) == 0 {
		return 0, errConflict("No affected files are waiting for repair.")
	}
	n, err := a.store.RequeueItems(ctx, ids)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, errConflict("The affected files are no longer saved. Run verification again.")
	}
	a.verify = nil
	a.event("info", fmt.Sprintf("Requeued %d file(s) for repair after archive verification.", n))
	return n, nil
}

type verifyResult struct {
	issue    *VerifyIssue
	healthy  bool
	sizeOnly bool
	err      error
}

func (a *App) verifySavedItem(it store.Item) verifyResult {
	abs, err := archive.Resolve(a.cfg.PhotosDir, it.LocalPath)
	if err != nil {
		return verifyResult{err: fmt.Errorf("resolve %q: %w", it.LocalPath, err)}
	}
	st, err := os.Stat(abs)
	if errors.Is(err, os.ErrNotExist) {
		return verifyResult{issue: &VerifyIssue{ID: it.ID, Name: it.Name, LocalPath: it.LocalPath, Kind: "missing", ExpectedBytes: it.Size}}
	}
	if err != nil {
		return verifyResult{err: fmt.Errorf("inspect %q: %w", it.LocalPath, err)}
	}
	actual := st.Size()
	if !st.Mode().IsRegular() || actual != it.Size {
		return verifyResult{issue: &VerifyIssue{ID: it.ID, Name: it.Name, LocalPath: it.LocalPath, Kind: "wrong_size", SizeBytes: actual, ExpectedBytes: it.Size}}
	}
	if it.MD5 == "" {
		return verifyResult{sizeOnly: true}
	}
	sum, err := archive.MD5File(abs)
	if err != nil {
		return verifyResult{err: fmt.Errorf("hash %q: %w", it.LocalPath, err)}
	}
	if !strings.EqualFold(sum, it.MD5) {
		return verifyResult{issue: &VerifyIssue{ID: it.ID, Name: it.Name, LocalPath: it.LocalPath, Kind: "checksum_mismatch", SizeBytes: actual, ExpectedBytes: it.Size}}
	}
	return verifyResult{healthy: true}
}

func (a *App) runVerify(ctx context.Context, st *VerifyState, items []store.Item) {
	for _, it := range items {
		if ctx.Err() != nil {
			st.finish(VerifyCanceled, nil)
			a.event("info", "Archive verification canceled.")
			return
		}
		res := a.verifySavedItem(it)
		if res.err != nil {
			st.finish(VerifyError, res.err)
			a.event("error", "Archive verification failed: "+shortError(res.err, 240))
			return
		}
		st.record(res.issue, res.healthy, res.sizeOnly)
	}
	st.finish(VerifyComplete, nil)
	snap := st.snapshot()
	issues := snap.Missing + snap.WrongSize + snap.ChecksumMismatch
	if issues > 0 {
		a.event("warn", fmt.Sprintf("Archive verification found %d file(s) needing repair: %d missing, %d wrong size, %d checksum mismatch.", issues, snap.Missing, snap.WrongSize, snap.ChecksumMismatch))
		return
	}
	a.event("success", fmt.Sprintf("Archive verified: %d healthy, %d size-only, no problems found.", snap.Healthy, snap.SizeOnly))
}

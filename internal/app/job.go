package app

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sbolen/homeward/internal/amazon"
	"github.com/sbolen/homeward/internal/archive"
	"github.com/sbolen/homeward/internal/store"
)

const (
	// JobIdle means there is no active download and no fresh result to show.
	JobIdle = "idle"
	// JobDownloading means workers are actively fetching files.
	JobDownloading = "downloading"
	// JobPaused means the run is suspended and can be resumed.
	JobPaused = "paused"
	// JobComplete means the run finished (possibly with failed files).
	JobComplete = "complete"
	// JobError means the run stopped because of a fatal error.
	JobError = "error"
	// JobAuthRequired means Amazon rejected the session and the user must reconnect.
	JobAuthRequired = "auth_required"
)

const (
	downloadMaxAttempts = 4
	partBufferSize      = 128 << 10
)

var (
	errPartShort   = errors.New("partial file is shorter than expected")
	errPartCorrupt = errors.New("partial file failed verification")
	errRestart     = errors.New("download must restart from the beginning")
	contentRangeRE = regexp.MustCompile(`^bytes (\d+)-(\d+)/(\d+|\*)$`)
)

// ActiveDownload describes one in-flight file.
type ActiveDownload struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	BytesDone int64  `json:"bytesDone"`
	Size      int64  `json:"size"`
}

// JobSnapshot is the browser-facing state of the downloader.
type JobSnapshot struct {
	Status           string           `json:"status"`
	StartedAt        *time.Time       `json:"startedAt,omitempty"`
	FinishedAt       *time.Time       `json:"finishedAt,omitempty"`
	Error            string           `json:"error,omitempty"`
	TotalItems       int              `json:"totalItems"`
	DoneItems        int              `json:"doneItems"`
	MD5VerifiedItems int              `json:"md5VerifiedItems"`
	SizeOnlyItems    int              `json:"sizeOnlyItems"`
	FailedItems      int              `json:"failedItems"`
	PendingItems     int              `json:"pendingItems"`
	TotalBytes       int64            `json:"totalBytes"`
	DoneBytes        int64            `json:"doneBytes"`
	BytesThisRun     int64            `json:"bytesThisRun"`
	SpeedBPS         float64          `json:"speedBps"`
	ETASeconds       *float64         `json:"etaSeconds"`
	Active           []ActiveDownload `json:"active"`
}

type activeEntry struct {
	ActiveDownload
	seq int64
}

// DownloadJob coordinates one download run across a small worker pool.
type DownloadJob struct {
	app         *App
	runID       int64
	concurrency int

	mu            sync.Mutex
	status        string
	startedAt     time.Time
	finishedAt    time.Time
	errMsg        string
	authExpired   bool
	fatalErr      error
	stopRequested bool
	paused        bool

	totalItems       int
	doneItems        int
	md5VerifiedItems int
	sizeOnlyItems    int
	failedItems      int
	totalBytes       int64
	doneBytesBase    int64
	doneBytesThisRun int64

	active map[string]*activeEntry
	seq    int64
	speed  float64

	networkBytes atomic.Int64

	runCtx       context.Context
	cancel       context.CancelFunc
	activeCtx    context.Context
	activeCancel context.CancelFunc
	resumeCh     chan struct{}
	doneCh       chan struct{}
}

func newDownloadJob(app *App, runID int64, summary store.Summary, concurrency int) *DownloadJob {
	if concurrency < minConcurrency || concurrency > maxConcurrency {
		concurrency = defaultConcurrency
	}
	now := time.Now()
	return &DownloadJob{
		app:              app,
		runID:            runID,
		concurrency:      concurrency,
		status:           JobDownloading,
		startedAt:        now,
		totalItems:       summary.Total,
		doneItems:        summary.DoneItems,
		md5VerifiedItems: summary.MD5VerifiedItems,
		sizeOnlyItems:    summary.SizeOnlyItems,
		totalBytes:       summary.TotalBytes,
		doneBytesBase:    summary.DoneBytes,
		active:           make(map[string]*activeEntry),
		resumeCh:         make(chan struct{}),
		doneCh:           make(chan struct{}),
		finishedAt:       time.Time{},
	}
}

func (j *DownloadJob) Active() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.status == JobDownloading || j.status == JobPaused
}

// StartDownload begins archiving every pending item in the catalog.
func (a *App) StartDownload(ctx context.Context) error {
	a.mu.Lock()
	if a.session == nil || a.client == nil {
		a.mu.Unlock()
		return errConflict("Connect Amazon Photos before starting a download.")
	}
	if a.scan != nil && a.scan.Active() {
		a.mu.Unlock()
		return errConflict("A library scan is running. Wait for it to finish before downloading.")
	}
	if a.job != nil && a.job.Active() {
		a.mu.Unlock()
		return errConflict("A download is already running.")
	}
	if a.verify != nil && a.verify.running() {
		a.mu.Unlock()
		return errConflict("Archive verification is running. Wait for it to finish before downloading.")
	}
	summary, err := a.store.Summary(ctx)
	if err != nil {
		a.mu.Unlock()
		return err
	}
	if !summary.Scanned {
		a.mu.Unlock()
		return errConflict("Count the library first so Homeward knows what to download.")
	}
	if summary.Total == 0 {
		a.mu.Unlock()
		return errConflict("The library is empty, so there is nothing to download.")
	}
	remainingItems := summary.Total - summary.DoneItems
	if remainingItems <= 0 {
		a.mu.Unlock()
		return errConflict("Everything in this catalog is already saved. Scan again to look for new photos.")
	}
	remainingBytes := summary.TotalBytes - summary.DoneBytes
	if free, ferr := freeDiskBytes(a.cfg.PhotosDir); ferr == nil && free >= 0 {
		if need := remainingBytes + diskSafetyMargin; free < need {
			a.mu.Unlock()
			return errConflict("Not enough free space at %s: about %s is still needed, but only %s is available.", a.cfg.PhotosDir, humanBytes(remainingBytes), humanBytes(free))
		}
	}

	runID, err := a.store.StartRun(ctx, summary.Total)
	if err != nil {
		a.mu.Unlock()
		return fmt.Errorf("start download run: %w", err)
	}
	job := newDownloadJob(a, runID, summary, a.concurrency)
	job.runCtx, job.cancel = context.WithCancel(context.Background())
	job.activeCtx, job.activeCancel = context.WithCancel(job.runCtx)
	a.job = job
	a.verify = nil
	a.wg.Add(1)
	a.mu.Unlock()

	a.event("info", fmt.Sprintf("Download started: %d files left to bring home (%s).", remainingItems, humanBytes(remainingBytes)))
	go func() {
		defer a.wg.Done()
		job.coordinate()
	}()
	return nil
}

// PauseDownload pauses the active run, closing in-flight connections cleanly.
func (a *App) PauseDownload() error {
	j := a.currentJob()
	if j == nil {
		return errConflict("No download is running.")
	}
	return j.Pause()
}

// ResumeDownload resumes a paused run.
func (a *App) ResumeDownload() error {
	j := a.currentJob()
	if j == nil {
		return errConflict("No download is paused.")
	}
	return j.Resume()
}

// StopDownload cancels the run, leaving unfinished items queued for next time.
func (a *App) StopDownload(ctx context.Context) error {
	j := a.currentJob()
	if j == nil {
		return errConflict("No download is running.")
	}
	wasActive := j.Active()
	if err := j.Stop(); err != nil {
		return err
	}
	if wasActive {
		select {
		case <-j.doneCh:
		case <-time.After(3 * time.Second):
		case <-ctx.Done():
		}
	}
	return nil
}

func (a *App) currentJob() *DownloadJob {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.job
}

// Pause suspends the run. Active transfers are canceled and their partial
// files stay in place for a Range resume.
func (j *DownloadJob) Pause() error {
	j.mu.Lock()
	if j.status != JobDownloading {
		status := j.status
		j.mu.Unlock()
		if status == JobPaused {
			return errConflict("The download is already paused.")
		}
		return errConflict("No download is running.")
	}
	j.paused = true
	j.status = JobPaused
	cancel := j.activeCancel
	j.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	j.app.event("info", "Download paused. Finished files are safe and partial files will resume.")
	return nil
}

// Resume continues a paused run with a fresh active-transfer context.
func (j *DownloadJob) Resume() error {
	j.mu.Lock()
	if j.status != JobPaused {
		status := j.status
		j.mu.Unlock()
		if status == JobDownloading {
			return errConflict("The download is already running.")
		}
		return errConflict("No download is paused.")
	}
	activeCtx, activeCancel := context.WithCancel(j.runCtx)
	j.activeCtx = activeCtx
	j.activeCancel = activeCancel
	j.paused = false
	j.status = JobDownloading
	close(j.resumeCh)
	j.resumeCh = make(chan struct{})
	j.mu.Unlock()
	j.app.event("info", "Download resumed.")
	return nil
}

// Stop cancels the entire run (including while paused).
func (j *DownloadJob) Stop() error {
	j.mu.Lock()
	if j.status != JobDownloading && j.status != JobPaused {
		j.mu.Unlock()
		return errConflict("No download is running.")
	}
	j.stopRequested = true
	cancel := j.cancel
	j.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return nil
}

func (j *DownloadJob) waitIfPaused(ctx context.Context) bool {
	for {
		if ctx.Err() != nil {
			return false
		}
		j.mu.Lock()
		if !j.paused {
			j.mu.Unlock()
			return ctx.Err() == nil
		}
		ch := j.resumeCh
		j.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return false
		}
	}
}

func (j *DownloadJob) failRun(err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.stopRequested {
		return
	}
	if amazon.IsAuthError(err) {
		j.authExpired = true
	} else if j.fatalErr == nil {
		j.fatalErr = err
	}
	if j.cancel != nil {
		j.cancel()
	}
}

func (j *DownloadJob) coordinate() {
	defer close(j.doneCh)
	runCtx := j.runCtx
	jobs := make(chan *store.Item)

	var workers sync.WaitGroup
	for i := 0; i < j.concurrency; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			j.worker(runCtx, jobs)
		}()
	}
	go j.dispatch(runCtx, jobs)

	speedDone := make(chan struct{})
	go func() {
		j.trackSpeed(runCtx)
		close(speedDone)
	}()

	workers.Wait()
	if j.cancel != nil {
		j.cancel()
	}
	<-speedDone
	j.finish()
}

func (j *DownloadJob) dispatch(runCtx context.Context, jobs chan<- *store.Item) {
	defer close(jobs)
	for {
		if !j.waitIfPaused(runCtx) {
			return
		}
		if runCtx.Err() != nil {
			return
		}
		item, err := j.app.store.ClaimNextPending(context.Background())
		if err != nil {
			j.failRun(fmt.Errorf("pick next file: %w", err))
			return
		}
		if item == nil {
			return
		}
		select {
		case jobs <- item:
		case <-runCtx.Done():
			_ = j.app.store.ReleaseItem(context.Background(), item.ID)
			return
		}
	}
}

func (j *DownloadJob) worker(runCtx context.Context, jobs <-chan *store.Item) {
	for item := range jobs {
		if !j.waitIfPaused(runCtx) || runCtx.Err() != nil {
			j.release(item.ID)
			continue
		}
		j.mu.Lock()
		activeCtx := j.activeCtx
		j.mu.Unlock()
		if activeCtx == nil {
			activeCtx = runCtx
		}
		if activeCtx.Err() != nil {
			j.release(item.ID)
			continue
		}

		j.beginItem(item)
		err := j.downloadItem(activeCtx, *item)
		if err == nil {
			j.itemDone(item)
			continue
		}

		if runCtx.Err() != nil || activeCtx.Err() != nil || errors.Is(err, context.Canceled) {
			j.release(item.ID)
			continue
		}
		if amazon.IsAuthError(err) {
			j.release(item.ID)
			j.failRun(err)
			continue
		}
		msg := shortError(err, 300)
		if dbErr := j.app.store.MarkFailed(context.Background(), item.ID, msg); dbErr != nil {
			j.release(item.ID)
			j.failRun(fmt.Errorf("save failure state: %w", dbErr))
			continue
		}
		j.itemFailed(item, msg)
	}
}

func (j *DownloadJob) beginItem(item *store.Item) {
	j.mu.Lock()
	j.seq++
	j.active[item.ID] = &activeEntry{
		ActiveDownload: ActiveDownload{ID: item.ID, Name: item.Name, Path: item.LocalPath, Size: item.Size},
		seq:            j.seq,
	}
	j.mu.Unlock()
}

func (j *DownloadJob) setActiveBytes(id string, bytes int64) {
	j.mu.Lock()
	if e, ok := j.active[id]; ok {
		e.BytesDone = bytes
	}
	j.mu.Unlock()
}

func (j *DownloadJob) itemDone(item *store.Item) {
	j.mu.Lock()
	delete(j.active, item.ID)
	j.doneItems++
	if item.MD5 != "" {
		j.md5VerifiedItems++
	} else {
		j.sizeOnlyItems++
	}
	j.doneBytesThisRun += item.Size
	j.mu.Unlock()
	label := item.LocalPath
	if label == "" {
		label = item.Name
	}
	j.app.event("info", fmt.Sprintf("Saved %s (%s).", label, humanBytes(item.Size)))
}

func (j *DownloadJob) itemFailed(item *store.Item, msg string) {
	j.mu.Lock()
	delete(j.active, item.ID)
	j.failedItems++
	j.mu.Unlock()
	label := item.LocalPath
	if label == "" {
		label = item.Name
	}
	j.app.event("warn", fmt.Sprintf("Could not save %s: %s", label, msg))
}

func (j *DownloadJob) release(id string) {
	j.mu.Lock()
	delete(j.active, id)
	j.mu.Unlock()
	if err := j.app.store.ReleaseItem(context.Background(), id); err != nil {
		j.failRun(fmt.Errorf("release queued file: %w", err))
	}
}

func (j *DownloadJob) trackSpeed(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	lastBytes := j.networkBytes.Load()
	lastTime := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			cur := j.networkBytes.Load()
			dt := now.Sub(lastTime).Seconds()
			if dt <= 0 {
				continue
			}
			instant := float64(cur-lastBytes) / dt
			j.mu.Lock()
			if instant < 0 {
				instant = 0
			}
			if j.speed == 0 {
				j.speed = instant
			} else {
				j.speed = 0.65*j.speed + 0.35*instant
			}
			if cur == lastBytes && len(j.active) == 0 {
				j.speed *= 0.5
			}
			if j.speed < 1024 {
				j.speed = 0
			}
			j.mu.Unlock()
			lastBytes, lastTime = cur, now
		}
	}
}

func (j *DownloadJob) finish() {
	j.mu.Lock()
	finishedAt := time.Now()
	j.finishedAt = finishedAt
	j.paused = false
	j.active = make(map[string]*activeEntry)
	j.activeCtx = nil
	j.activeCancel = nil
	j.resumeCh = nil

	stopRequested := j.stopRequested
	authExpired := j.authExpired
	fatalErr := j.fatalErr
	errMsg := j.errMsg
	doneItems := j.doneItems
	md5VerifiedItems := j.md5VerifiedItems
	sizeOnlyItems := j.sizeOnlyItems
	failedItems := j.failedItems
	totalItems := j.totalItems
	doneBytes := j.doneBytesBase + j.doneBytesThisRun

	runStatus := "complete"
	eventLevel := "success"
	eventMsg := ""
	switch {
	case stopRequested:
		j.status = JobIdle
		j.errMsg = ""
		runStatus = "stopped"
		eventLevel = "info"
		eventMsg = "Download stopped. Finished files are safe; run it again to pick up the rest."
	case authExpired:
		j.status = JobAuthRequired
		errMsg = "The Amazon session expired. Reconnect, then resume the download."
		j.errMsg = errMsg
		runStatus = "auth_required"
		eventLevel = "error"
		eventMsg = "The Amazon session expired during the download. Reconnect, then resume — finished files will be skipped."
	case fatalErr != nil:
		j.status = JobError
		errMsg = shortError(fatalErr, 300)
		j.errMsg = errMsg
		runStatus = "error"
		eventLevel = "error"
		eventMsg = "Download stopped with an error: " + errMsg
	case failedItems > 0:
		j.status = JobComplete
		runStatus = "partial"
		eventLevel = "warn"
		eventMsg = fmt.Sprintf("Download finished: %d of %d files are saved, with %d needing attention.", doneItems, totalItems, failedItems)
	default:
		j.status = JobComplete
		runStatus = "complete"
		eventLevel = "success"
		if sizeOnlyItems > 0 {
			eventMsg = fmt.Sprintf("Library is home: %d files (%s) saved — %d verified with size + MD5, %d by size only.", doneItems, humanBytes(doneBytes), md5VerifiedItems, sizeOnlyItems)
		} else {
			eventMsg = fmt.Sprintf("Library is home: %d files (%s) saved — all verified with size + MD5.", doneItems, humanBytes(doneBytes))
		}
	}
	runID := j.runID
	j.mu.Unlock()

	_ = j.app.store.FinishRun(context.Background(), runID, runStatus, doneItems, failedItems, doneBytes, errMsg)
	j.app.event(eventLevel, eventMsg)
}

// snapshot returns the current state without exposing internal synchronization.
func (j *DownloadJob) snapshot() JobSnapshot {
	j.mu.Lock()
	defer j.mu.Unlock()

	out := JobSnapshot{
		Status:           j.status,
		Error:            j.errMsg,
		TotalItems:       j.totalItems,
		DoneItems:        j.doneItems,
		MD5VerifiedItems: j.md5VerifiedItems,
		SizeOnlyItems:    j.sizeOnlyItems,
		FailedItems:      j.failedItems,
		TotalBytes:       j.totalBytes,
		DoneBytes:        j.doneBytesBase + j.doneBytesThisRun,
		BytesThisRun:     j.doneBytesThisRun,
		Active:           []ActiveDownload{},
	}
	if out.Status == JobIdle && out.TotalItems == 0 {
		return out
	}
	if out.Status == JobIdle {
		// Stopped runs leave nothing to display as an active job.
		return JobSnapshot{Status: JobIdle, Active: []ActiveDownload{}}
	}
	if !j.startedAt.IsZero() {
		t := j.startedAt
		out.StartedAt = &t
	}
	if !j.finishedAt.IsZero() {
		t := j.finishedAt
		out.FinishedAt = &t
	}
	if remaining := out.TotalItems - out.DoneItems - out.FailedItems; remaining > 0 {
		out.PendingItems = remaining
	}

	entries := make([]*activeEntry, 0, len(j.active))
	for _, e := range j.active {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(a, b int) bool { return entries[a].seq < entries[b].seq })
	activeBytes := int64(0)
	for _, e := range entries {
		cp := e.ActiveDownload
		if cp.BytesDone > cp.Size && cp.Size > 0 {
			cp.BytesDone = cp.Size
		}
		activeBytes += cp.BytesDone
		out.Active = append(out.Active, cp)
	}

	if out.Status == JobDownloading {
		out.SpeedBPS = j.speed
		progress := out.DoneBytes + activeBytes
		if j.speed >= 1024 && out.TotalBytes > progress {
			eta := float64(out.TotalBytes-progress) / j.speed
			if eta < 0 {
				eta = 0
			}
			out.ETASeconds = &eta
		}
	} else {
		out.SpeedBPS = 0
	}
	return out
}

// downloadItem fetches, verifies, and atomically files one catalog item.
func (j *DownloadJob) downloadItem(ctx context.Context, item store.Item) error {
	baseDir := j.app.cfg.PhotosDir
	rel := item.LocalPath
	if rel == "" {
		paths := archive.AssignPaths([]archive.PathInput{{ID: item.ID, Name: item.Name, ContentDate: item.ContentDate, CreatedDate: item.CreatedDate}})
		rel = paths[0]
	}
	abs, err := archive.Resolve(baseDir, rel)
	if err != nil {
		return fmt.Errorf("choose archive path: %w", err)
	}

	rel, abs, alreadyThere, err := j.resolveDestination(item, rel, abs)
	if err != nil {
		return err
	}
	if alreadyThere {
		return j.app.store.MarkDone(context.Background(), item.ID, rel, item.Size)
	}

	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return fmt.Errorf("create archive folder: %w", err)
	}
	partsDir := filepath.Join(baseDir, ".homeward", "parts")
	if err := os.MkdirAll(partsDir, 0o700); err != nil {
		return fmt.Errorf("create download workspace: %w", err)
	}
	partPath := filepath.Join(partsDir, partFilename(item.ID)+".part")

	var lastErr error
	for attempt := 1; attempt <= downloadMaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		fetchErr := j.fetchToPart(ctx, item, partPath)
		if fetchErr != nil {
			if ctx.Err() != nil || errors.Is(fetchErr, context.Canceled) {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return context.Canceled
			}
			if amazon.IsAuthError(fetchErr) {
				return fetchErr
			}
			lastErr = fetchErr
			if !retryableDownloadError(fetchErr) || attempt == downloadMaxAttempts {
				break
			}
			if waitErr := sleepContext(ctx, downloadBackoff(attempt)); waitErr != nil {
				return waitErr
			}
			continue
		}

		if err := verifyPart(partPath, item); err != nil {
			if amazon.IsAuthError(err) {
				return err
			}
			lastErr = err
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if !errors.Is(err, errPartShort) && !errors.Is(err, errPartCorrupt) && !errors.Is(err, errRestart) {
				return err
			}
			if attempt == downloadMaxAttempts {
				break
			}
			if waitErr := sleepContext(ctx, downloadBackoff(attempt)); waitErr != nil {
				return waitErr
			}
			continue
		}

		finalRel, finalAbs, err := j.freeFinalPath(baseDir, rel, abs)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(finalAbs), 0o755); err != nil {
			return fmt.Errorf("create archive folder: %w", err)
		}
		if err := os.Rename(partPath, finalAbs); err != nil {
			lastErr = fmt.Errorf("move file into archive: %w", err)
			if attempt == downloadMaxAttempts {
				break
			}
			if waitErr := sleepContext(ctx, downloadBackoff(attempt)); waitErr != nil {
				return waitErr
			}
			continue
		}
		if err := j.app.store.MarkDone(context.Background(), item.ID, finalRel, item.Size); err != nil {
			return fmt.Errorf("record saved file: %w", err)
		}
		return nil
	}
	if lastErr == nil {
		lastErr = errors.New("download failed")
	}
	return lastErr
}

// resolveDestination checks whether the intended file already exists. If it is
// the same content, the item is already archived. If a different file occupies
// the path, a non-destructive sibling name is chosen.
func (j *DownloadJob) resolveDestination(item store.Item, rel, abs string) (string, string, bool, error) {
	st, err := os.Stat(abs)
	if errors.Is(err, os.ErrNotExist) {
		return rel, abs, false, nil
	}
	if err != nil {
		return "", "", false, fmt.Errorf("inspect destination: %w", err)
	}
	if st.Mode().IsRegular() && st.Size() == item.Size {
		if item.MD5 == "" {
			return rel, abs, true, nil
		}
		sum, hashErr := archive.MD5File(abs)
		if hashErr == nil && strings.EqualFold(sum, item.MD5) {
			return rel, abs, true, nil
		}
	}
	for n := 2; n < 10000; n++ {
		altRel := archive.AlternativePath(rel, n)
		altAbs, resolveErr := archive.Resolve(j.app.cfg.PhotosDir, altRel)
		if resolveErr != nil {
			return "", "", false, resolveErr
		}
		if _, statErr := os.Lstat(altAbs); errors.Is(statErr, os.ErrNotExist) {
			if err := j.app.store.SetLocalPath(context.Background(), item.ID, altRel); err != nil {
				return "", "", false, err
			}
			return altRel, altAbs, false, nil
		} else if statErr != nil {
			return "", "", false, fmt.Errorf("inspect destination: %w", statErr)
		}
	}
	return "", "", false, errors.New("could not find an unused filename in the archive")
}

// freeFinalPath returns rel if it is still unused, otherwise the first free
// "name (n).ext" sibling. The final rename must happen promptly after this.
func (j *DownloadJob) freeFinalPath(baseDir, rel, abs string) (string, string, error) {
	if _, err := os.Lstat(abs); errors.Is(err, os.ErrNotExist) {
		return rel, abs, nil
	} else if err != nil {
		return "", "", fmt.Errorf("inspect destination: %w", err)
	}
	for n := 2; n < 10000; n++ {
		altRel := archive.AlternativePath(rel, n)
		altAbs, err := archive.Resolve(baseDir, altRel)
		if err != nil {
			return "", "", err
		}
		if _, err := os.Lstat(altAbs); errors.Is(err, os.ErrNotExist) {
			return altRel, altAbs, nil
		} else if err != nil {
			return "", "", fmt.Errorf("inspect destination: %w", err)
		}
	}
	return "", "", errors.New("could not find an unused filename in the archive")
}

// fetchToPart streams one download attempt into the item's .part file. When a
// partial file already exists it asks Amazon for the remainder with Range.
func (j *DownloadJob) fetchToPart(ctx context.Context, item store.Item, partPath string) error {
	var offset int64
	if st, err := os.Stat(partPath); err == nil {
		if !st.Mode().IsRegular() {
			return fmt.Errorf("download workspace entry is not a file: %s", partPath)
		}
		if item.Size > 0 && st.Size() > item.Size {
			_ = os.Remove(partPath)
		} else {
			offset = st.Size()
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect partial file: %w", err)
	}
	if item.Size > 0 && offset == item.Size {
		return nil
	}

	resp, err := j.app.client.OpenDownload(ctx, item.ID, offset)
	if err != nil {
		var he *amazon.HTTPError
		if offset > 0 && errors.As(err, &he) && he.Status == http.StatusRequestedRangeNotSatisfiable {
			_ = os.Remove(partPath)
			return fmt.Errorf("%w: Amazon rejected the resume range", errRestart)
		}
		return err
	}
	defer resp.Body.Close()

	appendMode := offset > 0 && resp.StatusCode == http.StatusPartialContent
	if offset > 0 && resp.StatusCode == http.StatusPartialContent {
		if !contentRangeStartsAt(resp.Header.Get("Content-Range"), offset) {
			appendMode = false
		}
	}
	flags := os.O_CREATE | os.O_WRONLY
	if appendMode {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
		offset = 0
	}
	f, err := os.OpenFile(partPath, flags, 0o600)
	if err != nil {
		return fmt.Errorf("open partial file: %w", err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = f.Close()
		}
	}()

	buf := make([]byte, partBufferSize)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := f.Write(buf[:n]); writeErr != nil {
				return fmt.Errorf("write partial file: %w", writeErr)
			}
			offset += int64(n)
			j.networkBytes.Add(int64(n))
			j.setActiveBytes(item.ID, offset)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if err := f.Close(); err != nil {
		closed = true
		return fmt.Errorf("close partial file: %w", err)
	}
	closed = true
	return nil
}

func contentRangeStartsAt(header string, want int64) bool {
	m := contentRangeRE.FindStringSubmatch(strings.TrimSpace(header))
	if len(m) != 4 {
		return false
	}
	start, err := strconv.ParseInt(m[1], 10, 64)
	return err == nil && start == want
}

func verifyPart(partPath string, item store.Item) error {
	st, err := os.Stat(partPath)
	if err != nil {
		return fmt.Errorf("inspect partial file: %w", err)
	}
	if item.Size > 0 {
		if st.Size() < item.Size {
			return fmt.Errorf("%w: received %d of %d bytes", errPartShort, st.Size(), item.Size)
		}
		if st.Size() > item.Size {
			_ = os.Remove(partPath)
			return fmt.Errorf("%w: received %d bytes, expected %d", errPartCorrupt, st.Size(), item.Size)
		}
	}
	if item.MD5 != "" {
		sum, err := archive.MD5File(partPath)
		if err != nil {
			return fmt.Errorf("read partial file for verification: %w", err)
		}
		if !strings.EqualFold(sum, item.MD5) {
			_ = os.Remove(partPath)
			return fmt.Errorf("%w: checksum mismatch", errPartCorrupt)
		}
	}
	return nil
}

func retryableDownloadError(err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, errPartShort) || errors.Is(err, errPartCorrupt) || errors.Is(err, errRestart) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var he *amazon.HTTPError
	if errors.As(err, &he) {
		return he.Status == http.StatusForbidden || he.Status == http.StatusNotFound || amazon.IsRetryableStatus(he.Status)
	}
	var ne net.Error
	if errors.As(err, &ne) {
		return true
	}
	// http.Client wraps connection resets/EOF in *url.Error, which implements
	// net.Error. Treat an abrupt end of stream as retryable too.
	if errors.Is(err, io.EOF) {
		return true
	}
	return false
}

func downloadBackoff(attempt int) time.Duration {
	delay := 750 * time.Millisecond * time.Duration(1<<min(attempt-1, 4))
	if delay > 10*time.Second {
		delay = 10 * time.Second
	}
	return delay + time.Duration(rand.IntN(300))*time.Millisecond
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func partFilename(id string) string {
	var b strings.Builder
	safe := true
	for _, r := range id {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			safe = false
			break
		}
	}
	if safe && b.Len() > 0 && b.Len() <= 128 {
		return b.String()
	}
	sum := md5.Sum([]byte(id))
	return "h-" + hex.EncodeToString(sum[:])
}

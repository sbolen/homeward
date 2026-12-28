package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sbolen/homeward/internal/amazon"
	"github.com/sbolen/homeward/internal/archive"
	"github.com/sbolen/homeward/internal/store"
)

// Config configures the local Homeward application.
type Config struct {
	DataDir       string
	PhotosDir     string
	Version       string
	AmazonAPIBase string
	DownloadBase  string
	RequestDelay  time.Duration
	PublicURL     string
	Auth          AuthConfig
}

const (
	settingConcurrency = "concurrency"
	defaultConcurrency = 3
	minConcurrency     = 1
	maxConcurrency     = 8
	diskSafetyMargin   = 64 << 20 // leave 64 MiB free on the destination
)

// App is the Homeward application core. A single user manages one Amazon
// account session and one archive on this server.
type App struct {
	cfg   Config
	store *store.Store

	mu          sync.RWMutex
	session     *persistedSession
	client      *amazon.Client
	auth        *authManager
	scan        *ScanState
	job         *DownloadJob
	verify      *VerifyState
	concurrency int
	wg          sync.WaitGroup
}

// New constructs the application, loads any saved session, recovers
// interrupted state, and prepares the archive directory.
func New(cfg Config, st *store.Store) (*App, error) {
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	if err := os.MkdirAll(cfg.PhotosDir, 0o755); err != nil {
		return nil, fmt.Errorf("create archive directory: %w", err)
	}
	auth, err := newAuthManager(cfg.Auth, st)
	if err != nil {
		return nil, err
	}
	a := &App{cfg: cfg, store: st, auth: auth, concurrency: defaultConcurrency}
	interrupted, err := st.ResetInterrupted(context.Background())
	if err != nil {
		return nil, fmt.Errorf("recover interrupted state: %w", err)
	}
	if interrupted > 0 {
		a.event("warn", fmt.Sprintf("Homeward restarted after an interrupted run (%d run(s)). Unfinished files were returned to the queue.", interrupted))
	}
	if raw, err := st.GetSetting(context.Background(), settingConcurrency); err == nil && raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= minConcurrency && n <= maxConcurrency {
			a.concurrency = n
		}
	}
	if err := a.loadSession(); err != nil {
		log.Printf("homeward: ignoring saved session: %v", err)
	}
	return a, nil
}

func (a *App) amazonOptions() amazon.Options {
	return amazon.Options{
		APIBase:      a.cfg.AmazonAPIBase,
		RequestDelay: a.cfg.RequestDelay,
	}
}

// event stores an activity line and mirrors it to the server log.
func (a *App) event(level, message string) {
	log.Printf("homeward [%s] %s", level, message)
	if err := a.store.AddEvent(context.Background(), level, message); err != nil {
		log.Printf("homeward: could not store event: %v", err)
	}
}

// Connect validates a pasted Amazon session and stores it if it works.
func (a *App) Connect(ctx context.Context, siteKey, rawCookies string) error {
	site, ok := amazon.SiteByKey(siteKey)
	if !ok {
		return errBadRequest("Choose a supported Amazon marketplace.")
	}
	cookies, err := amazon.ParseAndPrepareCookies(site, rawCookies)
	if err != nil {
		return errBadRequest("%s", err.Error())
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.scan != nil && a.scan.Active() {
		return errConflict("A library scan is running. Wait for it to finish before changing connections.")
	}
	if a.job != nil && a.job.Active() {
		return errConflict("A download is running. Pause and stop it before changing connections.")
	}
	if a.verify != nil && a.verify.running() {
		return errConflict("Archive verification is running. Wait for it to finish before changing connections.")
	}

	opts := a.amazonOptions()
	opts.DownloadBase = a.cfg.DownloadBase
	client := amazon.NewClient(site, cookies, opts)
	if err := client.Resolve(ctx); err != nil {
		return connectError(err)
	}
	if _, err := client.SearchPage(ctx, "type:(PHOTOS OR VIDEOS)", 0, 1); err != nil {
		return connectError(err)
	}

	accountChanged := a.session != nil && (a.session.OwnerID != client.OwnerID() || a.session.Site != site.Key)
	if accountChanged {
		if err := a.store.ClearLibrary(ctx); err != nil {
			return fmt.Errorf("clear previous account data: %w", err)
		}
	}

	sess := &persistedSession{
		Site:         site.Key,
		Cookies:      cookies,
		AppID:        client.AppID(),
		OwnerID:      client.OwnerID(),
		DownloadBase: client.DownloadBase(),
		ConnectedAt:  time.Now(),
	}
	if err := a.saveSession(sess); err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	a.session = sess
	a.client = client
	a.job = nil
	a.scan = nil
	a.verify = nil
	if accountChanged {
		a.event("info", fmt.Sprintf("Connected to a different Amazon account on %s. The previous catalog was cleared; local files were left untouched.", site.Host()))
	} else {
		a.event("success", fmt.Sprintf("Connected to %s. The session is stored only on this server.", site.Host()))
	}
	return nil
}

func connectError(err error) error {
	if amazon.IsAuthError(err) {
		return errBadRequest("Amazon rejected this session. Make sure you copied the full Cookie header from the signed-in account that owns the library, then try again.")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errBadRequest("Amazon took too long to respond. Check the connection and try again.")
	}
	if errors.Is(err, context.Canceled) {
		return errBadRequest("The connection attempt was canceled.")
	}
	return errBadRequest("Could not connect to Amazon: %s", shortError(err, 240))
}

// Disconnect forgets the stored Amazon session. Catalog metadata and archive
// files stay in place so the same account can resume after reconnecting.
func (a *App) Disconnect(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.scan != nil && a.scan.Active() {
		return errConflict("A library scan is running. Wait for it to finish or cancel it before disconnecting.")
	}
	if a.job != nil && a.job.Active() {
		return errConflict("A download is running. Stop it before disconnecting.")
	}
	if a.verify != nil && a.verify.running() {
		return errConflict("Archive verification is running. Wait for it to finish before disconnecting.")
	}
	host := "Amazon"
	if a.session != nil {
		if site, ok := amazon.SiteByKey(a.session.Site); ok {
			host = site.Host()
		}
	}
	if err := a.deleteSessionFile(); err != nil {
		return fmt.Errorf("remove saved session: %w", err)
	}
	a.session = nil
	a.client = nil
	a.job = nil
	a.scan = nil
	a.verify = nil
	a.event("info", fmt.Sprintf("Disconnected from %s. The saved session was removed from this server.", host))
	return nil
}

// SetConcurrency changes the number of parallel downloads for future runs.
func (a *App) SetConcurrency(ctx context.Context, n int) error {
	if n < minConcurrency || n > maxConcurrency {
		return errBadRequest("Concurrency must be between %d and %d.", minConcurrency, maxConcurrency)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.store.SetSetting(ctx, settingConcurrency, strconv.Itoa(n)); err != nil {
		return err
	}
	a.concurrency = n
	return nil
}

// Close cancels any running work and closes local resources.
func (a *App) Close(ctx context.Context) error {
	a.mu.Lock()
	scan := a.scan
	job := a.job
	verify := a.verify
	a.mu.Unlock()
	if scan != nil {
		scan.Cancel()
	}
	if job != nil {
		_ = job.Stop()
	}
	if verify != nil {
		verify.cancelRun()
	}
	done := make(chan struct{})
	go func() {
		a.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
	return a.store.Close()
}

// shortError trims an error for display in activity lines and file rows.
func shortError(err error, max int) string {
	if err == nil {
		return ""
	}
	msg := strings.TrimSpace(err.Error())
	if len(msg) > max {
		msg = msg[:max] + "…"
	}
	return msg
}

// buildCatalogItems converts Amazon nodes into store rows with archive paths.
func buildCatalogItems(nodes []amazon.Node) []store.CatalogItem {
	inputs := make([]archive.PathInput, len(nodes))
	for i, n := range nodes {
		inputs[i] = archive.PathInput{ID: n.ID, Name: n.Name, ContentDate: n.ContentProperties.ContentDate, CreatedDate: n.CreatedDate}
	}
	paths := archive.AssignPaths(inputs)
	items := make([]store.CatalogItem, len(nodes))
	for i, n := range nodes {
		items[i] = store.CatalogItem{
			ID:          n.ID,
			Name:        n.Name,
			ContentType: n.ContentProperties.ContentType,
			MediaKind:   n.MediaKind(),
			Size:        n.ContentProperties.Size,
			MD5:         strings.ToLower(strings.TrimSpace(n.ContentProperties.MD5)),
			ContentDate: n.ContentProperties.ContentDate,
			CreatedDate: n.CreatedDate,
			LocalPath:   paths[i],
			Description: n.Description,
			Favorite:    n.Settings.Favorite,
			ParentIDs:   append([]string(nil), n.Parents...),
		}
	}
	return items
}

// buildCatalogMetadata converts Amazon folders and albums into the normalized
// records stored alongside the active catalog.
func buildCatalogMetadata(meta amazon.LibraryMetadata) store.CatalogMetadata {
	out := store.CatalogMetadata{}
	folderByID := make(map[string]amazon.Folder, len(meta.Folders))
	for _, f := range meta.Folders {
		if f.ID != "" {
			folderByID[f.ID] = f
		}
	}
	pathCache := make(map[string]string, len(folderByID))
	var folderPath func(id string, visiting map[string]bool) string
	folderPath = func(id string, visiting map[string]bool) string {
		if p, ok := pathCache[id]; ok {
			return p
		}
		f, ok := folderByID[id]
		if !ok {
			return ""
		}
		if visiting[id] {
			return f.Name
		}
		visiting[id] = true
		parentPath := ""
		for _, parentID := range f.Parents {
			if parentID == "" || parentID == id {
				continue
			}
			if _, known := folderByID[parentID]; known {
				parentPath = folderPath(parentID, visiting)
				break
			}
		}
		p := f.Name
		if parentPath != "" {
			p = parentPath + " / " + f.Name
		}
		pathCache[id] = p
		return p
	}
	for _, f := range meta.Folders {
		if f.ID == "" || folderByID[f.ID].ID == "" {
			continue
		}
		parentID := ""
		for _, candidate := range f.Parents {
			if _, known := folderByID[candidate]; known {
				parentID = candidate
				break
			}
		}
		out.Folders = append(out.Folders, store.FolderRecord{
			ID:       f.ID,
			ParentID: parentID,
			Name:     f.Name,
			Path:     folderPath(f.ID, map[string]bool{}),
		})
	}
	sort.Slice(out.Folders, func(i, j int) bool {
		if out.Folders[i].Path == out.Folders[j].Path {
			return out.Folders[i].ID < out.Folders[j].ID
		}
		return out.Folders[i].Path < out.Folders[j].Path
	})
	albums := append([]amazon.Album(nil), meta.Albums...)
	sort.Slice(albums, func(i, j int) bool {
		ni, nj := strings.ToLower(albums[i].Name), strings.ToLower(albums[j].Name)
		if ni == nj {
			return albums[i].ID < albums[j].ID
		}
		return ni < nj
	})
	for _, a := range albums {
		if a.ID == "" {
			continue
		}
		out.Albums = append(out.Albums, store.AlbumRecord{
			ID:           a.ID,
			Name:         a.Name,
			Description:  a.Description,
			CreatedDate:  a.CreatedDate,
			ModifiedDate: a.ModifiedDate,
		})
		for pos, itemID := range a.ItemIDs {
			out.AlbumMembers = append(out.AlbumMembers, store.AlbumMember{AlbumID: a.ID, ItemID: itemID, Position: pos})
		}
	}
	return out
}

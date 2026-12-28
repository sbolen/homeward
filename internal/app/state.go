package app

import (
	"context"
	"time"

	"github.com/sbolen/homeward/internal/amazon"
	"github.com/sbolen/homeward/internal/store"
)

// ConnectionInfo describes the stored Amazon session to the browser. Cookie
// values are deliberately never included.
type ConnectionInfo struct {
	Connected   bool       `json:"connected"`
	Site        string     `json:"site,omitempty"`
	SiteLabel   string     `json:"siteLabel,omitempty"`
	Host        string     `json:"host,omitempty"`
	ConnectedAt *time.Time `json:"connectedAt,omitempty"`
}

// SettingsInfo is the non-secret configuration shown in the interface.
type SettingsInfo struct {
	Concurrency       int    `json:"concurrency"`
	Destination       string `json:"destination"`
	Layout            string `json:"layout"`
	LayoutDescription string `json:"layoutDescription"`
}

// CatalogState combines persisted summary data with the live scan task.
type CatalogState struct {
	store.Summary
	Scanning       bool                 `json:"scanning"`
	Scan           ScanInfo             `json:"scan"`
	AvailableBytes *int64               `json:"availableBytes"`
	Albums         []store.AlbumSummary `json:"albums"`
}

// SiteOption is one selectable marketplace in the connect dialog.
type SiteOption struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Host  string `json:"host"`
}

// StateResponse is the single polling payload used by the web interface.
type StateResponse struct {
	Version    string         `json:"version"`
	Auth       AuthInfo       `json:"auth"`
	Connection ConnectionInfo `json:"connection"`
	Settings   SettingsInfo   `json:"settings"`
	Catalog    CatalogState   `json:"catalog"`
	Download   JobSnapshot    `json:"download"`
	Verify     VerifySnapshot `json:"verify"`
	Events     []store.Event  `json:"events"`
	Runs       []store.Run    `json:"runs"`
	Sites      []SiteOption   `json:"sites"`
}

// State assembles a consistent snapshot for the web interface.
func (a *App) State(ctx context.Context) (StateResponse, error) {
	a.mu.RLock()
	sess := a.session
	scan := a.scan
	job := a.job
	verify := a.verify
	concurrency := a.concurrency
	a.mu.RUnlock()

	// Snapshot the job before reading the catalog. A completed job snapshot
	// therefore never pairs with a catalog summary from before its last
	// item update, which would briefly under-report failed or saved counts.
	downloadSnapshot := JobSnapshot{Status: JobIdle, Active: []ActiveDownload{}}
	if job != nil {
		downloadSnapshot = job.snapshot()
	}

	summary, err := a.store.Summary(ctx)
	if err != nil {
		return StateResponse{}, err
	}
	albums, err := a.store.Albums(ctx)
	if err != nil {
		return StateResponse{}, err
	}
	scanInfo := ScanInfo{}
	if scan != nil {
		scanInfo = scan.snapshot()
	}
	out := StateResponse{
		Version: a.cfg.Version,
		Auth:    a.auth.stateInfo(),
		Settings: SettingsInfo{
			Concurrency:       concurrency,
			Destination:       a.cfg.PhotosDir,
			Layout:            "date",
			LayoutDescription: "Year / month / original filename",
		},
		Catalog: CatalogState{
			Summary:  summary,
			Scanning: scanInfo.Active,
			Scan:     scanInfo,
			Albums:   albums,
		},
		Download: downloadSnapshot,
		Verify:   idleVerifySnapshot(),
	}
	if free, ferr := freeDiskBytes(a.cfg.PhotosDir); ferr == nil && free >= 0 {
		out.Catalog.AvailableBytes = &free
	}
	if sess != nil {
		ci := ConnectionInfo{Connected: true, Site: sess.Site}
		if site, ok := amazon.SiteByKey(sess.Site); ok {
			ci.SiteLabel = site.Label
			ci.Host = site.Host()
		}
		t := sess.ConnectedAt
		ci.ConnectedAt = &t
		out.Connection = ci
	}
	if verify != nil {
		out.Verify = verify.snapshot()
	}

	events, err := a.store.RecentEvents(ctx, 80)
	if err != nil {
		return StateResponse{}, err
	}
	out.Events = events
	runs, err := a.store.RecentRuns(ctx, 8)
	if err != nil {
		return StateResponse{}, err
	}
	out.Runs = runs
	for _, s := range amazon.Sites() {
		out.Sites = append(out.Sites, SiteOption{Key: s.Key, Label: s.Label, Host: s.Host()})
	}
	return out, nil
}

// Items returns a filtered page from the catalog for the library view.
func (a *App) Items(ctx context.Context, f store.ItemFilter) ([]store.Item, int, error) {
	return a.store.ListItems(ctx, f)
}

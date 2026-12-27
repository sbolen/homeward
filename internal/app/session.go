package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/sbolen/homeward/internal/amazon"
)

const sessionFilename = "session.json"

// persistedSession is stored with 0600 permissions in the data directory.
// It contains Amazon session cookies, which are bearer credentials for the
// connected account. They are never returned to the browser.
type persistedSession struct {
	Site         string            `json:"site"`
	Cookies      map[string]string `json:"cookies"`
	AppID        string            `json:"appId"`
	OwnerID      string            `json:"ownerId"`
	DownloadBase string            `json:"downloadBase,omitempty"`
	ConnectedAt  time.Time         `json:"connectedAt"`
}

func (p *persistedSession) client(opts amazon.Options) (*amazon.Client, error) {
	site, ok := amazon.SiteByKey(p.Site)
	if !ok {
		return nil, fmt.Errorf("unknown Amazon site %q in saved session", p.Site)
	}
	cookies := make(map[string]string, len(p.Cookies))
	for k, v := range p.Cookies {
		cookies[k] = v
	}
	base := p.DownloadBase
	if opts.DownloadBase != "" {
		base = opts.DownloadBase
	}
	opts.AppID = p.AppID
	opts.OwnerID = p.OwnerID
	opts.DownloadBase = base
	return amazon.NewClient(site, cookies, opts), nil
}

func (a *App) sessionPath() string {
	return filepath.Join(a.cfg.DataDir, sessionFilename)
}

func (a *App) loadSession() error {
	path := a.sessionPath()
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read saved session: %w", err)
	}
	var p persistedSession
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("saved session is not valid JSON: %w", err)
	}
	client, err := p.client(a.amazonOptions())
	if err != nil {
		return err
	}
	if p.Cookies == nil || p.AppID == "" || p.OwnerID == "" {
		return errors.New("saved session is incomplete")
	}
	a.session = &p
	a.client = client
	return nil
}

func (a *App) saveSession(p *persistedSession) error {
	if err := os.MkdirAll(a.cfg.DataDir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(a.cfg.DataDir, ".session-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, a.sessionPath())
}

func (a *App) deleteSessionFile() error {
	err := os.Remove(a.sessionPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

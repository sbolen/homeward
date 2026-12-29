package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/sbolen/homeward/internal/store"
)

const contentSecurityPolicy = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; font-src 'self' data:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'"

// Handler returns the HTTP handler for the JSON API and the embedded web app.
// assets must be rooted at the built frontend directory (containing index.html).
func (a *App) Handler(assets fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.handleHealth)
	mux.HandleFunc("GET /api/auth/state", a.handleAuthState)
	mux.HandleFunc("POST /api/auth/login", a.handleAuthLogin)
	mux.HandleFunc("POST /api/auth/setup", a.handleAuthSetup)
	mux.HandleFunc("POST /api/auth/logout", a.handleAuthLogout)
	mux.HandleFunc("GET /api/state", a.handleState)
	mux.HandleFunc("POST /api/connection", a.handleConnect)
	mux.HandleFunc("DELETE /api/connection", a.handleDisconnect)
	mux.HandleFunc("POST /api/scan", a.handleScan)
	mux.HandleFunc("POST /api/scan/cancel", a.handleScanCancel)
	mux.HandleFunc("POST /api/download/start", a.handleDownloadStart)
	mux.HandleFunc("POST /api/download/pause", a.handleDownloadPause)
	mux.HandleFunc("POST /api/download/resume", a.handleDownloadResume)
	mux.HandleFunc("POST /api/download/stop", a.handleDownloadStop)
	mux.HandleFunc("POST /api/settings", a.handleSettings)
	mux.HandleFunc("GET /api/items", a.handleItems)
	mux.HandleFunc("GET /api/manifest", a.handleManifest)
	mux.HandleFunc("POST /api/verify", a.handleVerifyStart)
	mux.HandleFunc("POST /api/verify/cancel", a.handleVerifyCancel)
	mux.HandleFunc("POST /api/verify/repair", a.handleVerifyRepair)

	if assets != nil {
		mux.Handle("/", spaHandler(assets))
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "The web interface has not been built. Run `make web` first.", http.StatusServiceUnavailable)
		})
	}
	return securityHeaders(originGuard(a.authMiddleware(mux)))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

// originGuard rejects cross-site state-changing requests. The server has no
// login yet, so this is the main CSRF defense for a localhost deployment.
func originGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "cross-site") {
			writeError(w, http.StatusForbidden, "Cross-origin requests are not allowed.")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(u.Host, r.Host) {
				writeError(w, http.StatusForbidden, "Cross-origin requests are not allowed.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": "homeward", "version": a.cfg.Version})
}

func (a *App) handleState(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	state, err := a.State(ctx)
	if err != nil {
		a.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (a *App) handleConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Site    string `json:"site"`
		Cookies string `json:"cookies"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		a.writeAppError(w, err)
		return
	}
	if strings.TrimSpace(req.Cookies) == "" {
		a.writeAppError(w, errBadRequest("Paste a Copy as cURL request or Cookie request header from a signed-in Amazon Photos request."))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 75*time.Second)
	defer cancel()
	if err := a.Connect(ctx, req.Site, req.Cookies); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := a.Disconnect(ctx); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleScan(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := a.StartScan(ctx); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleScanCancel(w http.ResponseWriter, r *http.Request) {
	if err := a.CancelScan(); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleDownloadStart(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if err := a.StartDownload(ctx); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleDownloadPause(w http.ResponseWriter, r *http.Request) {
	if err := a.PauseDownload(); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleDownloadResume(w http.ResponseWriter, r *http.Request) {
	if err := a.ResumeDownload(); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleDownloadStop(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := a.StopDownload(ctx); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Concurrency int `json:"concurrency"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		a.writeAppError(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := a.SetConcurrency(ctx, req.Concurrency); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.ItemFilter{
		Query:   q.Get("q"),
		Kind:    q.Get("kind"),
		Status:  q.Get("status"),
		AlbumID: q.Get("album"),
	}
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.Limit = n
		}
	}
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			f.Offset = n
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	items, total, err := a.Items(ctx, f)
	if err != nil {
		a.writeAppError(w, err)
		return
	}
	if f.Limit <= 0 {
		f.Limit = 25
	}
	if f.Limit > 200 {
		f.Limit = 200
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "limit": f.Limit, "offset": f.Offset})
}

func (a *App) handleVerifyStart(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := a.StartVerify(ctx); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleVerifyCancel(w http.ResponseWriter, r *http.Request) {
	if err := a.CancelVerify(); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleVerifyRepair(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if _, err := a.RepairArchive(ctx); err != nil {
		a.writeAppError(w, err)
		return
	}
	a.respondState(w, r)
}

func (a *App) handleManifest(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "csv" {
		a.writeAppError(w, errBadRequest("Unsupported manifest format. Use json or csv."))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	data, contentType, filename, err := a.ExportManifest(ctx, format)
	if err != nil {
		a.writeAppError(w, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func (a *App) respondState(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	state, err := a.State(ctx)
	if err != nil {
		a.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (a *App) writeAppError(w http.ResponseWriter, err error) {
	var ae *appError
	if errors.As(err, &ae) {
		writeError(w, ae.Status, ae.Message)
		return
	}
	if errors.Is(err, context.Canceled) {
		writeError(w, http.StatusRequestTimeout, "The request was canceled.")
		return
	}
	log.Printf("homeward: internal error: %v", err)
	writeError(w, http.StatusInternalServerError, "Something went wrong on the server. Check the server logs for details.")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errBadRequest("That request could not be read. Refresh the page and try again.")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("homeward: write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func spaHandler(assets fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(assets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if clean == "" {
			clean = "index.html"
		}
		st, err := fs.Stat(assets, clean)
		if err != nil || st.IsDir() {
			if clean != "index.html" && path.Ext(clean) != "" {
				http.NotFound(w, r)
				return
			}
			serveIndex(w, r, assets)
			return
		}
		if clean == "index.html" {
			serveIndex(w, r, assets)
			return
		}
		if strings.HasPrefix(clean, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		clone := r.Clone(r.Context())
		clone.URL.Path = "/" + clean
		fileServer.ServeHTTP(w, clone)
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request, assets fs.FS) {
	raw, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		http.Error(w, "The web interface has not been built. Run `make web` first.", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(raw)
	}
}

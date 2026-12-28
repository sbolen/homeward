// Command homeward runs the Homeward web application: a local, read-only
// archiver for an Amazon Photos library.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sbolen/homeward/internal/app"
	"github.com/sbolen/homeward/internal/store"
	"github.com/sbolen/homeward/web"
)

// version is overridden at build time with -ldflags "-X main.version=...".
var version = "0.1.0"

func main() {
	addr := flag.String("addr", envOr("HOMEWARD_ADDR", "127.0.0.1:8787"), "address for the web interface")
	dataDir := flag.String("data", envOr("HOMEWARD_DATA_DIR", "./data"), "directory for the state database and saved session")
	photosDir := flag.String("photos", envOr("HOMEWARD_PHOTOS_DIR", "./photos"), "directory where the photo archive is written")
	apiBase := flag.String("amazon-api-base", envOr("HOMEWARD_AMAZON_API_BASE", ""), "development override for Amazon's API base URL")
	downloadBase := flag.String("download-base", envOr("HOMEWARD_DOWNLOAD_BASE", ""), "development override for Amazon's download base URL")
	delay := flag.Duration("request-delay", envDurationOr("HOMEWARD_REQUEST_DELAY", 120*time.Millisecond), "pause between Amazon API requests")
	publicURL := flag.String("public-url", envOr("HOMEWARD_PUBLIC_URL", ""), "external base URL used for future OAuth callbacks (for example https://homeward.example.com)")
	authMode := flag.String("auth-mode", envOr("HOMEWARD_AUTH_MODE", app.AuthModeNone), "web authentication mode: none, password, or proxy")
	trustedProxies := flag.String("trusted-proxies", envOr("HOMEWARD_TRUSTED_PROXIES", ""), "comma-separated IPs or CIDRs allowed to supply proxy auth and forwarded headers")
	proxyUserHeader := flag.String("proxy-user-header", envOr("HOMEWARD_PROXY_USER_HEADER", "X-Forwarded-User"), "header carrying the signed-in user in proxy auth mode")
	sessionTTL := flag.Duration("session-ttl", envDurationOr("HOMEWARD_SESSION_TTL", 7*24*time.Hour), "browser session lifetime in password auth mode")
	flag.Parse()

	authCfg := app.AuthConfig{
		Mode:            *authMode,
		Password:        os.Getenv("HOMEWARD_AUTH_PASSWORD"),
		SessionTTL:      *sessionTTL,
		TrustedProxies:  *trustedProxies,
		ProxyUserHeader: *proxyUserHeader,
	}
	if err := run(*addr, *dataDir, *photosDir, *apiBase, *downloadBase, *delay, *publicURL, authCfg); err != nil {
		log.Fatalf("homeward: %v", err)
	}
}

func run(addr, dataDir, photosDir, apiBase, downloadBase string, delay time.Duration, publicURL string, authCfg app.AuthConfig) error {
	mode := strings.ToLower(strings.TrimSpace(authCfg.Mode))
	if mode == "" {
		mode = app.AuthModeNone
	}
	switch mode {
	case app.AuthModeNone, app.AuthModePassword, app.AuthModeProxy:
	default:
		return fmt.Errorf("unsupported HOMEWARD_AUTH_MODE %q; use none, password, or proxy", authCfg.Mode)
	}
	if mode == app.AuthModeNone && !isLoopbackAddr(addr) {
		return errors.New("authentication is required when listening beyond loopback; set HOMEWARD_AUTH_MODE=password or HOMEWARD_AUTH_MODE=proxy")
	}
	authCfg.Mode = mode
	publicURL, err := normalizePublicURL(publicURL)
	if err != nil {
		return err
	}

	absData, err := filepath.Abs(dataDir)
	if err != nil {
		return err
	}
	absPhotos, err := filepath.Abs(photosDir)
	if err != nil {
		return err
	}

	st, err := store.Open(filepath.Join(absData, "homeward.db"))
	if err != nil {
		return err
	}
	application, err := app.New(app.Config{
		DataDir:       absData,
		PhotosDir:     absPhotos,
		Version:       version,
		AmazonAPIBase: apiBase,
		DownloadBase:  downloadBase,
		RequestDelay:  delay,
		PublicURL:     publicURL,
		Auth:          authCfg,
	}, st)
	if err != nil {
		st.Close()
		return err
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		_ = application.Close(context.Background())
		return err
	}
	host, _, _ := net.SplitHostPort(addr)
	if mode != app.AuthModeNone {
		log.Printf("homeward: browser authentication: %s", mode)
	}

	srv := &http.Server{
		Handler:           application.Handler(web.Assets()),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.Serve(listener)
	}()

	displayHost := addr
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		_, port, splitErr := net.SplitHostPort(addr)
		if splitErr == nil {
			displayHost = net.JoinHostPort("localhost", port)
		}
	}
	log.Printf("homeward %s is running at http://%s", version, displayHost)
	log.Printf("homeward: archive → %s   state → %s", absPhotos, absData)

	select {
	case <-ctx.Done():
		log.Printf("homeward: shutting down")
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = application.Close(context.Background())
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	_ = application.Close(shutdownCtx)
	return nil
}

func normalizePublicURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("HOMEWARD_PUBLIC_URL must be an http or https URL with a host, got %q", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("HOMEWARD_PUBLIC_URL must not include a query string or fragment")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envDurationOr(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	if d, err := time.ParseDuration(v); err == nil {
		return d
	}
	if ms, err := strconv.Atoi(v); err == nil {
		return time.Duration(ms) * time.Millisecond
	}
	return fallback
}

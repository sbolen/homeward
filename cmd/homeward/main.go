// Command homeward runs the Homeward web application: a local, read-only
// archiver for an Amazon Photos library.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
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
	flag.Parse()

	if err := run(*addr, *dataDir, *photosDir, *apiBase, *downloadBase, *delay); err != nil {
		log.Fatalf("homeward: %v", err)
	}
}

func run(addr, dataDir, photosDir, apiBase, downloadBase string, delay time.Duration) error {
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
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		log.Printf("homeward: warning: the web interface has no login yet; only expose it on a trusted network or behind an authenticated proxy")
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

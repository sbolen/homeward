// Command smoke runs an opt-in, count-only live smoke test against a running
// Homeward server. It never downloads media, never mutates the library, and
// never prints cookies or signed URLs.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type smokeState struct {
	Connection struct {
		Connected bool   `json:"connected"`
		Host      string `json:"host"`
	} `json:"connection"`
	Catalog struct {
		Scanned     bool     `json:"scanned"`
		Scanning    bool     `json:"scanning"`
		Complete    bool     `json:"complete"`
		Total       int      `json:"total"`
		AmazonTotal int      `json:"amazonTotal"`
		Warnings    []string `json:"warnings"`
		Scan        struct {
			Active     bool   `json:"active"`
			Found      int    `json:"found"`
			Note       string `json:"note"`
			FinishedAt string `json:"finishedAt"`
			Error      string `json:"error"`
		} `json:"scan"`
	} `json:"catalog"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "live smoke failed:", err)
		os.Exit(1)
	}
}

func run() error {
	serverURL := flag.String("url", envOr("HOMEWARD_SMOKE_URL", "http://127.0.0.1:8787"), "URL of a running Homeward server")
	site := flag.String("site", envOr("HOMEWARD_SMOKE_SITE", "com"), "Amazon marketplace key (com, co.uk, de, ...)")
	minItems := flag.Int("min-items", envIntOr("HOMEWARD_SMOKE_MIN_ITEMS", 1), "minimum catalog size required for the smoke test to pass")
	timeout := flag.Duration("timeout", envDurationOr("HOMEWARD_SMOKE_TIMEOUT", 10*time.Minute), "maximum time to wait for the inventory scan")
	flag.Parse()

	cookie := strings.TrimSpace(os.Getenv("HOMEWARD_SMOKE_COOKIE"))
	if cookie == "" {
		return errors.New("HOMEWARD_SMOKE_COOKIE is not set")
	}
	base := strings.TrimRight(*serverURL, "/")
	client := &http.Client{Timeout: 90 * time.Second}

	if err := waitForHealth(base, 30*time.Second); err != nil {
		return err
	}

	status, body, err := request(client, http.MethodPost, base+"/api/connection", map[string]string{"site": *site, "cookies": cookie})
	if err != nil {
		return fmt.Errorf("connect request failed: %w", err)
	}
	if status != http.StatusOK {
		return apiError("connect", status, body)
	}
	// Never let the session linger in a temporary smoke server.
	defer func() {
		_, _, _ = request(client, http.MethodDelete, base+"/api/connection", nil)
	}()

	var connected smokeState
	if err := json.Unmarshal(body, &connected); err != nil {
		return fmt.Errorf("decode connect response: %w", err)
	}
	if !connected.Connection.Connected {
		return errors.New("Homeward reported the connection as not connected")
	}
	host := connected.Connection.Host
	if host == "" {
		host = "amazon." + *site
	}
	fmt.Printf("Connected to %s. Starting a count-only inventory scan.\n", host)

	status, body, err = request(client, http.MethodPost, base+"/api/scan", map[string]any{})
	if err != nil {
		return fmt.Errorf("scan request failed: %w", err)
	}
	if status != http.StatusOK {
		return apiError("scan", status, body)
	}

	deadline := time.Now().Add(*timeout)
	lastNote := ""
	for {
		state, err := fetchState(client, base)
		if err != nil {
			return err
		}
		if state.Catalog.Scan.Error != "" {
			return fmt.Errorf("inventory scan failed: %s", state.Catalog.Scan.Error)
		}
		if !state.Connection.Connected {
			return errors.New("connection was lost during the inventory scan")
		}
		if state.Catalog.Scan.Note != "" && state.Catalog.Scan.Note != lastNote {
			lastNote = state.Catalog.Scan.Note
			fmt.Printf("  %s (%d found so far)\n", lastNote, state.Catalog.Scan.Found)
		}
		if state.Catalog.Scanned && !state.Catalog.Scanning && !state.Catalog.Scan.Active {
			return evaluate(state, *minItems)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s waiting for the inventory scan (%d found so far)", *timeout, state.Catalog.Scan.Found)
		}
		time.Sleep(2 * time.Second)
	}
}

func evaluate(state smokeState, minItems int) error {
	c := state.Catalog
	if !c.Complete || len(c.Warnings) > 0 {
		return fmt.Errorf("inventory did not reconcile with Amazon: complete=%t, listed=%d, reported=%d, warnings=%v", c.Complete, c.Total, c.AmazonTotal, c.Warnings)
	}
	if c.Total != c.AmazonTotal {
		return fmt.Errorf("listed %d items but Amazon reported %d", c.Total, c.AmazonTotal)
	}
	if c.Total < minItems {
		return fmt.Errorf("listed %d items, fewer than the required minimum of %d; use a smoke account with media or lower HOMEWARD_SMOKE_MIN_ITEMS", c.Total, minItems)
	}
	fmt.Printf("Live smoke passed: %d items listed and matched Amazon's total, with no warnings.\n", c.Total)
	return nil
}

func waitForHealth(base string, timeout time.Duration) error {
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)
	for {
		resp, err := client.Get(base + "/api/health")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("Homeward at %s did not become healthy within %s", base, timeout)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func fetchState(client *http.Client, base string) (smokeState, error) {
	var state smokeState
	resp, err := client.Get(base + "/api/state")
	if err != nil {
		return state, fmt.Errorf("read state: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return state, fmt.Errorf("read state body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return state, apiError("state", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &state); err != nil {
		return state, fmt.Errorf("decode state: %w", err)
	}
	return state, nil
}

// request sends JSON and returns the status and response body. Bodies sent to
// /api/connection can contain cookies; callers never print the request body.
func request(client *http.Client, method, url string, payload any) (int, []byte, error) {
	var reader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, body, nil
}

func apiError(action string, status int, body []byte) error {
	var parsed struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &parsed) == nil && parsed.Error != "" {
		return fmt.Errorf("%s returned HTTP %d: %s", action, status, parsed.Error)
	}
	return fmt.Errorf("%s returned HTTP %d", action, status)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv(key))); err == nil {
		return n
	}
	return fallback
}

func envDurationOr(key string, fallback time.Duration) time.Duration {
	if d, err := time.ParseDuration(strings.TrimSpace(os.Getenv(key))); err == nil && d > 0 {
		return d
	}
	return fallback
}

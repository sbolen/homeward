package amazon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	photosFilter     = "type:(PHOTOS OR VIDEOS)"
	maxErrorBody     = 8 << 10
)

var (
	appIDPattern       = regexp.MustCompile(`"applicationId"\s*:\s*"([A-Za-z0-9+/=_-]+)"`)
	downloadURLPattern = regexp.MustCompile(`"downloadServiceEndpoint"\s*:\s*"([^"]+)"`)
)

// Options configures a Client. Zero values select Amazon's production hosts.
type Options struct {
	APIBase         string
	DownloadBase    string
	AppID           string
	OwnerID         string
	UserAgent       string
	RequestDelay    time.Duration
	MaxRetries      int
	WindowThreshold int
}

// Client is a small read-only client for the private endpoints used by the
// Amazon Photos web application. It can list media nodes and open original
// downloads. It never mutates the remote library.
type Client struct {
	site               Site
	cookies            map[string]string
	apiBase            string
	downloadBase       string
	downloadOverridden bool
	appID              string
	ownerID            string
	userAgent          string
	requestDelay       time.Duration
	maxRetries         int
	windowThreshold    int
	apiHTTP            *http.Client
	downloadHTTP       *http.Client
}

// NewClient constructs a read-only client. Call Resolve before listing or
// downloading so its app id, owner id, and regional download host are known.
func NewClient(site Site, cookies map[string]string, opts Options) *Client {
	apiBase := strings.TrimRight(opts.APIBase, "/")
	if apiBase == "" {
		apiBase = "https://www." + site.Host()
	}
	ua := opts.UserAgent
	if ua == "" {
		ua = defaultUserAgent
	}
	retries := opts.MaxRetries
	if retries <= 0 {
		retries = 5
	}
	delay := opts.RequestDelay
	if delay < 0 {
		delay = 0
	}
	threshold := opts.WindowThreshold
	if threshold <= 0 {
		threshold = windowThreshold
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = 15 * time.Second
	transport.ResponseHeaderTimeout = 60 * time.Second
	transport.IdleConnTimeout = 90 * time.Second
	transport.ExpectContinueTimeout = time.Second

	redirect := func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		stripSecretsForHost(req, site)
		return nil
	}

	c := &Client{
		site:            site,
		cookies:         cloneCookies(cookies),
		apiBase:         apiBase,
		appID:           opts.AppID,
		ownerID:         opts.OwnerID,
		userAgent:       ua,
		requestDelay:    delay,
		maxRetries:      retries,
		windowThreshold: threshold,
		apiHTTP: &http.Client{
			Transport:     transport,
			Timeout:       90 * time.Second,
			CheckRedirect: redirect,
		},
		downloadHTTP: &http.Client{
			Transport:     transport,
			CheckRedirect: redirect,
		},
	}
	if opts.DownloadBase != "" {
		c.downloadBase = strings.TrimRight(opts.DownloadBase, "/")
		c.downloadOverridden = true
	} else {
		c.downloadBase = "https://download-photos." + site.Host()
	}
	return c
}

func cloneCookies(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// stripSecretsForHost removes Amazon session credentials from a redirected
// request before it is sent anywhere outside the account's Amazon domain.
func stripSecretsForHost(req *http.Request, site Site) {
	host := strings.ToLower(req.URL.Hostname())
	base := strings.ToLower(site.Host())
	trusted := host == base || strings.HasSuffix(host, "."+base)
	if trusted {
		return
	}
	req.Header.Del("Cookie")
	req.Header.Del("x-amzn-sessionid")
	req.Header.Del("x-amz-clouddrive-appid")
	req.Header.Del("x-requested-with")
}

// Site returns the marketplace this client talks to.
func (c *Client) Site() Site { return c.site }

// OwnerID returns the account owner id resolved from the drive root node.
func (c *Client) OwnerID() string { return c.ownerID }

// AppID returns the Amazon Photos web application id.
func (c *Client) AppID() string { return c.appID }

// DownloadBase returns the regional download service base URL.
func (c *Client) DownloadBase() string { return c.downloadBase }

// Resolve fetches the web application id if needed, resolves the account's
// owner id, and discovers the regional download host where possible.
func (c *Client) Resolve(ctx context.Context) error {
	if c.appID == "" {
		id, err := c.fetchAppID(ctx)
		if err != nil {
			return err
		}
		c.appID = id
	}
	if c.ownerID == "" {
		owner, err := c.fetchOwnerID(ctx)
		if err != nil {
			return err
		}
		c.ownerID = owner
	}
	if err := c.discoverDownloadBase(ctx); err != nil {
		return err
	}
	return nil
}

func (c *Client) fetchAppID(ctx context.Context) (string, error) {
	bases := []string{c.apiBase}
	if c.site.Key != "com" && c.apiBase == "https://www."+c.site.Host() {
		bases = append(bases, "https://www.amazon.com")
	}
	var lastErr error
	for _, base := range bases {
		for attempt := 0; attempt < 3; attempt++ {
			if err := ctx.Err(); err != nil {
				return "", err
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/photos/share/x", nil)
			if err != nil {
				return "", err
			}
			req.Header.Set("User-Agent", c.userAgent)
			req.Header.Set("Accept", "text/html,application/xhtml+xml")
			resp, err := c.apiHTTP.Do(req)
			if err != nil {
				lastErr = fmt.Errorf("could not reach Amazon to read the Photos app id: %w", err)
				if err := c.wait(ctx, attempt, 0); err != nil {
					return "", err
				}
				continue
			}
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			resp.Body.Close()
			if readErr != nil {
				lastErr = fmt.Errorf("could not read Amazon's Photos page: %w", readErr)
				continue
			}
			if resp.StatusCode == http.StatusOK {
				if m := appIDPattern.FindSubmatch(body); len(m) == 2 {
					return string(m[1]), nil
				}
				lastErr = errors.New("Amazon's Photos page did not contain an application id")
				break
			}
			lastErr = fmt.Errorf("Amazon's Photos page returned HTTP %d while looking up the app id", resp.StatusCode)
			if !IsRetryableStatus(resp.StatusCode) {
				break
			}
			if err := c.wait(ctx, attempt, 0); err != nil {
				return "", err
			}
		}
	}
	if lastErr == nil {
		lastErr = errors.New("application id not found")
	}
	return "", fmt.Errorf("could not read the Amazon Photos app id (%v). Try again, or reconnect if the problem continues", lastErr)
}

func (c *Client) fetchOwnerID(ctx context.Context) (string, error) {
	q := url.Values{}
	q.Set("filters", "isRoot:true")
	q.Set("asset", "ALL")
	q.Set("tempLink", "false")
	q.Set("resourceVersion", "V2")
	q.Set("ContentType", "JSON")
	body, err := c.apiGet(ctx, "/drive/v1/nodes", q)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Data []struct {
			OwnerID string `json:"ownerId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("Amazon returned an unexpected drive root response: %w", err)
	}
	if len(parsed.Data) == 0 || strings.TrimSpace(parsed.Data[0].OwnerID) == "" {
		return "", errors.New("Amazon's drive root did not include an owner id")
	}
	return parsed.Data[0].OwnerID, nil
}

func (c *Client) discoverDownloadBase(ctx context.Context) error {
	if c.downloadOverridden {
		return nil
	}
	body, err := c.apiGet(ctx, "/photos/all", nil)
	if err != nil {
		if IsAuthError(err) || ctx.Err() != nil {
			return err
		}
		// Endpoint discovery is best-effort; the conventional host is a good default.
		return nil
	}
	m := downloadURLPattern.FindSubmatch(body)
	if len(m) != 2 {
		return nil
	}
	u, err := url.Parse(string(m[1]))
	if err != nil || u.Hostname() == "" {
		return nil
	}
	host := strings.ToLower(u.Hostname())
	base := strings.ToLower(c.site.Host())
	if u.Scheme != "https" || (host != "download-photos."+base && !strings.HasSuffix(host, "."+base)) {
		return nil
	}
	c.downloadBase = strings.TrimRight(u.Scheme+"://"+u.Host, "/")
	return nil
}

func (c *Client) setAPIHeaders(req *http.Request) {
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("x-amzn-sessionid", c.cookies["session-id"])
	req.Header.Set("x-amz-clouddrive-appid", c.appID)
	req.Header.Set("x-requested-with", "XMLHttpRequest")
	req.Header.Set("Cookie", CookieHeader(c.cookies))
}

// apiGet performs a GET with retries for throttling, transient server errors,
// and network failures. It returns the response body for any 2xx response.
func (c *Client) apiGet(ctx context.Context, path string, q url.Values) ([]byte, error) {
	fullURL := c.apiBase + path
	if len(q) > 0 {
		fullURL += "?" + q.Encode()
	}
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
		if err != nil {
			return nil, err
		}
		c.setAPIHeaders(req)
		resp, err := c.apiHTTP.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = err
			if waitErr := c.wait(ctx, attempt, 0); waitErr != nil {
				return nil, waitErr
			}
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if readErr != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = readErr
			if waitErr := c.wait(ctx, attempt, 0); waitErr != nil {
				return nil, waitErr
			}
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized {
			return nil, &AuthError{}
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if err := c.delay(ctx); err != nil {
				return nil, err
			}
			return body, nil
		}
		httpErr := &HTTPError{Status: resp.StatusCode, Body: truncateString(string(body), maxErrorBody), URL: redactURL(fullURL)}
		if !IsRetryableStatus(resp.StatusCode) || attempt == c.maxRetries {
			return nil, httpErr
		}
		lastErr = httpErr
		if err := c.wait(ctx, attempt, parseRetryAfter(resp.Header.Get("Retry-After"))); err != nil {
			return nil, err
		}
	}
	if lastErr == nil {
		lastErr = errors.New("request failed")
	}
	return nil, lastErr
}

func (c *Client) wait(ctx context.Context, attempt int, retryAfter time.Duration) error {
	delay := 500 * time.Millisecond * time.Duration(1<<min(attempt, 5))
	if delay > 20*time.Second {
		delay = 20 * time.Second
	}
	if retryAfter > 0 {
		delay = retryAfter
		if delay > 2*time.Minute {
			delay = 2 * time.Minute
		}
	}
	if delay > 0 {
		delay += time.Duration(rand.IntN(250)) * time.Millisecond
		t := time.NewTimer(delay)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
	return nil
}

func (c *Client) delay(ctx context.Context) error {
	if c.requestDelay <= 0 {
		return nil
	}
	t := time.NewTimer(c.requestDelay)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// redactURL drops query parameters so signed tokens never reach logs or UI.
func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	u.RawQuery = ""
	return u.String()
}

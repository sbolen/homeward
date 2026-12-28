package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"github.com/sbolen/homeward/internal/app"
	"github.com/sbolen/homeward/internal/fakeamazon"
)

func newCookieClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar, Timeout: 15 * time.Second}
}

func authDo(t *testing.T, client *http.Client, method, url string, body any, headers map[string]string) (int, http.Header, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Clone(), raw
}

func decodeAuthInfo(t *testing.T, raw []byte) app.AuthInfo {
	t.Helper()
	var info app.AuthInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		t.Fatalf("decode auth info: %v (%s)", err, raw)
	}
	return info
}

func sessionCookieFromHeader(t *testing.T, header http.Header) *http.Cookie {
	t.Helper()
	for _, line := range header.Values("Set-Cookie") {
		parts := strings.Split(line, ";")
		name, value, ok := strings.Cut(strings.TrimSpace(parts[0]), "=")
		if ok && name == "homeward_session" {
			return &http.Cookie{Name: name, Value: value}
		}
	}
	t.Fatalf("no homeward_session cookie in Set-Cookie: %v", header.Values("Set-Cookie"))
	return nil
}

func TestPasswordAuthSetupLoginLogoutAndProtection(t *testing.T) {
	env := newTestEnvWithConfig(t, fakeamazon.Options{Count: 4}, func(cfg *app.Config) {
		cfg.Auth = app.AuthConfig{
			Mode:               app.AuthModePassword,
			PasswordIterations: 1000,
			SessionTTL:         time.Minute,
		}
	})
	anon := &http.Client{Timeout: 15 * time.Second}

	status, _, raw := authDo(t, anon, http.MethodGet, env.api.URL+"/api/auth/state", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("auth state: %d %s", status, raw)
	}
	if info := decodeAuthInfo(t, raw); info.Mode != app.AuthModePassword || info.Authenticated || !info.SetupRequired {
		t.Fatalf("initial auth state: %+v", info)
	}

	for _, path := range []string{"/api/state", "/api/items", "/api/manifest?format=json", "/assets/index.js"} {
		status, _, raw = authDo(t, anon, http.MethodGet, env.api.URL+path, nil, nil)
		if status != http.StatusUnauthorized || strings.Contains(string(raw), "SUPERSECRET") {
			t.Fatalf("unauthenticated %s: status=%d body=%s", path, status, raw)
		}
	}

	status, header, page := authDo(t, anon, http.MethodGet, env.api.URL+"/", nil, map[string]string{"Accept": "text/html"})
	if status != http.StatusOK || !strings.Contains(string(page), "Set up Homeward") || !strings.Contains(string(page), "/auth.js") {
		t.Fatalf("setup page: status=%d type=%q body=%s", status, header.Get("Content-Type"), page)
	}
	if status, _, _ = authDo(t, anon, http.MethodGet, env.api.URL+"/", nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("non-HTML unauthenticated root status = %d, want 401", status)
	}

	client := newCookieClient(t)
	if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/setup", map[string]string{"password": "short"}, map[string]string{"Origin": env.api.URL}); status != http.StatusBadRequest {
		t.Fatalf("short setup password: %d %s", status, raw)
	}
	if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/setup", map[string]string{"password": "correct-horse-battery"}, map[string]string{"Origin": "https://evil.example"}); status != http.StatusForbidden {
		t.Fatalf("cross-origin setup: %d %s", status, raw)
	}
	if info := func() app.AuthInfo {
		_, _, b := authDo(t, anon, http.MethodGet, env.api.URL+"/api/auth/state", nil, nil)
		return decodeAuthInfo(t, b)
	}(); !info.SetupRequired {
		t.Fatalf("cross-origin setup should not configure auth: %+v", info)
	}

	status, header, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/setup", map[string]string{"password": "correct-horse-battery"}, map[string]string{"Origin": env.api.URL})
	if status != http.StatusOK {
		t.Fatalf("setup: %d %s", status, raw)
	}
	setCookie := strings.Join(header.Values("Set-Cookie"), "\n")
	if !strings.Contains(setCookie, "HttpOnly") || !strings.Contains(setCookie, "SameSite=Lax") || strings.Contains(setCookie, "Secure") {
		t.Fatalf("unexpected session cookie flags over HTTP: %s", setCookie)
	}
	firstCookie := sessionCookieFromHeader(t, header)
	if info := decodeAuthInfo(t, raw); !info.Authenticated || info.SetupRequired {
		t.Fatalf("auth state after setup: %+v", info)
	}
	if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/setup", map[string]string{"password": "another-password"}, nil); status != http.StatusConflict {
		t.Fatalf("second setup: %d %s", status, raw)
	}

	status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+"/api/state", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("authenticated state: %d %s", status, raw)
	}
	var state app.StateResponse
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatal(err)
	}
	if state.Auth.Mode != app.AuthModePassword || !state.Auth.Authenticated {
		t.Fatalf("state auth info: %+v", state.Auth)
	}
	if status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+"/api/items", nil, nil); status != http.StatusOK {
		t.Fatalf("authenticated items: %d %s", status, raw)
	}
	if status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+"/api/manifest?format=json", nil, nil); status != http.StatusConflict {
		t.Fatalf("authenticated manifest before scan should reach handler (409): %d %s", status, raw)
	}

	hash, err := env.st.GetSetting(context.Background(), "auth_password_hash")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "pbkdf2-sha256$1000$") || strings.Contains(hash, "correct-horse-battery") {
		t.Fatalf("stored password hash is not safe: %q", hash)
	}

	// CSRF protection applies with a valid session cookie.
	if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/settings", map[string]int{"concurrency": 4}, map[string]string{"Origin": "https://evil.example"}); status != http.StatusForbidden {
		t.Fatalf("cross-origin authenticated mutation: %d %s", status, raw)
	}
	if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/settings", map[string]int{"concurrency": 4}, map[string]string{"Origin": env.api.URL, "Sec-Fetch-Site": "same-origin"}); status != http.StatusOK {
		t.Fatalf("same-origin authenticated mutation: %d %s", status, raw)
	}
	if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/logout", nil, map[string]string{"Origin": "https://evil.example"}); status != http.StatusForbidden {
		t.Fatalf("cross-origin logout: %d %s", status, raw)
	}
	if status, _, _ = authDo(t, client, http.MethodGet, env.api.URL+"/api/state", nil, nil); status != http.StatusOK {
		t.Fatalf("session should survive rejected cross-origin logout: %d", status)
	}

	status, header, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/logout", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("logout: %d %s", status, raw)
	}
	if info := decodeAuthInfo(t, raw); info.Authenticated {
		t.Fatalf("auth state after logout: %+v", info)
	}
	if !strings.Contains(strings.Join(header.Values("Set-Cookie"), "\n"), "Max-Age=0") {
		t.Fatalf("logout should expire cookie: %v", header.Values("Set-Cookie"))
	}
	if status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+"/api/state", nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("state after logout: %d %s", status, raw)
	}

	// Replaying the logged-out cookie must fail server-side too.
	replay := &http.Client{Timeout: 15 * time.Second}
	status, _, raw = authDo(t, replay, http.MethodGet, env.api.URL+"/api/state", nil, map[string]string{"Cookie": firstCookie.Name + "=" + firstCookie.Value})
	if status != http.StatusUnauthorized {
		t.Fatalf("replayed cookie after logout: %d %s", status, raw)
	}

	// After logout, the page is a login page again and wrong/right passwords work.
	status, _, page = authDo(t, anon, http.MethodGet, env.api.URL+"/", nil, map[string]string{"Accept": "text/html"})
	if status != http.StatusOK || !strings.Contains(string(page), "Sign in to Homeward.") || strings.Contains(string(page), `id="password-confirm"`) {
		t.Fatalf("login page: status=%d body=%s", status, page)
	}
	if status, _, raw = authDo(t, anon, http.MethodPost, env.api.URL+"/api/auth/login", map[string]string{"password": "wrong-password"}, nil); status != http.StatusUnauthorized {
		t.Fatalf("wrong login: %d %s", status, raw)
	}
	client2 := newCookieClient(t)
	status, header, raw = authDo(t, client2, http.MethodPost, env.api.URL+"/api/auth/login", map[string]string{"password": "correct-horse-battery"}, nil)
	if status != http.StatusOK || !strings.Contains(strings.Join(header.Values("Set-Cookie"), "\n"), "HttpOnly") {
		t.Fatalf("login: %d %s", status, raw)
	}
	if status, _, raw = authDo(t, client2, http.MethodGet, env.api.URL+"/api/state", nil, nil); status != http.StatusOK {
		t.Fatalf("state after login: %d %s", status, raw)
	}
}

func TestPasswordAuthSessionExpiry(t *testing.T) {
	env := newTestEnvWithConfig(t, fakeamazon.Options{Count: 2}, func(cfg *app.Config) {
		cfg.Auth = app.AuthConfig{
			Mode:               app.AuthModePassword,
			Password:           "correct-horse-battery",
			PasswordIterations: 1000,
			SessionTTL:         120 * time.Millisecond,
		}
	})
	client := newCookieClient(t)
	status, _, raw := authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/login", map[string]string{"password": "correct-horse-battery"}, nil)
	if status != http.StatusOK {
		t.Fatalf("login: %d %s", status, raw)
	}
	if status, _, _ = authDo(t, client, http.MethodGet, env.api.URL+"/api/state", nil, nil); status != http.StatusOK {
		t.Fatalf("state before expiry = %d", status)
	}
	time.Sleep(300 * time.Millisecond)
	if status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+"/api/state", nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("state after expiry: %d %s", status, raw)
	}
	status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+"/api/auth/state", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("auth state after expiry: %d %s", status, raw)
	}
	if info := decodeAuthInfo(t, raw); info.Authenticated || info.SetupRequired {
		t.Fatalf("auth state after expiry: %+v", info)
	}
}

func TestPasswordAuthLoginThrottling(t *testing.T) {
	env := newTestEnvWithConfig(t, fakeamazon.Options{Count: 2}, func(cfg *app.Config) {
		cfg.Auth = app.AuthConfig{
			Mode:               app.AuthModePassword,
			Password:           "correct-horse-battery",
			PasswordIterations: 1000,
		}
	})
	client := &http.Client{Timeout: 15 * time.Second}
	status, _, raw := authDo(t, client, http.MethodGet, env.api.URL+"/api/auth/state", nil, nil)
	if status != http.StatusOK || decodeAuthInfo(t, raw).SetupRequired {
		t.Fatalf("configured password should not require setup: %d %s", status, raw)
	}

	wrong := map[string]string{"password": "not-the-password"}
	right := map[string]string{"password": "correct-horse-battery"}

	for i := 0; i < 4; i++ {
		if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/login", wrong, nil); status != http.StatusUnauthorized {
			t.Fatalf("wrong login %d: %d %s", i+1, status, raw)
		}
	}
	// A successful login clears the failure counter.
	if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/login", right, nil); status != http.StatusOK {
		t.Fatalf("successful login should reset throttle: %d %s", status, raw)
	}
	for i := 0; i < 4; i++ {
		if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/login", wrong, nil); status != http.StatusUnauthorized {
			t.Fatalf("post-reset wrong login %d: %d %s", i+1, status, raw)
		}
	}
	status, header, raw := authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/login", wrong, nil)
	if status != http.StatusTooManyRequests || header.Get("Retry-After") == "" {
		t.Fatalf("fifth wrong login should throttle: %d retry=%q body=%s", status, header.Get("Retry-After"), raw)
	}
	if status, _, raw = authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/login", right, nil); status != http.StatusTooManyRequests {
		t.Fatalf("correct password should remain throttled: %d %s", status, raw)
	}
}

func TestPasswordAuthLoginPageDoesNotLeakPassword(t *testing.T) {
	env := newTestEnvWithConfig(t, fakeamazon.Options{Count: 2}, func(cfg *app.Config) {
		cfg.Auth = app.AuthConfig{
			Mode:               app.AuthModePassword,
			Password:           "correct-horse-battery",
			PasswordIterations: 1000,
		}
	})
	anon := &http.Client{Timeout: 15 * time.Second}
	status, _, page := authDo(t, anon, http.MethodGet, env.api.URL+"/", nil, map[string]string{"Accept": "text/html"})
	if status != http.StatusOK || !strings.Contains(string(page), "Sign in to Homeward.") || strings.Contains(string(page), `id="password-confirm"`) {
		t.Fatalf("login page: %d %s", status, page)
	}
	if strings.Contains(string(page), "correct-horse-battery") {
		t.Fatal("login page leaked configured password")
	}
}

func TestProxyAuthTrustsOnlyConfiguredProxies(t *testing.T) {
	env := newTestEnvWithConfig(t, fakeamazon.Options{Count: 2}, func(cfg *app.Config) {
		cfg.Auth = app.AuthConfig{
			Mode:            app.AuthModeProxy,
			TrustedProxies:  "10.0.0.0/8",
			ProxyUserHeader: "X-Forwarded-User",
		}
	})
	client := &http.Client{Timeout: 15 * time.Second}
	status, _, raw := authDo(t, client, http.MethodGet, env.api.URL+"/api/auth/state", nil, nil)
	if status != http.StatusOK || decodeAuthInfo(t, raw).Authenticated {
		t.Fatalf("unauthenticated proxy state: %d %s", status, raw)
	}
	for _, path := range []string{"/api/state", "/api/items", "/assets/index.js"} {
		if status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+path, nil, map[string]string{"X-Forwarded-User": "sbolen"}); status != http.StatusUnauthorized {
			t.Fatalf("untrusted proxy request to %s: %d %s", path, status, raw)
		}
	}
	status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+"/", nil, map[string]string{"Accept": "text/html"})
	if status != http.StatusUnauthorized || !strings.Contains(string(raw), "Authentication required") {
		t.Fatalf("proxy login page: %d %s", status, raw)
	}

	trusted := newTestEnvWithConfig(t, fakeamazon.Options{Count: 2}, func(cfg *app.Config) {
		cfg.Auth = app.AuthConfig{
			Mode:            app.AuthModeProxy,
			TrustedProxies:  "127.0.0.1/32",
			ProxyUserHeader: "X-Forwarded-User",
		}
	})
	if status, _, raw = authDo(t, client, http.MethodGet, trusted.api.URL+"/api/state", nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("trusted proxy without header: %d %s", status, raw)
	}
	header := map[string]string{"X-Forwarded-User": "sbolen", "X-Forwarded-Proto": "https"}
	status, _, raw = authDo(t, client, http.MethodGet, trusted.api.URL+"/api/state", nil, header)
	if status != http.StatusOK {
		t.Fatalf("trusted proxy with header: %d %s", status, raw)
	}
	var state app.StateResponse
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatal(err)
	}
	if state.Auth.Mode != app.AuthModeProxy || !state.Auth.Authenticated {
		t.Fatalf("proxy state auth: %+v", state.Auth)
	}
	if status, _, raw = authDo(t, client, http.MethodGet, trusted.api.URL+"/api/items", nil, header); status != http.StatusOK {
		t.Fatalf("trusted proxy items: %d %s", status, raw)
	}
	status, _, raw = authDo(t, client, http.MethodGet, trusted.api.URL+"/api/auth/state", nil, header)
	if status != http.StatusOK || !decodeAuthInfo(t, raw).Authenticated {
		t.Fatalf("trusted proxy auth state: %d %s", status, raw)
	}
}

func TestPasswordAuthSecureCookieBehindTrustedProxy(t *testing.T) {
	env := newTestEnvWithConfig(t, fakeamazon.Options{Count: 2}, func(cfg *app.Config) {
		cfg.Auth = app.AuthConfig{
			Mode:               app.AuthModePassword,
			Password:           "correct-horse-battery",
			PasswordIterations: 1000,
			TrustedProxies:     "127.0.0.1/32",
		}
	})
	client := &http.Client{Timeout: 15 * time.Second}
	status, header, raw := authDo(t, client, http.MethodPost, env.api.URL+"/api/auth/login", map[string]string{"password": "correct-horse-battery"}, map[string]string{"X-Forwarded-Proto": "https"})
	if status != http.StatusOK {
		t.Fatalf("login behind proxy: %d %s", status, raw)
	}
	if setCookie := strings.Join(header.Values("Set-Cookie"), "\n"); !strings.Contains(setCookie, "Secure") {
		t.Fatalf("HTTPS proxy cookie should be Secure: %s", setCookie)
	}
}

func TestAuthDisabledOnLoopbackByDefault(t *testing.T) {
	env := newTestEnv(t, fakeamazon.Options{Count: 2})
	client := &http.Client{Timeout: 15 * time.Second}
	status, _, raw := authDo(t, client, http.MethodGet, env.api.URL+"/api/auth/state", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("auth state: %d %s", status, raw)
	}
	if info := decodeAuthInfo(t, raw); info.Mode != app.AuthModeNone || !info.Authenticated || info.SetupRequired {
		t.Fatalf("default loopback auth state: %+v", info)
	}
	if status, _, raw = authDo(t, client, http.MethodGet, env.api.URL+"/api/state", nil, nil); status != http.StatusOK {
		t.Fatalf("default loopback state: %d %s", status, raw)
	}
}

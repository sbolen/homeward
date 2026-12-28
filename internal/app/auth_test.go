package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type memorySettings map[string]string

func (m memorySettings) GetSetting(_ context.Context, key string) (string, error) {
	return m[key], nil
}

func (m memorySettings) SetSetting(_ context.Context, key, value string) error {
	m[key] = value
	return nil
}

func TestPasswordHashAndStoredSecret(t *testing.T) {
	hash, err := encodePasswordHash("correct-horse-battery", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(hash, "correct-horse-battery") {
		t.Fatal("hash contains plaintext password")
	}
	if !verifyPassword("correct-horse-battery", hash) {
		t.Fatal("correct password did not verify")
	}
	if verifyPassword("wrong-password", hash) {
		t.Fatal("wrong password verified")
	}
	if _, err := parsePasswordHash("not-a-hash"); err == nil {
		t.Fatal("invalid hash parsed")
	}
}

func TestPasswordEnvConfigurePersistAndRotate(t *testing.T) {
	settings := memorySettings{}
	cfg := AuthConfig{Mode: AuthModePassword, Password: "first-password", PasswordIterations: 1000}
	first, err := newAuthManager(cfg, settings)
	if err != nil {
		t.Fatal(err)
	}
	if first.setupRequiredNow() {
		t.Fatal("env password should skip setup")
	}
	if setup, ok := first.checkPassword("first-password"); setup || !ok {
		t.Fatalf("initial password rejected: setup=%v ok=%v", setup, ok)
	}
	if !verifyPassword("first-password", settings[authPasswordKey]) {
		t.Fatal("initial password was not hashed into settings")
	}

	// Restarting without the env password keeps the stored hash.
	persisted, err := newAuthManager(AuthConfig{Mode: AuthModePassword, PasswordIterations: 1000}, settings)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.setupRequiredNow() {
		t.Fatal("stored password should skip setup")
	}
	if _, ok := persisted.checkPassword("first-password"); !ok {
		t.Fatal("persisted password rejected")
	}

	// Setting a new env password rotates the stored hash.
	rotated, err := newAuthManager(AuthConfig{Mode: AuthModePassword, Password: "second-password", PasswordIterations: 1000}, settings)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rotated.checkPassword("first-password"); ok {
		t.Fatal("old password still works after rotation")
	}
	if _, ok := rotated.checkPassword("second-password"); !ok {
		t.Fatal("new password rejected after rotation")
	}
}

func TestPasswordSetupRequiredAndRejectsShortPassword(t *testing.T) {
	settings := memorySettings{}
	m, err := newAuthManager(AuthConfig{Mode: AuthModePassword, PasswordIterations: 1000}, settings)
	if err != nil {
		t.Fatal(err)
	}
	if !m.setupRequiredNow() {
		t.Fatal("missing password should require setup")
	}
	if err := m.setupPassword("short"); err == nil {
		t.Fatal("short setup password accepted")
	}
	if err := m.setupPassword("long-enough-password"); err != nil {
		t.Fatalf("setup password: %v", err)
	}
	if m.setupRequiredNow() {
		t.Fatal("setup still required after setup")
	}
	if err := m.setupPassword("another-long-password"); err == nil {
		t.Fatal("second setup accepted")
	}
	if _, ok := m.checkPassword("long-enough-password"); !ok {
		t.Fatal("configured setup password rejected")
	}
}

func TestAuthConfigValidation(t *testing.T) {
	if _, err := newAuthManager(AuthConfig{Mode: "bogus"}, memorySettings{}); err == nil {
		t.Fatal("unknown auth mode accepted")
	}
	if _, err := newAuthManager(AuthConfig{Mode: AuthModeProxy}, memorySettings{}); err == nil {
		t.Fatal("proxy mode without trusted proxies accepted")
	}
	if _, err := newAuthManager(AuthConfig{Mode: AuthModeProxy, TrustedProxies: "not-an-ip"}, memorySettings{}); err == nil {
		t.Fatal("invalid trusted proxy accepted")
	}
	if _, err := newAuthManager(AuthConfig{Mode: AuthModeProxy, TrustedProxies: "0.0.0.0/0"}, memorySettings{}); err == nil {
		t.Fatal("too-broad trusted proxy range accepted")
	}
	if _, err := newAuthManager(AuthConfig{Mode: AuthModePassword, Password: "short", PasswordIterations: 1000}, memorySettings{}); err == nil {
		t.Fatal("short env password accepted")
	}
}

func TestForwardedHeadersRequireTrustedProxy(t *testing.T) {
	m, err := newAuthManager(AuthConfig{
		Mode:               AuthModePassword,
		Password:           "correct-horse-battery",
		PasswordIterations: 1000,
		TrustedProxies:     "10.0.0.0/8",
	}, memorySettings{})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "http://example.test/api/auth/login", nil)
	req.RemoteAddr = "203.0.113.5:1234"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-For", "198.51.100.7")
	if m.isHTTPS(req) {
		t.Fatal("untrusted X-Forwarded-Proto was honored")
	}
	if got := m.clientKey(req); got != "203.0.113.5" {
		t.Fatalf("untrusted client key = %q, want remote address", got)
	}
	req.RemoteAddr = "10.1.2.3:1234"
	if !m.isHTTPS(req) {
		t.Fatal("trusted X-Forwarded-Proto was ignored")
	}
	if got := m.clientKey(req); got != "198.51.100.7" {
		t.Fatalf("trusted client key = %q, want forwarded client", got)
	}
}

func TestLoginLimiterResetsAfterWindow(t *testing.T) {
	m, err := newAuthManager(AuthConfig{Mode: AuthModePassword, Password: "correct-horse-battery", PasswordIterations: 1000}, memorySettings{})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_000, 0)
	m.now = func() time.Time { return now }
	for i := 0; i < authLoginMaxFailures; i++ {
		_, blocked := m.recordLoginFailure("127.0.0.1")
		if i < authLoginMaxFailures-1 && blocked {
			t.Fatalf("blocked too early at attempt %d", i+1)
		}
		if i == authLoginMaxFailures-1 && !blocked {
			t.Fatal("did not block at threshold")
		}
	}
	if _, blocked := m.loginBlocked("127.0.0.1"); !blocked {
		t.Fatal("limiter did not report blocked")
	}
	now = now.Add(authLoginWindow + time.Second)
	if _, blocked := m.loginBlocked("127.0.0.1"); blocked {
		t.Fatal("limiter remained blocked after window")
	}
}

func TestPublicAuthAssetsAndFonts(t *testing.T) {
	a := &App{}
	paths := []string{
		"/auth.css",
		"/auth.js",
		"/favicon.svg",
		"/auth-fonts/manrope-latin-wght-normal.woff2",
		"/auth-fonts/instrument-serif-latin-400-normal.woff2",
	}
	for _, path := range paths {
		if !a.isPublicAuthRequest(httptest.NewRequest(http.MethodGet, path, nil)) {
			t.Errorf("GET %s should be public", path)
		}
		if !a.isPublicAuthRequest(httptest.NewRequest(http.MethodHead, path, nil)) {
			t.Errorf("HEAD %s should be public", path)
		}
		if a.isPublicAuthRequest(httptest.NewRequest(http.MethodPost, path, nil)) {
			t.Errorf("POST %s should not be public", path)
		}
	}
	if a.isPublicAuthRequest(httptest.NewRequest(http.MethodGet, "/assets/index.js", nil)) {
		t.Error("application assets should require authentication")
	}
}

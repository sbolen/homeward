package app

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	AuthModeNone      = "none"
	AuthModePassword  = "password"
	AuthModeProxy     = "proxy"
	authSessionCookie = "homeward_session"
	authPasswordKey   = "auth_password_hash"

	authPasswordMinLength       = 10
	authDefaultPBKDF2Iterations = 600_000
	authDefaultSessionTTL       = 7 * 24 * time.Hour
	authDefaultProxyHeader      = "X-Forwarded-User"
	authLoginMaxFailures        = 5
	authLoginWindow             = 15 * time.Minute
)

// AuthConfig controls browser access to the web interface. Password mode uses
// a single password whose hash is stored in the database. Proxy mode trusts an
// identity header only when the request comes from a configured proxy address.
type AuthConfig struct {
	Mode               string
	Password           string
	SessionTTL         time.Duration
	TrustedProxies     string
	ProxyUserHeader    string
	PasswordIterations int
}

// AuthInfo is the non-secret authentication state exposed to the browser.
type AuthInfo struct {
	Mode          string `json:"mode"`
	Authenticated bool   `json:"authenticated"`
	SetupRequired bool   `json:"setupRequired"`
}

type authManager struct {
	mode        string
	store       storeSettingReader
	ttl         time.Duration
	iterations  int
	trusted     []netip.Prefix
	proxyHeader string

	hashMu        sync.RWMutex
	passwordHash  string
	setupRequired bool

	sessionsMu sync.Mutex
	sessions   map[[32]byte]time.Time

	limiterMu sync.Mutex
	failures  map[string]*loginAttempts

	now func() time.Time
}

// storeSettingReader is the small part of store.Store auth needs. Keeping the
// interface narrow makes the auth manager easy to test without a database.
type storeSettingReader interface {
	GetSetting(ctx context.Context, key string) (string, error)
	SetSetting(ctx context.Context, key, value string) error
}

type loginAttempts struct {
	failures     int
	first        time.Time
	blockedUntil time.Time
}

type passwordDigest struct {
	iterations int
	salt       []byte
	key        []byte
}

func newAuthManager(cfg AuthConfig, st storeSettingReader) (*authManager, error) {
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" {
		mode = AuthModeNone
	}
	switch mode {
	case AuthModeNone, AuthModePassword, AuthModeProxy:
	default:
		return nil, fmt.Errorf("unsupported HOMEWARD_AUTH_MODE %q; use none, password, or proxy", cfg.Mode)
	}

	header := strings.TrimSpace(cfg.ProxyUserHeader)
	if header == "" {
		header = authDefaultProxyHeader
	}
	if !validHeaderName(header) {
		return nil, fmt.Errorf("invalid HOMEWARD_PROXY_USER_HEADER %q", cfg.ProxyUserHeader)
	}

	trusted, err := parseTrustedProxies(cfg.TrustedProxies)
	if err != nil {
		return nil, err
	}
	if mode == AuthModeProxy && len(trusted) == 0 {
		return nil, errors.New("proxy authentication requires HOMEWARD_TRUSTED_PROXIES")
	}

	ttl := cfg.SessionTTL
	if ttl <= 0 {
		ttl = authDefaultSessionTTL
	}
	iterations := cfg.PasswordIterations
	if iterations <= 0 {
		iterations = authDefaultPBKDF2Iterations
	}
	m := &authManager{
		mode:        mode,
		store:       st,
		ttl:         ttl,
		iterations:  iterations,
		trusted:     trusted,
		proxyHeader: http.CanonicalHeaderKey(header),
		sessions:    make(map[[32]byte]time.Time),
		failures:    make(map[string]*loginAttempts),
		now:         time.Now,
	}
	if mode == AuthModePassword {
		if err := m.configurePassword(cfg.Password); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func parseTrustedProxies(raw string) ([]netip.Prefix, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var out []netip.Prefix
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		var prefix netip.Prefix
		if p, err := netip.ParsePrefix(item); err == nil {
			prefix = p.Masked()
		} else if a, err := netip.ParseAddr(item); err == nil {
			a = a.Unmap()
			prefix = netip.PrefixFrom(a, a.BitLen())
		} else {
			return nil, fmt.Errorf("invalid trusted proxy %q; use an IP address or CIDR", item)
		}
		if prefix.Bits() == 0 {
			return nil, fmt.Errorf("trusted proxy range %q is too broad; list the proxy addresses explicitly", item)
		}
		out = append(out, prefix)
	}
	return out, nil
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			continue
		}
		if !strings.ContainsRune("!#$%&'*+-.^_`|~", r) {
			return false
		}
	}
	return true
}

func (m *authManager) configurePassword(initial string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	stored, err := m.store.GetSetting(ctx, authPasswordKey)
	if err != nil {
		return fmt.Errorf("read auth settings: %w", err)
	}
	if initial != "" {
		if len([]rune(initial)) < authPasswordMinLength {
			return fmt.Errorf("HOMEWARD_AUTH_PASSWORD must be at least %d characters", authPasswordMinLength)
		}
		if stored == "" || !verifyPassword(initial, stored) {
			hash, err := encodePasswordHash(initial, m.iterations)
			if err != nil {
				return err
			}
			if err := m.store.SetSetting(ctx, authPasswordKey, hash); err != nil {
				return fmt.Errorf("save auth password: %w", err)
			}
			stored = hash
		}
	}
	if stored == "" {
		m.passwordHash = ""
		m.setupRequired = true
		return nil
	}
	if _, err := parsePasswordHash(stored); err != nil {
		return errors.New("stored auth password hash is invalid; set HOMEWARD_AUTH_PASSWORD to reset it")
	}
	m.passwordHash = stored
	m.setupRequired = false
	return nil
}

func encodePasswordHash(password string, iterations int) (string, error) {
	if iterations <= 0 {
		return "", errors.New("invalid password hash iterations")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return "", fmt.Errorf("derive password hash: %w", err)
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iterations, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func parsePasswordHash(encoded string) (passwordDigest, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return passwordDigest{}, errors.New("unsupported password hash format")
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 1 || iterations > 10_000_000 {
		return passwordDigest{}, errors.New("invalid password hash iterations")
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || len(salt) < 8 {
		return passwordDigest{}, errors.New("invalid password hash salt")
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(key) != 32 {
		return passwordDigest{}, errors.New("invalid password hash key")
	}
	return passwordDigest{iterations: iterations, salt: salt, key: key}, nil
}

func verifyPassword(password, encoded string) bool {
	digest, err := parsePasswordHash(encoded)
	if err != nil {
		return false
	}
	derived, err := pbkdf2.Key(sha256.New, password, digest.salt, digest.iterations, len(digest.key))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(derived, digest.key) == 1
}

func (m *authManager) enabled() bool {
	return m.mode != AuthModeNone
}

func (m *authManager) info(r *http.Request) AuthInfo {
	info := AuthInfo{Mode: m.mode}
	switch m.mode {
	case AuthModeNone:
		info.Authenticated = true
	case AuthModePassword:
		info.Authenticated = m.hasValidSession(r)
		m.hashMu.RLock()
		info.SetupRequired = m.setupRequired
		m.hashMu.RUnlock()
	case AuthModeProxy:
		_, info.Authenticated = m.proxyUser(r)
	}
	return info
}

func (m *authManager) stateInfo() AuthInfo {
	return AuthInfo{Mode: m.mode, Authenticated: true}
}

func (m *authManager) authenticated(r *http.Request) bool {
	switch m.mode {
	case AuthModeNone:
		return true
	case AuthModePassword:
		return m.hasValidSession(r)
	case AuthModeProxy:
		_, ok := m.proxyUser(r)
		return ok
	default:
		return false
	}
}

func (m *authManager) setupRequiredNow() bool {
	m.hashMu.RLock()
	defer m.hashMu.RUnlock()
	return m.mode == AuthModePassword && m.setupRequired
}

func (m *authManager) setupPassword(password string) error {
	if len([]rune(password)) < authPasswordMinLength {
		return errBadRequest("Use at least %d characters for the password.", authPasswordMinLength)
	}
	m.hashMu.Lock()
	defer m.hashMu.Unlock()
	if !m.setupRequired {
		return errConflict("Authentication is already set up. Sign in instead.")
	}
	hash, err := encodePasswordHash(password, m.iterations)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := m.store.SetSetting(ctx, authPasswordKey, hash); err != nil {
		return fmt.Errorf("save auth password: %w", err)
	}
	m.passwordHash = hash
	m.setupRequired = false
	return nil
}

func (m *authManager) checkPassword(password string) (setupRequired, ok bool) {
	m.hashMu.RLock()
	defer m.hashMu.RUnlock()
	if m.setupRequired {
		return true, false
	}
	return false, verifyPassword(password, m.passwordHash)
}

func (m *authManager) startSession(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(authSessionCookie); err == nil {
		m.deleteSessionToken(c.Value)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Errorf("generate session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	key := sha256.Sum256([]byte(token))
	expires := m.now().Add(m.ttl)
	m.sessionsMu.Lock()
	for existing, exp := range m.sessions {
		if !m.now().Before(exp) {
			delete(m.sessions, existing)
		}
	}
	m.sessions[key] = expires
	m.sessionsMu.Unlock()
	cookie := &http.Cookie{
		Name:     authSessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   m.isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	}
	if maxAge := int(m.ttl / time.Second); maxAge > 0 {
		cookie.Expires = expires
		cookie.MaxAge = maxAge
	} else {
		// Keep sub-second test TTLs manageable for cookie jars; the server-side
		// session table still enforces the exact expiry.
		cookie.MaxAge = 1
	}
	http.SetCookie(w, cookie)
	return nil
}

func (m *authManager) hasValidSession(r *http.Request) bool {
	c, err := r.Cookie(authSessionCookie)
	if err != nil || c.Value == "" {
		return false
	}
	key := sha256.Sum256([]byte(c.Value))
	now := m.now()
	m.sessionsMu.Lock()
	defer m.sessionsMu.Unlock()
	expires, ok := m.sessions[key]
	if !ok {
		return false
	}
	if !now.Before(expires) {
		delete(m.sessions, key)
		return false
	}
	return true
}

func (m *authManager) deleteSessionToken(token string) {
	if token == "" {
		return
	}
	key := sha256.Sum256([]byte(token))
	m.sessionsMu.Lock()
	delete(m.sessions, key)
	m.sessionsMu.Unlock()
}

func (m *authManager) endSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(authSessionCookie); err == nil {
		m.deleteSessionToken(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     authSessionCookie,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   m.isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (m *authManager) loginBlocked(key string) (time.Duration, bool) {
	now := m.now()
	m.limiterMu.Lock()
	defer m.limiterMu.Unlock()
	rec := m.failures[key]
	if rec == nil {
		return 0, false
	}
	if now.After(rec.blockedUntil) && now.Sub(rec.first) >= authLoginWindow {
		delete(m.failures, key)
		return 0, false
	}
	if now.Before(rec.blockedUntil) {
		return rec.blockedUntil.Sub(now), true
	}
	return 0, false
}

// recordLoginFailure records a failed attempt and reports whether this attempt
// triggered a lockout.
func (m *authManager) recordLoginFailure(key string) (retry time.Duration, blocked bool) {
	now := m.now()
	m.limiterMu.Lock()
	defer m.limiterMu.Unlock()
	rec := m.failures[key]
	if rec == nil || now.Sub(rec.first) >= authLoginWindow {
		rec = &loginAttempts{first: now}
		m.failures[key] = rec
	}
	if now.Before(rec.blockedUntil) {
		return rec.blockedUntil.Sub(now), true
	}
	rec.failures++
	if rec.failures >= authLoginMaxFailures {
		rec.blockedUntil = now.Add(authLoginWindow)
		return authLoginWindow, true
	}
	return 0, false
}

func (m *authManager) resetLoginFailures(key string) {
	m.limiterMu.Lock()
	delete(m.failures, key)
	m.limiterMu.Unlock()
}

func (m *authManager) remoteIP(r *http.Request) (netip.Addr, bool) {
	host := r.RemoteAddr
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return ip.Unmap(), true
}

func (m *authManager) isTrustedIP(ip netip.Addr) bool {
	for _, prefix := range m.trusted {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}

func (m *authManager) clientKey(r *http.Request) string {
	if ip, ok := m.remoteIP(r); ok {
		if m.isTrustedIP(ip) {
			if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
				first := strings.TrimSpace(strings.Split(forwarded, ",")[0])
				if parsed, err := netip.ParseAddr(first); err == nil {
					return parsed.Unmap().String()
				}
			}
		}
		return ip.String()
	}
	return r.RemoteAddr
}

func (m *authManager) isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if ip, ok := m.remoteIP(r); ok && m.isTrustedIP(ip) {
		proto := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0])
		return strings.EqualFold(proto, "https")
	}
	return false
}

func (m *authManager) proxyUser(r *http.Request) (string, bool) {
	ip, ok := m.remoteIP(r)
	if !ok || !m.isTrustedIP(ip) {
		return "", false
	}
	value := strings.TrimSpace(r.Header.Get(m.proxyHeader))
	if i := strings.IndexByte(value, ','); i >= 0 {
		value = strings.TrimSpace(value[:i])
	}
	if value == "" || len(value) > 256 || strings.ContainsAny(value, "\r\n") {
		return "", false
	}
	return value, true
}

func (a *App) handleAuthState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.auth.info(r))
}

func (a *App) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	if a.auth.mode != AuthModePassword {
		a.writeAppError(w, errBadRequest("Password sign-in is not enabled."))
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		a.writeAppError(w, err)
		return
	}
	key := a.auth.clientKey(r)
	if retry, blocked := a.auth.loginBlocked(key); blocked {
		writeLoginBlocked(w, retry)
		return
	}
	setupRequired, ok := a.auth.checkPassword(req.Password)
	if setupRequired {
		a.writeAppError(w, errConflict("Set up a password before signing in."))
		return
	}
	if !ok {
		if retry, blocked := a.auth.recordLoginFailure(key); blocked {
			writeLoginBlocked(w, retry)
			return
		}
		writeError(w, http.StatusUnauthorized, "Incorrect password.")
		return
	}
	a.auth.resetLoginFailures(key)
	if err := a.auth.startSession(w, r); err != nil {
		a.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, AuthInfo{Mode: a.auth.mode, Authenticated: true})
}

func writeLoginBlocked(w http.ResponseWriter, retry time.Duration) {
	seconds := int((retry + time.Second - 1) / time.Second)
	if seconds < 1 {
		seconds = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	writeError(w, http.StatusTooManyRequests, fmt.Sprintf("Too many sign-in attempts. Try again in %d seconds.", seconds))
}

func (a *App) handleAuthSetup(w http.ResponseWriter, r *http.Request) {
	if a.auth.mode != AuthModePassword {
		a.writeAppError(w, errBadRequest("Password setup is not enabled."))
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		a.writeAppError(w, err)
		return
	}
	if err := a.auth.setupPassword(req.Password); err != nil {
		a.writeAppError(w, err)
		return
	}
	if err := a.auth.startSession(w, r); err != nil {
		a.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, AuthInfo{Mode: a.auth.mode, Authenticated: true})
}

func (a *App) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	a.auth.endSession(w, r)
	writeJSON(w, http.StatusOK, a.auth.info(r))
}

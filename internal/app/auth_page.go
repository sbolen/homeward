package app

import (
	"io"
	"net/http"
	"strings"
)

func (a *App) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.auth.enabled() || a.isPublicAuthRequest(r) || a.auth.authenticated(r) {
			next.ServeHTTP(w, r)
			return
		}
		a.rejectUnauthenticated(w, r)
	})
}

func (a *App) isPublicAuthRequest(r *http.Request) bool {
	switch r.URL.Path {
	case "/api/health", "/api/auth/state", "/api/auth/login", "/api/auth/setup", "/api/auth/logout":
		return true
	case "/auth.css", "/auth.js", "/favicon.svg",
		"/auth-fonts/manrope-latin-wght-normal.woff2",
		"/auth-fonts/instrument-serif-latin-400-normal.woff2":
		return r.Method == http.MethodGet || r.Method == http.MethodHead
	default:
		return false
	}
}

func (a *App) rejectUnauthenticated(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		message := "Authentication required."
		if a.auth.mode == AuthModeProxy {
			message = "Authentication required by the reverse proxy."
		}
		writeError(w, http.StatusUnauthorized, message)
		return
	}
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && strings.Contains(r.Header.Get("Accept"), "text/html") {
		a.serveAuthPage(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, "Authentication required.", http.StatusUnauthorized)
}

func (a *App) serveAuthPage(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	if a.auth.mode == AuthModeProxy {
		status = http.StatusUnauthorized
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = io.WriteString(w, authPageHTML(a.auth.mode, a.auth.mode == AuthModePassword && a.auth.setupRequiredNow()))
}

func authPageHTML(mode string, setup bool) string {
	if mode == AuthModeProxy {
		return `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="robots" content="noindex, nofollow">
  <title>Authentication required | Homeward</title>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg">
  <link rel="stylesheet" href="/auth.css">
</head>
<body class="auth-body">
  <main class="auth-shell">
    <div class="auth-brand">
      <img src="/favicon.svg" alt="" class="auth-mark" width="42" height="42">
      <div>
        <span class="auth-brand-name">Homeward</span>
        <span class="auth-brand-sub">Photos, brought home</span>
      </div>
    </div>
    <section class="auth-card">
      <span class="auth-eyebrow">Proxy authentication</span>
      <h1 class="auth-title">Sign in through your proxy.</h1>
      <p class="auth-copy">Your reverse proxy controls access to this Homeward server. Homeward accepts the identity header only from configured proxy addresses.</p>
    </section>
    <p class="auth-foot">Your archive stays on this server.</p>
  </main>
</body>
</html>`
	}

	title := "Sign in to Homeward."
	eyebrow := "Browser access"
	copyText := "Enter the password for this Homeward server to view your archive."
	submit := "Sign in"
	autocomplete := "current-password"
	confirmField := ""
	script := `<script src="/auth.js" defer></script>`
	if setup {
		title = "Set up Homeward."
		eyebrow = "First-run setup"
		copyText = "Choose a password to protect this server. Homeward hashes it before saving and never stores the plain text."
		submit = "Set password"
		autocomplete = "new-password"
		confirmField = `
        <label class="auth-field">
          <span>Confirm password</span>
          <input id="password-confirm" name="password-confirm" type="password" autocomplete="new-password" minlength="10" required>
        </label>`
	}
	setupAttr := "false"
	if setup {
		setupAttr = "true"
	}
	return `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="robots" content="noindex, nofollow">
  <title>` + title + ` | Homeward</title>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg">
  <link rel="stylesheet" href="/auth.css">
</head>
<body class="auth-body" data-setup="` + setupAttr + `">
  <main class="auth-shell">
    <div class="auth-brand">
      <img src="/favicon.svg" alt="" class="auth-mark" width="42" height="42">
      <div>
        <span class="auth-brand-name">Homeward</span>
        <span class="auth-brand-sub">Photos, brought home</span>
      </div>
    </div>
    <section class="auth-card">
      <span class="auth-eyebrow">` + eyebrow + `</span>
      <h1 class="auth-title">` + title + `</h1>
      <p class="auth-copy">` + copyText + `</p>
      <form id="auth-form" class="auth-form" novalidate>
        <label class="auth-field">
          <span>Password</span>
          <input id="password" name="password" type="password" autocomplete="` + autocomplete + `" minlength="10" required autofocus>
        </label>` + confirmField + `
        <p class="auth-error" id="auth-error" role="alert" hidden></p>
        <noscript><p class="auth-error">JavaScript is required for sign-in.</p></noscript>
        <button type="submit" class="auth-submit" id="auth-submit" disabled>` + submit + `</button>
      </form>
      <p class="auth-hint">` + authHint(setup) + `</p>
    </section>
    <p class="auth-foot">Your archive stays on this server.</p>
  </main>
  ` + script + `
</body>
</html>`
}

func authHint(setup bool) string {
	if setup {
		return "Use at least 10 characters. You can reset it later with HOMEWARD_AUTH_PASSWORD."
	}
	return "Sessions expire automatically. Sign in again if this browser is closed or the session times out."
}

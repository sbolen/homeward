# Authentication

Homeward is a single-user application. It supports two ways to protect the web interface and API: a **password** stored only as a hash, or a **trusted reverse-proxy identity header**. Authentication can be disabled only on loopback for local development.

## Loopback default

When started directly on `127.0.0.1`, Homeward runs without browser authentication by default so local development and the demo stay convenient:

```bash
./bin/homeward
```

If `HOMEWARD_ADDR` listens on any non-loopback address (including `0.0.0.0`, `::`, or a LAN IP), Homeward refuses to start unless `HOMEWARD_AUTH_MODE` is `password` or `proxy`.

The container image sets `HOMEWARD_AUTH_MODE=password` by default because it listens on `0.0.0.0` inside the container.

## Password mode

Set `HOMEWARD_AUTH_MODE=password` to require a password.

### First-run setup

If no password has been configured yet, the first browser visit shows a setup page:

1. Start Homeward with `HOMEWARD_AUTH_MODE=password`.
2. Open the web interface and choose a password of at least 10 characters.
3. Homeward hashes the password and stores it in the SQLite database. You are signed in immediately.

The first visitor who can reach the setup page can set the password. For a server exposed before you have completed setup, set `HOMEWARD_AUTH_PASSWORD` before starting it instead.

### Setting or rotating the password with an environment variable

Set `HOMEWARD_AUTH_PASSWORD` to an initial password (at least 10 characters):

```bash
HOMEWARD_AUTH_MODE=password \
HOMEWARD_AUTH_PASSWORD='a-long-unique-password' \
./bin/homeward
```

At startup Homeward hashes it and stores only the hash in `settings` in the SQLite database. The environment variable is never written to the database or returned in API responses or logs. If you change `HOMEWARD_AUTH_PASSWORD` and restart, the stored hash is replaced with the new password, which also resets a forgotten password.

For containers, environment variables are visible to anyone who can inspect the container or its configuration. Prefer first-run setup, or inject the variable from a secret store if your platform supports it. After setting a password once, you can remove the variable and restart; the stored hash remains.

### Sessions and cookies

- The browser session cookie name is `homeward_session`.
- Cookies are `HttpOnly`, `SameSite=Lax`, and `Path=/`; they are marked `Secure` when Homeward sees direct TLS or a trusted proxy sending `X-Forwarded-Proto: https`.
- Sessions are stored in server memory. Restarting Homeward signs out browser sessions, but the password hash and Amazon session persist in `/config`.
- The default session lifetime is 7 days (`HOMEWARD_SESSION_TTL`, for example `24h` or `168h`). Expired sessions are rejected and must sign in again.
- **Sign out** in Settings clears the session on the server and expires the cookie.

### Login throttling

After five failed password attempts from the same client within 15 minutes, further attempts from that client are rejected with HTTP `429` and a `Retry-After` header until the window clears. A successful sign-in resets the failure count. Throttling is in memory, so restarting the server clears active lockouts.

### Password recovery and reset

- **Forgot the password:** set a new `HOMEWARD_AUTH_PASSWORD` and restart Homeward. The stored hash is rotated to the new value. After signing in, remove the environment variable if you prefer and restart again; the hash remains in the database.
- **Locked out by throttling:** wait for the 15-minute window to clear or restart the server.
- **Lost both password and access to the server:** stop the server, set `HOMEWARD_AUTH_PASSWORD` to a temporary password, start it, sign in, and then rotate it again. No password is ever recoverable from the stored hash.

### What is protected

In password mode, all application pages, static assets, API routes, and manifest downloads require a valid session. The only public routes are:

- `GET /api/health` — container healthcheck, returns only status and version
- `GET /api/auth/state` — whether setup or sign-in is needed
- `POST /api/auth/login`, `POST /api/auth/setup`, `POST /api/auth/logout`
- `/auth.css`, `/auth.js`, `/favicon.svg`, `/auth-fonts/*` — the standalone sign-in/setup page assets and bundled fonts

Unauthenticated API requests receive `401` JSON and unauthenticated asset requests receive `401`. Unauthenticated browser navigation receives the sign-in or setup page instead of the application shell.

## Trusted reverse-proxy mode

If you already authenticate users with a reverse proxy or SSO gateway (Authelia, Authentik, Caddy with `forward_auth`, Nginx `auth_request`, and similar), set:

```bash
HOMEWARD_AUTH_MODE=proxy
HOMEWARD_TRUSTED_PROXIES=172.18.0.0/16
HOMEWARD_PROXY_USER_HEADER=X-Forwarded-User
```

- `HOMEWARD_TRUSTED_PROXIES` is **required** in proxy mode. It is a comma-separated list of IP addresses or CIDRs for the proxy hosts that may reach Homeward. An empty list or an all-addresses range such as `0.0.0.0/0` is rejected. List only the proxy's actual address or Docker network range.
- `HOMEWARD_PROXY_USER_HEADER` defaults to `X-Forwarded-User`. Homeward treats the request as authenticated only when it arrives from a trusted proxy address **and** that header is non-empty. Choose a header your proxy sets after successful authentication.
- Requests from untrusted addresses are rejected even if they include the header. `X-Forwarded-For` and `X-Forwarded-Proto` are also honored only from trusted proxy addresses (for login throttling keys and `Secure` cookies).
- The proxy must strip or overwrite any client-supplied copy of the auth header before forwarding. Never pass a client-provided header through unchanged.
- Homeward does not implement SSO, logout, or user accounts in proxy mode. Signing out is handled by the proxy; the logged-in username is not stored.
- Missing or untrusted headers receive `401`; in a browser, Homeward shows a short explanation page pointing to the proxy.

Proxy mode is disabled unless `HOMEWARD_AUTH_MODE=proxy` and at least one trusted proxy address are explicitly configured.

## Security caveats

- Use HTTPS whenever Homeward is reachable over a network. Password mode marks cookies `Secure` on HTTPS; proxy mode relies on your proxy for TLS termination and user authentication.
- Keep the host port bound to `127.0.0.1` unless you have configured password or proxy authentication and TLS. Never forward port `8787` directly from the public internet.
- There is one password and one archive per server. There is no per-user role separation or audit log.
- `/config/session.json` contains the Amazon session cookies and is a bearer credential; protect `/config` backups.
- Authentication protects the Homeward web interface. It does not change Homeward's read-only behavior toward Amazon.
- For TLS termination and proxy configuration examples, see [`reverse-proxy.md`](reverse-proxy.md). Set `HOMEWARD_PUBLIC_URL` to your external HTTPS URL there so future OAuth callbacks use the right hostname.

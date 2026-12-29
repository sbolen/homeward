# Homeward — Engineering Handoff

**Last updated:** 2026-12-29 (local) / 2026-12-29 (UTC)
**Repository:** <https://github.com/sbolen/homeward> (public, MIT)
**Branch:** `main` after the `v0.3.1` patch release
**Product:** Homeward — a small, self-hosted web app that archives an Amazon Photos library to local disk. Go single binary with an embedded React/TypeScript UI and local SQLite state.

This document is the operating manual for continuing the build from another coding agent (Codex, Claude Code, OpenCode, etc.). Read the first three sections before touching code.

---

## 1. Immediate context and priorities

### Current state: v0.3 complete; v0.4 not started

**v0.3 (Docker & Unraid) is signed off** on 2026-12-28 (UTC), with a `v0.3.1` patch release on 2026-12-29:

- `v0.3.1` patch release adds Copy as cURL connection onboarding (per-browser guides, Chrome/Firefox/Safari/Windows `cmd` parsing), a balanced Settings layout, and all active downloads shown on Overview. `latest` tracks `0.3.1`; publish run `52628913116` produced `0.3.1`, `0.3`, `latest`, and `sha-952f29b` (digest `sha256:bca7109137f5f0c1d87a1e90a53d7cbcfab6a6dbdad4cff791c6afb222ccfd5f`).
- Website source updated and deployed to `homeward.photos` for `v0.3.1` (Version ID `1caf229e-fc6f-4a40-977e-95e983ab8608`); Cloudflare cache purged for the zone after deploy.
- Stable `v0.3.0` tag was published on 2026-12-28; GHCR has multi-arch `0.3.0`, `0.3`, `latest` (now `0.3.1`), and `sha-34dcae1` tags (publish run `52322264644`).
- `unraid/homeward.xml` tracks `ghcr.io/sbolen/homeward:latest` (currently `0.3.1`).
- **#13 (Unraid template)** and **#33 (auth typography)** are closed; milestone 2 is closed. Real Unraid-host validation passed for fresh install, ownership, restart, image-update persistence, health, and Safari/Firefox auth typography.
- `docs/stability.md` has the signed-off v0.3 gate and evidence; roadmap #31 is updated.
- **v0.4 (Multi-source foundation, #15–#19)** may begin but has **not started**. Do not start v0.5 or later before v0.4 sign-off; milestones remain sequential and gated by `docs/stability.md`.
- Community Applications submission for the Unraid template was **auto-approved on 2026-12-28** (`auto_approved`, Docker apps, non-duplicate); the listing appears after the next CA catalog build. `ca_profile.xml` is committed and the submission steps/support-thread draft are in `docs/deploy/community-applications.md`. The forum support thread URL has not been added to `<Support>` / `<Forum>` yet; `<Support>` points to GitHub issues. Add the forum thread URL when available.

Local workspace notes:

- `photos/` **does not exist** right now. The user explicitly asked to remove only the previously downloaded Amazon originals to free disk space; ~6,216 files / ~17 GB were deleted.
- `data/` **was intentionally left in place** (about 22 MB). It contains the old `homeward.db` catalog from the earlier live validation. That catalog still has ~43,660 items and 6,216 items marked done, but the files are gone. Do not delete `data/` unless the user explicitly asks. Connecting a different Amazon account to the same server clears the previous catalog automatically and does not touch local files.
- No Amazon session is saved (`data/session.json` is absent).
- No Homeward or fake-Amazon server is running; ports 8787/8788 are free. No Docker containers are running.
- `.demo/` exists (about 128 KB, demo database only) and is gitignored; safe to leave or clean.

To start the local app for a real account:

```bash
make build
./bin/homeward
# open http://127.0.0.1:8787
```

The binary binds loopback by default and runs without browser auth on loopback. The user pastes Amazon cookies directly into the UI. **Never ask the user to paste cookies into chat, and never print, copy, or screenshot cookies.**

If the user wants a separate data/archive location for the new library, set `--data` / `--photos` or `HOMEWARD_DATA_DIR` / `HOMEWARD_PHOTOS_DIR`. Remember `.gitignore` currently ignores only `/data/` and `/photos/`, so custom directories need care unless they are kept outside the repo or added to `.gitignore`.

---

## 2. User preferences and hard rules

### Product and communication

- **American English everywhere:** `behavior`, `license`, `canceled`, `catalog`, `organization`, etc. Scan before committing.
- **Polished UI matters:** Cool Ledger design system (neutral gray paper, navy structure, signal orange action, lime verification accents, Open Color–shaded tokens, Instrument Serif + Manrope).
- **Single Go binary** with embedded React/TypeScript UI; no npm runtime in production.
- **MIT license, public repo, open source.**
- **Amazon first; Flickr and other providers are backlogged** until Amazon is stable. Docker/Unraid comes before multi-source/Flickr.
- **No telemetry, no third-party network calls in the app.** Fonts and icons are bundled locally. The static website uses only Cloudflare Web Analytics (cookieless beacon, auto-installed by the proxied zone; CSP allows the script host `https://static.cloudflareinsights.com`).
- **Never print, commit, or ask for cookies/session headers in chat.** The user validates against their own account by pasting cookies into the local UI. Sanitize all validation notes to aggregate data only.
- Validation intentionally does **not** need a full archive. The Amazon stability gate was satisfied by a continuous 5,000-file / 10 GB run. Do not assume the remaining queue must be downloaded.
- Keep archive behavior **read-only toward Amazon**: no delete, upload, move, rename, or trash calls. Existing local files are never overwritten.
- Before committing, scan for British spellings and run the checks in section 12.

### Domain note

`homeward.photos` is registered and deployed as a Cloudflare assets-only Worker (`homeward-site`); source lives in `site/` and deployment steps are in `site/README.md`.

---

## 3. Current GitHub state

### Issues and milestones

| Milestone | State | Issues |
| --- | --- | --- |
| `v0.2 · Amazon stable` | **Closed** | 10 closed, 0 open |
| `v0.3 · Docker & Unraid` | **Closed** | 5 closed (#11, #12, #13, #14, #33), 0 open |
| `v0.4 · Multi-source foundation` | Open | #15–#19 open (not started) |
| `v0.5 · Flickr` | Open | #20–#24 open |
| `Later · More providers` | Open | #25–#30 open |
| `Later · Destinations & integrations` | Open | #32 open |
| `Later · Connection helpers` | Open | #34 open |

**Pinned Roadmap issue:** [#31](https://github.com/sbolen/homeward/issues/31). It contains the priority order, the stability-gate checklist, and issue-level backlog. Both the v0.2 and v0.3 gates are signed off and reflected there.

### Closed issues summary

| Issue | Summary |
| --- | --- |
| #1 | Live Amazon connect and full-library inventory validation (43,660 items exact match) |
| #2 | Live download, pause/resume/stop, Range resume, size+MD5 verification |
| #3 | Define and document Amazon stability gate (`docs/stability.md`) |
| #4 | End-to-end reauthentication with fresh cookies after live 401 |
| #5 | Per-file verification level (`size+md5` / `size-only`) and precise UI/manifest claims |
| #6 | Preserve Amazon album, folder, description, and favorite metadata; live-validated (986 folders, 22 albums, 17 favorites; no live descriptions) |
| #7 | Portable JSON/CSV manifest export (`docs/manifest.md`) |
| #8 | Archive verify/repair for missing, wrong-size, corrupted files |
| #9 | Real subprocess SIGKILL/restart recovery proof |
| #10 | Opt-in count-only live smoke workflow in CI |
| #11 | Multi-architecture Docker image published to GHCR, Compose example, healthcheck, Docker docs |
| #12 | Password authentication + trusted reverse-proxy header mode, login throttling, session expiry/logout, CSRF coverage, docs |
| #14 | Reverse proxy and TLS deployment docs; tested Caddy/nginx-equivalent NPM examples and optional Traefik |
| #13 | Unraid Community Applications template, icon, PUID/PGID entrypoint, docs; validated on a real Unraid host including image-update persistence |
| #33 | Fix doubled CSS font-weight declarations on auth/setup screen; bundled auth fonts and normalized weights, verified Safari/Firefox macOS |

**#32 (backlog):** Add a background Immich upload target using the official CLI. **#34 (backlog):** Add a first-party Chrome and Firefox extension for one-click Amazon session copy, in the `Later · Connection helpers` milestone. Browser cookie connector for other sources was discussed but not turned into an issue.

### Published tags / GHCR images

All published tags are public multi-architecture (`linux/amd64`, `linux/arm64`) images at `ghcr.io/sbolen/homeward`:

| Tag | Contents |
| --- | --- |
| `latest` | Current stable release; resolves to `0.3.1` |
| `v0.3.1` | Patch release: Copy as cURL connection onboarding, balanced Settings layout, all active downloads on Overview |
| `v0.3.0` | Prior stable release: bundled auth fonts + typography fix (#33), split download status line, Docker/Unraid/auth/proxy work |
| `v0.3.0-alpha.1` | Container image, GHCR publish workflow |
| `v0.3.0-alpha.2` | Password/trusted-proxy authentication |
| `v0.3.0-alpha.3` | Reverse proxy/TLS docs + `HOMEWARD_PUBLIC_URL` support |
| `v0.3.0-alpha.4` | Unraid template + PUID/PGID entrypoint |
| `v0.3.0-alpha.5` | Cool Ledger palette across app, site, auth, and icons; WCAG 2.2 AA updates |

- **Stable `v0.3.1` published** via run `52628913116`; it produced `0.3.1`, `0.3`, `latest`, and `sha-952f29b` (digest `sha256:bca7109137f5f0c1d87a1e90a53d7cbcfab6a6dbdad4cff791c6afb222ccfd5f`). Anonymous registry manifest check returned a 4-manifest OCI index (`linux/amd64`, `linux/arm64`, and attestations).
- **Stable `v0.3.0` published** via run `52322264644`; it produced `0.3.0`, `0.3`, `latest`, and `sha-34dcae1` (digest `sha256:edf98125162226b31ed0d095f2d1a9e8a5320cdd677be22b334f73071803447f`).
- Images were built by `.github/workflows/publish-image.yml` on `push` of `v*` tags. Successful publish runs:
  - `v0.3.0-alpha.1`: run `52209495765`
  - `v0.3.0-alpha.2`: run `52210612988`
  - `v0.3.0-alpha.3`: run `52211221146`
  - `v0.3.0-alpha.4`: run `52212084730`
  - `v0.3.0-alpha.5`: run `52220506592`
  - `v0.3.0`: run `52322264644`
  - `v0.3.1`: run `52628913116`
- `gh` CLI is authenticated as `sbolen`; token scopes: `delete_repo`, `gist`, `read:org`, `repo`, `workflow`. It lacks `read:packages`, but public GHCR pull was verified anonymously via registry token. Do not assume package admin API access from `gh`.
- Live smoke workflow `.github/workflows/live-smoke.yml` exists; `AMAZON_SMOKE_COOKIE` secret is **not configured** on the repo. The skip path was verified on Actions run `52203303039`. Repository variables `AMAZON_SMOKE_SITE` and `AMAZON_SMOKE_MIN_ITEMS` are optional.

---

## 4. Architecture overview

Homeward is one Go process serving a JSON API and an embedded React SPA. SQLite is the only persistence besides the saved Amazon session file and the photo archive.

```text
cmd/
  homeward/           production server binary
  fakeamazon/         synthetic Amazon API for demos/dev
  smoke/              count-only live smoke probe used by CI
internal/
  amazon/             read-only Amazon Photos client, cookies, signed downloads, metadata
  app/                orchestration, HTTP API, jobs, auth, manifest, verify/repair, state
  archive/            path sanitizing, date layout, traversal checks, MD5
  fakeamazon/         synthetic Amazon API server and fixture library
  store/              SQLite schema, migrations, catalog/runs/events/settings
web/
  src/                React + TypeScript UI
  public/             favicon.svg, auth.css, auth.js, auth-fonts/
  embed.go            go:embed wrapper for web/dist
docs/                 user/deployment/research docs and README screenshots
unraid/               Unraid template XML and icon PNG
```

### Runtime contract

- Go 1.26+ (`go.mod` says `go 1.26.0`; local toolchain is 1.27.5). Uses `modernc.org/sqlite` (no CGO).
- Frontend: Vite 8 + React 19 + TypeScript 7, Node 22.12+ required (local Node 26.14.0). `make build` installs npm deps with `npm ci`, builds `web/dist`, embeds it.
- Default local binary bind: `127.0.0.1:8787`; default local dirs: `./data`, `./photos`; default request delay `120ms`; download concurrency 3 (1–8 configurable via API/UI and persisted in SQLite settings).
- Archive layout: `photos/YYYY/MM/original-name.ext` (undated under `unknown/`); hidden workspace `photos/.homeward/parts/*.part`.
- Album/folder membership is metadata only; files are never duplicated per album. Same-day duplicate names receive a short node-id suffix; existing files are never overwritten; numbered sibling names are used if a different file occupies the destination.

### Data model

- `internal/store/store.go` holds schema/migrations. Current tables include items, runs, events, settings, folders, item_folders, albums, album_items.
- Item fields include: id, name, content type, media kind, size, MD5, content/created date, local path, status, downloaded size, verification level (`size+md5`/`size-only`), description, favorite, parent IDs, attempts, in-catalog, completed timestamp.
- `ReplaceCatalogWithMetadata` updates items/catalog and rebuilds folder/album membership atomically in a transaction, preserving done items on rescan. `ReplaceCatalog` remains a wrapper for older tests.
- Settings keys include `concurrency`, `catalog_meta`, and `auth_password_hash`.
- Auth password hash is stored in settings; never store the raw password.

### HTTP API / auth boundary

Main routes are registered in `internal/app/server.go`:

- Public always: `GET /api/health`.
- Public auth routes: `GET /api/auth/state`, `POST /api/auth/login`, `POST /api/auth/setup`, `POST /api/auth/logout`; static auth-page assets `/auth.css`, `/auth.js`, `/favicon.svg`, and `/auth-fonts/*`.
- Protected when auth is enabled: everything else, including `/api/state`, `/api/items`, `/api/manifest`, all mutations, SPA routes, `/assets/*`.
- Everything is wrapped by `securityHeaders` (CSP, `X-Frame-Options: DENY`, `nosniff`, referrer policy) and `originGuard` (rejects cross-site mutation `Origin`/`Sec-Fetch-Site`), then auth middleware.
- CSP is strict self-only: `default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; font-src 'self' data:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'`.

### State consistency note

`App.State` snapshots the download job **before** reading the SQLite summary. This fixes a race where a completed job snapshot paired with a catalog summary from before its last failure/done update. Keep that ordering.

---

## 5. Amazon integration decisions and live validation

### Endpoints and behavior

- Connection: pasted **Copy as cURL** command, browser `Cookie` header, or JSON cookie export (including extension `{name, value}` arrays) reduced to `session-id`, `ubid-*`, `at-*`. Saves `data/session.json` mode `0600`. Resolves Photos app id, owner id, regional download host; verifies with a one-item search. Nothing saved unless check passes.
- Inventory: `/drive/v1/search` with `type:(PHOTOS OR VIDEOS)`, sorted by upload date, adaptive date-window splitting above 4,000 items, dedupe by node id, final total compared with Amazon's reported count. Request delay 120ms default.
- Metadata: folders via `/drive/v1/nodes?filters=kind:FOLDER AND status:AVAILABLE`; albums via `kind:VISUAL_COLLECTION AND status:AVAILABLE` with legacy `/nodes/{ownerID}/listAlbums` fallback; album members via `/nodes/{albumID}/children`; node fields `parents`, `description`, `settings.favorite`.
- Download: signed originals via Amazon download endpoint, worker pool, `.part` files, HTTP Range resume (`Range: bytes=N-`), retry/backoff, 401 → `auth_required` stop. Final rename only after size and MD5 (when available) verification. No archive overwrite.
- Redirects to download CDN strip `Cookie`, `x-amzn-sessionid`, `x-amz-clouddrive-appid`, `x-requested-with`. Never call write/delete/move endpoints.
- Free-space check uses `remainingBytes + 64 MiB` safety margin; refuses start before writing when insufficient.
- Responses/errors are typed (`internal/amazon/errors.go`); optional metadata failures become scan warnings, auth/cancellation errors are fatal.
- Verification/repair (`internal/app/verify.go`): recheck saved files (size always, MD5 where recorded); missing/wrong-size/mismatch can be requeued; healthy files never touched; damaged files kept, replacements get numbered siblings.
- Manifest (`internal/app/manifest.go`, `docs/manifest.md`): schema `1.0`, additive metadata fields `description`, `favorite`, `folders`, `albums`; JSON and CSV; no credentials.

### Live validation completed (public summary in `docs/research/amazon-live.md`)

Account used: user's authorized `amazon.com` library. No cookies, personal filenames, identifiers, or signed URLs are in the repo.

- Full inventory: **43,660 / 43,660** items matched Amazon (43,498 photos, 162 videos, 121.9 GB), 0 warnings, adaptive windows through ~2m26s. Scan with metadata later took ~2m54s (~35s for metadata), 0 warnings.
- Metadata captured live: **986 folders**, **22 albums**, **17 favorites**; **0 non-empty descriptions** in that library (description field covered by fixtures). Nested folder paths resolved; 20 items belonged to multiple albums; no duplicate files.
- Initial download/recovery validation: pause/resume/stop UI, real partial `.part` Range resume, 401 + UI reconnect, resumed partial videos; all 1,106 files at that stage verified `size+md5`, 3 complete videos.
- **Scale gate Run 6 (2026-12-28 UTC):** continuous live run started `2026-12-28T01:52:48Z`, stopped intentionally `2026-12-28T02:07:08Z` (14m20.5s). Added **5,110 files**, **15.16 GB**, **114 new videos**, **0 failures**. Final archive: **6,216 files / 17.71 GB / 117 videos**, all `size+md5`, 0 size-only. Full archive verify: **6,216/6,216 healthy**, 0 missing, wrong-size, or checksum mismatch; 37,444 items remained pending.
- v0.2 gate signed off by `@sbolen` on **2026-12-28 (UTC)**; `docs/stability.md` contains checked gate items + evidence links, roadmap #31 updated, milestone 1 closed.
- After user request, all 6,216 live downloaded files (`photos/`, ~17 GB) were deleted locally; `data/` catalog left intact. No live account is currently connected.

---

## 6. Authentication and security model (shipped in #12)

Core implementation: `internal/app/auth.go`, `internal/app/auth_page.go`, `web/public/auth.css`, `web/public/auth.js`.

### Modes

- `HOMEWARD_AUTH_MODE=none` (default for local binary): unauthenticated only on loopback. Non-loopback bind (`0.0.0.0`, `::`, LAN IP, empty host, etc.) **fails startup** with an actionable error unless mode is `password` or `proxy`.
- `HOMEWARD_AUTH_MODE=password`: single-user password. Image/container default.
  - First-run setup page if no password hash and no `HOMEWARD_AUTH_PASSWORD`; setup min 10 chars.
  - `HOMEWARD_AUTH_PASSWORD` env sets/rotates password on startup (min 10 chars). Hash only stored in SQLite settings; plaintext never persisted/logged/returned.
  - PBKDF2-HMAC-SHA256, 600,000 iterations default, 16-byte random salt, 32-byte key; constant-time compare.
  - Session cookie `homeward_session`: `HttpOnly`, `SameSite=Lax`, `Secure` when direct TLS or trusted proxy sends `X-Forwarded-Proto: https`, `Path=/`, `Max-Age`/`Expires`; default TTL `168h` (`HOMEWARD_SESSION_TTL`, accepts Go duration).
  - Sessions held in memory; restart signs out browsers, while password hash/Amazon session/settings persist. Logout removes server-side session and expires cookie; old cookie replay rejected.
  - Login throttling: 5 failures per client per 15 min → HTTP 429 with `Retry-After`; success resets; in-memory so restart clears lockouts. Client key uses `X-Forwarded-For` only when remote peer is in trusted proxies.
  - Wrong login attempt 1–4 → 401; 5th triggers 429; subsequent correct password also 429 until window.
  - Standalone auth page is self-contained HTML + `/auth.css` + `/auth.js`; submit button disabled until JS loads. Password reset/recovery documented: set new `HOMEWARD_AUTH_PASSWORD` and restart, then optionally remove env (stored hash persists).
- `HOMEWARD_AUTH_MODE=proxy`:
  - Requires explicit `HOMEWARD_TRUSTED_PROXIES` comma-separated IPs/CIDRs. Empty or `0.0.0.0/0` rejected; no `::/0`.
  - `HOMEWARD_PROXY_USER_HEADER` defaults `X-Forwarded-User`; request authenticated only when TCP peer IP is trusted **and** header non-empty. Header trimmed; first comma value; max 256 chars; no CR/LF.
  - `X-Forwarded-For` and `X-Forwarded-Proto` honored only from trusted proxy IPs. Header spoofing from untrusted peers rejected. Proxy must overwrite/strip client header.
  - No local login/setup/logout in proxy mode; browser without header receives an explanatory 401 page. UI shows "Reverse proxy sign-in" status and no Sign out button.
- UI: `state.auth` (`mode`, `authenticated`, `setupRequired`) added to `/api/state` and TS types. Settings shows Browser access card and Sign out for password mode. App handles 401 during polling by clearing state and showing "Please sign in again" reload prompt.

### Other security invariants

- Read-only Amazon client (only list/download endpoints).
- Session file 0600, removed by Disconnect.
- Archive never overwrites; verify before final naming; redirect credential stripping.
- Strict CSP; same-origin mutation checks; no third-party network calls.
- Do not weaken these without an explicit security discussion in `CONTRIBUTING.md`.

---

## 7. Deployment assets (v0.3 work)

### Docker / GHCR

- `Dockerfile`: Node 22 Alpine web build → Go 1.27 Alpine cross-compile with `CGO_ENABLED=0` using BuildKit `TARGETOS`/`TARGETARCH` → Alpine 3.22 runtime with `ca-certificates`, `tzdata`, `su-exec`.
  - Important: do **not** give `ARG TARGETARCH=amd64` a default. That overrides BuildKit's automatic platform arg and builds an amd64 binary inside an arm64 image. Keep `ARG TARGETARCH` without default.
  - Runtime env defaults: `HOMEWARD_ADDR=0.0.0.0:8787`, `HOMEWARD_DATA_DIR=/config`, `HOMEWARD_PHOTOS_DIR=/photos`, `HOMEWARD_AUTH_MODE=password`, `HOME=/config`, `TZ=UTC`.
  - `VOLUME ["/config", "/photos"]`, `EXPOSE 8787`, `USER 1000:1000`.
  - Healthcheck: `wget -q -O /dev/null http://127.0.0.1:8787/api/health || exit 1`.
  - OCI labels; `VERSION` build arg injected into `main.version`; tag version strips leading `v`.
- `docker-entrypoint.sh`:
  - Entrypoint shell is busybox sh; app is `CMD ["/usr/local/bin/homeward"]`.
  - Default container runs as UID 1000; non-root path execs app directly. If `PUID`/`PGID` env provided and mismatched while running non-root, exits with actionable error (requires `--user 0:0`).
  - With `--user 0:0`: validates `PUID`/`PGID` numeric and non-zero (no root app), validates `UMASK` octal, sets ownership of `/config` recursively and `/photos` top-level only, `exec su-exec "$PUID:$PGID" "$@"`.
  - Do not add recursive chown of `/photos` on every start; archives can be large; docs tell users to `chown -R` once if changing UID/GID on existing archive.
- `.dockerignore` excludes `.git`, `.github`, docs, data, photos, `.demo`, bin, web/node_modules, web/dist. Do not ignore `Dockerfile` itself.
- `docker-compose.yml`: image `${HOMEWARD_IMAGE:-ghcr.io/sbolen/homeward:latest}`, container name `homeward`, restart unless-stopped, loopback port `127.0.0.1:8787:8787`, named volumes `homeward-config:/config`, `homeward-photos:/photos`, env including auth mode password. No `build:` block; local test with `docker build -t ghcr.io/sbolen/homeward:local .` then `HOMEWARD_IMAGE=... docker compose up -d`.
- `.github/workflows/publish-image.yml`: triggers on `v*` tags, only canonical repo; permissions contents read/packages write; QEMU + Buildx + login GHCR; metadata action tags semver version, major.minor, sha-prefixed; platforms linux/amd64 + linux/arm64; push with GHA cache. Actions currently pinned major versions: checkout@v7, setup-qemu@v4, setup-buildx@v4, login@v4, metadata@v6, build-push@v7.
- `docs/deploy/docker.md` covers tags, volumes, permissions, env vars, healthcheck, upgrades, backups, local builds, multi-arch, troubleshooting. README has a Docker section with tags/env/upgrade steps.

### Reverse proxy / TLS (#14)

- `docs/deploy/reverse-proxy.md` includes tested Caddy 2 config + Compose example (TLS, `request_body max_size 2MB`, 300s transport timeouts), Caddy `forward_auth` + `copy_headers` SSO example, Nginx Proxy Manager UI fields + Advanced-tab directives and equivalent standalone Nginx server block, optional Traefik labels, checklist and troubleshooting.
- `HOMEWARD_PUBLIC_URL` is implemented in `cmd/homeward` / `app.Config.PublicURL` as a validated/normalized external `http(s)` base URL without trailing slash/query/fragment. It is **not used for any live endpoint yet**; it exists for future OAuth callbacks (v0.4+/v0.5). README/docs/docker env tables mention it.
- Validation against published `ghcr.io/sbolen/homeward:0.3.0-alpha.3` (Caddy 2 and nginx:alpine using NPM directives): HTTPS setup/login/logout, Secure cookie via trusted X-Forwarded-Proto, 401 before auth / 200 after, manifest handler reachable (409 pre-scan), oversized body 413, proxy-header mode 200 with client header spoof overwritten. Caddyfile also passed `caddy validate`. **NPM was tested via equivalent nginx config, not actual NPM UI container**; #14 comment notes this transparently.
- Proxy example validation used temp files under the machine's `/private/var/.../T/opencode/homeward-dev` (not in repo).

### Unraid (#13, closed)

- `unraid/homeward.xml`: CA repository XML `<Container version="2">`; `<Repository>ghcr.io/sbolen/homeward:latest</Repository>` (currently stable `0.3.1`); bridge network; WebUI `http://[IP]:[PORT:8787]`; `/config` → `/mnt/user/appdata/homeward`; `/photos` → `/mnt/user/photos/homeward`; `<ExtraParams>--user 0:0</ExtraParams>`; config entries for port, paths, PUID 99, PGID 100, UMASK 022, Auth Mode password, Auth Password masked optional, Public URL, Session TTL, Request Delay, Timezone; Support/Project/TemplateURL/Icon/Screenshot raw GitHub URLs; Category `MediaApp:Photos Tools:Utilities`; changelog/date/license.
- `unraid/icon.png`: 512×512 PNG rendered from the sacred geometry favicon; raw URL returns 200.
- `docs/deploy/unraid.md`: install via CA or template file; template reference; ownership; update/rollback; verified real-host checklist; troubleshooting; CA submission steps; states that issue #13 is closed.
- Local validation: `--user 0:0 -e PUID=99 -e PGID=100` with published images and named volumes → PID 1 UID/GID 99:100, `/config` db/session/photos owned 99:100, `session.json` 0600; full synthetic flow (6 scan/download) success; recreate with same volumes preserved auth hash, Amazon connection, catalog, done count, concurrency setting, photos.
- **Real Unraid host validation (2026-12-28):** user installed the template, completed first-run password setup, connected Amazon account, counted 43,660 items and downloaded a sample, verified files under `/mnt/user/photos/homeward/YYYY/MM/` and config files owned `99:100` with `session.json` mode `0600`, restarted and resumed, confirmed settings/connection persistence, updated to stable `0.3.0` with catalog/session/settings/archive intact, About/`/api/health` showing `0.3.0`, healthcheck `healthy`, `docker diff` empty. Auth typography rechecked on Safari and Firefox on macOS.
- **macOS Docker Desktop gotcha:** bind-mount ownership showed 0:0 via `stat` depending on exec user in Docker Desktop virtualization; named volumes correctly showed 99:100. Don't treat that as an entrypoint bug; verify real Linux/Unraid behavior on the host.
- **Community Applications submission:** auto-approved on 2026-12-28 (`auto_approved`, Docker apps, non-duplicate); listing appears after the next CA catalog build. Template has stable `latest` tag, validated XML, icon, changelog, and `ca_profile.xml` at root. `docs/deploy/community-applications.md` has the submission checklist, listing details, and support-thread draft. Add a forum thread URL to `<Support>`/`<Forum>` when available; `<Support>` currently points to GitHub issues.

---

## 8. UI and branding

- Design system in `web/src/styles.css` (shared tokens with `site/assets/site.css` and `web/public/auth.css`): Cool Ledger palette — neutral gray paper (Open Color gray 0–9), deep navy sidebar/structure (Open Color blue + AA-extended navy shades), signal-orange action, lime verification accents, red errors; rounded cards, serif display titles, Manrope body, bundled fonts (`@fontsource-variable/manrope`, `@fontsource/instrument-serif`), no external network calls. WCAG 2.2 AA: 4.5:1 text contrast, 3:1 controls/focus, 12px minimum type with 16px body base, 24px minimum targets, focusable scroll regions, named progress bars.
- Pages: Overview, Library, Activity, Settings; sidebar + mobile header; connect modal; toasts; activity feed; charts.
- Icon refresh (commit `ff45439`; recolored to Cool Ledger): sacred geometry mark — regular hexagon with four linked isometric rhombi, orange/blue/lime face tints, navy linework, orange hearth dot on a gray tile. Files: `web/src/components/Logo.tsx`, `web/public/favicon.svg`, regenerated `docs/screenshots/*.png`. Matching 512px icon in `unraid/icon.png`.
- Auth pages use `web/public/auth.css` + `auth.js` with bundled Manrope Variable and Instrument Serif fonts under `web/public/auth-fonts/` (served publicly at `/auth-fonts/*`); styled setup/login/proxy-required card.
- `docs/screenshots/` are generated against the fake demo library; update them if UI changes materially. Screenshots use synthetic demo data only.

---

## 9. Local workspace state (this machine)

- Working directory: `/Users/stephenbolen/Projects/amazon-photos`
- macOS arm64; Go 1.27.5; Node 26.14.0; Docker Desktop 29.10.2 with buildx v0.39.0; `gh` authenticated as `sbolen`.
- `git status` is clean on `main` after the `v0.3.1` release; everything is pushed to `origin/main`. Stable tag `v0.3.1` is published.
- Gitignored local files:
  - `data/homeward.db` + WAL/SHM (~22 MB, old live catalog, no session file, photos deleted)
  - `.demo/data/homeward.db` (~128 KB)
  - `bin/` (~21 MB, local builds; `make build` rebuilds; default local `VERSION ?= 0.1.0` and `main.version` default `0.1.0` unless tag/build arg injected)
- No server listening on 8787/8788; no Docker containers/volumes from tests remain (only local Docker images may still be cached: `ghcr.io/sbolen/homeward:local`, `caddy:2-alpine`, `nginx:alpine`, published alpha images, etc.).
- Temp scratch used during validation: `/private/var/folders/kk/wjbnw3ys2klbd2w1v7w4fgwm0000gn/T/opencode/homeward-dev` (contains Playwright `pw/` setup with Chrome path `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`, demo artifacts, proxy test files, auth-run screenshots). Not part of repo; safe to ignore/clean.
- Docker Desktop exposes `host.docker.internal` on this Mac for fake-Amazon container tests.
- Branch policy used so far: direct commits to `main`, push after checks; tags annotated `v0.3.0-alpha.N` and `v0.3.1`.

---

## 10. Commands and validation workflow

### Core checks (run before every commit)

```bash
gofmt -w cmd internal
go vet ./...
go test ./...
go test -race ./...
make test-web          # TypeScript typecheck
make build             # frontend build + Go binary
go run github.com/rhysd/actionlint/cmd/actionlint@latest .github/workflows/*.yml
```

- `make test` runs `go test ./...` plus frontend typecheck (does not build frontend unless deps/build).
- `make build` runs `npm ci` if needed, Vite build, Go build with `-ldflags "-s -w -X main.version=$(VERSION)"`.
- `make demo` runs fake Amazon on 8788 and Homeward on 8787 with `.demo` state; paste `session-id=demo; ubid-main=demo; at-main=demo` into the UI. Always stop demo after use (don't leave ports occupied).
- `make fake` builds `bin/fakeamazon`.
- Frontend dev: `make demo` + `make dev-ui` (Vite 5173 proxies `/api` to 8787).
- Scan for British spellings before commit (examples: behavior, color, favorite, organize, recognize, license, catalog, center, cancel, label, modeled, traveled, defense, offense, program, while, among, gray, artifact, judgment, acknowledgment, fulfill, honor, humor, neighbor, flavor, rumor, vapor, odor, tumor, apologize, authorize, optimize, minimize, maximize, serialize, customize, normalize, initialize, finalize, summarize, realize, utilize, specialize, categorize, standardize, visualize, memorize, characterize, tokenize, randomize, toward, afterward, aging, jewelry, mustache, omelet, practice, pretense, skeptic, specialty, maneuver, plow, story, cozy, curb, tire, check, medieval, installment, enrollment, fulfillment, dialing, signaling, leveled, fueled, counseling, modeled, labeled, traveled, traveling). Watch false positives like `aria-labelledby` and valid `cancellation`.

### Tests / coverage map

- `internal/amazon/client_test.go`: resolve, adaptive window splitting (incl. >9,999 synthetic), metadata endpoints/folders/albums/sharing, auth errors, Range download, redirect credential stripping, typed errors.
- `internal/amazon/cookies_test.go`: cookie parsing/sites/deterministic header.
- `internal/store/store_test.go`: verification levels/migrations, catalog replace/preservation, filters/paging, run lifecycle, metadata tables/album updates/album disappearance/no duplicate items, clear library.
- `internal/archive/paths_test.go`: deterministic dates, long names, traversal safety, alternative sibling names.
- `internal/app/integration_test.go`: end-to-end connect/scan/download/verify, pause/resume/stop, auth expiry/retry, account switch clears catalog, non-destructive collisions, verify/repair, metadata scan + album filter + manifest JSON/CSV, CSP headers, low-space refusal, session permissions/CSRF, etc.
- `internal/app/auth_test.go`: PBKDF2 hash/rotation/persistence, setup validation, config validation, trusted proxy parsing, forwarded-header trust, throttle window.
- `internal/app/auth_integration_test.go`: setup/login/logout, unauth API/asset rejection, Secure cookie via trusted HTTPS proxy, session expiry, throttling + reset, CSRF with cookies, proxy mode trust/header rules, loopback none default.
- `internal/app/restart_integration_test.go`: builds real binary, SIGKILL mid-transfer, restart recovery.
- `cmd/homeward/main_test.go`: loopback parsing, non-loopback no-auth refusal, auth mode validation, public URL normalization.
- `cmd/smoke/main.go`: live count-only smoke tool; workflow skips cleanly without secret.

### Docker validation recipes

```bash
# local image
docker build --build-arg VERSION=0.3.0-test -t ghcr.io/sbolen/homeward:local .
# compose startup (local)
HOMEWARD_IMAGE=ghcr.io/sbolen/homeward:local docker compose up -d --pull never
docker inspect --format '{{.State.Health.Status}}' homeward
curl -s http://127.0.0.1:8787/api/health
docker compose down -v

# multi-arch build (no load needed)
docker buildx build --platform linux/amd64,linux/arm64 \
  --build-arg VERSION=0.3.0-test -t ghcr.io/sbolen/homeward:local-multi .

# PUID/PGID root-init test
docker run --rm --user 0:0 -e PUID=99 -e PGID=100 \
  -v some-config:/config -v some-photos:/photos \
  ghcr.io/sbolen/homeward:local /bin/sh -c 'id; stat -c "%u:%g %n" /config /photos'
```

- Auth-enabled container first visit: `docker compose up -d` on local image defaults to password mode; UI shows setup page; `/api/state` returns 401 until setup. For API tests use a cookie jar: `POST /api/auth/setup` -> cookie -> `POST /api/connection` with demo cookies -> `POST /api/scan` -> `POST /api/download/start`.
- Container writes only volumes: `docker diff <container>` empty after use (volume writes not shown by diff).

### Publishing a release

```bash
git tag -a v0.3.1 -m "Homeward v0.3.1"
git push origin v0.3.1
gh run list -R sbolen/homeward --limit 1
gh run watch <run-id> -R sbolen/homeward --exit-status
```

- Workflow outputs `ghcr.io/sbolen/homeward:0.3.1`, `0.3`, `latest` (expected for stable semver), and `sha-<short>`.
- Verify anonymous pull and multiarch manifest; verify `/api/health` version and Settings `vX.Y.Z`.
- For prereleases `v0.3.0-alpha.N`, no `latest` tag is produced (expected).

---

## 11. Known limitations / open items / gotchas

1. **#13 and #33 are closed; v0.3 gate signed off** — stable `v0.3.1`/`latest` published, template tracks `latest`, real Unraid host validation and auth typography recheck passed. Community Applications submission was auto-approved on 2026-12-28; listing appears after the next catalog build.
2. **v0.3 complete; v0.4 not started** — do not start v0.5+ before v0.4 sign-off; milestones remain sequential and gated by `docs/stability.md`.
3. **Unraid template pin / CA support field** — template intentionally tracks `latest` (currently `0.3.1`); CA approved with `<Support>` pointing to GitHub issues. A forum support thread is optional; add its URL to `<Support>`/`<Forum>` when created.
4. **Local old catalog references missing photos** — photos intentionally deleted; `data/homeward.db` remains. Connecting a different Amazon account clears prior catalog automatically. Do not delete `data/` without explicit user request. If user wants a clean start for their new library, ask/confirm first.
5. **No `session.json`**; no Amazon account connected. Local binary loopback auth is off by default; container auth defaults password. On launch for user, paste cookies only into the UI.
6. **OAuth callbacks not implemented yet** — `HOMEWARD_PUBLIC_URL` is validated/stored only; future milestones build provider OAuth callbacks from it.
7. **Auth sessions in memory** — container/container restart signs browser sessions out; password hash + Amazon session/settings persist in `/config`. Login throttle map also in memory (restart clears lockout). First-run setup is open to the first visitor who can reach the server; docs warn to complete setup on trusted network or set `HOMEWARD_AUTH_PASSWORD`.
8. **Live Amazon description field** — test library had zero non-empty descriptions; parsing and manifest output covered by synthetic fixtures only. Legacy `listAlbums` fallback not needed live; covered by fake fixtures.
9. **NPM reverse proxy validation** — actual NPM UI container was not run; equivalent nginx:alpine config using documented NPM Advanced directives was validated against published image. Mentioned transparently in #14.
10. **Full 43,660-item archive not completed** — scale gate satisfied by continuous 5,000 files/10 GB run (6,216 files/17.71 GB final); remaining 37,444 catalog items were pending when local archive was deleted. Full archive optional, not required by gate.
11. **Live smoke secret** — `AMAZON_SMOKE_COOKIE` absent; workflow skip path verified. Don't add secrets or request cookies in chat.
12. **Local `bin/homeward` version** — Makefile default `VERSION ?= 0.1.0` and `main.go` default `0.1.0`; only tagged Docker workflow injects tag version. Don't assume local binary shows `v0.3.x`; if needed pass `VERSION=... make build` or test container image.
13. **Docker Desktop macOS bind mount / Rosetta** — when cross-building, `TARGETARCH` default previously caused amd64-in-arm64 image; fixed. Docker Desktop bind mount stat ownership may show root; named volumes exhibit correct UID mapping. Real Unraid/Linux host validation passed on 2026-12-28.
14. **Historical live validation data** — old 1,106-file and 6,216-file local archive no longer exists; only aggregate evidence in docs. Do not re-run destructive commands against Amazon; read-only only.
15. **Future backlog** — v0.4 #15–#19 (provider interface, source-scoped persistence/UI, OAuth framework, capability docs), v0.5 #20–#24 (Flickr research/OAuth/enumeration/downloads/contract tests), later providers #25–#30, Immich #32, first-party Chrome/Firefox extension #34. See roadmap #31.
16. **Connection onboarding** — per-browser **Copy as cURL** guide lives in `docs/connect.md`, the in-app Connect dialog, and `site/docs/#connect`; `internal/amazon/cookies.go` extracts cookies from Chrome/Firefox/Safari and Windows `cmd` cURL output. Amazon's `at-*` cookie is `HttpOnly`, so bookmarklets/`document.cookie` cannot read the full session. No first-party browser extension is shipped yet; issue #34 in `Later · Connection helpers` tracks a Chrome/Firefox extension using the `cookies` permission (publishing needs store accounts/review).

---

## 12. Key files quick map

| Area | Files |
| --- | --- |
| Entrypoints | `cmd/homeward/main.go`, `cmd/fakeamazon/main.go`, `cmd/smoke/main.go` |
| App core | `internal/app/{app,scan,job,verify,state,server,session,manifest,errors}.go` |
| Auth | `internal/app/{auth,auth_page}.go`, `web/public/{auth.css,auth.js}`, `web/public/auth-fonts/*` |
| Store | `internal/store/store.go`, tests |
| Amazon | `internal/amazon/{client,cookies,download,errors,metadata,search,sites,types}.go` |
| Archive paths | `internal/archive/paths.go` |
| Fake fixture | `internal/fakeamazon/fake.go` |
| UI | `web/src/{App,api,types,styles.css}`, `web/src/components/*`, `web/src/pages/*` |
| Branding | `web/src/components/Logo.tsx`, `web/public/favicon.svg`, `unraid/icon.png`, `docs/screenshots/*` |
| Container | `Dockerfile`, `.dockerignore`, `docker-entrypoint.sh`, `docker-compose.yml` |
| CI | `.github/workflows/{publish-image,live-smoke}.yml` |
| Unraid | `unraid/homeward.xml`, `unraid/icon.png`, `docs/deploy/unraid.md` |
| Website | `site/index.html`, `site/docs/index.html`, `site/features/index.html`, `site/faq/index.html`, `site/README.md` |
| Docs | `README.md`, `CONTRIBUTING.md`, `docs/connect.md`, `docs/deploy/{docker,authentication,reverse-proxy,unraid,community-applications}.md`, `docs/manifest.md`, `docs/stability.md`, `docs/research/amazon-live.md` |
| CA metadata | `ca_profile.xml` |
| Build | `Makefile`, `go.mod`, `go.sum`, `web/package.json`, `web/package-lock.json`, `web/vite.config.ts`, `web/embed.go` |

---

## 13. Chronological build history (for context)

1. **Initial local build:** Go server, embedded React UI, fake Amazon API, SQLite store, archive path planner, worker pool with `.part` files, retries, UI pages, README/docs/screenshots, MIT license, public GitHub repo `sbolen/homeward`.
2. **v0.2 Amazon validation issues (#1–#10):**
   - Live connect + full inventory exact count (43,660).
   - Live download/pause/resume/stop, Range partial resume, size+MD5 verification.
   - Verification level recording/UI/manifest (#5); manifest JSON/CSV (#7).
   - Stability gate definition (#3) and roadmap #31.
   - Live 401/reconnect partial video resume (#4); 3 complete videos, 1,106 files at that stage.
   - Metadata preservation (#6): folders/albums/descriptions/favorites, normalized tables, album filter UI, manifest fields; live validated 986 folders/22 albums/17 favorites, 0 descriptions.
   - Archive verify/repair (#8), SIGKILL restart proof (#9), opt-in live smoke workflow (#10).
   - Scale run Run 6: +5,110 files/+15.16 GB/+114 videos in 14m20s, 0 failures; final 6,216 files/17.71 GB/117 videos; all `size+md5`; verify 6,216/6,216 healthy. v0.2 gate signed off 2026-12-28 UTC; milestone 1 closed.
3. **Branding:** replaced old photo-card mark with sacred geometry hexagon/four-rhombus mark + coral hearth; updated favicon, screenshots, Unraid icon.
4. **User clean-up:** removed only local Amazon downloaded `photos/` (~17 GB, 6,216 files) while retaining `data/` catalog and `.demo/`. Stopped live server and removed Amazon session.
5. **v0.3 Docker & Unraid:**
   - #11 container image + publish workflow + Compose + Docker docs; published alpha.1.
   - #12 password/proxy auth + standalone auth UI + tests/docs + container defaults; published alpha.2.
   - #14 reverse proxy/TLS docs + `HOMEWARD_PUBLIC_URL`; tested Caddy/nginx against published alpha.3.
   - #13 Unraid template/icon/PUID/PGID entrypoint/docs prepared; published alpha.4; local named-volume tests passed; real Unraid validation deferred by user while focusing on another photo download.
   - Real Unraid host validation completed: fresh install, WebUI/auth, 43,660-item count and small download sample, share/config ownership `99:100`, `session.json` 0600, restart persistence, settings persistence, healthcheck healthy, `docker diff` empty.
   - #33 auth screen typography fixed (bundled `/auth-fonts/*`, normalized single weight declarations); stable `v0.3.0` tagged and published with multi-arch `0.3.0`/`0.3`/`latest`/`sha-34dcae1`; Unraid template updated to `latest`; image-update persistence rechecked on the real host; docs/site/PRODUCT/roadmap/stability updated; #13, #33, and milestone 2 closed; v0.3 gate signed off. Website source updated to stable status and deployed to `homeward.photos` (version `c9b3d669-4c78-404d-8cda-1dd7bb149b62`). Added `ca_profile.xml` and `docs/deploy/community-applications.md`; Community Applications submission auto-approved on 2026-12-28 (listing appears after next catalog build).
6. **v0.3.1 patch release:**
   - Copy as cURL connection onboarding: `internal/amazon/cookies.go` accepts Chrome/Firefox/Safari and Windows `cmd` cURL commands; Connect dialog adds per-browser guide tabs; `docs/connect.md` and `site/docs/#connect` document the flow; README/PRODUCT/HANDOFF and site FAQ/features updated.
   - Settings layout balances Archive destination against stacked Download behavior and Verification cards (equal column heights); Overview shows all active transfers instead of capping at three.
   - Release prep commit `952f29b`; annotated tag `v0.3.1`; publish run `52628913116` produced `0.3.1`/`0.3`/`latest`/`sha-952f29b`; `unraid/homeward.xml` date/changelog updated to `2026-12-29` / `v0.3.1`; website deployed to `homeward.photos` (Version ID `1caf229e-fc6f-4a40-977e-95e983ab8608`) and Cloudflare cache purged.

---

## 14. First actions for the next agent

1. Check `git status`, current branch, and recent commits. v0.3 is signed off and `v0.3.1` is the latest stable release.
2. If the user is ready for the next milestone: v0.4 (`#15`–`#19`, multi-source foundation) may begin now; it has not started. Do not start v0.5+ before v0.4 sign-off.
3. Unraid template is auto-approved in Community Applications (2026-12-28); listing appears after the next catalog build. Optionally create the forum support thread later and update `<Support>`/`<Forum>`; do not claim forum support thread exists until created.
4. If the user deploys website changes: follow `site/README.md` (`cf deploy .` from `site/` after dry run); do not add third-party scripts beyond the allowed Cloudflare Web Analytics beacon.
5. If helping with a real Amazon download: start `./bin/homeward` (rebuild with `make build` if needed) on `127.0.0.1:8787`, let user paste cookies in the UI, and do not print/copy/request credentials. Respect the deleted `photos/` and retained `data/`; ask before deleting or replacing user data.
6. Never mark issues/checklists complete without evidence; keep existing tests/race/vet/build passing; keep docs and GitHub issue/milestone state synchronized with repository changes.

# Homeward

**A safe way home for your Amazon Photos library.**

Homeward is a small, self-hosted web app that counts an entire Amazon Photos library, then brings every original photo and video to folders you control — verified, resumable, and read-only.

It runs as one Go binary with the web interface embedded, keeps its state in a local SQLite database, and talks only to Amazon. No account, cloud service, or telemetry sits in the middle.

Project website: <https://homeward.photos> — landing page, install guide and documentation, FAQ, and running feature list in [`site/`](site/).

![Homeward overview](docs/screenshots/overview.png)

> **Working name and early alpha.** Homeward is unofficial and not affiliated with Amazon. The Amazon client follows the private web endpoints used by current open-source clients as of December 2026. Connection, full-library inventory, download integrity, pause/resume/stop, real Range resume, a real `401` + UI reconnect, post-reconnect video recovery, metadata capture, and a continuous scale run have been live-validated against `amazon.com`. The local archive holds 6,216 originals (~17.71 GB), including 117 videos, all recorded as `size+md5` and all 6,216 healthy in a full archive verification; the continuous scale run added 5,110 files and 15.16 GB with zero failures. Metadata capture found 986 folders, 22 albums, and 17 favorites (no descriptions were set in the test library). See [the live validation notes](docs/research/amazon-live.md). A complete full-library run and non-US marketplaces remain unvalidated. Test on a small set before trusting a whole archive. The Amazon stability gate is satisfied and signed off in [`docs/stability.md`](docs/stability.md).

## What it does

- **Connects with a browser session, not a password.** Paste the `Cookie` request header from a signed-in Amazon Photos tab once. Only the three cookies the web client needs are kept, in a `0600` file on the server, and they are never returned to the browser.
- **Counts the whole library first.** Homeward walks upload dates in adaptive windows, splits busy windows automatically, deduplicates by node id, and compares its total with Amazon's own count before downloading anything.
- **Downloads untouched originals.** Every photo and video is fetched to a hidden `.part` file, checked against Amazon's size and MD5 (when reported), and only then renamed into `YYYY/MM/original-name.ext`.
- **Survives interruptions.** Pause, stop, lose Wi-Fi, or restart the server. Finished files are skipped, partial files resume with HTTP Range requests, and failed files can be retried without touching what is already safe.
- **Never destructive.** Homeward only lists and downloads. It has no upload, delete, move, or rename calls. Existing local files are never overwritten; a numbered sibling is used instead.
- **Precise verification records.** Every saved item records whether it was verified by `size+md5` or `size-only`. The overview, library table, run history, and manifest show checksum coverage instead of assuming every file had a digest.
- **Albums and folders stay attached.** Scans preserve Amazon album membership, original folder paths, descriptions, and favorites as catalog metadata and in the manifest. Files are never duplicated per album, and the Library can filter by album.
- **Portable manifest export.** Download a versioned JSON or CSV manifest of every active catalog item with archive path, size, source checksum, verification level, albums, folders, descriptions, favorites, dates, and status. See [`docs/manifest.md`](docs/manifest.md).
- **Archive integrity check and repair.** Recheck every saved file against the catalog (size always, MD5 where recorded), see healthy, size-only, missing, wrong-size, and checksum-mismatch counts, and requeue only the damaged items. Healthy files are never touched; damaged files remain on disk and replacements use numbered sibling names.
- **Crash-safe recovery.** Killing the server mid-transfer and restarting preserves partial files, marks the interrupted run with accurate counts, returns unfinished items to the queue, and resumes without corrupt or duplicate final files. This path is covered by a real subprocess SIGKILL integration test.
- **Looks after itself.** SQLite tracks the catalog, per-file state, run history, and a live activity feed. The overview shows free space, library shape by year, and anything needing attention before you start.
- **One portable binary.** The React interface is embedded with `go:embed`, so production needs no Node.js or database server. That keeps the eventual Docker/Unraid image a single small container.

### A look inside

| Connect once | Live download progress |
| --- | --- |
| ![Connect dialog](docs/screenshots/connect.png) | ![Downloading](docs/screenshots/downloading.png) |

| The counted library | Every file, searchable |
| --- | --- |
| ![Ready to download](docs/screenshots/ready.png) | ![Library table](docs/screenshots/library.png) |

## Quick start

**Requirements to build:** Go 1.26+ and Node.js 22.12+ (Node is only needed for the frontend build; `make` installs its dependencies with `npm ci`).

```bash
make build
./bin/homeward
```

Open <http://127.0.0.1:8787>.

1. Click **Connect Amazon Photos**.
2. Choose the marketplace where the library lives (for example `amazon.com`, `amazon.co.uk`, `amazon.de`).
3. Sign in to the account that owns the library in your normal browser, copy the `Cookie` request header from a Photos page request, and paste it into Homeward.
4. Click **Count the library**, review the count and size, then **Start download**.

### Pause, stop, reconnect, and recovery

- **Pause and resume:** Use **Pause** on the Overview page. Open transfers close cleanly, partial files wait in the hidden workspace, and **Resume download** continues them from the last byte. Finished files are skipped.
- **Stop a run:** **Stop run** ends the current run but keeps every finished file and leaves the remaining items queued. **Start download** later continues the queue.
- **Reconnect after session expiry:** If Amazon ends the session, the run stops with an `auth_required` message and the UI asks you to reconnect. Paste fresh cookies for the same account, then resume; the catalog, saved files, and queue stay intact.
- **Recover after a restart or crash:** Start `./bin/homeward` again and reopen <http://127.0.0.1:8787>. Unfinished items return to the queue and partial files resume or restart safely. A file only receives its final name after its size and, when Amazon reports one, MD5 match.
- **Verify or repair files:** On **Settings**, choose **Verify archive** to recheck saved files. If any are missing, wrong-size, or mismatched, choose **Requeue … for download** and resume. Healthy files are never touched, and replacements use numbered sibling names.

`make fake` builds `bin/fakeamazon`, the synthetic Amazon API used for development and demos.

### Try it without an Amazon account

```bash
make demo
```

This starts the fake Amazon API on port `8788` and Homeward on <http://127.0.0.1:8787> with a synthetic 164-file library. Paste these demo cookies on the connect screen:

```text
session-id=demo; ubid-main=demo; at-main=demo
```

Demo state lands in `.demo/` and is gitignored.

### Options

| Flag | Environment variable | Default | Purpose |
| --- | --- | --- | --- |
| `--addr` | `HOMEWARD_ADDR` | `127.0.0.1:8787` | Address for the web interface |
| `--data` | `HOMEWARD_DATA_DIR` | `./data` | SQLite database and saved Amazon session |
| `--photos` | `HOMEWARD_PHOTOS_DIR` | `./photos` | Destination for the archive |
| `--request-delay` | `HOMEWARD_REQUEST_DELAY` | `120ms` | Pause between Amazon catalog requests |
| `--auth-mode` | `HOMEWARD_AUTH_MODE` | `none` | Browser authentication: `none` on loopback, `password`, or `proxy`. Non-loopback binds require `password` or `proxy`. |
| `--trusted-proxies` | `HOMEWARD_TRUSTED_PROXIES` | *(empty)* | Comma-separated IPs/CIDRs allowed to supply proxy auth and forwarded headers |
| `--proxy-user-header` | `HOMEWARD_PROXY_USER_HEADER` | `X-Forwarded-User` | Header carrying the signed-in user in proxy mode |
| `--session-ttl` | `HOMEWARD_SESSION_TTL` | `168h` | Browser session lifetime in password mode |
| `--public-url` | `HOMEWARD_PUBLIC_URL` | *(empty)* | External HTTPS base URL for future OAuth callbacks (for example `https://homeward.example.com`) |
| `--amazon-api-base` | `HOMEWARD_AMAZON_API_BASE` | *(production hosts)* | Development override for the Amazon API base |
| `--download-base` | `HOMEWARD_DOWNLOAD_BASE` | *(production hosts)* | Development override for the download host |

`--request-delay` accepts a Go duration (`120ms`, `1s`) or a number of milliseconds. The optional `HOMEWARD_AUTH_PASSWORD` environment variable sets or rotates the password in password mode; it is hashed before being stored. See [`docs/deploy/authentication.md`](docs/deploy/authentication.md) for password and trusted-proxy setups.

## Docker

A multi-architecture image (`linux/amd64` and `linux/arm64`) is published to GitHub Container Registry:

```bash
docker pull ghcr.io/sbolen/homeward:latest
```

Or use the included [`docker-compose.yml`](docker-compose.yml):

```bash
docker compose up -d
```

Open <http://127.0.0.1:8787>. On the first visit, create the password for the web interface. The Compose example binds to loopback only, uses named volumes, and enables password authentication by default.

| Image tag | Meaning |
| --- | --- |
| `latest` | Most recent stable release |
| `X.Y.Z` | Exact release, for example `0.3.0` — recommended for always-on installs |
| `X.Y` | Latest patch in a minor line |
| `sha-<short>` | Commit-specific build |

The container runs as **UID/GID `1000:1000`** by default, listens on `0.0.0.0:8787`, includes a `/api/health` healthcheck, and writes only to its two volumes. For Unraid-style ownership, start with `--user 0:0` and set `PUID`/`PGID`; the entrypoint fixes ownership then drops privileges before running Homeward as that user.

| Volume | Purpose |
| --- | --- |
| `/config` | SQLite catalog, settings, and saved Amazon session |
| `/photos` | Downloaded originals and hidden workspace state |

| Environment variable | Image default | Purpose |
| --- | --- | --- |
| `HOMEWARD_ADDR` | `0.0.0.0:8787` | Listen address inside the container |
| `HOMEWARD_DATA_DIR` | `/config` | State directory |
| `HOMEWARD_PHOTOS_DIR` | `/photos` | Archive directory |
| `HOMEWARD_AUTH_MODE` | `password` | Browser auth: `password`, `proxy`, or `none` (container binding `0.0.0.0` requires `password` or `proxy`) |
| `HOMEWARD_AUTH_PASSWORD` | *(unset)* | Optional initial or rotating password, at least 10 characters; hashed at rest |
| `HOMEWARD_SESSION_TTL` | `168h` | Browser session lifetime in password mode |
| `HOMEWARD_TRUSTED_PROXIES` | *(unset)* | Required for `proxy` mode; comma-separated proxy IPs/CIDRs |
| `HOMEWARD_PROXY_USER_HEADER` | `X-Forwarded-User` | Identity header trusted from configured proxies |
| `HOMEWARD_PUBLIC_URL` | *(unset)* | External HTTPS base URL for future OAuth callbacks |
| `HOMEWARD_REQUEST_DELAY` | `120ms` | Delay between Amazon catalog requests |
| `TZ` | `UTC` | Timezone for logs and timestamps |
| `PUID` / `PGID` / `UMASK` | `1000` / `1000` / `022` with root init | Ownership mapping when started with `--user 0:0` |

To upgrade, back up `/config/homeward.db`, set the desired version tag, then run `docker compose pull && docker compose up -d`. The catalog, Amazon session, settings, and photos live in `/config` and `/photos`, so they survive image updates. Browser sessions are held in memory, so you will sign in again after replacing the container. Database migrations run automatically at startup.

**Exposing beyond loopback:** the container enables password authentication by default and asks you to create a password on first visit. Use HTTPS and keep the host port bound to `127.0.0.1` until authentication and TLS are configured; never publish port `8787` directly to the internet without them. For SSO or an existing auth gateway, use `HOMEWARD_AUTH_MODE=proxy` with explicit `HOMEWARD_TRUSTED_PROXIES` and see [`docs/deploy/authentication.md`](docs/deploy/authentication.md).

See [`docs/deploy/docker.md`](docs/deploy/docker.md) for bind-mount permissions, backups, local builds, multi-architecture builds, and troubleshooting. Unraid users can start with the [Unraid guide](docs/deploy/unraid.md) and [`unraid/homeward.xml`](unraid/homeward.xml). For putting Homeward behind HTTPS, see the tested [Caddy, Nginx Proxy Manager, and Traefik examples](docs/deploy/reverse-proxy.md).

## How it works

```mermaid
flowchart LR
  A[Browser session cookies] --> B[Amazon Photos web endpoints]
  B --> C[(SQLite catalog)]
  C --> D[Bounded worker pool]
  D --> E[.homeward/parts/*.part]
  E -->|size verified; MD5 when reported| F[photos/YYYY/MM/original-name]
  D --> C
  F --> G[Embedded React UI]
  C --> G
```

1. **Connect.** The pasted header (or a JSON cookie export) is reduced to `session-id`, `ubid-*`, and `at-*` for the chosen marketplace. Homeward resolves the Photos web app id, the account owner id, and the regional download host, then verifies access with a one-item search. Nothing is saved unless that check passes.
2. **Count.** `/drive/v1/search` is queried with `type:(PHOTOS OR VIDEOS)`, sorted by upload date. A library covering many years starts as wide date windows; any window reporting more than 4,000 items is split in half recursively, down to one-minute windows, and very dense windows paginate. Everything is deduplicated by node id and the final total is checked against Amazon's own count. Where Amazon exposes them, the scan also reads folder nodes, album collections, descriptions, and favorite flags; optional metadata failures become scan warnings instead of losing the media inventory.
3. **Plan.** Paths are assigned deterministically as `YYYY/MM/<sanitized original name>`. Capture date wins over upload date, and undated files go to `unknown/`. Same-day duplicate names both receive a short node-id suffix instead of overwriting each other.
4. **Download.** A small worker pool (3 by default, configurable 1–8) requests signed original downloads. Files stream into `<photos>/.homeward/parts/`. Interrupted files resume with `Range: bytes=N-`; servers that ignore Range restart cleanly. Retryable network, throttling, and server errors back off with jitter. Amazon 401s pause the run as `auth_required` instead of hammering the API.
5. **Verify and file.** A file is renamed to its real name only after its byte count matches and, when Amazon provides one, its MD5 matches. MD5 mismatches discard the part and retry fresh. Each saved item records its verification level: `size+md5` when a digest was checked, otherwise `size-only`. Missing digests never block a download. If a different file already occupies the destination, a numbered sibling such as `IMG (2).JPG` is chosen and the catalog is updated.
6. **Record and export.** Every finished file, failure, milestone, and run is recorded with checksum coverage. Albums, original folders, descriptions, and favorites are stored in normalized catalog tables; a rescan replaces those memberships without touching files or duplicating items. Completed items stay done as long as their remote size/checksum is unchanged; items that disappeared from Amazon stay on disk and in the database but leave the active catalog. The current catalog can be exported as a versioned [manifest](docs/manifest.md) in JSON or CSV, including album and folder membership.

### Archive layout

```text
photos/
  2024/
    05/
      IMG_1234.HEIC
      PXL_20240518_143022.jpg
  2023/
    11/
      VID_20231102_101500.mp4
  unknown/
    scan-0042.jpg
  .homeward/                  # hidden workspace
    parts/
      <node-id>.part
data/
  homeward.db                 # catalog, runs, events, settings
  session.json                # saved session cookies, mode 0600
```

- Original bytes are never recompressed, transcoded, or stripped of metadata.
- HEIC, RAW, Live Photo components, and videos are downloaded exactly as Amazon stores them.
- Files are organized by date. Album membership, original folder paths, descriptions, and favorites are preserved as catalog metadata and in the manifest, not duplicated as extra files.

## Security and privacy

Homeward is designed for a **single user on a private machine**. Password or trusted-proxy authentication can protect it on a LAN or behind a reverse proxy, but keep it on loopback until you configure authentication and TLS. See [`docs/deploy/authentication.md`](docs/deploy/authentication.md) and the [reverse proxy and TLS guide](docs/deploy/reverse-proxy.md).

- The server binds `127.0.0.1:8787` by default and runs without browser authentication only on loopback. Binding to any other address requires `HOMEWARD_AUTH_MODE=password` or `HOMEWARD_AUTH_MODE=proxy`; startup fails otherwise.
- Password mode hashes the password with PBKDF2-HMAC-SHA256 and a random salt before saving it in SQLite. Browser cookies are `HttpOnly`, `SameSite=Lax`, and `Secure` on HTTPS. Failed logins are throttled.
- Proxy mode trusts the configured identity header only from explicitly listed proxy IPs/CIDRs; missing or untrusted headers receive `401`. `X-Forwarded-*` headers are honored only from trusted proxies.
- Application pages, static assets, API routes, and manifest downloads require authentication in password or proxy mode. `/api/health` stays public for container healthchecks.
- Amazon session cookies are stored only in `<data>/session.json` with owner-only permissions. They are never included in API responses, events, or logs.
- Cookies are sent only to the connected Amazon domain. Redirects to download CDNs strip `Cookie`, `x-amzn-sessionid`, `x-amz-clouddrive-appid`, and `x-requested-with`.
- State-changing API calls reject cross-origin `Origin` headers and `Sec-Fetch-Site: cross-site`.
- The embedded app is served with a strict Content Security Policy, `X-Frame-Options: DENY`, and `nosniff`.
- There is no telemetry and no third-party network access. Fonts and icons are bundled locally.
- A pasted cookie header is a bearer credential for the whole Amazon account. Only archive an account you own or are explicitly authorized to access, use a private browser window when copying cookies, and click **Disconnect** (or log out of Amazon) when finished.

## Scope and known limitations

- **Unofficial API.** Amazon has no public Photos API. Homeward uses the same private endpoints as the web app; Amazon can change, throttle, or block them without notice. The API layer is isolated in `internal/amazon` so it can be repaired in one place.
- **Owned active library only.** Family Vault items and albums that are merely shared with another account are not listed. Trash is excluded. Photos and videos are included; other Drive documents are not.
- **Session expiry.** Browser sessions can expire during a long archive. Homeward stops safely with a **Reconnect** prompt; reconnecting with fresh cookies from the same account lets the run resume.
- **Checksums when available.** Size is always verified. MD5 is verified whenever Amazon's node metadata includes it; if Amazon omits a digest, the file is recorded as `size-only` and Homeward does not claim hash verification for it. The overview shows how many saved files have MD5 coverage.
- **Date-based file layout only.** Files stay under `YYYY/MM/`. Original folders and albums are preserved as catalog/manifest metadata, not recreated as archive directories.
- **Live validation is substantial, not a full-library archive.** On `amazon.com`, connection, full-library inventory, pause/resume/stop, real Range resume, a real 401/reconnect cycle, post-reconnect partial-video recovery, metadata capture, and a continuous live scale run have passed. The scale run added 5,110 files (~15.16 GB), including 114 new videos, with zero failures in 14m 20s; the final archive is 6,216 files (~17.71 GB, 117 videos), all verified by `size+md5`, and a full archive verification found 6,216 healthy with no missing, wrong-size, or mismatched files. The live library exposed 986 folders, 22 albums, and 17 favorites; no non-empty descriptions were present, so that field is covered only by synthetic fixtures. The remaining 37,444 catalog items stay queued locally, and a complete full-library run and non-US marketplaces remain unverified. This evidence satisfies the Amazon stability gate in [`docs/stability.md`](docs/stability.md). See [the live validation notes](docs/research/amazon-live.md).

## Development

```text
cmd/
  homeward/           production server binary
  fakeamazon/         synthetic Amazon API for demos and development
internal/
  amazon/             cookie handling and the read-only Amazon Photos client
  app/                orchestration, jobs, state, HTTP API, embedded UI serving
  archive/            filename sanitizing, date layout, path safety, MD5
  fakeamazon/         fake Amazon API and synthetic library generator
  store/              SQLite catalog, runs, events, settings
web/
  src/                React + TypeScript interface
  embed.go            go:embed wrapper for web/dist
docs/screenshots/     README images (generated against the demo library)
```

### Useful commands

```bash
make build        # build frontend, embed it, produce bin/homeward
make test         # go test ./... plus frontend typecheck
make test-go      # Go unit + integration tests
make test-web     # TypeScript typecheck
make demo         # fake Amazon API + Homeward in demo mode
make dev          # run the Go server with an existing frontend build
make dev-ui       # Vite dev server on :5173, proxying /api to :8787
make fmt          # gofmt
make clean        # remove build output and demo state
```

For hot-reloading UI work, run `make demo` in one terminal (or `go run ./cmd/fakeamazon` plus the server with the two base-URL overrides) and `make dev-ui` in another. Vite proxies `/api` to `127.0.0.1:8787`.

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the PR checklist, security expectations, and the opt-in live-account smoke workflow (secret setup, rotation, and failure handling).

The test suite includes an end-to-end flow over the HTTP API: connect, scan with adaptive date windows, folder/album/description/favorite capture, overlapping album memberships without duplicate downloads, album-filtered library queries, checksum verification with and without remote MD5, manifest JSON/CSV export, archive verify/repair for missing/wrong-size/corrupted files, an abrupt SIGKILL/restart recovery test against the real server binary, non-destructive collision handling, session expiry, failed-file retry, account switching, CSRF rejection, CSP headers, low-space refusal before writing, and session-file permissions. None of it needs an Amazon account.

## Later phases

The authoritative priority order and issue-level backlog live in the pinned [Roadmap issue #31](https://github.com/sbolen/homeward/issues/31). Milestones are sequential and governed by the stability gates in [`docs/stability.md`](docs/stability.md):

1. **v0.2 · Amazon stable** — complete; live validation, correctness, and the stability gate are signed off
2. **v0.3 · Docker & Unraid** — multi-arch image, authentication, Unraid template, and deployment guides
3. **v0.4 · Multi-source foundation** — provider interface, source-scoped persistence and UI, OAuth framework
4. **v0.5 · Flickr** — OAuth 1.0a connection, catalog enumeration, originals, metadata, and contract tests
5. **Later · More providers** — Google Photos Takeout import, iCloud import, Dropbox, OneDrive, Google Drive, SmugMug/pCloud evaluation

Planned after this initial local build:

- **Docker image and Unraid template** — multi-stage build, one container, `/config` and `/photos` volumes, PUID/PGID friendly, healthcheck, amd64/arm64.
- **Access control for container deployments** — a login or proxy-auth mode, trusted-proxy handling, and TLS guidance before binding beyond localhost.
- **Optional sidecar metadata** — write per-file JSON sidecars alongside originals if users want metadata next to files instead of only in the catalog and manifest.
- **Release automation** — cross-platform binaries, checksums, signed images, and live-account smoke tests.
- **Linux and Windows polish** — free-space reporting on Windows is currently unavailable.

## License

[MIT](LICENSE) © 2026 Stephen Bolen.

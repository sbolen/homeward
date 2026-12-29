# Homeward

Homeward copies an Amazon Photos library to local folders. It counts the whole library first, downloads each original photo and video, verifies every file before assigning its final name, and never changes anything in Amazon Photos.

It runs as one Go binary with the web interface embedded and keeps its catalog in local SQLite. Its only network connection is to Amazon. There is no Homeward account, cloud service, or telemetry in between.

Project website: <https://homeward.photos>. The landing page, install guide, documentation, FAQ, and feature list live in [`site/`](site/).

[![Support me on Ko-fi](https://img.shields.io/badge/Support%20me%20on%20Ko--fi-c2410c?style=for-the-badge&logo=kofi&logoColor=ffffff)](https://ko-fi.com/O8H12DAZOK)

![Homeward Overview page showing library totals, free space, and archive controls for the synthetic demo library](docs/screenshots/overview.png)

> **Current release (v0.3.1) and unofficial.** Homeward is not affiliated with Amazon. It uses the private web endpoints the browser client uses as of December 2026. Amazon can change, throttle, or block those endpoints without notice. On `amazon.com`, live tests have covered browser-session connection, full-library inventory, pause, resume, stop, Range resume, a `401` reconnect, post-reconnect video recovery, metadata capture, and a continuous scale run. The test archive holds 6,216 originals (17.71 GB, including 117 videos), all recorded as `size+md5`, and full archive verification found all 6,216 healthy. The scale run added 5,110 files (15.16 GB) with zero failures. Metadata capture found 986 folders, 22 albums, and 17 favorites; the test library had no descriptions set. A complete full-library run and non-US marketplaces remain unvalidated. Test on a small set before relying on it for a whole library. The Amazon stability gate is signed off in [`docs/stability.md`](docs/stability.md); recorded figures and caveats are in [the live validation notes](docs/research/amazon-live.md).

## What it does

Homeward connects with a browser session instead of an Amazon password. Copy a signed-in Photos request with **Copy as cURL** in your browser's developer tools and paste it into Homeward; the raw `Cookie` request header and JSON cookie exports are also accepted. Homeward keeps only `session-id`, `ubid-*`, and `at-*` for the chosen marketplace, stores them in a `0600` file on the server, and never returns them to the browser. Per-browser steps are in [`docs/connect.md`](docs/connect.md).

The count runs before any download. Homeward queries upload dates in adaptive windows, splits windows above 4,000 items down to one-minute ranges, paginates dense ranges, deduplicates by node id, and compares its total with Amazon's own count. Folder nodes, albums, descriptions, and favorites are captured when Amazon exposes them. If metadata lookup fails, the scan records a warning and keeps the inventory.

Downloads stream into hidden `.part` files under `.homeward/parts/`. A file is renamed to `YYYY/MM/original-name.ext` only after its byte count matches and, when Amazon reports a digest, its MD5 matches. Every saved item records its verification level as `size+md5` or `size-only`, and the overview, library table, run history, and manifest report that coverage.

A few behaviors matter in daily use:

- **Interruptions are expected.** Pause, stop, restart, or lose connectivity. Finished files are skipped, partial files resume with `Range: bytes=N-`, and retryable errors back off with jitter. Amazon `401` responses pause the run as `auth_required` instead of retrying in a loop.
- **Homeward is read-only toward Amazon.** It has no upload, delete, move, rename, or trash calls. Local files are never overwritten: if a name is taken, Homeward uses a numbered sibling such as `IMG (2).JPG`.
- **Albums and folders stay as metadata.** Original folder paths, album membership, descriptions, and favorites live in the catalog and manifest. Files are never duplicated per album, and the Library filters by album.
- **Repair touches only damage.** Archive verification rechecks saved files against the catalog (size always, MD5 where recorded), reports healthy, size-only, missing, wrong-size, and checksum-mismatch counts, and requeues damaged items. Healthy files are left alone. Damaged files stay on disk, and replacements use numbered sibling names.
- **Crashes are recoverable.** Killing the server mid-transfer and restarting keeps partial files, marks the interrupted run accurately, returns unfinished items to the queue, and avoids corrupt or duplicate final files. A subprocess SIGKILL integration test covers this path.
- **The catalog exports cleanly.** Download the active catalog as a versioned JSON or CSV manifest with archive path, size, source checksum, verification level, albums, folders, descriptions, favorites, dates, and status. See [`docs/manifest.md`](docs/manifest.md).

SQLite tracks the catalog, per-file state, run history, and a live activity feed. The overview shows free space, the shape of the library by year, and items that need attention before a run starts. The React interface is embedded with `go:embed`, so production needs no Node.js runtime or separate database server.

### Screenshots

All screenshots use the synthetic 164-file demo library.

| Connect dialog | Download progress |
| --- | --- |
| ![Connect dialog for choosing a marketplace and pasting a Copy as cURL request or Cookie header](docs/screenshots/connect.png) | ![Download progress with active transfers, speed, and completed file counts](docs/screenshots/downloading.png) |

| Counted library | Library table |
| --- | --- |
| ![Ready-to-download screen showing the counted library size and free space](docs/screenshots/ready.png) | ![Library table with search, album filter, and per-file verification levels](docs/screenshots/library.png) |

## Quick start

Build with Go 1.26+ and Node.js 22.12+. Node is needed only for the frontend build; `make` installs its dependencies with `npm ci` and embeds the output into the binary.

```bash
make build
./bin/homeward
```

Open <http://127.0.0.1:8787>.

1. Click **Connect Amazon Photos**.
2. Choose the marketplace where the library lives, such as `amazon.com`, `amazon.co.uk`, or `amazon.de`.
3. Sign in to the account that owns the library in a private browser window, open Developer Tools → Network, reload Photos, right-click a request to the Amazon host, and choose **Copy** → **Copy as cURL**. Paste it into Homeward. The [per-browser connection guide](docs/connect.md) covers Chrome, Edge, Brave, Arc, Firefox, and Safari.
4. Click **Count the library**, review the count and size, then click **Start download**.

### Pause, stop, reconnect, and recovery

- **Pause and resume.** Use **Pause** on the Overview page. Open transfers close cleanly, partial files wait in the hidden workspace, and **Resume download** continues from the last byte. Finished files are skipped.
- **Stop a run.** **Stop run** ends the current run, keeps every finished file, and leaves the remaining items queued. **Start download** continues the queue later.
- **Reconnect after session expiry.** When Amazon ends the session, the run stops with an `auth_required` message and the UI asks you to reconnect. Paste fresh cookies for the same account, then resume. The catalog, saved files, and queue stay intact.
- **Recover after a restart or crash.** Start `./bin/homeward` again and reopen <http://127.0.0.1:8787>. Unfinished items return to the queue, and partial files resume or restart safely. A file receives its final name only after its size and, when Amazon reports one, MD5 match.
- **Verify or repair files.** On **Settings**, choose **Verify archive** to recheck saved files. If any are missing, wrong-size, or mismatched, choose **Requeue … for download** and resume. Healthy files are untouched, and replacements use numbered sibling names.

`make fake` builds `bin/fakeamazon`, the synthetic Amazon API used for development and demos.

### Try it without an Amazon account

```bash
make demo
```

The demo starts the fake Amazon API on port `8788` and Homeward on <http://127.0.0.1:8787> with a 164-file synthetic library. Paste these demo cookies on the connect screen:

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
| `--trusted-proxies` | `HOMEWARD_TRUSTED_PROXIES` | *(empty)* | Comma-separated IPs or CIDRs allowed to supply proxy auth and forwarded headers |
| `--proxy-user-header` | `HOMEWARD_PROXY_USER_HEADER` | `X-Forwarded-User` | Header carrying the signed-in user in proxy mode |
| `--session-ttl` | `HOMEWARD_SESSION_TTL` | `168h` | Browser session lifetime in password mode |
| `--public-url` | `HOMEWARD_PUBLIC_URL` | *(empty)* | External HTTPS base URL for future OAuth callbacks, such as `https://homeward.example.com` |
| `--amazon-api-base` | `HOMEWARD_AMAZON_API_BASE` | *(production hosts)* | Development override for the Amazon API base |
| `--download-base` | `HOMEWARD_DOWNLOAD_BASE` | *(production hosts)* | Development override for the download host |

`--request-delay` accepts a Go duration (`120ms`, `1s`) or a number of milliseconds. `HOMEWARD_AUTH_PASSWORD` sets or rotates the password in password mode; it is hashed before storage. Password recovery and trusted-proxy setup are covered in [`docs/deploy/authentication.md`](docs/deploy/authentication.md).

## Docker

A multi-architecture image (`linux/amd64`, `linux/arm64`) is published to GitHub Container Registry. The current stable release is `0.3.1`, and `latest` tracks the latest stable release:

```bash
docker pull ghcr.io/sbolen/homeward:latest
```

The included [`docker-compose.yml`](docker-compose.yml) defaults to `latest`:

```bash
docker compose up -d
```

Pin an exact version for always-on installs if you want to control upgrades:

```bash
HOMEWARD_IMAGE=ghcr.io/sbolen/homeward:0.3.1 docker compose up -d
```

Open <http://127.0.0.1:8787> and create the web interface password on the first visit. The Compose file binds to loopback only, uses named volumes, and enables password authentication by default.

| Image tag | Meaning |
| --- | --- |
| `latest` | Latest stable release; currently `0.3.1` |
| `X.Y.Z` | Exact release, such as `0.3.1` for always-on installs |
| `X.Y` | Latest patch in a minor line |
| `sha-<short>` | Commit-specific build |

The container runs as **UID/GID `1000:1000`** by default, listens on `0.0.0.0:8787`, checks `/api/health` in its healthcheck, and writes only to its two volumes. For Unraid-style ownership, start with `--user 0:0` and set `PUID` and `PGID`. The entrypoint fixes ownership, then drops privileges before running Homeward as that user.

| Volume | Purpose |
| --- | --- |
| `/config` | SQLite catalog, settings, password hash, and saved Amazon session |
| `/photos` | Downloaded originals and hidden workspace state |

| Environment variable | Image default | Purpose |
| --- | --- | --- |
| `HOMEWARD_ADDR` | `0.0.0.0:8787` | Listen address inside the container |
| `HOMEWARD_DATA_DIR` | `/config` | State directory |
| `HOMEWARD_PHOTOS_DIR` | `/photos` | Archive directory |
| `HOMEWARD_AUTH_MODE` | `password` | Browser auth: `password`, `proxy`, or `none` (a `0.0.0.0` bind requires `password` or `proxy`) |
| `HOMEWARD_AUTH_PASSWORD` | *(unset)* | Optional initial or rotating password, at least 10 characters, hashed at rest |
| `HOMEWARD_SESSION_TTL` | `168h` | Browser session lifetime in password mode |
| `HOMEWARD_TRUSTED_PROXIES` | *(unset)* | Required for `proxy` mode; comma-separated proxy IPs or CIDRs |
| `HOMEWARD_PROXY_USER_HEADER` | `X-Forwarded-User` | Identity header trusted from configured proxies |
| `HOMEWARD_PUBLIC_URL` | *(unset)* | External HTTPS base URL for future OAuth callbacks |
| `HOMEWARD_REQUEST_DELAY` | `120ms` | Delay between Amazon catalog requests |
| `TZ` | `UTC` | Timezone for logs and timestamps |
| `PUID`, `PGID`, and `UMASK` | `1000`, `1000`, and `022` with root init | Ownership mapping when started with `--user 0:0` |

To upgrade, back up `/config/homeward.db`, set the image tag, and run `docker compose pull && docker compose up -d`. Database migrations run at startup. The catalog, Amazon session, settings, and photos live in `/config` and `/photos` and survive image updates. Browser sessions are held in memory, so replacing the container signs you out.

**Exposing beyond loopback.** The container enables password authentication and asks you to create a password on first visit. Configure HTTPS and keep the host port bound to `127.0.0.1` until authentication and TLS are ready. Do not publish port `8787` directly to the internet. For SSO or an existing auth gateway, set `HOMEWARD_AUTH_MODE=proxy` with explicit `HOMEWARD_TRUSTED_PROXIES`; see [`docs/deploy/authentication.md`](docs/deploy/authentication.md).

More detail is in [`docs/deploy/docker.md`](docs/deploy/docker.md) for bind-mount permissions, backups, local builds, multi-architecture builds, and troubleshooting. Unraid users can start with the [Unraid guide](docs/deploy/unraid.md) and [`unraid/homeward.xml`](unraid/homeward.xml). For HTTPS, see the tested [Caddy, Nginx Proxy Manager, and Traefik examples](docs/deploy/reverse-proxy.md).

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

1. **Connect.** Homeward extracts cookies from a pasted **Copy as cURL** command, raw `Cookie` header, or JSON cookie export, and reduces them to `session-id`, `ubid-*`, and `at-*` for the chosen marketplace. It resolves the Photos web app id, the account owner id, and the regional download host, then checks access with a one-item search. It saves nothing unless that check passes.
2. **Count.** Homeward queries `/drive/v1/search` with `type:(PHOTOS OR VIDEOS)`, sorted by upload date. A multi-year library starts as wide date windows. Any window reporting more than 4,000 items splits in half recursively down to one-minute windows, and dense windows paginate. Results are deduplicated by node id, and the total is checked against Amazon's own count. Where Amazon exposes them, the scan reads folder nodes, album collections, descriptions, and favorite flags. Metadata errors become scan warnings and do not stop the media inventory.
3. **Plan.** Paths are assigned deterministically as `YYYY/MM/<sanitized original name>`. Capture date takes priority over upload date, and undated files go to `unknown/`. Duplicate names on the same day both receive a short node-id suffix instead of overwriting each other.
4. **Download.** A worker pool of three by default (configurable from 1 to 8) requests signed originals. Files stream into `<photos>/.homeward/parts/`. Interrupted transfers resume with `Range: bytes=N-`; servers that ignore Range restart cleanly. Retryable network, throttling, and server errors back off with jitter. Amazon `401` responses pause the run as `auth_required` instead of retrying in a loop.
5. **Verify and file.** A file is renamed only after its byte count matches and, when Amazon provides one, its MD5 matches. An MD5 mismatch discards the part and retries from the start. Each saved item records `size+md5` when a digest was checked, otherwise `size-only`. A missing digest does not block a download. If a different file already has the destination name, Homeward picks a numbered sibling such as `IMG (2).JPG` and updates the catalog.
6. **Record and export.** Homeward records every finished file, failure, milestone, and run with checksum coverage. Albums, original folders, descriptions, and favorites are stored in normalized catalog tables. A rescan replaces memberships without touching files or duplicating items. Completed items stay done while their remote size and checksum are unchanged. Items that disappear from Amazon stay on disk and in the database but leave the active catalog. The active catalog exports as a versioned [manifest](docs/manifest.md) in JSON or CSV, including album and folder membership.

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

Original bytes are not recompressed, transcoded, or stripped of metadata. HEIC, RAW, Live Photo components, and videos are downloaded as Amazon stores them. Files are organized by date. Album membership, original folder paths, descriptions, and favorites remain catalog metadata and manifest fields, not extra files or directories.

## Security and privacy

Homeward targets a single user on a private machine. Password or trusted-proxy authentication can protect it on a LAN or behind a reverse proxy. Keep it on loopback until authentication and TLS are configured. See [`docs/deploy/authentication.md`](docs/deploy/authentication.md) and the [reverse proxy and TLS guide](docs/deploy/reverse-proxy.md).

- The server binds `127.0.0.1:8787` by default and runs without browser authentication only on loopback. Binding to any other address requires `HOMEWARD_AUTH_MODE=password` or `HOMEWARD_AUTH_MODE=proxy`; startup fails otherwise.
- Password mode hashes the password with PBKDF2-HMAC-SHA256 and a random salt before saving it in SQLite. Session cookies use `HttpOnly`, `SameSite=Lax`, and `Secure` on HTTPS. Failed logins are throttled.
- Proxy mode trusts the configured identity header only from listed proxy IPs or CIDRs. Missing or untrusted headers receive `401`. `X-Forwarded-*` headers are honored only from trusted proxies.
- Application pages, static assets, API routes, and manifest downloads require authentication in password or proxy mode. `/api/health` stays public for container healthchecks.
- Amazon session cookies live only in `<data>/session.json` with owner-only permissions. They are never included in API responses, events, or logs.
- Cookies are sent only to the connected Amazon domain. Redirects to download CDNs strip `Cookie`, `x-amzn-sessionid`, `x-amz-clouddrive-appid`, and `x-requested-with`.
- State-changing API calls reject cross-origin `Origin` headers and `Sec-Fetch-Site: cross-site`.
- The embedded app is served with a strict Content Security Policy, `X-Frame-Options: DENY`, and `nosniff`.
- Homeward has no telemetry and makes no third-party network calls. Fonts and icons are bundled locally.
- Treat a pasted cURL command, cookie header, or cookie export like a password for the whole Amazon account. Archive only an account you own or are authorized to access, copy it in a private browser window, and click **Disconnect** (or sign out of Amazon) when finished.

## Scope and known limitations

- **Unofficial API.** Amazon has no public Photos API. Homeward uses the same private endpoints as the web app. Amazon can change, throttle, or block them without notice. The API layer lives in `internal/amazon` so changes stay in one place.
- **Owned active library only.** Family Vault items and albums shared from another account are excluded, along with trash and other Drive documents. Photos and videos are included.
- **Session expiry.** Browser sessions expire during long archives. Homeward stops with a **Reconnect** prompt; fresh cookies for the same account let the run resume.
- **Checksums depend on Amazon metadata.** Size is always verified. MD5 is verified only when Amazon's node metadata includes a digest; otherwise the item is recorded as `size-only`, and Homeward does not claim hash verification for it. The overview shows MD5 coverage across saved files.
- **Date-based layout only.** Files stay under `YYYY/MM/`. Original folders and albums remain metadata in the catalog and manifest, not archive directories.
- **Validation was not a full-library archive.** On `amazon.com`, live tests passed for connection, full-library inventory, pause, resume, stop, Range resume, a `401` reconnect, post-reconnect partial-video recovery, metadata capture, and a continuous scale run. The scale run added 5,110 files (15.16 GB) including 114 videos with zero failures in 14m 20s. The final archive holds 6,216 files (17.71 GB, 117 videos), all verified by `size+md5`, and full archive verification found 6,216 healthy files. The live library exposed 986 folders, 22 albums, and 17 favorites; it had no non-empty descriptions, so synthetic fixtures cover that field. The remaining 37,444 catalog items stayed queued locally. Non-US marketplaces remain unvalidated. The Amazon stability gate is satisfied in [`docs/stability.md`](docs/stability.md); see [the live validation notes](docs/research/amazon-live.md) for the raw figures.
- **Windows free-space reporting is unavailable.** Other platforms report available space before a run starts.

## Development

```text
cmd/
  homeward/           production server binary
  fakeamazon/         synthetic Amazon API for demos and development
  smoke/              count-only live smoke probe used by CI
internal/
  amazon/             cookie handling and the read-only Amazon Photos client
  app/                orchestration, jobs, state, HTTP API, embedded UI serving
  archive/            filename sanitizing, date layout, path safety, MD5
  fakeamazon/         fake Amazon API and synthetic library generator
  store/              SQLite catalog, runs, events, settings
web/
  src/                React + TypeScript interface
  embed.go            go:embed wrapper for web/dist
site/                 static website for homeward.photos
unraid/               Unraid template XML and icon PNG
docs/                 deployment, research, and manifest documentation
```

### Useful commands

```bash
make build        # build frontend, embed it, produce bin/homeward
make test         # go test ./... plus frontend typecheck
make test-go      # Go unit and integration tests
make test-web     # TypeScript typecheck
make demo         # fake Amazon API + Homeward in demo mode
make dev          # run the Go server with an existing frontend build
make dev-ui       # Vite dev server on :5173, proxying /api to :8787
make fmt          # gofmt
make clean        # remove build output and demo state
```

For hot-reloading UI work, run `make demo` in one terminal and `make dev-ui` in another. Vite proxies `/api` to `127.0.0.1:8787`. Alternatively, run `go run ./cmd/fakeamazon` plus the server with the two base-URL overrides in place of `make demo`.

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the PR checklist, security expectations, and the opt-in live-account smoke workflow.

The test suite includes an end-to-end HTTP API flow with no Amazon account: connect, adaptive-window scan, folder, album, description, and favorite capture; overlapping album memberships without duplicate downloads; album-filtered library queries; checksum verification with and without remote MD5; manifest JSON and CSV export; archive verify and repair for missing, wrong-size, and corrupted files; abrupt SIGKILL restart recovery against the real server binary; non-destructive collision handling; session expiry; failed-file retry; account switching; CSRF rejection; CSP headers; low-space refusal before writing; and session-file permissions.

## Roadmap

The authoritative priority order and issue-level backlog are in pinned [Roadmap issue #31](https://github.com/sbolen/homeward/issues/31). Milestones are sequential and governed by the stability gates in [`docs/stability.md`](docs/stability.md):

1. **v0.2, Amazon stable:** complete. Live validation, correctness, and the stability gate are signed off.
2. **v0.3, Docker and Unraid:** complete. The stable `v0.3.0` release, multi-architecture image, both authentication modes, reverse-proxy guides, and Unraid template are validated, including real Unraid-host install, restart, and image-update persistence.
3. **v0.4, Multi-source foundation:** planned, not started. Provider interface, source-scoped storage and UI, and an OAuth framework.
4. **v0.5, Flickr:** planned. OAuth 1.0a connection, catalog enumeration, originals, metadata, and contract tests.
5. **Later, more providers:** Google Photos Takeout import, iCloud import, Dropbox, OneDrive, Google Drive, SmugMug, and pCloud.
6. **Later, integrations and connection helpers:** a background Immich upload target (#32) and a first-party Chrome and Firefox extension for one-click Amazon session copy (#34).

Still planned:

- Optional per-file JSON sidecars alongside originals for people who want metadata next to files instead of only in the catalog and manifest.
- Release automation for cross-platform binaries, checksums, signed images, and live-account smoke tests.
- Linux and Windows improvements, including free-space reporting on Windows.

## License

[MIT](LICENSE) © 2026 Stephen Bolen.

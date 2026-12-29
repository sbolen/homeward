# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

People who own an Amazon Photos library and want a durable local copy: self-hosters, home-lab and Unraid users, and privacy-minded families archiving photos and videos they already have access to. They run Homeward on a personal machine, NAS, or home server, usually through a browser on the same network.

[Inferred from the user's brief: the new marketing and documentation website at homeward.photos serves prospective self-hosters evaluating the project, plus existing users looking for install steps, documentation, and current feature status.]

## Product Purpose

Homeward is a small, self-hosted web app that counts an entire Amazon Photos library, then brings every original photo and video to folders the user controls — verified, resumable, and read-only. Success means a user can understand the project quickly, trust what it does with their library, and reach a working install without guesswork.

## Positioning

It owns the whole archive path in one portable Go binary with an embedded React interface and local SQLite state: browser-session connection, full-library inventory compared against Amazon's own count, download to `.part` files with HTTP Range resume, size plus MD5 verification whenever Amazon reports a digest, non-destructive filing under `YYYY/MM/`, archive verification and repair, and portable JSON/CSV manifests. It never uploads, deletes, moves, renames, or overwrites; it talks only to Amazon with no account, cloud service, or telemetry in the middle. Unofficial and not affiliated with Amazon.

## Operating Context

- Self-hosted on a personal computer, NAS, Docker host, or Unraid server; the default local binary binds `127.0.0.1:8787` and uses `./data` and `./photos`.
- Docker deployments use `/config` and `/photos` volumes with password authentication on by default; reverse proxies (Caddy, Nginx Proxy Manager, Traefik) provide HTTPS.
- The user connects with a copied **Copy as cURL** request, `Cookie` request header, or JSON cookie export from a signed-in Amazon Photos tab; only the three cookies the web client needs are kept.
- Users may evaluate the project through the website's install guide, documentation, FAQ, and running feature list before committing to an install.
- A demo mode with a synthetic 164-file library and fake Amazon API lets people try the interface without an Amazon account.
- Milestones are sequential and governed by stability gates: v0.2 Amazon stable (complete), v0.3 Docker & Unraid (complete), v0.4 Multi-source foundation (planned, not started), v0.5 Flickr (planned), then later providers.

## Capabilities and Constraints

Shipped and validated on `amazon.com` as of December 2026:

- Browser-session connection (pasted Copy as cURL request, cookie header, or JSON cookie export), with session cookies stored only in an owner-only `session.json`.
- Adaptive full-library inventory: date windows split above 4,000 items, pagination, deduplication by node id, total compared with Amazon's reported count.
- Original-byte downloads with `.part` workspace, HTTP Range resume, retry with backoff, and `401` → `auth_required` stop.
- Verification before final naming: size always, MD5 when Amazon reports it; every saved item records `size+md5` or `size-only`.
- Pause, stop, crash-safe recovery (real SIGKILL test), reconnect after session expiry, and post-reconnect video recovery.
- Read-only toward Amazon; no upload, delete, move, or rename calls; existing local files are never overwritten (numbered siblings are used).
- Albums, folders, descriptions, and favorites preserved as catalog metadata and in the manifest; files are never duplicated per album.
- Portable manifest export in JSON and CSV, schema version `1.0`.
- Archive verification and repair for missing, wrong-size, and checksum-mismatch files.
- SQLite catalog, run history, live activity feed, library table with album filtering, free-space precheck.
- Single Go binary with embedded React/TypeScript UI; no Node.js runtime in production; no telemetry or third-party network calls; fonts and icons bundled locally.
- Docker image (`linux/amd64`, `linux/arm64`), `/api/health` healthcheck, Compose example, password and trusted-proxy authentication, CSRF/CSP protections, reverse-proxy/TLS guides.
- Unraid template with PUID/PGID ownership handling is committed and validated on a real Unraid host (fresh install, ownership, restart, and image-update persistence).
- Current published image is stable `ghcr.io/sbolen/homeward:0.3.0`; `latest` resolves to `0.3.0` and is multi-architecture (`linux/amd64`, `linux/arm64`).

Known limits:

- Unofficial API using private Amazon Photos web endpoints; Amazon can change, throttle, or block them.
- Owned active library only; Family Vault and shared-with-you items excluded; trash excluded; other Drive documents excluded.
- Browser sessions expire; reconnecting with fresh cookies resumes the queue.
- MD5 is verified only when Amazon supplies a digest; missing digests never block a download.
- Date-based layout only (`YYYY/MM/`); original folders and albums are metadata, not directories.
- Live validation is substantial but not a complete full-library archive; non-US marketplaces remain unvalidated.
- Single user per server; no roles or audit log.
- Windows free-space reporting is unavailable.

## Brand Commitments

- Name: Homeward. Tagline in the app wordmark: "Photos, brought home."
- Unofficial; not affiliated with Amazon.
- Open source under the MIT license, © 2026 Stephen Bolen; public repository at `github.com/sbolen/homeward`.
- Current interface identity (Cool Ledger): neutral gray paper shaded from Open Color gray 0–9, deep blue structural bands and links shaded from Open Color blue, signal orange for primary actions and in-progress attention, lime reserved for verification/success accents, with single-use AA-extended end shades; Instrument Serif display and Manrope body; a sacred-geometry logo mark (regular hexagon with linked isometric rhombi, orange hearth dot on a gray tile with orange, blue, and lime face tints).
- Voice: plain, careful, calm, precise about verification and limitations. The app has no telemetry or third-party network calls. The static website uses only Cloudflare Web Analytics, a cookieless beacon enabled at the Cloudflare zone.

## Evidence on Hand

- Product copy and detail: `README.md`, `HANDOFF.md`, `docs/manifest.md`, `docs/stability.md`, `docs/research/amazon-live.md`.
- Deployment guides: `docs/deploy/docker.md`, `docs/deploy/unraid.md`, `docs/deploy/authentication.md`, `docs/deploy/reverse-proxy.md`.
- Real application screenshots against the synthetic demo library: `docs/screenshots/overview.png`, `connect.png`, `downloading.png`, `ready.png`, `library.png`.
- Logo/favicon: `web/public/favicon.svg`, `web/src/components/Logo.tsx`, `unraid/icon.png`; fonts bundled under `web/node_modules/@fontsource*`.
- Live validation facts: 43,660 / 43,660 items counted (43,498 photos, 162 videos, 121.9 GB); scale run added 5,110 files / 15.16 GB with zero failures; final archive 6,216 files / 17.71 GB / 117 videos, all `size+md5`; full verify 6,216 / 6,216 healthy; 986 folders, 22 albums, 17 favorites captured live.
- Public links: GitHub repository, README, roadmap issue #31, issues, MIT license.
- Absences not to fabricate: no hosted service, no pricing, no testimonials, no customer logos, no benchmarks beyond the recorded live-validation facts, no email signup, no non-US marketplace validation.

## Product Principles

1. **Count first, then bring originals home.** Inventory and verification come before any download; nothing is filed until it matches.
2. **Never destructive.** Read-only toward Amazon, no overwrites locally, damaged files preserved, healthy files untouched.
3. **Tell the truth about verification.** Distinguish `size+md5` from `size-only`; never claim hash verification that did not happen.
4. **Survive real life.** Pauses, crashes, expired sessions, and restarts are normal and recover cleanly.
5. **Yours, locally.** One portable binary, local SQLite, no account, no telemetry, no third-party network calls.

## Accessibility & Inclusion

Both the app and the website target WCAG 2.2 AA: text and large-text contrast (4.5:1 / 3:1), 3:1 non-text contrast for controls and focus rings, visible keyboard focus, 24×24px minimum target sizes, keyboard-focusable scroll regions, no text below 12px with a 16px body base, accessible progress bars, non-color cues for status, and reduced-motion fallbacks. Layouts are checked on phones and desktops.

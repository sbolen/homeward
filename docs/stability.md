# Stability gates

Homeward moves in a deliberate order: **Amazon Photos first, then Docker/Unraid, then the multi-source foundation, then Flickr, then additional providers and destinations.** A milestone does not start until the previous gate is satisfied and signed off, and it is not complete until every required item below has linked evidence.

This document defines the gates. Defining a gate does not satisfy it. Evidence belongs in linked issues, [`docs/research/amazon-live.md`](research/amazon-live.md), or automated tests in the repository.

## Amazon Photos gate (v0.2)

The Amazon path is stable when all of the following are true for an authorized real account.

### 1. Live validation

- [x] The web UI connects with fresh browser session cookies for a supported marketplace. — [Live notes](research/amazon-live.md#connection-and-identity-resolution)
- [x] A full-library inventory matches Amazon's reported total, or every discrepancy is explained and surfaced as a catalog warning. — [Live notes](research/amazon-live.md#full-library-inventory)
- [x] A library larger than 9,999 items is counted without missing items; adaptive date windows are exercised. — [Live notes](research/amazon-live.md#full-library-inventory)
- [x] At least one complete original **photo** and one complete original **video** are downloaded through the app. — [Photo run](research/amazon-live.md#download-validation), [video run](research/amazon-live.md#second-live-session--video-simulated-expiry-reconnect-and-resume-2026-12-27-utc)
- [x] Downloaded files match Amazon's reported byte size, and MD5 whenever Amazon provides one. No file is marked complete on partial or unverified data. — [Live notes](research/amazon-live.md#download-validation), [final verification](research/amazon-live.md#fourth-live-session--continuous-scale-run-2026-12-28-utc)
- [x] Pause, resume, and stop work in the UI; run history shows the final state accurately. — [Live notes](research/amazon-live.md#download-validation)
- [x] An interrupted partial file resumes through Range (or restarts cleanly when Range is not honored), with no duplicate or corrupt final file. — [Partial-file resume](research/amazon-live.md#partial-file-resume), [post-reconnect resume](research/amazon-live.md#resume-after-reconnect)
- [x] A live `401` session expiry stops the run without a retry loop or misleading success. Reconnecting with fresh cookies for the same account preserves the catalog and resumes the queue. — [Live 401 and reconnect](research/amazon-live.md#real-401-and-ui-reconnect)
- [x] Abruptly stopping the server mid-transfer and restarting leaves no partial file with a final name, no duplicate file, and a resumable queue. — [`TestAbruptRestartRecovery`](../internal/app/restart_integration_test.go)
- [x] None of the following appear in API responses, events, logs, manifests, or the browser UI: cookies, session ids, signed URLs, API keys, or account identifiers. — [Integration tests](../internal/app/integration_test.go), [redirect credential test](../internal/amazon/client_test.go), [sanitized live notes](research/amazon-live.md)

### 2. Scale and completion

- [x] One of the following has completed with zero unexplained failures:
  - a full archive run on an authorized live library, or
  - a continuous live run that archived at least **5,000 files and 10 GB**, including at least one video.
  - Evidence: Run 6 added **5,110 files**, **15.16 GB**, and **114 videos** in 14m 20s with zero failures; [fourth live session](research/amazon-live.md#fourth-live-session--continuous-scale-run-2026-12-28-utc).
- [x] Completed files are skipped on the next run; failed files can be retried without touching healthy files. — [Integration tests](../internal/app/integration_test.go)
- [x] A rescan after completion preserves saved state while adding new or changed items. — [Integration test](../internal/app/integration_test.go), [metadata rescan test](../internal/store/store_test.go)
- [x] Changing the connected Amazon account clears the previous catalog without deleting local files. — [`TestConnectingDifferentAccountClearsCatalog`](../internal/app/integration_test.go)

### 3. Correctness and honesty

- [x] Each item records its verification level (`size+md5` or `size-only`), and the UI shows checksum coverage without overclaiming. — [Manifest documentation](manifest.md), [integration tests](../internal/app/integration_test.go)
- [x] Known limitations are stated in the README: owned active library only, no Family Vault or shared items, album/folder metadata stored in the catalog and manifest rather than mirrored as directories, and marketplace support status. — [README limitations](../README.md#scope-and-known-limitations)
- [x] Unsupported or unclear Amazon responses fail with an actionable error rather than a silent short count. — [Amazon client tests](../internal/amazon/client_test.go), [scanner](../internal/amazon/search.go)
- [x] Free-space checks stop a run before writing when the destination cannot hold the remaining queue. — [`TestStartDownloadStopsWhenDestinationIsTooSmall`](../internal/app/integration_test.go), [download start check](../internal/app/job.go)

### 4. Safety and operations

- [x] The Amazon client is read-only: no delete, upload, move, rename, or trash endpoints are reachable from Homeward. — [Client](../internal/amazon/client.go), [search](../internal/amazon/search.go), [metadata](../internal/amazon/metadata.go)
- [x] Existing local files are never overwritten; collisions use numbered siblings, and the catalog records the final path. — [`TestFileCollisionIsNonDestructive`](../internal/app/integration_test.go), [verify/repair test](../internal/app/integration_test.go)
- [x] The session file remains owner-only (`0600`); **Disconnect** removes it. — [Integration tests](../internal/app/integration_test.go), [session store](../internal/app/session.go)
- [x] The embedded UI keeps a strict Content Security Policy, same-origin mutation checks, and no third-party network calls. — [Headers and origin guard](../internal/app/server.go), [`TestSecurityHeaders`](../internal/app/integration_test.go), [CSRF test](../internal/app/integration_test.go)
- [x] `go test ./...`, `go test -race ./...`, `go vet ./...`, the frontend typecheck, and `make build` all pass. — Verified 2026-12-27 before sign-off; see sign-off below.
- [x] There are no open **P0** or **P1** Amazon issues. Known P2/P3 issues are listed in the milestone with a workaround or explicit acceptance. — All ten v0.2 issues are closed; no open v0.2 issues remain on [Roadmap #31](https://github.com/sbolen/homeward/issues/31).

### 5. Documentation

- [x] Live validation notes are published in [`docs/research/amazon-live.md`](research/amazon-live.md) with credentials and account identifiers removed.
- [x] The README states what has and has not been live-validated. — [README security and limitations](../README.md#scope-and-known-limitations)
- [x] Setup, reconnect, pause/resume, stop, and recovery steps are documented for a non-developer. — [Quick start](../README.md#quick-start), [pause, stop, reconnect, and recovery](../README.md#pause-stop-reconnect-and-recovery)
- [x] Known limitations and the unofficial-API risk are easy to find from the README. — [README scope and known limitations](../README.md#scope-and-known-limitations)

### Severity definitions

- **P0** — Data loss, credential exposure, account lockout, or destructive behavior.
- **P1** — Core flow broken (connect, count, download, resume, reconnect) or a false success claim.
- **P2** — Important gap with a workaround, or missing metadata that does not risk the archive.
- **P3** — Polish, wording, or nice-to-have improvement.

### Gate ownership and sign-off

- **Gate owner:** repository owner (`@sbolen`).
- **How to sign off:** check every box above with a linked evidence reference, add the sign-off date and approver to this file, and close the gate tracking checklist on the roadmap issue.
- **Effect:** no work on `v0.4 · Multi-source foundation`, `v0.5 · Flickr`, or later provider milestones begins before sign-off. `v0.3 · Docker & Unraid` also starts after sign-off.

### Sign-off

- **Signed off:** 2026-12-28 (UTC)
- **Approved by:** `@sbolen` (gate owner)
- **Scale evidence:** Run 6 added **5,110 files** and **15.16 GB**, including **114 new videos**, in 14m 20s with zero failures. The archive reached **6,216 files / 17.71 GB / 117 videos**; a full archive verification found **6,216 healthy, 0 issues**. See [Fourth live session](research/amazon-live.md#fourth-live-session--continuous-scale-run-2026-12-28-utc).
- **Automated checks:** `go test ./...`, `go test -race ./...`, `go vet ./...`, the frontend typecheck/build, and `make build` passed on 2026-12-27 (local) before sign-off.
- **Open issues:** All ten v0.2 issues are closed; no open P0/P1 Amazon issues and no open v0.2 P2/P3 issues remain. The v0.2 milestone is closed.

### Current evidence snapshot (2026-12-28)

This snapshot is informational; the checkboxes above are authoritative.

| Gate item | Status | Evidence |
| --- | --- | --- |
| Connect, full inventory, exact count match on `amazon.com` | Passed | [Live validation notes](research/amazon-live.md), issue #1 |
| 6,216 originals (~17.71 GB, 117 videos) archived; all size + MD5 verified | Passed | Continuous live scale run; [live notes](research/amazon-live.md#fourth-live-session--continuous-scale-run-2026-12-28-utc), issue #2 |
| Pause, resume, and stop in the UI | Passed | [Live validation notes](research/amazon-live.md), issue #2 |
| Partial `.part` resume on the live endpoint | Passed | [Live validation notes](research/amazon-live.md), issue #2 |
| Live video Range requests (HTTP 206) | Passed (probe only) | [Live validation notes](research/amazon-live.md), issue #2 |
| Full original video downloaded through the app | Passed | 117 complete videos in the final archive, including resumed partials; [live notes](research/amazon-live.md), issue #2 |
| Live 401 / reconnect / resume cycle | Passed | Invalid local session copy → real 401 → UI reconnect → partials resumed; [live notes](research/amazon-live.md), issues #2 and #4 |
| Verification level per file, UI wording, and manifest coverage | Shipped | Issue #5, [`docs/manifest.md`](manifest.md) |
| Folder, album, description, and favorite metadata capture | Passed | 986 folders, 22 albums, 17 favorites (no live descriptions); [live notes](research/amazon-live.md), issue #6 |
| Archive verify/repair for missing, wrong-size, and corrupted files | Shipped | Issue #8; real-subprocess and API tests |
| Abrupt SIGKILL/restart recovery with accurate interrupted run | Shipped | Issue #9; [`TestAbruptRestartRecovery`](../internal/app/restart_integration_test.go) |
| Live-account smoke workflow (count-only, opt-in) | Shipped | Issue #10; `.github/workflows/live-smoke.yml`, `CONTRIBUTING.md` |
| Continuous live scale run: 5,000 files and 10 GB, or a full archive | Passed | Run 6 added 5,110 files / 15.16 GB / 114 new videos, 0 failures; [fourth live session](research/amazon-live.md#fourth-live-session--continuous-scale-run-2026-12-28-utc) |
| Full archive verification after scale run | Passed | 6,216 / 6,216 healthy; 0 size-only, missing, wrong-size, or checksum mismatch; 27.1s |
| Gate sign-off and open issues | Complete | Signed off 2026-12-28 (UTC) by `@sbolen`; all v0.2 issues closed |

### Architecture decisions recorded by this gate

- The archive is **read-only toward Amazon**: Homeward downloads and catalogs originals, never mutates or deletes cloud media.
- Verification claims must be backed by stored evidence per file; size-only is allowed but must be labeled.
- A failed or interrupted download never gets a final filename until verification passes.

## Later gates (summary)

Detailed criteria will be added here before each later milestone starts.

### Docker & Unraid (v0.3)

- Multi-architecture image published to GHCR, runs non-root, writes only to `/config` and `/photos`, reports healthy.
- Authentication is required before exposing the UI beyond loopback.
- Auth and first-run setup pages render the intended type weights with no duplicated CSS `font-weight` declarations (Safari and Firefox on macOS; issue #33).
- Unraid install, update, restart, and persistence verified on a real Unraid host.
- Reverse proxy and TLS examples tested against the published image.

### Multi-source foundation (v0.4)

- Amazon behavior is unchanged after moving behind the provider interface; all tests pass.
- Schema migration from the v0.1 layout preserves existing catalogs and archive files.
- Two sources coexist without path or key collisions.
- OAuth connect, refresh, callback errors, and disconnect pass against a mock provider.
- Provider capability matrix and contributor guide are published.

### Flickr (v0.5)

- OAuth 1.0a connect/reconnect/disconnect works and tokens are stored securely.
- Photostream and album enumeration reconcile counts with Flickr and handle rate limits.
- Originals or highest available sizes download with metadata preserved; fallback sizes are labeled.
- Contract tests run without network access; at least one live Flickr run is documented.

### Later providers and destinations

- Google Photos is treated as a Takeout importer, not a direct API source.
- iCloud Photos is treated as an export/import workflow.
- Every new destination, including Immich push, is isolated from download success and retries independently.

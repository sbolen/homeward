# Amazon Photos live validation — 2026-12-27

This note records the first live-account validation of Homeward against `amazon.com`. It covers connection, full-library inventory, download integrity, pause/resume/stop behavior, and live Range support.

All data here is sanitized and aggregated. No cookie values, account identifiers, signed URLs, request headers, or personal filenames are included. The local test archive and session lived only in the gitignored `data/` and `photos/` folders and were not committed.

## Environment

| Item | Value |
| --- | --- |
| Homeward version | 0.1.0 (`bin/homeward` from `make build`) |
| Marketplace | `amazon.com` (United States) |
| Server | Local macOS arm64, bound to `127.0.0.1:8787` |
| Go toolchain | 1.27.5 |
| Request delay | 120 ms between catalog requests (default) |
| Download concurrency | 3 (default) |
| Destination free space before download | ~332 GB |

## Results at a glance

| Area | Result |
| --- | --- |
| Connect with pasted browser session | Passed |
| Full-library inventory and count reconciliation | Passed |
| Original downloads | Passed — 365 files, 941.8 MB, 0 failures |
| Size + MD5 verification | Passed — 365 / 365 matched |
| Pause, resume, and stop in the UI | Passed |
| Resume from a real partial `.part` file | Passed |
| Live video Range probe | Passed — HTTP 206, correct `Content-Range` |
| Full video download through the app | Not tested in this pass |
| Live 401 / reconnect cycle | Not tested in this pass |
| Non-US marketplaces | Not tested in this pass |
| Complete 43,660-file archive | Not attempted in this pass |

## Connection and identity resolution

- The session cookie header was pasted into the Connect dialog for `amazon.com`. Homeward reduced it to `session-id`, `ubid-main`, and `at-main`.
- The public Photos share page returned an `applicationId` that matched Homeward's extraction logic.
- The drive root request resolved the account `ownerId` and the search probe succeeded. No endpoint, header, or parser changes were required.
- The session was stored at `data/session.json` with mode `0600`. Cookie values never appeared in `/api/state`, events, or server logs.
- After validation, the session was removed with the Disconnect action before stopping the server.

## Full-library inventory

The scanner used `type:(PHOTOS OR VIDEOS)` sorted by `createdDate ASC` in UTC, with 200-item pages and adaptive splitting for windows reporting more than 4,000 items.

| Metric | Value |
| --- | --- |
| Items listed by Homeward | 43,660 |
| Items reported by Amazon | 43,660 |
| Photos | 43,498 |
| Videos | 162 |
| Other media | 0 |
| Total size | 121,901,057,821 bytes (121.9 GB) |
| Year buckets in the catalog | 18 |
| Scan duration | 2m 26.8s (12:17:46 to 12:20:13 local) |
| Warnings | None |
| Catalog complete flag | `true` |

Observations:

- The library is well beyond the 9,999-item window that causes problems with naive pagination. The adaptive window splitting handled it without a short count.
- The final listed count matched Amazon's own count exactly.
- Count-only scanning downloaded nothing and wrote no archive files.
- No path or catalog-shape bugs surfaced in the UI (stats, year chart, library table, and activity feed all populated correctly).

## Download validation

Two stopped runs were recorded while validating:

| Run | Started (UTC) | Stopped (UTC) | Files saved | Failed | Bytes saved |
| --- | --- | --- | ---: | ---: | ---: |
| 1 | 2026-12-27T18:21:25Z | 2026-12-27T18:23:51Z | 360 | 0 | 935,406,820 |
| 2 | 2026-12-27T18:24:25Z | 2026-12-27T18:24:26Z | 365 | 0 | 941,788,317 |

Run 1 included a UI pause at 209 files followed by a UI resume. Run 2 was a short server-driven start/stop cycle to exercise the partial file left at the end of Run 1. At the end of validation:

- 365 files (941.8 MB) were saved and **all 365 matched Amazon's reported byte size and MD5**.
- Sample files were recognized by `file` as valid HEIC and JPEG originals.
- Files were filed under `YYYY/MM/` with their original names; no `.part` file was promoted to a final name before verification.
- Pending queue after stopping: **43,295 files**; failed count: **0**.
- Run history showed both runs as `stopped`. The UI returned to the ready/resume state after stopping.

### Partial-file resume

The first pause landed between files, so no `.part` remained. Stopping later left a real `.part` file for a 1,572,574-byte JPEG at **1,072,868 bytes (68.2%)**. The item was still marked pending.

On the next start, that item was first in the pending order. It completed at exactly 1,572,574 bytes, its MD5 matched Amazon's metadata, and no duplicate was created. This confirms the live partial-file resume path through the signed-download endpoint.

A second `.part` file remained queued when the final stop completed; that is expected state for the next run, not corruption.

### Live Range probe on a video

Because the download queue for this library reached photos before videos, a full video was not downloaded through the UI in this pass. Instead, two small Range requests were made directly against the live signed endpoint for a 38,649,736-byte MOV:

- `Range: bytes=0-1023` → **HTTP 206**, `Content-Range: bytes 0-1023/38649736`, 1,024 bytes returned.
- `Range: bytes=1024-2047` → **HTTP 206**, `Content-Range: bytes 1024-2047/38649736`, 1,024 bytes returned.
- The two 1,024-byte slices differed, and the second response started at byte 1024 as requested.

This confirms that the real download host honors Range requests and reports the expected total size. A full video transfer through the app remains a follow-up check.

## Findings

1. **No client changes were needed for live Amazon.** The endpoints, query parameters, headers, and response shapes already implemented matched what `amazon.com` returned.
2. **Adaptive date windows work at scale.** A library of this size completed with an exact count and no warnings.
3. **The signed-download endpoint returns original bytes.** All 365 downloaded files matched Amazon's size and MD5, and the sampled files were valid originals.
4. **Pause is safe between files and mid-file.** Pausing between files left the queue clean; stopping mid-file left a resumable `.part` that completed and verified on the next run.
5. **Homeward's verification claim is accurate here.** Every downloaded item in this slice had an Amazon-reported MD5, so all 365 were verified by size and hash. This does not prove that every future library will expose MD5 for every node; issue #5 tracks making verification level explicit.
6. **The year distribution is old in this library.** Download order starts with the newest effective dates, so the first 365 files came from one year bucket and were all photos. Videos and other years remain in the queue.

## Not validated in this pass

- A full video download through the app (only direct Range probes were done).
- A live `401` session expiry and Reconnect-then-resume cycle. The fake-server tests cover this logic; Amazon's real expiry timing was not forced.
- Marketplaces other than `amazon.com`.
- Shared, Family Vault, or hidden items (excluded by design).
- A complete archive of all 43,660 files. The remaining queue is intact locally, but this validation intentionally stopped after 365 files.

## Follow-up issues

- **#1** — Connect and inventory validation: complete with this note (closed).
- **#2** — Live download validation: photo downloads, pause/resume/stop, partial resume, and Range probes passed; full video download and live reconnection remain.
- **#4** — End-to-end reauthentication with fresh Amazon cookies.
- **#5** — Record verification level per file and make UI claims precise.

## Reproducing the sanitized checks

For another authorized test account, the same validation can be repeated with:

```bash
make build
./bin/homeward
# open http://127.0.0.1:8787, connect, then Count the library
```

For local inspection without exposing credentials, compare completed files against `/api/items?status=done` and check that each file's byte size and MD5 match the catalog before recording only aggregate results.

# Amazon Photos live validation — 2026-12-27 to 2026-12-28 UTC

This note records live-account validation of Homeward against `amazon.com` across four sessions. It covers connection, full-library inventory, download integrity, pause/resume/stop behavior, live Range support, metadata capture, and a continuous scale run.

All data here is sanitized and aggregated. No cookie values, account identifiers, signed URLs, request headers, or personal filenames are included. The local test archive and session lived only in the gitignored `data/` and `photos/` folders and were not committed.

A second live session covered the remaining transfer checks: downloading full videos through the app, forcing a real `401` with an invalid local session copy, reconnecting from the UI with fresh cookies, and resuming two partial videos. That session is documented under [Second live session](#second-live-session--video-simulated-expiry-reconnect-and-resume-2026-12-27-utc). A third session covered folder, album, description, and favorite metadata under [Third live session](#third-live-session--folder-and-album-metadata-2026-12-28-utc). A fourth session ran the continuous scale check under [Fourth live session](#fourth-live-session--continuous-scale-run-2026-12-28-utc).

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
| Original downloads | Passed — 6,216 files, ~17.71 GB, 0 failures across all runs |
| Size + MD5 verification | Passed — 6,216 / 6,216 recorded as `size+md5`; on-disk rechecks matched |
| Pause, resume, and stop in the UI | Passed |
| Resume from a real partial `.part` file | Passed |
| Live video Range probe | Passed — HTTP 206, correct `Content-Range` |
| Full video download through the app | Passed — 117 complete videos in the final archive, including resumed partials |
| Live 401 / reconnect cycle | Passed — invalid stored session → real 401 → UI reconnect → resume |
| Folder, album, description, and favorite metadata capture | Passed — 986 folders, 22 albums, 17 favorites; no non-empty descriptions in this library |
| Continuous live scale run | Passed — +5,110 files and +15.16 GB, including 114 new videos, 0 failures in 14m 20s |
| Archive verification after the scale run | Passed — 6,216 / 6,216 healthy, 0 size-only, 0 missing, wrong-size, or mismatch |
| Non-US marketplaces | Not tested in this pass |
| Complete 43,660-file archive | Not attempted; the scale run intentionally stopped at 6,216 files |

## Connection and identity resolution

- The session cookie header was pasted into the Connect dialog for `amazon.com`. Homeward reduced it to `session-id`, `ubid-main`, and `at-main`.
- The public Photos share page returned an `applicationId` that matched Homeward's extraction logic.
- The drive root request resolved the account `ownerId` and the search probe succeeded. No endpoint, header, or parser changes were required.
- The session was stored at `data/session.json` with mode `0600`. Cookie values never appeared in `/api/state`, events, or server logs.
- After the first session, the session was removed with the Disconnect action before stopping the server. The second session reconnected with fresh cookies and was disconnected again at the end.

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
5. **Homeward's verification claim is accurate here.** Every downloaded item in this slice had an Amazon-reported MD5, so all 365 were verified by size and hash. This does not prove that every future library will expose MD5 for every node; issue #5 later made the verification level explicit (`size+md5` vs `size-only`) in the catalog, API, UI, run history, and manifest.
6. **The year distribution is old in this library.** Download order starts with the newest effective dates, so the first 365 files came from one year bucket and were all photos. Videos and other years remained in the queue.

## Second live session — video, simulated expiry, reconnect, and resume (2026-12-27 UTC)

After issue #5 shipped, the server was restarted against the same local catalog. The schema migration preserved all 365 saved files and backfilled them as `size+md5` with zero size-only items. A live session was reconnected and the remaining checks were run.

### Full video download through the app

- **Run 3** resumed the queue and was stopped as soon as the first video completed: **1,098 saved files total** (733 added in this run), about 2.3 GB, 0 failures.
- The completed video (3,549,169 bytes, QuickTime `.MOV`) matched Amazon's size and MD5 and was recognized by `file` as an Apple QuickTime movie.
- A larger 38,649,736-byte video and a 20,049,728-byte video were still in progress when the run stopped, leaving two `.part` files for the resume test below.
- All 1,098 saved items recorded `size+md5`; a full on-disk size check and MD5 recheck of the previously saved 365 files passed.

### Real 401 and UI reconnect

To exercise a real `401` without disturbing the browser's Amazon session, Homeward's local `data/session.json` cookie values were replaced with invalid values, the server was restarted, and a download was started. The browser still showed Homeward as connected; the next Amazon request returned `401`.

- **Run 4** ended with status `auth_required` and the message “The Amazon session expired. Reconnect, then resume the download.”
- The UI switched to the Reconnect screen and made no retry loop; the server log showed one clean error event.
- Saved files, the catalog, and the pending queue were preserved: **1,098 done, 42,562 pending, 0 failed**.
- Reconnecting from the UI with fresh cookies for the same account replaced the invalid session, kept the catalog and queue intact, and cleared the failed job.

### Resume after reconnect

Two partial files were waiting when the session was invalidated:

| Partial file | Size on disk | Expected size | Complete |
| --- | ---: | ---: | ---: |
| `2019/07/2019-07-09_17-01-11_000.MOV` | 33,513,184 B | 38,649,736 B | 86.7% |
| `2019/07/2019-07-07_11-20-12_000.MOV` | 1,791,712 B | 20,049,728 B | 8.9% |

- **Run 5** resumed after reconnect and was stopped once both partial videos completed and a few more photos were saved.
- Both videos reached their exact expected byte sizes, matched Amazon's MD5, and were recognized as Apple QuickTime movies. Both had `verificationLevel: size+md5` and were resumed with `attempts: 3`.
- Final state after Run 5: **1,106 saved files (~2.55 GB), 1,106 size+md5, 0 size-only, 0 failed, 42,554 pending, 0 `.part` files remaining**, including **3 complete videos**.
- Run history recorded the sequence accurately: `stopped` → `auth_required` → `stopped`.

## Third live session — folder and album metadata (2026-12-28 UTC)

After issue #6 shipped, the server was restarted against the same catalog and a fresh live scan was run. The schema migration preserved all 1,106 saved files. The inventory count was unchanged and the scan completed with zero warnings.

### Endpoints exercised live

- **Folders:** `GET /drive/v1/nodes?filters=kind:FOLDER AND status:AVAILABLE` returned paginated folder nodes; parent chains were resolved into paths without changing the archive layout.
- **Albums:** `GET /drive/v1/nodes?filters=kind:VISUAL_COLLECTION AND status:AVAILABLE` returned album nodes. The legacy `/nodes/{ownerId}/listAlbums` fallback was not needed on `amazon.com`.
- **Album members:** `GET /drive/v1/nodes/{albumId}/children` returned paginated member nodes, including albums with thousands of members.
- **Descriptions and favorites:** item nodes carried `settings.favorite` where set. The `description` field was parsed when present, but this library had no non-empty item or album descriptions.

### Metadata captured

| Metric | Value |
| --- | ---: |
| Media items listed / reported by Amazon | 43,660 / 43,660 |
| Scan warnings | 0 |
| Scan duration | ~2m 54s, including ~35s for folder and album metadata |
| Folder nodes | 986 |
| Items linked to at least one folder | 43,659 |
| Nested folder paths resolved (containing ` / `) | 983 |
| Albums | 22 |
| Album member links | 11,735 |
| Distinct items in at least one album | 11,715 |
| Items in two or more albums | 20 |
| Favorites | 17 |
| Non-empty item descriptions | 0 |
| Non-empty album descriptions | 0 |
| Previously saved files preserved | 1,106 |

- The 22 albums were mostly Amazon's year-named collections plus a small number of custom albums; seven year collections were empty and still preserved as albums.
- Every album member resolved to an item in the active catalog in this library. The catalog and fixture tests also cover album members outside the active catalog.
- The live manifest export contained all 43,660 items: 43,659 with folder paths, 11,715 with album references, 11,735 total album links, 20 multi-album items, and 17 favorites.
- No archive files were added, removed, or duplicated by the metadata scan; visible archive files stayed at 1,106.

## Fourth live session — continuous scale run (2026-12-28 UTC)

A fresh session was connected against the same catalog and metadata, then one continuous download was run to satisfy the gate's scale requirement. When the archive crossed both thresholds with margin, the monitor stopped the run through the API. There were no pauses, reconnects, errors, or server restarts during the run.

### Run 6 result

| Metric | Baseline | Added in Run 6 | Final |
| --- | ---: | ---: | ---: |
| Saved files | 1,106 | +5,110 | 6,216 |
| Bytes saved | 2,546,178,922 (2.55 GB) | +15,163,082,579 (15.16 GB) | 17,709,261,501 (17.71 GB) |
| Completed videos | 3 | +114 | 117 |
| `size+md5` files | 1,106 | +5,110 | 6,216 |
| `size-only` files | 0 | 0 | 0 |
| Failed items | 0 | 0 | 0 |

- Run 6 started at `2026-12-28T01:52:48Z` and was stopped at `2026-12-28T02:07:08Z` (14m 20.5s), with status `stopped` and no error.
- Average throughput was about 17.6 MB/s across the run (20-second samples ranged roughly from 8 to 37 MB/s).
- At stop: 6,216 saved, 37,444 pending, 0 failed, and 0 `.part` files left in the workspace.
- The catalog remained 43,660 items with 986 folders, 22 albums, and 17 favorites; no metadata was lost.
- A full archive verification immediately after the run checked all 6,216 saved files in 27.1s: 6,216 healthy, 0 size-only, 0 missing, 0 wrong-size, 0 checksum mismatch, issues not truncated.
- The archive contained exactly 6,216 visible files on disk (plus hidden workspace state only).

The run exceeded the gate threshold of 5,000 files and 10 GB and included 114 new videos (117 completed videos in the archive), with zero failures. This satisfies the stability gate's scale-run requirement; the rest of the 43,660-item library remains queued locally.

## Not validated

- Marketplaces other than `amazon.com`.
- Shared, Family Vault, or hidden items (excluded by design).
- A complete archive of all 43,660 files. The scale run intentionally stopped at 6,216 files (~17.71 GB), leaving 37,444 pending locally; the continuous 5,000-file / 10 GB gate requirement was satisfied.
- A file without an Amazon-reported MD5 on a live account (the size-only path is covered by automated tests with synthetic nodes).
- Non-empty live description fields (none were set in this library; synthetic fixtures cover parsing and manifest output).
- The legacy `listAlbums` fallback on a live account (the generic album listing worked).

## Related issues

- **#1** — Connect and inventory validation: complete with this note (closed).
- **#2** — Live download validation: complete with this note (closed).
- **#4** — End-to-end reauthentication with fresh cookies: complete with this note (closed).
- **#5** — Verification level per file and precise UI claims: shipped and closed.
- **#6** — Folder, album, description, and favorite metadata: shipped, live-validated here, and closed.
- **#7** — Portable JSON/CSV manifest export: shipped and closed; see [`docs/manifest.md`](../manifest.md).
- **#3 / #31** — Amazon stability gate: satisfied and signed off on 2026-12-28 (UTC); see [`docs/stability.md`](../stability.md).

## Reproducing the sanitized checks

For another authorized test account, the same validation can be repeated with:

```bash
make build
./bin/homeward
# open http://127.0.0.1:8787, connect, then Count the library
```

For local inspection without exposing credentials, compare completed files against `/api/items?status=done` and check that each file's byte size and MD5 match the catalog before recording only aggregate results.

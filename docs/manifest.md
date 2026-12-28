# Archive manifest

Homeward can export a portable description of the current catalog so the archive can be audited without opening the SQLite database.

- **JSON (authoritative):** `GET /api/manifest?format=json`
- **CSV (flat convenience):** `GET /api/manifest?format=csv`
- **In the UI:** **Settings → Archive manifest → JSON / CSV**

Both responses are downloads (`Content-Disposition: attachment`). A manifest is only available after the library has been counted; before that, the endpoint returns `409 Conflict`.

The manifest contains the **active catalog** (items currently listed by Amazon Photos), including pending and failed items, sorted by archive path. Items removed from Amazon on a later scan remain on disk but are outside the active catalog and outside the manifest.

## Privacy

The manifest never includes session cookies, owner ids, signed download URLs, API keys, or request headers. It may include the marketplace host (for example `amazon.com`) while that account is connected.

## JSON schema (version 1.0)

```json
{
  "schemaVersion": "1.0",
  "generator": "homeward",
  "generatorVersion": "0.1.0",
  "generatedAt": "2026-12-27T18:30:00Z",
  "source": {
    "provider": "amazon",
    "marketplace": "amazon.com"
  },
  "archive": {
    "scannedAt": "2026-12-27T18:20:13Z",
    "totalItems": 3,
    "totalBytes": 600,
    "savedItems": 2,
    "savedBytes": 300,
    "md5VerifiedItems": 1,
    "sizeOnlyItems": 1,
    "pendingItems": 1,
    "failedItems": 0,
    "complete": true
  },
  "items": [
    {
      "remoteId": "example-node-id",
      "path": "2024/05/IMG_0001.HEIC",
      "name": "IMG_0001.HEIC",
      "mediaKind": "photo",
      "contentType": "image/heic",
      "sizeBytes": 200,
      "checksum": {
        "algorithm": "md5",
        "value": "0123456789abcdef0123456789abcdef"
      },
      "verificationLevel": "size+md5",
      "description": "Sunset over the lake",
      "favorite": true,
      "folders": ["Trips", "Trips / Italy 2024"],
      "albums": [
        { "id": "album-best-2024", "name": "Best of 2024" },
        { "id": "album-italy", "name": "Italy" }
      ],
      "capturedAt": "2024-05-12T10:00:00.000Z",
      "uploadedAt": "2024-05-13T10:00:00.000Z",
      "status": "done",
      "completedAt": "2026-12-27T18:29:59Z"
    }
  ]
}
```

### Top-level fields

| Field | Meaning |
| --- | --- |
| `schemaVersion` | Manifest format version. Currently `1.0`. |
| `generator` / `generatorVersion` | Tool and version that produced the manifest. |
| `generatedAt` | Export time in UTC. Changes on every request. |
| `source.provider` | Currently always `amazon`. |
| `source.marketplace` | Connected Amazon host, omitted when disconnected. |
| `archive` | Catalog totals at export time, including verification coverage. |
| `items` | One entry per active catalog item, sorted by `path` then `remoteId`. |

### Archive fields

- `totalItems` / `totalBytes`: Everything in the active catalog.
- `savedItems` / `savedBytes`: Items with status `done` and their combined size.
- `md5VerifiedItems`: Saved items whose `verificationLevel` is `size+md5`.
- `sizeOnlyItems`: Saved items whose `verificationLevel` is `size-only`.
- `pendingItems`: Items waiting to download (`pending` or `downloading`).
- `failedItems`: Items whose last attempt failed.
- `complete`: Whether the last inventory scan reconciled with Amazon's total without warnings.

### Item fields

| Field | Meaning |
| --- | --- |
| `remoteId` | Provider node id. Used for resume, collision suffixes, and future album joins. |
| `path` | Relative archive path (POSIX separators), e.g. `2024/05/IMG_0001.HEIC`. |
| `name` | Original filename from Amazon. |
| `mediaKind` / `contentType` | `photo`, `video`, or `other`; MIME type when known. |
| `sizeBytes` | Expected original size reported by Amazon. |
| `checksum` | Source-reported digest. Present only when Amazon supplies an MD5. |
| `verificationLevel` | How the **saved local file** was checked (see below). Empty for items that are not saved yet. |
| `description` | Amazon Photos description, omitted when empty. |
| `favorite` | Whether the item is marked favorite in Amazon Photos. |
| `folders` | Original Amazon folder paths for this item, ordered by path. Empty when the item lives at the library root or Amazon exposes no folder metadata. |
| `albums` | Albums containing this item, each as `{ "id", "name" }`, ordered by album name. An item can belong to multiple albums. |
| `capturedAt` / `uploadedAt` | Capture date (`contentDate`) and upload date (`createdDate`) as reported by Amazon; may be empty. |
| `status` | `pending`, `downloading`, `done`, or `failed`. |
| `completedAt` | When the verified file was filed, omitted for incomplete items. |

Album and folder metadata is metadata only: the archive still stores one copy of each file under `YYYY/MM/`, even when an item belongs to several albums or folders. Album members that are not in the active catalog (for example, an item Amazon no longer lists) are kept in the catalog's album tables but do not appear as manifest items.

## Verification levels

| Value | Meaning |
| --- | --- |
| `size+md5` | The saved file's byte count matched Amazon's size **and** its MD5 matched the digest in `checksum`. |
| `size-only` | The saved file's byte count matched, but Amazon did not report an MD5 digest, so no hash comparison was possible. |
| `""` (empty) | The item is not saved yet or did not verify. |

Important: a `checksum` value can appear on a pending item when Amazon reports an MD5 before download. The digest only proves the local file when `status` is `done` and `verificationLevel` is `size+md5`.

If Amazon later starts reporting an MD5 for a previously size-only item, Homeward resets that item to pending on the next scan so it can be re-verified. If Amazon stops reporting a digest for an already-verified file, the historical `size+md5` level is preserved rather than re-downloading the file.

## CSV columns

The CSV has one header row and one row per item:

```text
schema_version, remote_id, path, original_name, media_kind, content_type,
size_bytes, checksum_algorithm, checksum_value, verification_level,
description, favorite, folders, albums,
captured_at, uploaded_at, status, completed_at
```

- `checksum_algorithm` and `checksum_value` are empty when Amazon reported no digest.
- `favorite` is `true` or `false`.
- `folders` and `albums` are semicolon-separated lists (`Trips; Trips / Italy 2024` and `Best of 2024; Italy`).
- `completed_at` is empty unless the item is saved.
- Use JSON when you need archive-level totals, source metadata, or a versioned document to feed another tool. CSV is a convenience view of the item rows.

## Versioning

`schemaVersion` changes only for breaking field changes. Additive fields keep the same major version. Consumers should ignore unknown fields.

## Examples

Download with `curl`:

```bash
curl -fsS -o homeward-manifest.json "http://127.0.0.1:8787/api/manifest?format=json"
curl -fsS -o homeward-manifest.csv  "http://127.0.0.1:8787/api/manifest?format=csv"
```

Count verification coverage with `jq`:

```bash
jq '.archive | {savedItems, md5VerifiedItems, sizeOnlyItems}' homeward-manifest.json
```

List saved files that were only verified by size:

```bash
jq -r '.items[] | select(.status == "done" and .verificationLevel == "size-only") | .path' homeward-manifest.json
```

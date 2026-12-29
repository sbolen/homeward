# Community Applications submission

Homeward's Unraid template is validated on a real Unraid host and was **auto-approved for [Unraid Community Applications](https://ca.unraid.net/submit) on 2026-12-28**. Community Applications scans this public GitHub repository, parses the template XML and `ca_profile.xml`, checks for duplicate listings, and publishes approved Docker apps on the next catalog build.

## Submission details

| Field | Value |
| --- | --- |
| Repository | `https://github.com/sbolen/homeward` |
| Template | `unraid/homeward.xml` |
| Template raw URL | `https://raw.githubusercontent.com/sbolen/homeward/main/unraid/homeward.xml` |
| Name | `Homeward` |
| Image | `ghcr.io/sbolen/homeward:latest` (currently stable `0.3.1`) |
| Platform | `linux/amd64`, `linux/arm64` |
| Category | `MediaApp:Photos Tools:Utilities` |
| WebUI | `http://[IP]:[PORT:8787]` — container port `8787` |
| Config volume | `/mnt/user/appdata/homeward` → `/config` |
| Photos volume | `/mnt/user/photos/homeward` → `/photos` |
| License | MIT (`LICENSE` at repository root) |
| Project | `https://github.com/sbolen/homeward` |
| Website | `https://homeward.photos` |
| Icon | `https://raw.githubusercontent.com/sbolen/homeward/main/unraid/icon.png` |
| Screenshot | `https://raw.githubusercontent.com/sbolen/homeward/main/docs/screenshots/overview.png` |
| Submitter profile | `ca_profile.xml` at repository root |
| Support | GitHub issues now; add the Unraid forum support thread URL to `unraid/homeward.xml` `<Support>` and `ca_profile.xml` `<Forum>` before submitting |

## Step 1: Create the Unraid forum support thread

Community Applications reviewers generally expect an Unraid forum support thread, and users look for one there.

1. Sign in at [forums.unraid.net](https://forums.unraid.net) with the account you will use for Community Applications.
2. Start a new topic in **Application Support → Docker Containers**. Only Community Developers can start new topics there; if you cannot post there yet, create the support topic in an available Unraid forum section (such as General Discussion or Community Applications), then report it or PM a moderator to move it to Docker Containers. The topic URL does not change when a moderator moves it.
3. Title it: `[Support] Homeward — Amazon Photos library archiver`
4. Paste the draft below and post it.
5. Copy the resulting topic URL (for example `https://forums.unraid.net/topic/123456-support-homeward-amazon-photos-library-archiver/`).
6. Put that URL in two places:
   - `unraid/homeward.xml`: replace the GitHub issues URL in `<Support>` with the forum thread URL (keep `<Project>` pointing at GitHub).
   - `ca_profile.xml`: uncomment `<Forum>` and use the thread URL.
7. Commit and push the changes to `main`.

### Support thread draft

```markdown
# [Support] Homeward — Amazon Photos library archiver

**Homeward** is an unofficial, self-hosted web app that counts an Amazon Photos library, downloads every original photo and video to folders you control, verifies each file before giving it its final name, and stays read-only toward Amazon. It runs as one Go binary with an embedded web interface and local SQLite state.

- Project and source: https://github.com/sbolen/homeward
- Website and install guide: https://homeward.photos
- Docker and Unraid guide: https://github.com/sbolen/homeward/blob/main/docs/deploy/unraid.md
- Current stable release: `ghcr.io/sbolen/homeward:latest` (`0.3.1`), multi-architecture for `linux/amd64` and `linux/arm64`
- License: MIT

## What it does

- Counts the whole library first and compares its total with Amazon's own count.
- Downloads original bytes into `.part` files, resumes interrupted transfers with Range, and renames only after byte count and (when Amazon reports it) MD5 verification.
- Pauses, resumes, stops, and recovers cleanly after a crash or session expiry.
- Never overwrites local files; collisions use numbered siblings.
- Keeps albums, folders, descriptions, and favorites as catalog metadata and manifest metadata; files are stored under `YYYY/MM/` and not duplicated per album.
- Copy as cURL connection onboarding with per-browser guides, plus raw Cookie header and JSON export support.
- Read-only toward Amazon: no upload, delete, move, rename, or trash calls.
- Password authentication on by default in the container; optional trusted reverse-proxy mode. No telemetry or third-party network calls in the app.

## Unraid install notes

The template is installed from `unraid/homeward.xml` (download it from the repository and copy it to `/boot/config/plugins/dockerMan/templates-user/my-Homeward.xml`, or use Add Container → Template after copying). Defaults:

- `/config` → `/mnt/user/appdata/homeward` — SQLite catalog, settings, password hash, and saved Amazon session. **Keep this private:** `session.json` contains Amazon cookies.
- `/photos` → `/mnt/user/photos/homeward` — downloaded originals under `YYYY/MM/` and the hidden `.homeward/` workspace.
- WebUI port `8787`; `PUID=99`, `PGID=100`, `UMASK=022`.
- Auth Mode `password`; create the password on the first web visit or set an optional initial Auth Password (at least 10 characters).
- The template uses `<ExtraParams>--user 0:0</ExtraParams>` so the entrypoint can set ownership and then drop privileges to `PUID:PGID`. Homeward itself never runs as root.

Open `http://YOUR-UNRAID-IP:8787`, create the password, connect your Amazon Photos account by pasting a Copy as cURL request (or browser cookies) into the UI, count the library, then start with a small test download before archiving a whole library.

## Important notes and current limits

- Unofficial API using private Amazon Photos web endpoints; Amazon can change, throttle, or block them. Amazon Photos is the only provider in this release.
- Owned active library only; Family Vault, shared-with-you items, trash, and other Drive documents are excluded.
- The Amazon archive path was live-validated on `amazon.com` (43,660 items counted; 6,216 originals verified; continuous scale run of 5,110 files / 15.16 GB). It was not a complete full-library run, and non-US marketplaces remain unvalidated.
- Browser sessions expire. Reconnect in Homeward with a fresh Copy as cURL request or fresh cookies for the same account; catalog and saved files remain intact.
- **Never post your Amazon cookies, session headers, signed URLs, or personal library details in this thread.** For account-specific bugs, post aggregate details only (Homeward version, Unraid version, container logs with secrets removed, steps to reproduce), or open an issue at https://github.com/sbolen/homeward/issues.

## Getting help

Reply in this thread or open a GitHub issue. Please include the Homeward version from **Settings → About**, your Unraid version, and the relevant container log lines with personal data and credentials removed. For Unraid updates, keep the template pointed at `ghcr.io/sbolen/homeward:latest` or pin an exact version tag if you prefer controlled upgrades.
```

## Step 2: Validate the repository locally

Before using the portal:

1. Confirm the repository is public, active, and on the default branch `main`.
2. Confirm `LICENSE` is at the repository root and `ca_profile.xml` has a non-empty `<Profile>` and, if available, `<Forum>`.
3. Confirm the template XML is well formed and its raw URLs resolve:

```bash
xmllint --noout unraid/homeward.xml ca_profile.xml
curl -fsSI https://raw.githubusercontent.com/sbolen/homeward/main/unraid/homeward.xml | head -1
curl -fsSI https://raw.githubusercontent.com/sbolen/homeward/main/unraid/icon.png | head -1
curl -fsSI https://raw.githubusercontent.com/sbolen/homeward/main/docs/screenshots/overview.png | head -1
```

4. Confirm GHCR has the stable image and `latest` resolves to it:

```bash
docker buildx imagetools inspect ghcr.io/sbolen/homeward:latest | head -5
docker buildx imagetools inspect ghcr.io/sbolen/homeward:0.3.1 | head -5
```

## Step 3: Submit in the Community Applications portal

1. Open [ca.unraid.net/submit/new](https://ca.unraid.net/submit/new) and sign in with your Unraid account.
2. Enter the repository URL: `https://github.com/sbolen/homeward`.
3. Run **Validate**, then **Scan**.
4. Review the scan results:
   - `unraid/homeward.xml` parses as the Homeward Docker app.
   - `ca_profile.xml` supplies the submitter profile.
   - Duplicate sweep finds no existing Homeward listing.
   - Listing preview shows the Homeward name, description, icon, screenshot, category, support/project links, and WebUI.
5. If the scanner reports an issue, fix it in the repository, push to `main`, and rerun **Validate** and **Scan**.
6. Submit for review. Approved Docker apps appear in the catalog after the next Community Applications build.

If the scanner objects to unrelated XML files in this repository (for example `site/sitemap.xml`), create a small dedicated repository such as `sbolen/homeward-unraid` containing `README.md`, `LICENSE`, `ca_profile.xml`, `unraid/icon.png`, and `templates/homeward.xml`. Update the template's `<TemplateURL>` and image/screenshot URLs to that repository's raw paths, then submit that repository instead. Do not maintain two divergent copies of the template.

## Step 4: After publication

1. Update `docs/deploy/unraid.md`, `README.md`, the website Unraid docs/FAQ/feature list, and `HANDOFF.md` to say Homeward is listed in Community Applications.
2. Deploy the website changes with `cf deploy . --message "..."` from `site/`.
3. For future releases, update the template's `<Date>` and `<Changelog>` when behavior or configuration changes, push to `main`, and let the portal/catalog read the update. Drafts and prereleases stay on their existing tags; the template should continue pointing at the stable `latest` tag unless a deliberate change is needed.
4. Keep the support thread active; respond to user reports without requesting cookies or personal library data.

## Current status

- Template, icon, PUID/PGID entrypoint, and docs are committed and validated on a real Unraid host with stable `v0.3.0`.
- `ca_profile.xml` is committed at the repository root.
- Forum support thread: URL not added to `<Support>` / `<Forum>` yet; add it when available so users have a forum support link.
- Community Applications submission: **auto-approved on 2026-12-28** (`auto_approved`, Docker apps, non-duplicate); listing appears after the next catalog build. `<Support>` currently points to GitHub issues.

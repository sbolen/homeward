# Unraid

Homeward ships an Unraid Docker template in [`unraid/homeward.xml`](../../unraid/homeward.xml), with an app icon at [`unraid/icon.png`](../../unraid/icon.png).

The template installs the multi-architecture image from GitHub Container Registry, maps `/config` and `/photos`, opens the web interface on port `8787`, and runs the Homeward process as the Unraid `nobody:users` (`99:100`) user by default.

> **Current image pin:** the template's `<Repository>` tracks `ghcr.io/sbolen/homeward:latest`, which currently resolves to stable `0.3.1`. Pin an exact version tag instead if you want to control upgrades manually.

## Install the template

Homeward is listed in Community Applications; open **Apps** in Unraid, search for **Homeward**, and click **Install**. You can also install the template directly from this repository while waiting for the catalog refresh.

### Option A: Add the template file to Unraid

1. Download [`unraid/homeward.xml`](https://raw.githubusercontent.com/sbolen/homeward/main/unraid/homeward.xml).
2. Copy it to your Unraid flash drive at:

   ```text
   /boot/config/plugins/dockerMan/templates-user/my-Homeward.xml
   ```

   You can use the Unraid terminal or a file share such as `\\tower\flash\config\plugins\dockerMan\templates-user\`.
3. In Unraid, open **Docker → Add Container**.
4. Choose **Homeward** from the **Template** dropdown.
5. Review the defaults and fill in:
   - **Config:** `/mnt/user/appdata/homeward` (or your preferred appdata path)
   - **Photos:** `/mnt/user/photos/homeward` (or another share folder with free space)
   - **WebUI Port:** `8787` (change the host port if it is already in use)
   - **PUID:** `99`, **PGID:** `100`, **UMASK:** `022` (Unraid defaults)
   - **Auth Mode:** `password`
   - **Auth Password:** optional; leave blank to create the password on the first web visit, or set a password of at least 10 characters now
6. Click **Apply**. Open `http://YOUR-UNRAID-IP:8787`.
7. On the first visit, create the Homeward password (unless **Auth Password** was set), then connect your Amazon Photos account and count the library.

The template includes `<ExtraParams>--user 0:0</ExtraParams>`. This starts the small entrypoint as root only long enough to set ownership on `/config` and `/photos`, then drops privileges to `PUID:PGID` before starting Homeward. The Homeward process itself never runs as root, and `PUID=0`/`PGID=0` are rejected.

### Option B: Community Applications

Homeward was auto-approved for Community Applications on 2026-12-28; the listing appears after the next catalog build. Once visible:

1. Open **Apps** in Unraid and search for **Homeward**.
2. Click **Install** and review the same fields listed above.
3. Open the WebUI and complete first-run password setup.

## Template reference

| Setting | Default | Notes |
| --- | --- | --- |
| Repository | `ghcr.io/sbolen/homeward:latest` | Currently stable `0.3.1`; pin an exact version tag to control upgrades |
| Network | `bridge` | Publish only the WebUI port; use HTTPS/reverse proxy for remote access |
| WebUI | `http://[IP]:[PORT:8787]` | Port `8787` inside the container |
| Config path | `/mnt/user/appdata/homeward` → `/config` | SQLite catalog, settings, password hash, and saved Amazon session. Back up privately; `session.json` contains cookies. |
| Photos path | `/mnt/user/photos/homeward` → `/photos` | Downloaded originals under `YYYY/MM/` plus hidden `.homeward/` workspace |
| PUID / PGID | `99` / `100` | Unraid `nobody:users`; passed to the entrypoint and used to run Homeward |
| UMASK | `022` | File creation mask for new files and folders |
| Auth Mode | `password` | `password` (default) or `proxy` behind an authenticated reverse proxy |
| Auth Password | *(empty)* | Optional initial/rotating password, at least 10 characters, masked in the UI; stored only as a PBKDF2 hash |
| Public URL | *(empty)* | External HTTPS URL such as `https://homeward.example.com` for future OAuth callbacks |
| Session TTL | `168h` | Browser session lifetime in password mode |
| Request Delay | `120ms` | Pause between Amazon catalog requests |
| Timezone | `UTC` | Timezone for logs and timestamps |

## Ownership handling

The image defaults to non-root UID/GID `1000:1000` when run without `--user`. For Unraid shares, the template overrides this with `PUID=99`, `PGID=100`, and `--user 0:0` so the entrypoint can align the mounted directories with the Unraid `nobody:users` ownership and then drop privileges.

At startup, the entrypoint:

1. Validates `PUID`, `PGID`, and `UMASK`.
2. Sets ownership of `/config` recursively to `PUID:PGID` (the config database and session are small).
3. Sets ownership of `/photos` itself to `PUID:PGID`; new year/month directories and files are created by Homeward as `PUID:PGID`. It does **not** recursively chown a large existing photo archive on every start.
4. Starts Homeward as `PUID:PGID`.

If you change PUID/PGID later and an existing `/photos` archive has old ownership, fix it once from the Unraid terminal before restarting the container:

```bash
chown -R 99:100 /mnt/user/photos/homeward
```

If you remove `<ExtraParams>--user 0:0</ExtraParams>`, the image runs directly as UID/GID `1000:1000` and `PUID`/`PGID` switching is disabled; leave the default extra parameter in place when using PUID/PGID.

For Unraid behind Caddy, Nginx Proxy Manager, or Traefik with HTTPS, see [`reverse-proxy.md`](reverse-proxy.md) and [`authentication.md`](authentication.md).

## Updating

1. **Back up `/config`** (especially `homeward.db` and `session.json`) before a major update.
2. In Unraid, check **Docker** for the Homeward container update and apply it, or change the pinned image tag and recreate/pull the image. With `latest`, a new stable image is picked up by Unraid's normal update check.
3. **Catalog, saved Amazon session, settings, and photos stay in `/config` and `/photos`**, so they survive image replacement. Browser login sessions live in memory and you will sign in again after the container is recreated.
4. Open the WebUI, sign in, confirm **Settings → About** shows the expected version, and verify the connection/catalog are intact.
5. Database migrations run automatically on startup. If you need to roll back, stop the container, restore the saved `/config/homeward.db` copy if necessary, and set the previous image tag.

## What to verify on a real Unraid host

Verified on a real Unraid host on 2026-12-28 with `v0.3.0`. Keep this checklist for future upgrades:

- [x] Fresh install from the template starts the container and `http://UNRAID-IP:8787` opens the Homeward setup/login page.
- [x] First-run password setup or **Auth Password** login works; `/api/health` reports the expected version.
- [x] The setup and login pages render the intended type weights with no doubled CSS `font-weight` declarations (Safari and Firefox on macOS; issue #33).
- [x] Connecting a test Amazon account and counting/downloading a small set succeeds.
- [x] Archive files land under `/mnt/user/photos/homeward/YYYY/MM/` and are owned by `99:100` (`nobody:users`).
- [x] `/mnt/user/appdata/homeward/homeward.db` and `session.json` (mode `0600`) exist and are owned by `99:100`.
- [x] Settings (for example parallel downloads) and the Amazon connection survive a container restart.
- [x] After an image update, the catalog, saved Amazon session, settings, and archive files are intact; browser sign-in works again and **About** shows the new tag's version.
- [x] `docker inspect` reports the Homeward container as `healthy`.
- [x] No files or unexpected writes appear outside `/config` and `/photos` (`docker diff <container>` should be empty).

## Troubleshooting

- **WebUI does not open:** check the container logs in Unraid; confirm port `8787` is not already used by another container and that the WebUI port mapping is present.
- **Container exits with `homeward: PUID ...` or `PGID ...` error:** the template's `<ExtraParams>--user 0:0</ExtraParams>` is required for PUID/PGID switching; keep PUID/PGID numeric and non-zero (`99`/`100` on Unraid).
- **Permission denied writing photos:** check `/mnt/user/photos/homeward` ownership. If it contains files from an earlier UID/GID, run `chown -R 99:100 /mnt/user/photos/homeward` once and restart.
- **Forgot password:** set **Auth Password** to a new value (at least 10 characters) and restart the container; Homeward rotates the stored hash. After signing in, you can clear the variable and restart again if you prefer. See [`authentication.md`](authentication.md).
- **Session expired:** in Homeward, click **Reconnect** and paste fresh Amazon cookies. The catalog and archive stay intact.
- **Reverse proxy / HTTPS:** see [`reverse-proxy.md`](reverse-proxy.md); keep `HOMEWARD_TRUSTED_PROXIES` restricted to the proxy's IP or Docker network.
- **Healthcheck `unhealthy`:** inspect container logs; verify `/api/health` from the Unraid terminal with `docker exec Homeward wget -qO- http://127.0.0.1:8787/api/health`.

## Publishing to Community Applications

Community Applications scans the public GitHub repository, parses the template XML and `ca_profile.xml`, checks for duplicate listings, and publishes approved Docker apps on the next catalog build. The full checklist, listing details, and ready-to-post support thread draft are in [`community-applications.md`](community-applications.md).

Before submitting:

1. Confirm stable `v0.3.1` is published and `ghcr.io/sbolen/homeward:latest` exists; `unraid/homeward.xml` tracks `latest`.
2. Create the Unraid forum support thread from the draft in [`community-applications.md`](community-applications.md), then put its URL in `unraid/homeward.xml` `<Support>` and `ca_profile.xml` `<Forum>`.
3. Confirm `ca_profile.xml` and `LICENSE` are at the repository root, `<Date>`/`<Changelog>` are current, and the icon/screenshot raw URLs return 200.
4. Validate `unraid/homeward.xml` and `ca_profile.xml`, then submit `https://github.com/sbolen/homeward` at [ca.unraid.net/submit/new](https://ca.unraid.net/submit/new), run **Validate** and **Scan**, review the listing, and submit for review.
5. Do not announce that Homeward is listed in Community Applications until the portal shows it approved/published.

The template follows the Community Applications repository XML format with one `<Container version="2">` per app, all config entries using the required attributes, GitHub-hosted icon/screenshot URLs, and a changelog.

### Local template validation status

The template XML and icon are committed in this repository. Local validation covers XML syntax, template fields, container startup as `99:100` with the entrypoint ownership switch, and local restart/persistence behavior. Real Unraid host validation passed for fresh install, ownership, restart, image-update persistence, and auth typography on stable `v0.3.0`; issue #13 is closed.

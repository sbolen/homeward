# Docker deployment

Homeward is published as a small multi-architecture container image at:

```text
ghcr.io/sbolen/homeward
```

The image contains the Go server, the embedded web interface, CA certificates, and timezone data. It runs as a non-root user and stores everything in two volumes: `/config` for state and `/photos` for the archive.

## Image tags

| Tag | Meaning |
| --- | --- |
| `latest` | Most recent stable release |
| `X.Y.Z` | Exact release, for example `0.3.0` — best for reproducible installs |
| `X.Y` | Latest patch release in a minor line |
| `sha-<short>` | Image built from a specific commit |

Images are published for **`linux/amd64`** and **`linux/arm64`**. Pin an exact version for an always-on server and upgrade deliberately.

## Quick start with Compose

The repository includes [`docker-compose.yml`](../../docker-compose.yml), which binds Homeward to localhost only and uses named volumes:

```bash
docker compose up -d
docker compose ps
```

Open <http://127.0.0.1:8787>. On the first visit, Homeward asks you to create the password that protects the web interface. Password mode is enabled by default in the image.

Useful checks:

```bash
# Container health should become "healthy"
docker inspect --format '{{.State.Health.Status}}' homeward

# Follow logs
docker compose logs -f homeward

# Stop without deleting state or photos
docker compose down
```

> **Security note:** The container enables password authentication by default, but the example publishes the port on `127.0.0.1` only. Keep it loopback-only until you finish first-run setup and put HTTPS in front of it; never expose port `8787` directly to the internet. See [`authentication.md`](authentication.md) for password recovery and trusted reverse-proxy mode.

## Volumes and permissions

| Container path | Purpose |
| --- | --- |
| `/config` | SQLite catalog, settings, and saved Amazon session (`session.json`, mode `0600`) |
| `/photos` | Downloaded originals under `YYYY/MM/` and the hidden `.homeward/` workspace |

Both volumes are required for upgrades and restarts. The container runs as **UID/GID `1000:1000`** by default and is designed to write only inside `/config` and `/photos`.

For host ownership mapping (for example Unraid's `99:100`), start the container with `--user 0:0` and set `PUID` and `PGID`. The small entrypoint starts as root only to set ownership, then drops privileges with `su-exec` and runs Homeward as `PUID:PGID`. PUID/PGID `0` is rejected. See [`unraid.md`](unraid.md) for the Unraid template behavior.

Named volumes work without host permission setup. For bind mounts on Linux, create the directories and give them to UID/GID `1000:1000` first:

```bash
mkdir -p ./homeward/config ./homeward/photos
sudo chown -R 1000:1000 ./homeward/config ./homeward/photos
```

Or map a different owner with PUID/PGID:

```bash
docker run -d --user 0:0 -e PUID=99 -e PGID=100 \
  -p 127.0.0.1:8787:8787 \
  -v /mnt/user/appdata/homeward:/config \
  -v /mnt/user/photos/homeward:/photos \
  ghcr.io/sbolen/homeward:0.3.0
```

Example bind-mount Compose file:

```yaml
services:
  homeward:
    image: ghcr.io/sbolen/homeward:0.3.0
    container_name: homeward
    restart: unless-stopped
    ports:
      - "127.0.0.1:8787:8787"
    volumes:
      - ./homeward/config:/config
      - ./homeward/photos:/photos
```

Do not run the archive as root just to avoid permissions; fix the ownership of the share instead.

## Environment variables

| Variable | Default in image | Purpose |
| --- | --- | --- |
| `HOMEWARD_ADDR` | `0.0.0.0:8787` | Listen address inside the container. Binding beyond loopback requires `password` or `proxy` auth mode. |
| `HOMEWARD_DATA_DIR` | `/config` | SQLite database, settings, and saved session |
| `HOMEWARD_PHOTOS_DIR` | `/photos` | Photo archive destination |
| `HOMEWARD_AUTH_MODE` | `password` | Browser authentication: `password`, `proxy`, or `none` (non-loopback binds reject `none`) |
| `HOMEWARD_AUTH_PASSWORD` | *(unset)* | Optional initial or rotating password (at least 10 characters); only its hash is stored |
| `HOMEWARD_SESSION_TTL` | `168h` | Browser session lifetime in password mode |
| `HOMEWARD_TRUSTED_PROXIES` | *(unset)* | Required for `proxy` mode; comma-separated proxy IPs/CIDRs |
| `HOMEWARD_PROXY_USER_HEADER` | `X-Forwarded-User` | Identity header trusted only from configured proxies |
| `HOMEWARD_PUBLIC_URL` | *(unset)* | External HTTPS base URL used for future OAuth callbacks |
| `PUID` | `1000` with root init | Numeric UID when started with `--user 0:0`; the app drops to this UID. Ignored when already non-root. |
| `PGID` | `1000` with root init | Numeric GID when started with `--user 0:0` |
| `UMASK` | `022` | File creation mask for new files and folders |
| `HOMEWARD_REQUEST_DELAY` | `120ms` | Pause between Amazon catalog requests; accepts a duration (`250ms`, `1s`) or milliseconds |
| `TZ` | `UTC` | Timezone for container logs and timestamps |

The development-only overrides (`HOMEWARD_AMAZON_API_BASE`, `HOMEWARD_DOWNLOAD_BASE`) are not needed for normal container use.

## Healthcheck

The image includes a `HEALTHCHECK` that requests `http://127.0.0.1:8787/api/health` every 30 seconds. Docker reports the container as `healthy` once the server is answering and `unhealthy` if it stops responding. The endpoint returns JSON such as:

```json
{"name":"homeward","ok":true,"version":"0.3.0"}
```

## Upgrading

1. Pin the desired tag in `docker-compose.yml` (or pull the exact version).
2. Optionally back up `/config/homeward.db`; it contains the catalog and saved settings.
3. Pull and recreate the container:

   ```bash
   docker compose pull
   docker compose up -d
   ```

4. Confirm the healthcheck, then check **Settings** in the UI. The version badge should match the image tag without the leading `v` (image tag `0.3.0` shows as `v0.3.0`).
5. Existing catalog, saved Amazon session, settings, and photos are preserved because they live in `/config` and `/photos`. Browser login sessions are held in memory, so sign in again after the container is replaced.

Database migrations run automatically at startup. To roll back, stop the container, restore the `/config/homeward.db` copy from before the upgrade if needed, set the previous image tag, and run `docker compose up -d`. Do not delete `/photos` during an upgrade or rollback.

## Backup notes

- Back up `/config` for the catalog, settings, and saved session. Treat `session.json` as a credential — it contains Amazon session cookies.
- Back up `/photos` for the archived originals and hidden workspace state.
- Stopping the container before copying `/config/homeward.db` gives the cleanest database snapshot.

## Building locally

```bash
docker build --build-arg VERSION=0.3.0 -t ghcr.io/sbolen/homeward:local .
HOMEWARD_IMAGE=ghcr.io/sbolen/homeward:local docker compose up -d
```

To build both supported architectures with Buildx:

```bash
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  --build-arg VERSION=0.3.0 \
  -t ghcr.io/sbolen/homeward:local \
  .
```

## Publishing

Pushing a version tag triggers `.github/workflows/publish-image.yml`:

```bash
git tag v0.3.0
git push origin v0.3.0
```

The workflow builds `linux/amd64` and `linux/arm64`, injects the version without the leading `v` into the binary and OCI labels, and pushes the version, minor, and commit tags to GitHub Container Registry.

## Troubleshooting

- **`unhealthy` status:** run `docker compose logs homeward` and check `/api/health` from inside the container with `docker exec homeward wget -qO- http://127.0.0.1:8787/api/health`.
- **Sign-in or forgotten password:** see [`authentication.md`](authentication.md) for password reset/recovery and trusted-proxy mode.
- **Reverse proxy or HTTPS:** see [`reverse-proxy.md`](reverse-proxy.md) for tested Caddy, Nginx Proxy Manager, and Traefik examples.
- **Permission denied on bind mounts:** confirm the host directories are owned by `1000:1000`, or switch to named volumes. For another owner such as Unraid's `99:100`, start with `--user 0:0` and set `PUID=99`/`PGID=100`; if an existing archive has old ownership, run `chown -R 99:100` on that path once.
- **Port already in use:** change the host side of the port mapping (for example `127.0.0.1:8788:8787`) and open the new URL.
- **Wrong architecture:** use an official multi-architecture tag; the published image supports `linux/amd64` and `linux/arm64`.

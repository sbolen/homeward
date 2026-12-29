# Reverse proxy and TLS

Homeward should be reached through HTTPS when it is used beyond `localhost`. This guide gives tested examples for **Caddy 2** and **Nginx Proxy Manager (NPM)**, with an optional Traefik snippet.

> **Do not expose Homeward directly to the internet.** Terminate TLS at the proxy, enable authentication for the web interface, keep the Homeward container on a private network without a published host port, and never publish port `8787` directly. Password mode is enabled by default in the container image; see [`authentication.md`](authentication.md) for password and trusted-proxy auth modes.

## Before you configure the proxy

### 1. Choose how Homeward authenticates the browser

**Password mode (recommended default):**

```yaml
environment:
  HOMEWARD_AUTH_MODE: password
  HOMEWARD_TRUSTED_PROXIES: 172.30.0.0/24
  HOMEWARD_PUBLIC_URL: https://homeward.example.com
```

- Keep `HOMEWARD_AUTH_MODE=password`.
- Set `HOMEWARD_TRUSTED_PROXIES` to the proxy container's IP or the Docker network CIDR that contains it. This lets Homeward trust `X-Forwarded-Proto: https` (so cookies are marked `Secure`) and `X-Forwarded-For` (for login throttling). It does **not** bypass the password.
- On first visit through HTTPS, create the password, or pre-set `HOMEWARD_AUTH_PASSWORD`. See [`authentication.md`](authentication.md).

**Trusted-proxy SSO mode:**

```yaml
environment:
  HOMEWARD_AUTH_MODE: proxy
  HOMEWARD_TRUSTED_PROXIES: 172.30.0.0/24
  HOMEWARD_PROXY_USER_HEADER: X-Forwarded-User
  HOMEWARD_PUBLIC_URL: https://homeward.example.com
```

- Your proxy or auth gateway must authenticate the user and set the configured header after authentication.
- The proxy must strip or overwrite any client-supplied copy of that header before forwarding. Homeward only trusts the header when the TCP peer is in `HOMEWARD_TRUSTED_PROXIES`.
- Missing or untrusted headers return `401`.

### 2. Set the external public URL

Set `HOMEWARD_PUBLIC_URL` to the exact HTTPS URL users open in the browser, with no trailing slash, query string, or fragment:

```text
HOMEWARD_PUBLIC_URL=https://homeward.example.com
```

Homeward validates and stores this value. Future provider OAuth callbacks will build their redirect URLs from it, so set it now if you know the final hostname. It must match the URL in the proxy's TLS certificate and DNS record.

### 3. Proxy defaults to preserve

- **Body size:** Homeward's JSON API accepts request bodies up to 1 MiB. Allow at least 2 MiB at the proxy so cookie headers and JSON payloads are never cut off early. Homeward has no large upload endpoint.
- **Timeouts:** most work runs in the background (scanning and downloading are polled from the browser), but `POST /api/connection` can take up to 75 seconds and manifest export up to 60 seconds. Use proxy read/send timeouts of **300 seconds** for safety.
- **Forwarded headers:** preserve `Host`, `X-Forwarded-For`, `X-Forwarded-Proto`, and (in proxy mode) the configured identity header. Homeward ignores `X-Forwarded-*` from addresses outside `HOMEWARD_TRUSTED_PROXIES`.
- **No WebSocket requirement:** Homeward uses ordinary HTTP polling and fetch requests.
- **TLS:** force HTTP to HTTPS at the proxy and use a trusted certificate for the public hostname.

### 4. Find the trusted proxy network

When Homeward and the proxy share a Docker Compose network, the source IP Homeward sees is the proxy container's address on that network. Use a fixed subnet in Compose so the allowlist is predictable:

```yaml
networks:
  proxy:
    ipam:
      config:
        - subnet: 172.30.0.0/24
```

Then set `HOMEWARD_TRUSTED_PROXIES=172.30.0.0/24` (or a narrower address, such as `172.30.0.10/32`, for a fixed proxy IP). Never use `0.0.0.0/0`; Homeward rejects an all-addresses range.

## Caddy 2

Save this `Caddyfile` beside your Compose file. Caddy obtains and renews a public certificate automatically for a real domain. Replace `homeward.example.com` with your hostname.

```caddyfile
homeward.example.com {
	encode zstd gzip
	request_body {
		max_size 2MB
	}
	reverse_proxy homeward:8787 {
		transport http {
			read_timeout 300s
			write_timeout 300s
		}
	}
}
```

Caddy sets `Host`, `X-Forwarded-For`, and `X-Forwarded-Proto` automatically.

Compose example with Caddy and Homeward on a private network (no published Homeward port):

```yaml
services:
  homeward:
    image: ghcr.io/sbolen/homeward:0.3.1
    restart: unless-stopped
    environment:
      HOMEWARD_AUTH_MODE: password
      HOMEWARD_TRUSTED_PROXIES: 172.30.0.0/24
      HOMEWARD_PUBLIC_URL: https://homeward.example.com
      HOMEWARD_REQUEST_DELAY: 120ms
    volumes:
      - homeward-config:/config
      - homeward-photos:/photos
    networks: [proxy]

  caddy:
    image: caddy:2-alpine
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile:ro
      - caddy-data:/data
      - caddy-config:/config
    networks: [proxy]

volumes:
  homeward-config:
  homeward-photos:
  caddy-data:
  caddy-config:

networks:
  proxy:
    ipam:
      config:
        - subnet: 172.30.0.0/24
```

### Caddy with SSO identity forwarding

If Caddy authenticates through a forward-auth service (for example Authelia), copy the authenticated username into Homeward's header and switch Homeward to `HOMEWARD_AUTH_MODE=proxy`:

```caddyfile
homeward.example.com {
	encode zstd gzip
	request_body {
		max_size 2MB
	}
	forward_auth authelia:9091 {
		uri /api/verify?rd=https://auth.example.com/
		copy_headers Remote-User>X-Forwarded-User
	}
	reverse_proxy homeward:8787 {
		transport http {
			read_timeout 300s
			write_timeout 300s
		}
	}
}
```

Keep `HOMEWARD_TRUSTED_PROXIES` set to Caddy's network. `copy_headers` overwrites `X-Forwarded-User` from the auth response, so a client cannot supply its own value.

## Nginx Proxy Manager

Create a **Proxy Host** in Nginx Proxy Manager with these values:

| Field | Value |
| --- | --- |
| Domain Names | `homeward.example.com` |
| Scheme | `http` |
| Forward Hostname / IP | `homeward` |
| Forward Port | `8787` |
| Block Common Exploits | Enabled |
| Websockets Support | Optional (not required) |
| SSL | Request a new SSL certificate, Force SSL enabled |

On the **Advanced** tab, add the following custom configuration:

```nginx
client_max_body_size 2m;
proxy_connect_timeout 10s;
proxy_read_timeout 300s;
proxy_send_timeout 300s;

proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

Connect NPM and Homeward to the same private Docker network, do not publish Homeward's port separately, and set `HOMEWARD_TRUSTED_PROXIES` to that network or NPM's fixed IP. The equivalent standalone Nginx server block is:

```nginx
server {
    listen 443 ssl;
    server_name homeward.example.com;

    ssl_certificate     /etc/nginx/certs/fullchain.pem;
    ssl_certificate_key /etc/nginx/certs/privkey.pem;
    client_max_body_size 2m;

    location / {
        proxy_pass http://homeward:8787;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_connect_timeout 10s;
        proxy_read_timeout 300s;
        proxy_send_timeout 300s;
    }
}
```

For proxy-auth mode through Nginx/NPM, an authenticating layer must supply the user header. Do not set `X-Forwarded-User` from an untrusted request header. For example, when an auth gateway provides the authenticated username as `$remote_user`, add it only inside the authenticated location:

```nginx
proxy_set_header X-Forwarded-User $remote_user;
```

Then set `HOMEWARD_AUTH_MODE=proxy` and keep `HOMEWARD_TRUSTED_PROXIES` limited to the Nginx/NPM address.

## Traefik (optional)

Traefik sets `X-Forwarded-For` and `X-Forwarded-Proto` automatically. Attach labels to the Homeward service and put Traefik and Homeward on the same network:

```yaml
services:
  homeward:
    image: ghcr.io/sbolen/homeward:0.3.1
    networks: [proxy]
    environment:
      HOMEWARD_AUTH_MODE: password
      HOMEWARD_TRUSTED_PROXIES: 172.30.0.0/24
      HOMEWARD_PUBLIC_URL: https://homeward.example.com
    labels:
      - traefik.enable=true
      - traefik.http.routers.homeward.rule=Host(`homeward.example.com`)
      - traefik.http.routers.homeward.entrypoints=websecure
      - traefik.http.routers.homeward.tls.certresolver=letsencrypt
      - traefik.http.services.homeward.loadBalancer.server.port=8787
```

Use the actual Traefik network CIDR or proxy IP for `HOMEWARD_TRUSTED_PROXIES`; do not publish Homeward's port directly.

## Verification checklist

After starting the stack, check through the HTTPS hostname:

1. `GET https://homeward.example.com/api/health` returns `200` with JSON and the expected version. This route is intentionally public for healthchecks.
2. `GET https://homeward.example.com/api/state` returns `401` before signing in and unauthenticated `/assets/...` requests are rejected.
3. Opening `/` shows Homeward's setup or sign-in page, not the application shell.
4. After setup/login, the session cookie has `Secure`, `HttpOnly`, and `SameSite=Lax`.
5. `GET /api/state` returns `200` with `"auth":{"mode":"password","authenticated":true}` (or mode `proxy` in header mode), and the manifest download works after a scan.
6. A request body larger than the proxy limit returns `413`; normal JSON actions succeed.
7. With proxy mode, removing the identity header (or sending it from an untrusted source) returns `401`. A client-supplied header must be overwritten by the proxy.

### Troubleshooting

- **Redirect loop or sign-in page keeps returning:** in password mode, check `HOMEWARD_TRUSTED_PROXIES` includes the proxy's actual network/IP. Without trust, `X-Forwarded-Proto: https` is ignored and the `Secure` cookie is not set on an HTTPS reverse proxy.
- **`401` in proxy mode:** confirm the proxy sends `HOMEWARD_PROXY_USER_HEADER` on every request and that the proxy's source IP is listed in `HOMEWARD_TRUSTED_PROXIES`.
- **`413 Request Entity Too Large`:** raise `client_max_body_size` (Nginx/NPM) or `request_body` max size (Caddy) to at least 2 MiB.
- **`504 Gateway Timeout` on connection testing or manifest export:** raise `proxy_read_timeout` / `read_timeout` to 300 seconds.
- **Wrong cookies or mixed content:** make sure the public URL is `https://` and the proxy forwards `X-Forwarded-Proto: https`.

The Caddy and Nginx configurations in this guide are exercised against the published multi-architecture Homeward container: TLS login/setup, logout, `Secure` cookie handling, unauthorized and authorized API access, request-size rejection, and trusted proxy-header authentication.

# Contributing to Homeward

Thanks for helping bring photo libraries home. Homeward is deliberately small: a Go server with an embedded React interface, local SQLite state, and one provider at a time. Please keep changes focused and preserve the archive-safety guarantees.

## Development setup

Requirements: Go 1.26+ and Node.js 22.12+.

```bash
make build       # install frontend deps, build UI, build bin/homeward
make test        # go test ./... plus frontend typecheck
make demo        # synthetic Amazon API + Homeward on 127.0.0.1:8787
```

Before opening a pull request:

- Run `make test`, `go vet ./...`, and `go test -race ./...`.
- Update docs when behavior, configuration, or the manifest schema changes.
- Do not commit cookies, session files, signed URLs, account ids, or personal library data. Test fixtures must be synthetic or scrubbed.
- Do not weaken the read-only Amazon client, archive-safety checks, redirect credential stripping, CSP, or same-origin guards without a security discussion.
- Add tests for both failure and success paths. The fake Amazon API (`internal/fakeamazon`) is the default test fixture; no live account is needed for normal CI.

## Live Amazon smoke workflow

`.github/workflows/live-smoke.yml` is a manually triggered, **count-only** check that catches Amazon endpoint and authentication drift between releases. It never downloads media and never deletes, uploads, or changes anything in Amazon Photos.

### What it does

1. Runs only on the canonical `sbolen/homeward` repository.
2. Skips cleanly with a notice when `AMAZON_SMOKE_COOKIE` is not configured.
3. Starts a temporary Homeward server with throwaway data and photo directories.
4. Connects with the smoke account, runs a full inventory scan, requires the listed count to match Amazon's reported total with no warnings, and requires at least `AMAZON_SMOKE_MIN_ITEMS` items (default `1`).
5. Prints only aggregate results and the server log. The `cmd/smoke` probe never prints cookie values or signed URLs. Only the temporary server log (also free of credentials) is uploaded when a run fails.

### Repository secret and variables

Configure these under **Settings → Secrets and variables → Actions** on `sbolen/homeward`:

| Name | Type | Required | Purpose |
| --- | --- | --- | --- |
| `AMAZON_SMOKE_COOKIE` | Secret | Yes | Full `Cookie` request header from a signed-in browser session for the dedicated smoke account. |
| `AMAZON_SMOKE_SITE` | Variable | No | Marketplace key such as `com` (default), `co.uk`, `de`, or `fr`. |
| `AMAZON_SMOKE_MIN_ITEMS` | Variable | No | Minimum expected catalog size; default `1`. |

Use a **dedicated test Amazon account with a small, synthetic photo library** if possible. Do not point the smoke workflow at a personal library. The smoke run reports the library count in the workflow log; treat that count as public information on a public repository.

### Setup and rotation

1. In a private browser window, sign in to the smoke account at Amazon Photos for the chosen marketplace.
2. Copy the full `Cookie` request header (or a `Cookie` value from **Copy as cURL**) from a request to that Amazon host, exactly as for the in-app connection. See [`docs/connect.md`](docs/connect.md) for per-browser steps.
3. Add or update the `AMAZON_SMOKE_COOKIE` Actions secret. Never commit it, paste it into an issue, or include it in a screenshot.
4. Trigger **Actions → Live Amazon smoke → Run workflow** on `main`.
5. When the session expires (the smoke tool reports a connect/401 error), repeat steps 1–3 with fresh cookies.
6. If the smoke account may have been compromised, change its Amazon password and sign out all sessions first, then rotate `AMAZON_SMOKE_COOKIE`. Treat any leaked cookie as full account access.

Secrets are available only to workflows running in the canonical repository; forks do not receive them. This workflow is `workflow_dispatch` only and runs no pull-request code with secrets. Do not add `pull_request_target` or run untrusted branch code with the secret.

### When the workflow fails

- **401 / session rejected:** refresh `AMAZON_SMOKE_COOKIE` from a new sign-in. This is expected periodically because browser sessions expire.
- **Count mismatch or warnings:** run the workflow again in case the library changed mid-scan; if it repeats, open an issue with the sanitized counts and warning text.
- **Endpoint or parser failure:** open an issue with the error message and downloaded server log artifact only. Never attach cookies, request headers, or signed URLs. Add a fake-server regression test before fixing the client.

## Pull request checklist

- [ ] Tests pass locally (`make test`, `go vet ./...`, `go test -race ./...`).
- [ ] Behavior changes have tests with synthetic fixtures.
- [ ] Docs/README/manifest schema are updated when needed.
- [ ] No credentials, personal library identifiers, or signed URLs appear in code, logs, fixtures, or screenshots.
- [ ] Archive-safety guarantees remain intact: read-only toward Amazon, no overwrites, verify before final naming.

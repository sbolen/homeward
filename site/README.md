# homeward.photos website

Static website for Homeward at <https://homeward.photos> — landing page, install guide and documentation, running feature list, FAQ, and 404. Plain HTML/CSS/JS with self-hosted fonts and real app screenshots from the synthetic demo library. No build step. The only third-party script is Cloudflare Web Analytics, enabled through the proxied zone and allowed by the CSP.

## Preview locally

From the repository root:

```bash
python3 -m http.server 4173 --bind 127.0.0.1 --directory site
```

Open <http://127.0.0.1:4173/>.

## Structure

```text
site/
  index.html            landing page (hero, how it works, features, validation, feature list preview, FAQ preview, install CTA)
  docs/index.html       install guide + documentation (source, Docker, Unraid, operations, manifest, config, auth, proxy, troubleshooting)
  features/index.html   running feature list with All / Shipped / In progress / Planned filters
  faq/index.html        full FAQ with category navigation and live search
  blog/index.html       blog index
  blog/homeward/index.html  post: motivation, two-day spike, architecture decisions, validation, and backlog
  privacy/index.html    privacy notice for the website and the self-hosted app
  404.html              not-found page
  assets/site.css       shared design system and responsive layout
  assets/site.js        progressive enhancements (nav, copy, TOC, filters, FAQ search)
  assets/fonts/         bundled Manrope Variable + Instrument Serif (from the app's fontsource packages)
  assets/screenshots/   real app screenshots from docs/screenshots (synthetic demo library)
  assets/favicon.svg    Homeward mark
  _headers              security headers and asset caching for Cloudflare Workers static assets
  .assetsignore         files excluded from the deployed assets directory
  robots.txt, sitemap.xml
```

Content must stay truthful to `README.md`, `HANDOFF.md`, and the repository docs: the current stable image is `ghcr.io/sbolen/homeward:0.3.0` (`latest` resolves to it), Unraid real-host validation passed for fresh install, ownership, restart, and image-update persistence, and live validation is not a complete full-library run. Update the "Last updated" dates on the feature list and docs when status changes.

## Deploy to Cloudflare

The site is deployed as an assets-only Cloudflare Worker named `homeward-site` in the personal Cloudflare account (`personal` CLI profile, activated for this repository). Production URL: <https://homeward.photos>.

`site/cloudflare.config.ts` declares the Worker and attaches the custom domain:

```ts
worker: {
  name: "homeward-site",
  compatibilityDate: "2026-12-08",
  domains: ["homeward.photos"],
}
```

Deploy from `site/`:

```bash
cd site
npm install                 # first time only; provides the cf/config import
cf deploy . --message "Update homeward.photos"
```

A dry run validates without uploading:

```bash
cd site
cf deploy . --dry-run
```

Cloudflare creates/updates the Worker's DNS record and certificate for `homeward.photos` when the custom domain is declared in `cloudflare.config.ts`. To add another hostname later (for example `www.homeward.photos`), add it to `domains` and redeploy. The Worker name also comes from `site/package.json`. `.cloudflare/` build output and `node_modules/` are gitignored.

Note: missing paths currently return an empty HTTP 404 body from the assets-only Worker; `/404.html` is present in the uploaded assets. A configured `not_found_handling: "404-page"` (via Wrangler) would serve it automatically, but `cf deploy` assets-only output does not currently set that option.

Cloudflare Web Analytics is enabled for the zone with automatic setup. Cloudflare injects its cookieless beacon into HTML; no analytics snippet is checked into `site/`. The CSP in `_headers` allows the beacon script, and beacons go to same-origin `/cdn-cgi/rum`.

## Design and Impeccable

- `PRODUCT.md` records product truth.
- `DESIGN.md` + `.impeccable/design.json` record the Homeward design system and website extensions (archive ledger, receipt card, photo prints, status pills, code blocks).
- `.impeccable/config.json` enables the design hook for this project; `config.local.json` and `.impeccable/review/` are local runtime state and stay uncommitted (the review folder ignores itself).
- The site inherits the app's Cool Ledger identity (neutral gray paper, navy structure, signal orange action, lime verification accents; Open Color–shaded tokens; Instrument Serif + Manrope) and its sacred-geometry mark.
- Do not add third-party fonts, other analytics, or scripts. `_headers` enforces a self-only CSP with one exception for the Cloudflare Web Analytics script host (`https://static.cloudflareinsights.com`). Beacons post to same-origin `/cdn-cgi/rum`; `connect-src 'self'` covers that.

---
name: Homeward
description: A safe way home for your Amazon Photos library.
colors:
  paper: "#f8f9fa"
  paper-deep: "#f1f3f5"
  card: "#ffffff"
  card-strong: "#ffffff"
  ink: "#212529"
  ink-soft: "#343a40"
  muted: "#495057"
  faint: "#868e96"
  line: "#dee2e6"
  line-strong: "#ced4da"
  line-control: "#868e96"
  navy: "#14436b"
  navy-deep: "#0a243c"
  navy-mid: "#1864ab"
  on-dark: "#f8f9fa"
  accent: "#c2410c"
  accent-deep: "#a63608"
  accent-ink: "#b83a08"
  accent-soft: "#fff4e6"
  accent-pale: "#fff8f0"
  warn-soft: "#fff4e6"
  warn-ink: "#b83a08"
  warn-strong: "#8a2c05"
  blue: "#1864ab"
  blue-soft: "#e7f5ff"
  blue-bright: "#74c0fc"
  lime-ink: "#497808"
  lime-soft: "#f4fce3"
  lime-bright: "#a9e34b"
  lime-mark: "#5c940d"
  orange-bright: "#ffa94d"
  orange-mark: "#e8590c"
  red: "#c92a2a"
  red-soft: "#fff5f5"
  red-ink: "#a61e1e"
typography:
  display:
    fontFamily: "Instrument Serif, Iowan Old Style, Palatino Linotype, Georgia, serif"
    fontSize: "clamp(3.05rem, 6.4vw, 5.9rem)"
    fontWeight: 400
    lineHeight: "0.94"
    letterSpacing: "-0.024em"
  heading:
    fontFamily: "Instrument Serif, Iowan Old Style, Palatino Linotype, Georgia, serif"
    fontSize: "clamp(2.35rem, 4.4vw, 3.9rem)"
    fontWeight: 400
    lineHeight: "1.0"
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Instrument Serif, Iowan Old Style, Palatino Linotype, Georgia, serif"
    fontSize: "1.6rem"
    fontWeight: 400
    lineHeight: "1.1"
  body:
    fontFamily: "Manrope Variable, Manrope, ui-sans-serif, system-ui, sans-serif"
    fontSize: "16px"
    fontWeight: 500
    lineHeight: "1.65"
  label:
    fontFamily: "Manrope Variable, Manrope, ui-sans-serif, system-ui, sans-serif"
    fontSize: "12px"
    fontWeight: 750
    lineHeight: "1.4"
  mono:
    fontFamily: "ui-monospace, SF Mono, Menlo, Consolas, monospace"
    fontSize: "12px"
    fontWeight: 600
    lineHeight: "1.7"
rounded:
  sm: "13px"
  md: "18px"
  lg: "24px"
  xl: "30px"
  pill: "999px"
spacing:
  xs: "6px"
  sm: "12px"
  md: "18px"
  lg: "28px"
  xl: "48px"
  gutter: "clamp(20px, 4.5vw, 48px)"
  section: "clamp(76px, 10vw, 132px)"
components:
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "#ffffff"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    padding: "12px 20px"
  button-primary-hover:
    backgroundColor: "{colors.accent-deep}"
    textColor: "#ffffff"
  button-outline:
    backgroundColor: "{colors.card}"
    textColor: "{colors.ink}"
    borderColor: "{colors.line-control}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    padding: "12px 20px"
  pill-shipped:
    backgroundColor: "{colors.lime-soft}"
    textColor: "{colors.lime-ink}"
    rounded: "{rounded.pill}"
    padding: "4px 10px"
  pill-progress:
    backgroundColor: "{colors.warn-soft}"
    textColor: "{colors.warn-ink}"
    rounded: "{rounded.pill}"
    padding: "4px 10px"
  pill-planned:
    backgroundColor: "{colors.paper-deep}"
    textColor: "{colors.ink-soft}"
    rounded: "{rounded.pill}"
    padding: "4px 10px"
  pill-alpha:
    backgroundColor: "{colors.accent-soft}"
    textColor: "{colors.accent-ink}"
    rounded: "{rounded.pill}"
    padding: "4px 10px"
  pill-info:
    backgroundColor: "{colors.blue-soft}"
    textColor: "{colors.blue}"
    rounded: "{rounded.pill}"
    padding: "4px 10px"
---

# Design System: Homeward

## Overview

**Creative North Star: "The Archive Ledger"**

Homeward is a self-hosted photo archiver, and its surfaces read like a well-kept archival field guide rather than a backup-tool dashboard. The identity is now **Cool Ledger**: neutral gray paper, deep blue structural bands, signal orange for the one action that matters, and lime reserved for verification. Open Color 1.9.1 is the shading foundation for every ramp, with AA-extended end shades (orange 10–11, blue 10–12, lime 10–11, red 10) where text or filled controls need contrast. The archive-ledger vocabulary carries over unchanged: manifests, checked file paths, verification stamps, and real application screenshots treated as physical prints.

The world keeps the Homeward app and homeward.photos aligned: gray paper is the ground, navy carries structure (sidebar, narrative bands, footer, code panels), orange marks action and in-progress attention, blue carries links, information, selection, and active work, and lime marks anything verified, shipped, or healthy. Instrument Serif display pairs with Manrope body; monospace is kept for file paths, commands, verification levels, and tabular metadata.

**Key Characteristics:**
- Neutral gray paper (`#f8f9fa`) with fixed subtle grain; deep navy bands for narrative, sidebar, footer, and code panels.
- Open Color–shaded tokens: gray 0–9, orange 0–11, blue 0–12, lime 0–11, red 0–10.
- Instrument Serif display headlines paired with Instrument Serif titles and Manrope body/UI copy.
- Orange used for primary actions, one emphasized phrase per heading at most, focus (on light), and in-progress states.
- Blue used for structure, links, info/success alternatives, active/selection states, and progress work.
- Lime used sparingly as the verification accent: shipped/healthy pills, checkmarks, stamps, syntax keys, and dark-band chapter numerals.
- Real product screenshots shown as captioned prints; no stock photography or fabricated metrics.

## Colors

Open Color 1.9.1 (https://yeun.github.io/open-color/) supplies the primitive ramps. Shade 10+ extends a ramp only where WCAG 2.2 AA requires a darker ink or filled control.

### Primitive ramps

| Ramp | Base (Open Color 1.9.1) | AA-extended end shades |
|---|---|---|
| Gray | 0 `#f8f9fa` → 9 `#212529` | — |
| Orange | 0 `#fff4e6` → 9 `#d9480f` | 10 `#c2410c` (action fill), 11 `#a63608` (hover / focus) |
| Blue | 0 `#e7f5ff` → 9 `#1864ab` | 10 `#14436b` (navy), 11 `#0e3252`, 12 `#0a243c` (navy-deep) |
| Lime | 0 `#f4fce3` → 9 `#5c940d` | 10 `#497808` (text/icons), 11 `#3f6a0a` (strong text) |
| Red | 0 `#fff5f5` → 9 `#c92a2a` | 10 `#a61e1e` (strong/error hover) |

### Semantic roles

#### Ground & ink (neutral grays)
- **Paper** (`paper` = gray-0 `#f8f9fa`, `paper-deep` = gray-1 `#f1f3f5`, `card` / `card-strong` `#ffffff`): page ground, tinted bands, raised cards.
- **Ink** (`ink` = gray-9 `#212529`, `ink-soft` = gray-8 `#343a40`, `muted` = gray-7 `#495057`): headings, body copy, supporting copy, placeholders. `faint` (gray-6 `#868e96`) is non-text only — decorative separators and large step numerals.
- **Rules** (`line` = gray-3 `#dee2e6`, `line-strong` = gray-4 `#ced4da`): hairlines and card frames. `line-control` = gray-6 `#868e96` is the required 3:1 boundary for inputs, selects, and outlined controls.

#### Structure & information (blues)
- **Archive navy** (`navy` = blue-10 `#14436b`, `navy-deep` = blue-12 `#0a243c`, `navy-mid` = blue-9 `#1864ab`): narrative bands, sidebar, footer, code panels, dark toggles.
- **Signal blue** (`blue` / `blue-ink` = blue-9 `#1864ab`, `blue-soft` = blue-0 `#e7f5ff`, `blue-bright` = blue-3 `#74c0fc`): inline links, info pills and callouts, active/selected segmented controls, progress work, light text on navy.
- **On dark** (`on-dark` = gray-0 `#f8f9fa`, `on-dark-soft` 78%, `on-dark-faint` 68%): text and dividers on navy surfaces.

#### Action & attention (orange)
- **Signal orange** (`accent` = orange-10 `#c2410c`, `accent-deep` = orange-11 `#a63608`, `accent-ink` `#b83a08`, `accent-soft` = orange-0 `#fff4e6`, `accent-pale` `#fff8f0`): primary button fill and hover, one italic phrase per heading, eyebrows, active markers, focus ring on light.
- **Notice / progress** (`warn-soft` = orange-0, `warn-ink` `#b83a08`, `warn-strong` `#8a2c05`): in-progress and alpha pills, caution callouts, paused states.
- **Bright orange** (`orange-bright` = orange-4 `#ffa94d`, `orange-mark` = orange-8 `#e8590c`, `accent-bright` = orange-3 `#ffc078`): dark-surface emphasis, warm tape tabs, light-surface graphic dots.

#### Verification (lime)
- **Lime ink** (`lime-ink` = lime-10 `#497808`, `lime-ink-strong` = lime-11 `#3f6a0a`, `lime-mark` = lime-9 `#5c940d`, `lime-soft` = lime-0 `#f4fce3`, `lime-bright` = lime-4 `#a9e34b`): shipped and healthy pills, checkmarks, verification receipt stamp, success rings, syntax keys on navy, chapter numerals on dark bands, checked paths.

#### Error (red)
- **Error red** (`red` = red-9 `#c92a2a`, `red-soft` = red-0 `#fff5f5`, `red-ink` = red-10 `#a61e1e`): failed states, destructive confirmation, error toasts and callouts.

**The One Accent Rule.** Orange is the signal for action and in-progress attention; use it for primary buttons, one emphasized phrase per heading at most, and active states. Blue carries structure, links, info, selection, and active work. Lime is a verification accent, not confetti: reserve it for checked, verified, shipped, healthy, and index/key syntax. Status color belongs to status pills and verification marks.

## Typography

**Display Font:** Instrument Serif (with Iowan Old Style / Georgia serif fallback)
**Body Font:** Manrope Variable (with system sans fallback)
**Mono Font:** system monospace stack (for paths, commands, checksums, and status metadata)

Instrument Serif gives headlines an editorial, printed-page voice and is allowed one italic phrase in orange per major heading. Manrope keeps long documentation and FAQ copy plain and readable at 15–18px with 1.6–1.7 line-height. The app now matches the site's 16px base so long-running states and dense catalogs stay readable.

### Hierarchy & type floor
- **Display** (400, `clamp(3.05rem, 6.4vw, 5.9rem)`, line-height 0.94, tracking -0.024em): landing hero headline only.
- **Heading** (400, `clamp(2.35rem, 4.4vw, 3.9rem)`, line-height 1.0, tracking -0.02em): section headings, subpage titles, closing CTA.
- **Title** (400, 1.5–1.9rem, line-height 1.1): step titles, FAQ questions, feature group titles.
- **Body** (500, 15.5–17px, line-height 1.65, measure 60–72ch): paragraphs, ledes, documentation prose; app base body is 16px.
- **Label / UI** (650–800, 12–15px, line-height 1.35–1.5): navigation, buttons, pills, metadata, table cells.
- **Mono** (600, 12–12.5px, line-height 1.7): file paths, commands, verification levels, ledger strips.
- **Type floor:** no text below 12px anywhere. Labels, pills, table headers, metadata, receipt-stamp details, mobile nav labels, and code use 12px minimum; auth hints/footers are 13px; form inputs are 16px; body copy is 16px on site, app, and auth. Inline `code` uses `max(12px, 0.88em)`.

## Layout

The marketing and documentation site is a static, responsive layout on a 1200px content rail with a `clamp(20px, 4.5vw, 48px)` gutter and `clamp(76px, 10vw, 132px)` vertical section rhythm. Landing sections alternate between paper, paper-deep, and full-bleed navy bands; the hero header uses an asymmetric editorial grid with a tilted receipt card and a fanned print row that becomes a horizontal snap row on small screens.

Documentation uses a 236px sticky table-of-contents rail beside a 78ch article column; the rail collapses to a disclosure panel and the FAQ search moves above the answers on mobile. Feature list rows use a three-column ledger layout (status, description, reference) that stacks status and reference metadata on narrow screens. Breakpoints: 1100px, 1020px, 860px, 640px. Horizontal-scroll regions (print row, code blocks, tables, activity feed, library table) are keyboard focusable so keyboard users can scroll them.

## Elevation & Depth

Depth is paper-on-paper: thin gray hairlines and soft navy-tinted ambient shadows. Tilted prints and receipt cards add physical lift without glass or glow. The auth card is a solid white surface, not a blurred glass panel.

**Shadow Vocabulary**
- `--shadow-sm` (`0 1px 2px rgba(10, 36, 60, 0.05), 0 14px 34px -24px rgba(10, 36, 60, 0.24)`): Path cards, feature icons, contact-sheet cards.
- `--shadow-md` (`0 24px 60px -30px rgba(10, 36, 60, 0.36)`): Receipt card, print cards, tree card, hovered contact-sheet cards.
- `--shadow-lg` (`0 36px 80px -34px rgba(7, 24, 42, 0.5)`): Reserved for large overlays.

## Shapes

Cards and panels use generous rounded corners (13px small controls, 18px default cards, 24px large panels, 30px extra-large surfaces). Buttons, status pills, and tags are full pills (999px). Photo prints use a small white frame (10–12px padding) with taped corners and slight rotations (-1.9° to +2.8°) that settle to straight on hover. Verification marks are circular dashed-ring postmarks in lime ink on lime paper.

## Components

**Buttons** — Pill-shaped, bold Manrope labels, 12px 20px padding; primary is signal orange (`accent` `#c2410c`) with white text and `accent-deep` `#a63608` hover; outline is white with a gray-6 control border; on-dark is gray-0 with navy text. Hover raises 1px and deepens fill; focus-visible uses a 2px orange-11 outline with 3px offset on light, orange-3 `#ffc078` on navy.

**Status pills** — Small full-radius labels with a 6px dot: Shipped uses lime-soft/lime-ink, In progress uses warn-soft/warn-ink, Planned uses paper-deep/ink-soft, Early alpha uses accent-soft/accent-ink, Info uses blue-soft/blue-ink, Failed uses red-soft/red.

**Receipt card (signature)** — A tilted white card with an orange tape tab, dashed divider, monospace path, serif statement, tabular verification rows, a small footer note, and an overlapping circular lime postmark stamp (`Verified on arrival · size + md5`).

**Photo prints (signature)** — Real application screenshots inside white print cards with two translucent tape tabs (orange and lime), serif captions, and monospace file labels. The landing hero fans three prints across the fold; the contact sheet lays four out on a 12-column editorial grid.

**Archive strip** — A paper-deep band beneath the hero showing checked archive paths with lime check icons and their verification level in monospace.

**Manifest panel** — A deep navy code panel (`navy-deep` `#0a243c`) with a file header bar, lime keys, orange-3 strings, blue-2 flags, and a two-column verification-level legend below.

**Documentation code blocks** — Navy panels with a header label and Copy button; copy feedback swaps to "Copied" and a lime-tinted border.

**Callouts** — Warn uses orange-0/orange-ink, OK uses lime-soft/lime-ink, Note uses blue-soft/blue-ink.

**App stat tiles** — Four roles: Photos orange, Videos blue, Library size lime, Years neutral gray.

**FAQ disclosures** — Native `<details>` rows with a serif question, hairline separators, and a circular plus icon that rotates to a navy-filled × when open. The FAQ page adds a live search filter and mobile search field.

## Accessibility — WCAG 2.2 AA

- **Text contrast (4.5:1 minimum; large text 3:1):**
  - Ink 14.63:1 and muted 7.76:1 on paper; ink-soft 10.91:1.
  - White on primary orange-10 5.18:1; hover orange-11 6.66:1; orange ink 5.46:1 on paper and 5.30:1 on orange-0.
  - Blue-9 5.77:1 on paper and 5.48:1 on blue-0; white on blue-9 6.09:1.
  - Lime-10 5.01:1 on paper, 4.75:1 on paper-deep, 5.00:1 on lime-0; lime-4 10.35:1 on navy-deep.
  - Red-9 5.46:1 on white and 5.10:1 on red-0; red-10 6.95:1 on red-0.
  - On-dark text on navy-deep 14.97:1; on-dark-soft 9.55:1; on-dark-faint 7.59:1; orange-3 9.82:1 on navy-deep; blue-3 8.03:1.
- **Non-text contrast (3:1):** form and select boundaries use gray-6 `#868e96` (3.32:1 on white, 3.15:1 on paper); focus rings are orange-11 `#a63608` / orange-10 `#c2410c` on light (6.32:1 / 4.91:1 on paper) and orange-3 on navy (9.82:1); progress fills and success rings hold ≥3:1 against their tracks; graphic dots use orange-8, lime-9, or blue-9.
- **Focus:** visible `:focus-visible` ring (2px outline, 3px offset) on every interactive element, with light-on-dark overrides for sidebar, dark bands, footer, code panels, and toasts. Inputs add a 3px orange ring in addition to the border color change.
- **Target size:** interactive controls meet the 24×24 CSS px minimum (WCAG 2.2 2.5.8); inline text links carry 26px minimum height or spacing; buttons are 36–52px tall; icon buttons are 24–42px.
- **Keyboard:** skip link, native details/summary, focusable scroll regions for code blocks, tables, print row, activity feed, and library table; progress bars carry accessible names and the rings use `role="img"` labels.
- **Color is never the only cue:** pills pair dot + text, verification states pair checkmark + label, chart bars pair labels + legend, and status messages state the condition in copy.
- **Labels in name:** brand links use their visible text for the accessible name (no mismatched `aria-label`).
- **Motion:** page/print/receipt motion is one authored settle and is disabled under `prefers-reduced-motion`; transitions collapse to near-zero.
- **Reflow & resizing:** layouts are verified from 320px through desktop; text uses relative units and reflows without loss of content; form inputs use 16px text to avoid mobile zoom.
- **Browser surfaces:** `accent-color`, `caret-color`, and `::selection` are themed from the palette; status is never communicated by hue alone.

## Do's and Don'ts

### Do:
- **Do** keep the neutral gray paper ground, navy structural bands, signal orange primary action, lime verification accents, Instrument Serif + Manrope pairing, and sacred-geometry mark shared by the Homeward app and website.
- **Do** use Open Color 1.9.1 primitives and the AA-extended shades (`orange-10/11`, `blue-10..12`, `lime-10/11`, `red-10`) for all tokens and new components.
- **Do** label synthetic demo screenshots and state live-validation limits exactly as recorded (43,660 items counted, 6,216 originals verified, not a full-library run).
- **Do** maintain WCAG 2.2 AA contrast, a 12px minimum type size, visible keyboard focus, 24px minimum targets, and reduced-motion fallbacks.
- **Do** use monospace only for paths, commands, verification levels, and numeric metadata.

### Don't:
- **Don't** reintroduce the old cream / forest-green / coral / gold-and-sage palette, or scatter lime as general decoration.
- **Don't** invent pricing, testimonials, customer logos, hosted-service claims, or new benchmark numbers.
- **Don't** use glass, gradient text, hard offset shadows, eyebrow labels above headings, emoji icons, or one-sided accent bars.
- **Don't** use continuously auto-scrolling marquees; the archive strip is static and readable at the visitor's pace.
- **Don't** set text below 12px or use pale hairlines as the only boundary for inputs and selects.
- **Don't** duplicate files as per-album folders or promise hash verification where only `size-only` was recorded.

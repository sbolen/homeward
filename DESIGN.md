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

<!-- impeccable:design-map -->
Name: Homeward
Colors: primary: accent #c2410c; secondary: navy #14436b; tertiary: lime-ink #497808; neutral: paper #f8f9fa; error: red #c92a2a; primary: accent-deep #a63608; primary: accent-ink #b83a08 (+24 more in the sidecar)
Fonts: Instrument Serif (display, heading, title); Manrope Variable (body, label); ui-monospace (mono)
Type sizes: display clamp(3.05rem, 6.4vw, 5.9rem), heading clamp(2.35rem, 4.4vw, 3.9rem), title 1.6rem, body 16px, label 12px, mono 12px
Spacing: xs 6px, sm 12px, md 18px, lg 28px, xl 48px, gutter clamp(20px, 4.5vw, 48px), section clamp(76px, 10vw, 132px)
Radius: sm 13px, md 18px, lg 24px, xl 30px, pill 999px
North Star: "The Archive Ledger"
Rules:
- The One Accent Rule. Orange is the signal for action and in-progress attention; use it for primary buttons, one emphasized phrase per heading at most, and active states.
Don't:
- Don't reintroduce the old cream / forest-green / coral / gold-and-sage palette, or scatter lime as general decoration.
- Don't invent pricing, testimonials, customer logos, hosted-service claims, or new benchmark numbers.
- Don't use glass, gradient text, hard offset shadows, eyebrow labels above headings, emoji icons, or one-sided accent bars.
- Don't use continuously auto-scrolling marquees; the archive strip is static and readable at the visitor's pace.
- Don't set text below 12px or use pale hairlines as the only boundary for inputs and selects.
- Don't duplicate files as per-album folders or promise hash verification where only `size-only` was recorded.
Do:
- Do keep the neutral gray paper ground, navy structural bands, signal orange primary action, lime verification accents, Instrument Serif + Manrope pairing, and sacred-geometry mark shared by the Homeward app and website.
- Do use Open Color 1.9.1 primitives and the AA-extended shades (`orange-10/11`, `blue-10..12`, `lime-10/11`, `red-10`) for all tokens and new components.
- Do label synthetic demo screenshots and state live-validation limits exactly as recorded (43,660 items counted, 6,216 originals verified, not a full-library run).
- Do maintain WCAG 2.2 AA contrast, a 12px minimum type size, visible keyboard focus, 24px minimum targets, and reduced-motion fallbacks.
- Do use monospace only for paths, commands, verification levels, and numeric metadata.
Components (13): Ramp, Gray, Orange, Blue, Lime, Red, Primary Button, Outline Button, Status Pills, Receipt Card, Photo Print, Documentation Code Block, FAQ Disclosure
Full: .impeccable/design-full.md (read a section when you need its detail)

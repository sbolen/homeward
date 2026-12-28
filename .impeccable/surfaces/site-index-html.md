---
version: 1
slug: "site-index-html"
primary_target: "site/index.html"
related_targets: []
---

# homeward.photos

- Scope: Marketing landing page, install guide and documentation, FAQ, and running feature list for Homeward at homeward.photos.
- Mode: persuade (landing), read (docs, FAQ, feature list).
- Audience: People with an Amazon Photos library who are deciding whether to self-host Homeward, and existing users who need install, configuration, and recovery answers.
- Job: Understand what Homeward does, trust its read-only/verification guarantees, find accurate install steps, and check current feature status without guesswork.
- Proof: Real app screenshots from the synthetic demo library; recorded live-validation facts (43,660 items counted, 6,216 originals / 17.71 GB verified, 6,216/6,216 healthy on full verify); published repo docs; MIT license; issue #31 roadmap.
- Constraints: Static HTML/CSS/JS deployed to Cloudflare; self-hosted fonts; no third-party network calls; no fabricated pricing, testimonials, or hosted-service claims; state alpha status and Unraid validation honestly; American English; WCAG AA contrast, keyboard, reduced motion.
- Surface questions (unattended assumptions, labeled): The visitor should believe the archive is careful and non-destructive before installing; success is reaching the install guide or GitHub and finding docs/FAQ quickly; nothing existing in the repo should change; a glossy SaaS landing page, invented metrics, or hidden limitations would feel wrong.

## Direction contract

**THESIS:** Homeward's site is an open archival field guide for a photo library coming home: every promise is shown as a checked, stamped entry from the archive ledger rather than a SaaS claim. It refuses the generic hero-plus-card-grid template and the glossy backup-tool pitch.

**OWN-WORLD:** Carry Homeward's Cool Ledger identity across site and app: neutral gray paper, deep navy structural bands, signal orange action, lime verification accents, Open Color–shaded tokens (gray, orange, blue, lime, red with AA-extended shades), Instrument Serif display and Manrope body, sacred-geometry mark, paper grain, hairline rules, rounded cards. Add an archive-ledger vocabulary: manifest strips, checked file paths, verification stamps, real app screenshots treated as physical prints with captions, and tabular numbers for validation totals.

**STORY:** The visitor understands in one viewport that Homeward counts a library first, brings originals home untouched, verifies every file before filing it, and never deletes or overwrites. They see real screenshots and live-validation receipts, scan the running feature list, answer safety questions in the FAQ, then follow an install path for source, Docker, or Unraid.

**FIRST VIEWPORT:** Neutral gray paper masthead with the Homeward mark and sticky pill-less navigation. An oversized Instrument Serif headline spans left 60% with the italic orange phrase "safe way home"; supporting copy and a signal-orange install button plus a quiet GitHub link sit beneath. On the right, a rotated white verification receipt card carries an orange tape tab and a lime stamp reading "size + md5 / verified on arrival." Across the full width at the lower fold, three real app screenshots fan like physical prints with orange and lime tape corners, above a static paper-deep archive strip of checked paths. Motion is one authored settle: prints arrive with small staggered rotations; reduced motion stops it.

**FORM:** Archive ledger lead, ordered-list position 1 of the surface round, seed:b3d44c35130902c2.

**FINISH:** "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"

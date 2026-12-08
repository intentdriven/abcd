---
schema_version: 1
id: "iss-2612041315314069"
slug: "the-site-s-third-ink-colour-ink-3-7d8594"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "web surfaces lab review, 4 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/setupsrc/site.css"
remedy: "Darken the light theme's --ink-3 until it reaches 4.5:1 on --surface-2 (the weakest ground), and add a test that reads the :root tokens of site.css and checks each text and ground pair with the WCAG formula statusline/contrast.go already has (WCAG 2.2 SC 1.4.3)"
---

The site's third ink colour --ink-3 (#7d8594), used for small text, measures about 3.4:1 on the light ground, 3.7:1 on the surface and 3.2:1 on --surface-2, below the 4.5:1 WCAG AA minimum for normal text; both site.css copies carry it.

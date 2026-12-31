---
schema_version: 1
id: "iss-2612301144280857"
slug: "the-guided-workspace-is-narrow-and-its"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.css"
remedy: "let the workspace use the window width, give most of it to the text being edited, and let the person dismiss the banner and keep it dismissed"
---

The Guided workspace uses a narrow column in a wide window and its hosting banner stays. The live workspace is at most 1320 px wide (internal/surface/session/web/session.css, the g-live rule): in a local render 2576 px wide it filled 51 per cent of the window and the text being edited 458 px, 18 per cent. The banner that says who is hosting has no control that closes it (session.js, build).

---
schema_version: 1
id: "iss-2612301144266801"
slug: "the-documents-list-covers-the-finished"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "bug"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.css"
remedy: "keep the Documents card within the window height, let its list scroll on its own and keep it inside its own row, with a test"
---

The Documents list covers the Finished box. In Guided the list is a sticky card with no height limit and no scroll of its own (internal/surface/session/web/session.css, the docs-card rule), so when it is taller than the window and the page is scrolled to the end it rides over the row below. In a local render at 1440 by 900 with 20 documents it lay over the left 264 px of the box headed Finished? Send it to GitHub, 170 px deep, and hid the text there.

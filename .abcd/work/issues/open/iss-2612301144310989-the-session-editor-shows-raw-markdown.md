---
schema_version: 1
id: "iss-2612301144310989"
slug: "the-session-editor-shows-raw-markdown"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "offer a formatted view, at least for guests, drawn over the same raw text so that a pull request changes only what a person changed"
---

The editor shows raw Markdown, to guests too: heading marks, asterisks and backticks are on the screen (internal/surface/session/web/session.js, openFile, which opens the editor in its Markdown language mode; seen in a local render). Editing the raw text was chosen on purpose, so that sending rewrites no line nobody touched (research note 2026-10-14-live-co-editing-to-one-pull-request.md), and a formatted view has to keep that. The product thinker ruled on 30 November 2026 that each kind of passage keeps its form while it is edited (itd-2610091016262335, Decisions); v0.19.3 does not do that.

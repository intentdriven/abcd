---
schema_version: 1
id: "iss-2612301144348731"
slug: "the-scope-page-has-a-no-entry-icon"
severity: "nitpick"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "give scope pages a neutral icon and keep no-entry for nothing that can be opened"
---

The Scope page of a brief looks blocked. The page gives any file whose name holds scope, non-goal or not- a no-entry icon (internal/surface/session/web/session.js, fileIcon), so the entry reads as something that cannot be opened, though it can.

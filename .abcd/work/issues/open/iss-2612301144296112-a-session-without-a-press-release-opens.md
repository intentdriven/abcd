---
schema_version: 1
id: "iss-2612301144296112"
slug: "a-session-without-a-press-release-opens"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "with no press release, open the README of the brief, then the page stating the product purpose, and only then the first file, with a test"
---

A brief with no press release opens on the first file by name. firstFile takes the file whose name holds press-release, or else the first path in order (internal/surface/session/web/session.js), so a brief that starts with a page about its own file naming, such as 00-meta.md, opens on that page, as the first use reported. The fallback was written so on purpose (spc-2610141709430146), under the ruling that a session opens on the brief, press release first (itd-2610091016262335, Decisions); a fix changes the fallback.

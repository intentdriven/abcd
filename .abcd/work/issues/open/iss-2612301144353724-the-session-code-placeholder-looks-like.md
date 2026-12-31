---
schema_version: 1
id: "iss-2612301144353724"
slug: "the-session-code-placeholder-looks-like"
severity: "nitpick"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "use a placeholder that cannot be read as a code, such as six dots, and put any example in the hint text"
---

The empty session code field looks filled in. It shows the example K7M2QX as its placeholder, in large spaced capitals that have the shape of a real code (internal/surface/session/web/session.js, the code input; seen in a local render, in grey). The first use reported taking it for a code already entered.

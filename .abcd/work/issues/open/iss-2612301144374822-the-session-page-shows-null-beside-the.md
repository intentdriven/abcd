---
schema_version: 1
id: "iss-2612301144374822"
slug: "the-session-page-shows-null-beside-the"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "bug"
source: "agent-finding"
found_during: "checking the reports from the first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "append the badge only when there is one, with a test that the header holds no null before a session is joined"
---

The Guided top bar shows the word null beside the name of a person who has signed in and is not yet in a session. renderTop appends either a badge or null to the header with the DOM append method, which writes null as text when the person is not in the roster (internal/surface/session/web/session.js, renderTop). Seen in a local render of the start screen; the first use did not report it.

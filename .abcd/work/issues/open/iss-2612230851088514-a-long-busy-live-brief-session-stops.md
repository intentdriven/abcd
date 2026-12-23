---
schema_version: 1
id: "iss-2612230851088514"
slug: "a-long-busy-live-brief-session-stops"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/session/relay.go"
remedy: "On log-full, make the editor read-only, keep Send to GitHub, and say on the page in plain words that the session is full, that new edits are not shared, and to use Send to GitHub before ending it. Stopping the typing also keeps the page short of the 1,000 refusals. Batching updates can follow separately. Test: a log-full answer shows that message, blocks further typing and leaves Send to GitHub visible."
---

A long, busy live brief session stops sharing edits, while each page goes on showing its own text as if connected. The relay keeps a log of at most 50,000 updates or 8 MiB and never compacts it, and about one entry is used per keystroke. Past the limit, relay.go refuses each update with log-full. session.js has no handling for that code beyond a brief notice, so the members' documents diverge. The notice advises closing the session, which discards what was not sent to GitHub. After 1,000 refusals the relay closes the connection for policy; the page treats that as the end of the session and hides Send to GitHub, so a member who types on loses the way to send what they wrote. The limit is by design; the silent divergence is not described. This was found by reading; no test reproduced it on the page. Three members typing without pause would reach the limit in about ninety minutes by estimate; several hours of real editing by two or three people, within the 12-hour session life, is the likelier way. Related: spc-2610141709430146.

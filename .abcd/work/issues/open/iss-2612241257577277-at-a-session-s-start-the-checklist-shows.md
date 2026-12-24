---
schema_version: 1
id: "iss-2612241257577277"
slug: "at-a-session-s-start-the-checklist-shows"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "second token audit, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
decision_needed: "The product thinker signed that the whole of the last checklist comes back at a start (itd-2610170638184486). May a start instead show a session its own open items whole and only count what other sessions wait on?"
found_at: "internal/core/checklist/checklist.go"
remedy: "Record the writing session on each item; at a start show the items at work, the session's own items and every item with no writer whole, and count the other sessions' waiting items by what they wait on, naming the command that lists them; where the writer cannot be read, show every open item as today."
---

At a session's start the checklist shows every open item, newest first, and one list serves every session of a working copy. On 24 Dec 2026 it held 5 items at work and 53 waiting, so each of nine sessions read about 4,100 bytes at every start and compaction, and up to 9,000 with the person present, nearly all of it other sessions' work. An item does not record which session wrote it, so a start cannot tell a session's own waits from the others'.

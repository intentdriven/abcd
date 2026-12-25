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
decision_needed: "The product thinker signed that the whole of the last checklist comes back at a start (itd-2610170638184486). May a start instead show a session its own open items and those of ended sessions whole, and only count what other running sessions wait on?"
found_at: "internal/core/checklist/checklist.go"
remedy: "Record the writing session on each item; at a start show the items at work, the session's own items, every item with no writer and every item whose writer is no longer running whole, and count only the waiting items of other live sessions by what they wait on, naming the command that lists them; where the writer, or whether it still runs, cannot be read, show every open item as today."
---

At a session's start the checklist shows every open item, newest first, and one list serves every session of a working copy. On 24 Dec 2026 it held 5 items at work and 53 waiting, so each of nine sessions read about 4,100 bytes at every start and compaction, and up to 9,000 with the person present, nearly all of it other sessions' work. An item does not record which session wrote it, so a start cannot tell a session's own waits from the others'. A recorded writer can also be read wrongly: on 24 December the stop check once named a branch as owed by a session that had not made it. Both the ruling and the design must weigh that a session's own wait, taken for another's, would only be counted.

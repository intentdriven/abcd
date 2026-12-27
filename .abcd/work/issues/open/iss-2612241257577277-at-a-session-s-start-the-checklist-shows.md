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
found_at: "internal/core/checklist/checklist.go"
remedy: "Record on each item the session that wrote it. At a start, show the session's own items first and in full. Show in full too every item whose writer has ended or is unknown, and every item of which it cannot be told whether its writer still runs. Give the items of other running sessions, waiting or at work, only as a count, naming the command for listing them."
---

At a session's start the checklist shows every open item, newest first, and one list serves every session of a working copy. On 24 Dec 2026 it held 5 items at work and 53 waiting, so each of nine sessions read about 4,100 bytes at every start and compaction, and up to 9,000 with the person present, nearly all of it other sessions' work. An item does not record which session wrote it, so a start cannot tell a session's own waits from the others'. A recorded writer can also be read wrongly: on 24 December the stop check once named a branch as owed by a session that had not made it. Both the ruling and the design must weigh that a session's own wait, taken for another's, would only be counted.

2026-12-26: decided by the product thinker, dcn-2612260957088294. A session start shows the session's own items first and in full, and the items of other running sessions, waiting or at work, only as a number, next to the command for listing them. Items of ended sessions, and items where the writer, or whether it still runs, cannot be told, stay whole.

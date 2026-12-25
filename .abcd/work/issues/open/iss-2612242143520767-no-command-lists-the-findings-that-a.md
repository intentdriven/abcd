---
schema_version: 1
id: "iss-2612242143520767"
slug: "no-command-lists-the-findings-that-a"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/land.md"
remedy: "Have `abcd land` print, on request, the findings that the branch's sheet has as left, filed or unknown, one line each with the round, the location, the severity and what became of it, for the brief of the next reader. A test records a fixed finding, a left one and an undeclared one, and reads the left one and the undeclared one, as unknown, without the fixed one."
---

No command lists the findings that a change's earlier review rounds left open, so a later reader looks through every round to learn them. `abcd land --record-round` and `--record-review` keep each finding's disposition, fixed, left or filed, where the author declares it, on the review fact sheet, and no command prints the sheet back: the reader that a planned intent gives the sheet (itd-2612181318193433) is for comparing review sets. Any project that reviews a change in rounds has the same.

---
schema_version: 1
id: "iss-2612231247482118"
slug: "an-issue-build-reserves-only-the-file"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reservation.go"
remedy: "When the issue's file is a command's, add to the build's footprint at its start the pages a command change always touches (its command page, the CLI reference and the brief page), so an overlap is refused before the work."
---

A build of an issue reserves only the file the issue names, so a clash over a page that a command change also touches shows only after the build. On 23 December 2026 a lane had reserved its issue's found_at file alone; the clash over commands/implement.md, which the other account held, showed only after the build, and the lane waited from 10:55 to 12:15 (80 minutes, measured, once). The workaround was a note to the other account, which freed the page. Any project has the same wherever a change of one kind always touches the same pages. Related: iss-2611251940198642 (hand-kept lists reserved whole) and iss-2610230839002949 (what an intent's build reserves).

## Note, 24 December 2026, fourteenth round

On 24 December two approved branches conflicted only in issue files to which both had added a dated note. Asked for: a note is a file of its own, or the notes of one record join by date.

## Note, 25 December 2026, twenty-third round

Two reservations met on one page. The waiting branch was to land second, but the change ahead of it had to be rebuilt and slipped by a day. The two accounts then swapped places by writing to each other, about two hours after the page was wanted (measured from those notes). Asked for: the refusal says how far the holder's change has come, such as whether a review receipt or a passed full run stands for its head, where this computer can read that.

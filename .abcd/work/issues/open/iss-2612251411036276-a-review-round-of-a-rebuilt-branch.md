---
schema_version: 1
id: "iss-2612251411036276"
slug: "a-review-round-of-a-rebuilt-branch"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-second round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/sheet.go"
remedy: "--record-round also accepts a head that the branch has dropped but the repository still has, provided --replaced-by names a head the branch does hold. Such a round is flagged as entered after a rebuild and sorted ahead of its replacement; it is never taken as the sheet's latest head, which lets the sheet close and join its merge as before. No receipt comes of it, and --record-review is unchanged. commands/land.md tells authors to enter a round before they rebuild. Test, failing first: a failed round entered, a rebuild, a passing round, then another failed round entered late, must leave all three in sequence with the late one flagged, the passing head last, and a sheet that joins its merge and closes; an unknown head is refused."
---

Once a branch has been rebuilt, a round of review that was not yet entered cannot be. `abcd land --record-round` accepts any verdict, yet wants the head the return names to be on the branch (`namedHead` in `internal/core/landing/sheet.go`). So where a failed review is answered by rewriting commits not yet pushed, a wrong trailer being one reason, the earlier head leaves the branch and its round with it. What goes unrecorded is exactly the asking for changes, and the sheet, and any number taken from it, then reads as a first-time pass.

One example is from 25 December 2026: of three readings of a plan, two asked for changes, and the third alone made it onto the sheet. Projects that review ahead of pushing meet this too.

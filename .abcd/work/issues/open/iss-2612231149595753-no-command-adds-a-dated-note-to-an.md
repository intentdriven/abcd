---
schema_version: 1
id: "iss-2612231149595753"
slug: "no-command-adds-a-dated-note-to-an"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/remedy.go"
remedy: "Add capture note <iss-N> \"<text>\", which appends a dated section to the record and changes nothing else."
---

No command adds a dated note to an existing record. When a finding is already recorded and new figures or a second sighting arrive, an agent edits the file or writes a small script that appends and checks that nothing else changed. One review session added 12 notes this way, a few minutes each (estimate), and this filing needed two more. capture remedy rewrites only the proposed fix, and filing many records at once is iss-2611101320265526. Any project that keeps an issue ledger with abcd has the same, most after a review or an audit.
## Figures 2026-12-24, sixth round

On 23 December 47 dated notes were placed by a script (counted).

## Note, 24 December 2026, ninth round

35 notes waited for a merge because their records were on another branch, and a trial merge had to show that each would find its record: about 5 minutes (estimate), and one of the records had been closed in the meantime. Asked for as well: a note for a record that is not on this branch is kept in the local tier until a merge brings the record.

## Note, 24 December 2026, fourteenth round

Asked for beside notes: one command that edits part of a remedy and the typed links (related_issues, refines) and shows the difference. `capture remedy` replaces the whole line and `capture link` sets blocked_by alone. On 24 December two rounds of corrections to records each used a script written for it. Test, failing first: an edit of one phrase of a remedy changes that phrase alone and prints it before and after, and an edit naming text that is not there is refused.

## Note, 25 December 2026

Asked for with the command: it reads the note from standard input with `-`; a second form renames an issue together with its text, title, slug and file name; and both say when a live reservation holds the issue, since a note on a record that a branch is about to close ends in a closed record with nobody to build it (seen twice on 24 December in one batch, reported). Three rounds of records used a script written by hand for these.

## Note, 25 December 2026, twenty-first round

Seen again the same day: in one morning eight records got a dated sentence and three had statements corrected, each by a small script written for it (reported). A correction of a statement is the edit of a phrase asked for in the fourteenth round, which a command that only appends does not give.

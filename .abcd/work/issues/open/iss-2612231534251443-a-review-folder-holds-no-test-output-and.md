---
schema_version: 1
id: "iss-2612231534251443"
slug: "a-review-folder-holds-no-test-output-and"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "Give every review folder the evidence: the commit, the changed lines since the last look, the base's version of each changed file, the result of each test run with the commit it judged, a built program, and one command that runs a named test on a copy inside a sandbox."
---

A review folder holds no test output and no program built from the commit under review, so reviewers read for what one run would show and build the same tools again: a sandbox that denies writes and network, a throwaway repository, a harness lifted out of a test. On 23 December 2026 eight of ten reviewers reported this (counted from their reports), and two test failures were found by reading alone. abcd's own round folder holds the brief it renders and the reviewer's return, with the diff in the request where the reviewer route takes it; it holds no base version of a changed file, no test result and no program. Any project whose changes are reviewed by agents pays the same, once for each reviewer.
## Figures 2026-12-23, fifth round

A second part, for the review form: one change was approved after five review rounds with none of its tests run, because the machine belonged to a release. In a late round both reviewers found, by reading, tests that could not pass; that cost one more round of two reviewers and 9 minutes (measured). Asked for: the review request says that the tests have not run, so that a reviewer looks for this kind of fault first.

## Note, 24 December 2026, eleventh round

Seen again on 24 December, in two ways. Two reviewers of one branch found that the copy of the code before the change lacked the workflow templates, and that three issues the branch repairs stood only on another branch; abcd has no command that makes such a copy, so a session's own script made it. And two reviewers of one commit each built it, while a third build of it waited 13 minutes at the load gate and had not started (measured, 11:20 to 11:33); the other reviewer needed the program of the commit before, which was gone. Asked for as well: one built program for each commit under review, beside the review folder, built by the first who needs it, the commit before included, and removed when the branch has landed.

## Note, 24 December 2026, fourteenth round

Also asked for: the review folder lists the files unchanged since the reader's last head, so a second reading does not read them again. Today nothing says which records a reader has read at an earlier head.

## Note, 24 December 2026, fifteenth round

Asked for as well: proof that a saved diff is the commit it stands for. `abcd land --review-brief` prints the return to fill in and writes no diff (only `abcd land review <provider>` composes its own), so a session saves the diff itself and a reader compares checksums by hand. A diff that abcd writes into the review folder names both full commit ids, and a check says whether the file still is that diff. Test, failing first: a saved diff with one line changed is refused.

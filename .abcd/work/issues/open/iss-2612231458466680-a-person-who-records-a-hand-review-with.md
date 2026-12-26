---
schema_version: 1
id: "iss-2612231458466680"
slug: "a-person-who-records-a-hand-review-with"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/brief.go"
remedy: "In `internal/core/landing/brief.go`, print `### Findings` above the findings and state the item's form, `- **<file>:<line>** [critical, major, minor or nitpick] <finding>`, with the path relative to the repository. At recording, add a note when a return names places but no finding was read from it, giving the form that is read. Leave the parser alone. Amend itd-2612181318193433 (decision D5, its decision table and its links) and the tests of step 2 in spc-2612181856357566, which say that no brief is changed. Say the form in `commands/land.md` and the `--disposition` help, and ask for it, heading included, in the instruction `abcd land review` sends on main. Test: fill `ReviewBrief` with one finding in that form, record it and expect it on the sheet (today none); a severity-first return expects the note."
---

A person who records a hand review with `abcd land --record-review` or `--record-round` can get a review sheet that holds none of the reviewer's findings, with nothing said. `--disposition` for one is then refused, exit 2, and at a first recording the receipt with it. `ReadFindings` counts a list item only under a heading reading exactly `Findings` and opening with `file:line`, but the brief that `ReviewBrief` prints gives neither the heading nor that form. An absolute path into another checkout is dropped too. Seen in one computer's store: of 82 returns matched out of 84, 28 lost about 80 items and 3 had findings read; some answered hand-written prompts. The sheet keeps only a digest, so without the return file the findings are lost. The refused flag was read in the code, not seen, and no test was run. Verdicts and receipts are read correctly, and no landing is decided by a sheet. The comparison planned as step 6 of spc-2612181856357566 would count these reviews as finding nothing.

Added 24 December 2026, from a comparison of all the open records with each other: iss-2612231933540788 tells reviewers to put settled findings in the Analysis, so a clean return may name places there. Add the note only when the return names places, no finding was read from it, and it either has no Findings heading or has a list item, table or sub-heading that names a place in that section. Test: a return with an empty Findings section, naming places only in its Analysis, stays quiet.

## Note, 25 December 2026, twenty-fourth round

A review brief written by hand asked for a form that `abcd land --record-round` does not read, and a script converted the answers. The readers proposed using the output of `abcd land --review-brief`, which still gives no `Findings` heading (read in internal/core/landing/brief.go).

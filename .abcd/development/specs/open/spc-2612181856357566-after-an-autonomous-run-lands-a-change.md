---
id: spc-2612181856357566
slug: after-an-autonomous-run-lands-a-change
intent: itd-2612181318193433
origin: researcher-authored
production_mode: hand-written
---
# after-an-autonomous-run-lands-a-change

## Summary

spc-2612181856357566 delivers itd-2612181318193433: a fact sheet per change of each review round, written by the loop from its run state and by `abcd land` for hand-run lanes, joined to landings and read through `abcd landings` as a summary of how often each review set passed a head a later check failed. It builds in six steps: the store and writer, severity reading, loop writes, hand-run recording, the join and classification of later failures, and the summary with its import seam. The design below is the record the fidelity review audits against; each step's tests name the criteria it satisfies.

## Design

Two packages hold the record, kept apart so the loop's choices can never read it (D2). `internal/core/reviewsheet` is the store and the writer: one sheet per change under the account's abcd home, keyed on the repository's root commit as the worktree store is, written through the home-scope file helpers the agents ledger uses; it exports writing and pruning, and nothing that returns stored content. `internal/core/reviewsheet/sheetread` is the reader, the join and the summary; it imports `internal/core/landings` and the writer's types, and neither the landings package nor the loop imports it. The store prunes sheets older than 180 days when it is next written (D1). A sheet holds no reviewer text (D7): a round carries its head, cause, full-round flag and start; a reviewer entry its role, its model with the model's status, the model its return named where that differs from the one asked, and its verdict; a finding its reviewer, round, location, severity and disposition; a recorded return keeps only its digest.

A sheet stays open across rebases and squashes of its branch. A new one opens after the change it belongs to has landed, with each new loop run, and when a hand-run author records with `--new-sheet`.

Two sources write rounds. The loop writes from its run state as each validation round closes, keeping the run state's round number: the cause from the round's kind (first review, fix, sync, preflight fix, CI fix, records), the full flag false for a records round, findings and dispositions from the fix report and the judge (applied is fixed, rejected is left, struck is struck), and a finding an issue filed during the change's review names reads filed, which is how a cap-landed lane's findings read (D9). A lane the run state records as landed at its fix-round cap is marked so on its sheet. Severity is read from each brief's own shape (D5), in one order: a bracketed tag after the location, then a label (in parentheses, or opening the text after the dash, ending at a closing parenthesis, a colon, a dash or closing emphasis), then list place (FIX FIRST is blocking, NOTES a note); two different labels fall back to list place, a word in the statement is never read, and a security tag gives the security mark with an unknown severity. No brief changes.

A hand-run lane writes through `abcd land`. The act that writes the merge gate's receipt for a passing pair writes that round; `--record-review` keeps refusing a failing return, exit 2, writing nothing. `abcd land --record-round <return>` writes a round of any verdict to the sheet alone, at the head the return names, never a receipt: exit 0 on a write, exit 1 writing nothing when the store cannot be written, exit 2 writing nothing for a return that names no head the branch holds or has no verdict it can read. A hand-run round is one head and one cause: the returns recorded at that head under that cause are one round, a re-recording with a new cause moves every return of that round to it, and one with no cause keeps the earlier one. A round with no declared cause is not a full round; `--rests-on` declares a delta review. The author declares each reviewer's role and model with repeatable flags paired by position with the returns, and the cause once for the call; the builder comes from the branch's Assisted-by trailer or a declaration, each with its status. A hand-recorded round on a loop lane's sheet is numbered after the loop's last round and marked hand-recorded. Where a commit carries the answering-model lines of itd-2612161516007424, they are preferred to a declared model once that draft settles their shape (D11).

The reader joins a sheet to a landing when the sheet's last reviewed head is one of the pull request's own commits: reachable from the merge's second parent and not its first. Merge commits on GitHub are joined; a squash- or rebase-merged lane is shown outside the join, found by its pull request or by patch identity, and its later failures read unattributed. A landed lane whose last reviewed head before its records commit has no round on its sheet, or a loop lane whose round numbers have a gap, shows its rounds as unknown, read from the sheet alone, since the receipt and the run state go with the worktree.

Later failures are classed by the curing-fix rule (D4). A full check or CI job that failed on a head a full round passed, or on a records commit or delta-reviewed head above it (charged to the last full round before it), is a confirmed escape of that round when the commit that cured it touched a file in the charged round's own range, and the curing head descends from the failing head. It is unattributed when a re-run cured it, when the fix touched only files a records commit or a delta-reviewed commit brought in, when the curing head does not descend from the failing head or the charged head is gone from the object store, for a merge-group run, and while nothing has cured it. A CI re-run attempt that passes is a re-run. A pull-request CI failure is confirmed only when the run's derived base, the last first-parent merge of the default branch whose forge merge time preceded the run's creation, is in the reviewed head's history and the cure merged nothing of the default branch into the lane nor rebased onto it; the sheet marks the base derived, and a base needing an arrival not known is unattributed. A later issue naming a touched line or file, or a revert, is a possible escape. A cap-landed lane is reported apart and its failures are unattributed. CI conclusions and merge times come from the forge through the landings listing's local-tier cache, asked only for the merges between a lane's first reviewed head and its last CI run (D10, invariant 7).

The summary is read through `abcd landings`: rows of builder by review set over the code-review roles (ruthless and security), read and unread counts, the confirmed share with a 95% Wilson interval, the median fix rounds over known counts, findings by severity, disagreements within each role, cap-landed lanes and changes whose reviewer named another model apart, two spans side by side, the coverage line and the limits line. Two rows are comparable when they share builder and route (loop or hand-run), have the same number of reviewers in each role, differ in exactly one code reviewer's model, carry no unknown model and no reviewer that named another model, and their median changed-file counts are within a factor of two; when two comparable rows' intervals do not overlap, the summary names the model-matrix run that scores the two differing models.

The routing ban is held by an import test: neither `internal/core/runner`, nor the loop's reviewer and class choice, nor any package they import, imports `sheetread`; the loop imports only `reviewsheet` (D2), as `internal/core/fence` holds its own seam.

Follow-ups this spec owns: when the runner-run review verb of iss-235 lands, its rounds are written to the sheet by that verb with each model as the runner reports it (the verb's builder was told on 18 Dec); when itd-2612161516007424 settles the commit model lines, the reader reads them.

## Steps

1. The sheet store and its writer
   - packages: internal/core/reviewsheet
   - tests: a round written twice is one round; a re-recording with a new cause moves the whole round, with none keeps it; a sheet carries no return text; a sheet past 180 days is pruned on the next write; the store sits under the account's abcd home keyed on the root commit and survives a worktree's removal; a new sheet opens after a landing, with a new loop run and on --new-sheet, and not on a rebase
   - needs: none
2. Severity read from each brief's own shape
   - packages: internal/core/reviewsheet
   - tests: the D5 table: a bracketed tag, a parenthesised label, a label opening the text and ending at each terminator, two different labels, a word in the statement, list place, a security tag; nothing is defaulted; no brief file changes
   - needs: none
3. Loop lanes write their rounds
   - packages: internal/core/implement/loop, internal/core/reviewsheet
   - tests: a lane reviewed at three heads, two failing, writes three rounds with causes first review, fix, fix; a records round is not full; a merge-up re-review is not a fix round; struck, rejected and filed findings map as D9 says; a cap landing is marked; a failed sheet write still writes the receipt and says so in one line
   - needs: 1, 2
4. Hand-run recording through abcd land
   - packages: internal/core/landing, internal/surface/cli, internal/core/reviewsheet
   - tests: a passing pair writes the receipt and the round in one act; --record-review still refuses a failing return, exit 2, nothing written; --record-round writes a failing return to the sheet alone, exit 0, the gate reads nothing of it; exit 1 on an unwritable store and exit 2 on an unreadable return, nothing written; a round with no cause is not full; --rests-on is a delta review; declared role, model, cause and disposition carry their status; the builder is read from the Assisted-by trailer
   - needs: 1
5. The join and later failures, classed
   - packages: internal/core/reviewsheet/sheetread
   - tests: the join by the pull request's own commits; a squash or rebase merge shown outside it; unknown rounds read from a landed head with no round and from a gap; the curing-fix table: charged range, records and delta heads, re-run, rebase cure, gone head, merge-group run, the derived pull-request base by forge merge time, a cure merging or rebasing onto the default branch, cap-landed lanes, possible escapes
   - needs: 1
6. The summary in abcd landings, and the seam
   - packages: internal/core/reviewsheet/sheetread, internal/surface/cli, commands
   - tests: the summary's rows, intervals, medians, disagreements, the rows reported apart, spans side by side, the comparability rule and the matrix pointer; neither internal/core/runner nor the loop's reviewer and class choice, nor any package they import, imports sheetread, and internal/core/landings does not import it; nothing under the sheet store is committed or released
   - needs: 3, 4, 5

## Footprint

- packages: internal/core/reviewsheet, internal/core/reviewsheet/sheetread, internal/core/implement/loop, internal/core/landing, internal/surface/cli, commands
- tests: internal/core/reviewsheet store and writer tests; sheetread join, classification and summary tests; loop round-write tests; landing review-recording tests; the landings summary surface test; the seam import test

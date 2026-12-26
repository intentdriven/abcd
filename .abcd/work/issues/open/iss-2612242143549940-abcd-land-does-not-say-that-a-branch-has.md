---
schema_version: 1
id: "iss-2612242143549940"
slug: "abcd-land-does-not-say-that-a-branch-has"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixteenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/mergecheck.go"
remedy: "Before it pushes, have `abcd land` count the merge bases of the head and the default branch as fetched, and where there is more than one, say so with the command that joins the default branch. Have `make preflight`'s merge check print the same line, since by the time `abcd land` says it the check has been paid for and the join voids it. A test gives each of the two a branch with two merge bases and reads the line and the command, and a branch with one and reads neither. Make each of the two test merges a second time without rename pairing, and count a conflict in either, since each finds conflicts the other misses; use a form git 2.38 also takes, confirmed by the test. internal/core/implement/loop/conflict.go is a third place that makes the same merge. Tests: a branch moves a record that the default branch edited, and both read the conflict; a record that one side moved to resolved/ and the other to wontfix/ still reads as one."
---

`abcd land` does not say that a branch has more than one merge base with the default branch, and the forge may then report a conflict where git's own merge is clean. On 24 December 2026 a branch that held the head of another pull request had two merge bases once that one landed: git's own merge found no conflict, the forge reported one, and joining the default branch changed no file. Any project that lands stacked branches through a forge has the same.

## Note, 25 December 2026

A second way the forge reports a conflict where git's own merge is clean, seen on pull request #2232: the default branch had edited an issue in open/ which the branch moves to resolved/, and the forge does not pair a moved file with an edit. `git merge-tree -X no-renames` shows it. It cost a full run of 34 minutes, a join and two readings (reported). Any project whose records move between folders has it.

## Note, 25 December 2026, two more pull requests

Pull requests #2247 and #2248 each had two merge bases with the default branch, and git's own merge of each, which is what abcd's merge check makes, was clean. On #2247 the forge reported a conflict, and with either base given to `git merge-tree` on its own the merge conflicts. On #2248 the forge reported none, and its merged tree held one issue in open/ and in resolved/ at once, so record-lint refused a duplicate id there. The same tree comes out of `git merge-tree` with one of the two bases given. A clean answer from the forge is therefore no sign that it merged what git would. In both cases a person learns of it only after the preflight and the push. Both were reproduced with `git merge-tree` on 25 December 2026. That the forge merges from one base only is inferred from these results.

## Note, 25 December 2026, twenty-third round

On 25 December one account checked 15 branches by hand for a single merge base (reported).

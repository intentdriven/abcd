---
schema_version: 1
id: "iss-2612231504359109"
slug: "an-agent-that-searches-with-git-c"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/scriptgit.go"
remedy: "Add `grep` to `gitReadOnly`. `grep` with `-O` or `--open-files-in-pager`, also bundled with other letters or shortened, starts a program and stays counted as one: `gitReadsOnlyElsewhere` must read this with the approver's table for `grep` (`gitRunParsers`), since `gitOutputOption` knows neither. In `live`, count an escaped bracket, brace, star, question mark or hash in double quotes as data, like the same byte without the backslash; leave `$` and the backtick as they are. Test, seen to fail first: a `git -C` search of a worktree for `state/matrix` and the `grep` into `\"$OUT\"` are allowed. Must still hold: `-O<program>`, `-nO<program>` and `--op=<program>` are not a pure read, and every row refused today stays refused."
---

An agent that searches with `git -C <checkout> grep` can be refused as `lab-matrix-store-write`, as if it wrote into a lab's records, and loses a turn looking for a write that is not there. There are two causes. First, `gitReadOnly` (`scriptgit.go`) lacks `grep`, so `gitTargets` counts the search as a write the guard cannot place. That refuses it when the line also names abcd's home folder and `state/matrix`. Second, inside double quotes the `live` reader in `plainPatterns` (`labmatrixstore.go`) skips an escaped bracket instead of making it plain, so `lineWords` can take the rest of the line for one open group. That also reaches `grep -rn -E "func New\(|\"regexp/syntax\"" . > "$OUT"`. In counted session transcripts, 4 of 498 `git -C ... grep` calls were refused, all by this rule. Both causes touch this rule alone. Seen with `abcd guard check`; causes read in the code, no test run. Related: iss-2612230014485537 (same refusal, other cause), dcn-2612120733378479.

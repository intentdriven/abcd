---
schema_version: 1
id: "iss-2612232323040853"
slug: "while-a-build-is-under-way-the-lane-s"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/receipt.go"
remedy: "Before a hand-out, both stages check that the lane's folder is there. If not, they hand nothing out and say: the worktree is gone, the commits stand on this branch, uncommitted files went with the folder, and `git worktree add -f <path> <branch>` puts it back (tried; it works). `--restart` gives the same words, and `implement status` says it too. Test: move the folder aside before each of the two stages; the step refuses and records no launch."
---

While a build is under way the lane's worktree folder disappears, for example because the person empties abcd's worktree store to free space. `abcd implement step` still says `lane-1 awaits the implementer`, `abcd build <itd-N>` says `start a fresh implementer agent with the brief`, and `abcd implement status` prints the path as if it stood there. The brief sends the agent into the missing folder. If the work was already committed, its receipt is accepted, and two reviewers are handed out too, with a `git -C` command for the same missing folder. So up to three agents can be paid for nothing. Tried with a hand-written receipt; no real agent ran. The two stages check only that the state names the right path (`internal/core/implement/loop/receipt.go:630`, `validate.go:157`). `abcd implement resume` does say `the lane's worktree is gone`, and `--restart` refuses, but without a command that helps. The commits are safe on the lane's branch. Since v0.12.0.

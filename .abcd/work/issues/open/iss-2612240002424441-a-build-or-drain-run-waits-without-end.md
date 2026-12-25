---
schema_version: 1
id: "iss-2612240002424441"
slug: "a-build-or-drain-run-waits-without-end"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/configwatch.go"
remedy: "Give these git calls a limit. For reads of settings, HEAD and branches, use the minute with one retry that the loop has in `gitenvs.go`. For calls that read the whole tree, use the reset's limit, since a large tree on a slow disk needs time. At the limit, stop git so that it removes its lock files, and say that git did not answer. Test with a git that never answers."
---

A build or drain run waits without end when git does not answer in a lane's worktree. The run has no time limit for these questions and says nothing. A disk or network drive that stalls can cause it: in the check of the git settings that opens each step (`takeFingerprint` in `internal/core/implement/loop/configwatch.go`), or when uncommitted work is saved on a restart, a take-over, a stop or a rate limit (`snapshot` in `restart.go`). The run's lock is held meanwhile, so other commands that change a run in this checkout are told to try again. `abcd implement stop` does not end the wait, because it is read before the next move. Ctrl-C does. No work is lost. The reset in the same code has a limit; these calls have none. Found by reading the code; no run waited.

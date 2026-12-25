---
schema_version: 1
id: "iss-2612240318000030"
slug: "a-push-or-commit-abcd-makes-can-wait-for"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/net.go"
remedy: "Set `WaitDelay` in `runHookedAs` for every caller, as `runCommitBounded` does. When git exited 0 and only its output was still held, report a push or a commit as done. For a listing keep the error, so that a short answer is never taken for a whole one. Keep the shorter delay for callers with their own deadline. Tests that fail first: a pre-push hook, and a post-commit hook, that run `sleep 20 &` and exit 0; each call must return without error in under 10 seconds."
---

A push or commit abcd makes can wait for ever on a process a git hook left running. When abcd pushes, or makes the landing's records commit, the repository's hooks run. If a hook starts a process and leaves it running with git's output still open, such as a server or a file watcher, git finishes and the push lands, but abcd goes on waiting until that process ends. The limit of ten minutes does not help, because it stops only git (`runHookedAs` in `internal/gitutil/net.go`). An unattended drive then stands still. `abcd land`, `abcd reserve` and `abcd announce` can wait in the same way. A hook that never ends holds the call past the limit too. No work is lost, and Ctrl-C ends the wait. A hook that sends the output of what it starts to `/dev/null` does not cause it. The fault has been there since v0.12.0. Shown with git and a small stand-in program, not with abcd itself. Neighbour with another repair: iss-2612222354166763.

---
schema_version: 1
id: "iss-2612230708440033"
slug: "the-stop-check-counts-two-own-branches"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "landing a lane-brief fix with the person away, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Judge own branches by commit: where two or more hold the same head, count one item that names them all, and take as the base of a stacked branch the one with a pull request, a receipt or a running preflight. A test gives the check two own branches at one unpushed commit and finds one item naming both."
---

The stop check counts two own branches at the same commit as two pieces of work not pushed. Each own branch is judged alone (unpushed in internal/core/autonomy/owedread.go), so a branch fast-forwarded to a follow-up branch leaves both on the list, and the check names the leftover one first as commits to push, and as the base of a branch stacked on the other. The session cannot clear it: pushing both would publish one commit twice, and the shell guard refuses to remove the leftover worktree while a reservation of the landing covers its files. Seen with two branches at one commit, one of them in its preflight: the leftover was named at three stops as commits to push and at two as the stacked branch's base, though nothing on it was owed.

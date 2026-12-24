---
schema_version: 1
id: "iss-2612240840402571"
slug: "which-finished-branch-still-lacks-what"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, ninth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing"
remedy: "Add one read-only list of this checkout's finished branches with what each still lacks: review receipt, full-run receipt, the default branch merged in, reservation and open records."
---

Which finished branch still lacks what is found by looking into each worktree by hand. On 24 December 2026 a branch noted as ready to land lacked its review receipt, found by looking into the folders of six branches; at the landing it would have been refused, first in the queue after a long pause. `abcd land` reads the full-run receipt, whether the branch still merges and, in auto, the review receipt; it does not check the branch's own reservation or open records, and it has no form that only lists. iss-2612240244537209 asks for a command that puts a branch on named commits; this asks which branch is ready. Any project with more than one open branch has the same.

---
schema_version: 1
id: "iss-2612241651004253"
slug: "abcd-ahoy-worktree-prune-over-many"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, thirteenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/prune.go"
remedy: "Print a line, or a count, as each worktree is judged, on the error stream so that the JSON stays whole, and say which step takes the time. A test prunes two worktrees and reads the sign for the first before the second is judged."
---

`abcd ahoy worktree prune` over many worktrees gives no sign that it is working. Reported on 24 December 2026: 25 minutes for 108 folders, with nothing printed for the first 10, so a run that works cannot be told from one that hangs. Any project with many worktrees has the same.

---
schema_version: 1
id: "iss-2612241843510169"
slug: "a-commit-seen-on-a-lane-s-branch-is-not"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, fourteenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/implement.md"
remedy: "Add a read-only check that whoever joins finished branches runs first: given each branch with the full id of the commit its builder handed over, it refuses a branch with no such commit, says when a branch has moved on since, and prints the commits to join. A lane of a run takes the id from its receipt's `commits`. A test, failing first, moves a branch on after its commit was named and sees the named commit printed and the move reported, and sees a branch with no named commit refused."
---

A commit seen on a lane's branch is not yet handed over, and outside a run, whose receipt names its commits, nothing says which commit is. On 24 December 2026 a builder amended its last commit after a slip, before its report; a join had already taken the earlier commit, whose test would have failed, and the join was made again. Any project with several agents that work on branches has the same.

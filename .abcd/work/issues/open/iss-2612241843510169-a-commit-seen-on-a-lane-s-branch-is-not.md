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
remedy: "Have a lane say it is ready with the full id of the commit it means, and have whatever joins branches take only a commit so named. A test, failing first, moves a branch on after its lane named a commit and sees the join take the named commit, and sees a join of a branch with no named commit refused."
---

A commit seen on a lane's branch is not yet handed over, and nothing says which commit is. On 24 December 2026 a builder amended its last commit after a slip, before its report; a join had already taken the earlier commit, whose test would have failed, and the join was made again. Any project with several agents that work on branches has the same.

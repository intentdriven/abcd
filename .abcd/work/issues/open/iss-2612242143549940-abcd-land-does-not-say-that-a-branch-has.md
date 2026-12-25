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
remedy: "Before it pushes, have `abcd land` count the merge bases of the head and the default branch as fetched, and where there is more than one, say so with the command that joins the default branch. Have `make preflight`'s merge check print the same line, since by the time `abcd land` says it the check has been paid for and the join voids it. A test gives each of the two a branch with two merge bases and reads the line and the command, and a branch with one and reads neither."
---

`abcd land` does not say that a branch has more than one merge base with the default branch, and the forge may then report a conflict where git's own merge is clean. On 24 December 2026 a branch that held the head of another pull request had two merge bases once that one landed: git's own merge found no conflict, the forge reported one, and joining the default branch changed no file. Any project that lands stacked branches through a forge has the same.

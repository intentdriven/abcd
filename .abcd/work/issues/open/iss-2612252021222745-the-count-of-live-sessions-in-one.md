---
schema_version: 1
id: "iss-2612252021222745"
slug: "the-count-of-live-sessions-in-one"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "following up the single time the shared-checkout refusal test failed, 1 November 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/occupancy/occupancy.go"
remedy: "In occupancy.Note, keep a marker whose host is newer than the process list and judge nothing from a list that was slow to read, as the name register does when it prunes; report that the count could not be made when a marker was skipped and fewer than two sessions are known; treat a .git file leading to a git directory with no commondir as a main tree, after deciding what that should mean for a submodule; print a line when git fails at session start. Tests, each seen failing first: the two starts in that order count two, a marker others may write is reported, and a separate git directory is refused as a main tree."
---

The count of live sessions in one checkout can fall short, and then a record is written where it should have been refused. Three ways were each reproduced with two sessions running. A session that starts in the same instant as another, but read the list of processes first, finds no host for the newer one and deletes its marker. A marker file that other users are allowed to write is skipped without a word. A main checkout created with --separate-git-dir has a file where .git is expected, so abcd reads it as a linked worktree; the same test decides whether an agent session may write records there (that part is from the code, not from a run). A further gap is from reading alone: when git returns an error as a session starts, internal/surface/cli/hook_occupancy.go leaves the session out and prints nothing. The count protects the sessions of a single account from their own mistakes and was never meant to keep anyone out. Neighbouring case: iss-2612160833581814, where a fenced program cannot read the process list at all.

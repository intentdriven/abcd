---
schema_version: 1
id: "iss-2612232323116703"
slug: "when-a-lane-s-agent-is-gone-abcd-saves"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/pickcommit.go"
remedy: "Pass `-c submodule.recurse=false` on that reset, as abcd's fetches already do, and correct the page. Before the reset, look for uncommitted changes in each checked-out submodule, starting no program its settings name, and list in `aside.json` and in the answer each submodule that has some or has moved. Test, seen to fail first: a lane with a checked-out submodule, the setting on and one edit inside it; restart; the edit is still there and the answer names the submodule."
---

When a lane's agent is gone, abcd saves what it left uncommitted and resets the lane's worktree to its last commit. The save does not look inside a checked-out submodule. Where git's `submodule.recurse` is true, the reset does go in: an uncommitted edit to a tracked file there is discarded and abcd keeps no copy. If it was the only edit, a restart reports that nothing was left uncommitted. Untracked files and commits inside the submodule stay. `commands/implement.md` says that the reset goes in, but not that such edits are lost. Three things must meet: that setting, which is off by default; a submodule checked out in the lane by the agent or by a hook, since abcd checks none out; and an edit left in it. A restart is affected since v0.13.4 where the repository holds the setting, and since v0.14.1 where the person does; a take-over and a stop since v0.16.2. Shown by running abcd's git commands with git 2.52.0 and 2.54.0; abcd itself was not run.

Added 24 December 2026: Look into each checked-out submodule before the reset, with the time limit of iss-2612240002424441, and name what is found in `aside.json` and in the answer. Where `pickcommit.go` has `noSubmoduleRecursion`, the setting on the reset is done; then correct the texts in `commands/implement.md` and `remoteid.go` that say a lane's reset goes into submodules.

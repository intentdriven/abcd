---
schema_version: 1
id: "iss-2612232323122407"
slug: "when-a-lane-s-agent-is-gone-abcd-saves"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/restart.go"
remedy: "Read the patch and the list of files with `--ignore-submodules=none`, and take the moved submodules from `gitutil.MovedGitlinks`, so that one git no longer stages is at least named in `aside.json` with both commits. Correct the comment. Test, seen to fail first: a lane with a moved submodule whose `ignore` is `all`; restart; the answer and `aside.json` name it, with either git."
---

When a lane's agent is gone, abcd saves its uncommitted work as `changes.patch` and names the files. If the agent moved a submodule to another commit and the repository sets that submodule's `ignore` to `all`, the move is in neither the patch nor the list, and nothing says so. Newer git makes it worse: with git 2.54.0 and the setting in `.gitmodules`, `git add` no longer stages the move at all, so the comment in `internal/core/implement/loop/submodules.go` that it reads no such setting is out of date. The submodule's folder is not touched, so the commit can still be found there. A restart, a take-over, a stop and a rate limit are affected, the first since v0.13.4. Shown by running abcd's git commands with git 2.52.0 and 2.54.0; abcd itself was not run.

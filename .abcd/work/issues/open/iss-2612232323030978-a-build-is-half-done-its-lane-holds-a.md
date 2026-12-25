---
schema_version: 1
id: "iss-2612232323030978"
slug: "a-build-is-half-done-its-lane-holds-a"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/state.go"
remedy: "When a build starts, name every lane in the store whose run no worktree of this clone has on record, with its branch, commits ahead and uncommitted files, and go on. Let the advice say `move the run directory aside`, and that the lane's work stays in its worktree. Say `a copy whose local files are gone, or your copy on another computer`. Test: start a run, commit in its lane, move the local folder aside, build with `--take-over`; the first lane is named."
---

A build is half done: its lane holds a commit and an uncommitted file. Then the run's state goes. Either `git clean -xdf` removes `.abcd/.work.local/`, or `state.json` no longer parses and the person follows abcd's advice, `restore it or remove the run directory` (`internal/core/implement/loop/state.go:2002`). The next `abcd build` opens a second lane from the default branch and pays the implementer and reviewers again. It does not say that the first lane still stands in abcd's worktree store; only `abcd ahoy worktree list` and `abcd sweep` show it, by run id. After the clean, once `abcd ahoy install` has made the folder again, build also says `your copy on another computer reserved it`, although it was this one, whose key went with the folder (`internal/core/claim/copykey.go:151`). Both ways were tried; the lane itself loses nothing. The advice is there since v0.11.1, the sentence about another computer since v0.16.0. A second start while the run is still on record is an issue of its own.

Added 24 December 2026: In a drain, look once when it opens, not at every lane: each lane passes the same start. Take the runs on record from the reading of the worktrees that the start check makes anyway (iss-2612230106516563), ask git only in lanes without one, and name at most five and the number of the rest.

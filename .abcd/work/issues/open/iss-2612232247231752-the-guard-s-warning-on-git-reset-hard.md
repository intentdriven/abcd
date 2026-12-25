---
schema_version: 1
id: "iss-2612232247231752"
slug: "the-guard-s-warning-on-git-reset-hard"
severity: "minor"
category: "inconsistency"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/defaults/guard.json"
remedy: "In the advice of `git-reset-hard`, say that `git restore <path>` also drops that file's uncommitted edits, so they are saved first. In a second step, add one warning for a git command that drops every uncommitted edit in the tree at once. Undoing one named file, taking files out of the index and changing branch stay without a warning."
---

The guard's warning on `git reset --hard` offers a way that loses work too, and does not say so. It warns because git cannot bring back work that was never committed. Its advice then says: undo one file with `git restore <path>`. That command drops the uncommitted edits of that file for good as well. An agent has already wiped its own uncommitted work by undoing one file with git, though it could be recovered (iss-60).

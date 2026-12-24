---
schema_version: 1
id: "iss-2612231749556862"
slug: "a-person-with-git-older-than-2-36-ubuntu"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/hidden.go"
remedy: "In `hiddenFolderApart`, list through `gitutil.ListWorktreesContext` under `gitRaw`'s time bound, add git's words to the refusal when both forms fail, and refuse a folder name that holds a line break. `laneScopeSettings` must fail closed: keep `readBy` and its bounds, ask again without `-z` only on exit 129, parse with `gitutil.ParseWorktreeList`, and refuse a line that is no known attribute. Nothing changes on git 2.36 or later. Test, seen failing first: with a fake git first on PATH that exits 129 for `-z`, a hidden tests' folder outside every worktree is accepted and one inside a worktree is still refused."
---

A person with git older than 2.36 (Ubuntu 22.04 ships 2.34.1) cannot run an experiment with hidden tests (`abcd experiment`, `abcd lab matrix`): the start is always refused, saying that the folder cannot be told apart from the checkout's worktrees. The message names the folder and not git. `hiddenFolderApart` runs `git worktree list --porcelain -z` itself, with no second form, and drops git's answer. `-z` arrived in git 2.36, and abcd states no minimum for hidden tests. The helper with the fallback, `gitutil.ListWorktrees`, exists. `laneScopeSettings` (`remoteid.go`), reached only where per-worktree settings are on, is a second place with a weaker harm, since its message carries git's words. The versions are documented and the refusal was read in the code; nothing was run on Linux or with an old git.

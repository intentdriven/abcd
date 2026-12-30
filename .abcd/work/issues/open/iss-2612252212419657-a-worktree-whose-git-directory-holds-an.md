---
schema_version: 1
id: "iss-2612252212419657"
slug: "a-worktree-whose-git-directory-holds-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "a closing round on the check for work no status lists, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/submodules.go"
remedy: "Write the test first, a worktree with an empty modules folder in its git directory; then answer with no repository where the folder holds nothing, and keep the hold where it cannot be read."
---

A worktree whose git directory holds an empty modules folder is kept for ever, with a reason saying that the folder keeps the repository of a submodule once checked out there. SubmoduleRepositories in internal/gitutil/submodules.go answers for any directory of that name without looking inside, so the reason can be untrue, and abcd never removes the worktree. Read in the code; neither this nor git's own answer to such a folder was tried.

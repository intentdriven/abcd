---
schema_version: 1
id: "iss-2612260019352924"
slug: "the-check-for-work-no-status-lists-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "a closing round on the check for work no status lists, 26 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/submodules.go"
remedy: "Write the test first, with a link followed by two dots; join the pointer as written, as heldlane.go's under does, and look for modules without tidying the path; and either state the runners' limit in the package comment of heldlane.go or start git on the git directory the look judged."
---

The check for work no status lists can look for the modules folder somewhere git does not. SubmoduleRepositories in internal/gitutil/submodules.go joins a relative gitdir: line to the worktree folder and tidies the result as text, so two dots after a link take off the link's name, while git follows the link first. Tried on 26 December 2026 in a throwaway repository with git 2.52.0: a store worktree with a repository placed in the modules folder of its git directory was kept; after its .git file was rewritten by hand to a relative path ending in a link and then two dots, git still reached the same git directory, yet the prune's dry run said the worktree would be reclaimed. The real prune kept it, on git's own refusal to remove a worktree with submodules. Only a hand-written .git file was tried, and the delete proof was not. A second limit sits beside it and holds for every runner in internal/gitutil: the held-lane look comes before git starts and git then reads the .git file itself, so a launch that takes a lane and hands it back within one git call is not seen.

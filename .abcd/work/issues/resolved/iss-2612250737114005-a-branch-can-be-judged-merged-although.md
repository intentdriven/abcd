---
schema_version: 1
id: "iss-2612250737114005"
slug: "a-branch-can-be-judged-merged-although"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the branch that repairs the merged judgement, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/merged.go"
remedy: "Treat an equal patch id as a nomination only. Confirm it by replaying the branch's change onto the nominated commit's parent with git merge-tree, away from the repository and its settings, and call the change merged only when that merge is clean and yields the nominated commit's tree."
resolution: "A matching patch id no longer makes a branch merged on its own. The change must also replay, on the parent of the commit the id nominated, into that commit's exact tree. So three kinds of branch that read as merged are now kept: one that renames a file whose patch follows a binary file's, one that changes a word after a NUL byte in a file an attribute shows as text, and one that edited one of two identical blocks while the default branch edited the other. Content now proves nothing with a git older than 2.40, which has no replay, for a landing that needed one of the repository's merge drivers, in a shallow repository, or where there are several best common ancestors. Each of these keeps more and loses nothing."
impact: fix
resolved_by:
  commit: "476cc574b4"
---

Equal patch ids were read as equal changes, so abcd could call a branch merged whose work existed nowhere else. A patch id from git skips what follows a NUL byte on a line, the name of a file patched after a binary file, and the position of a change inside its file, and the repository's diff.context and diff.suppressBlankEmpty settings can make it skip more. Three kinds of branch therefore passed as merged: one with a rename behind a binary file, one with a changed word behind a NUL in a file that an attribute shows as text, and one whose edit sat in one of two identical blocks while the default branch had edited the other. abcd sweep and the worktree prune could then delete the only copy. Runs in throwaway repositories with git 2.52 showed this, and no work is known to have been lost. The judgement has relied on patch ids from its first version.

---
schema_version: 1
id: "iss-2612051429475902"
slug: "the-stop-hook-s-owed-branch-read"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "landing review of stophook-notes-1205"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Also require that git's answered absolute git dir lies under this repository's common directory (its worktrees entry for that name), or compare the git common dir with the root's by file, and treat a listed path resolving to the session's own root as unknown rather than clean."
---

The stop hook's owed-branch read (internal/core/autonomy/owedread.go) proves a listed worktree path is the toplevel of some repository, not of this repository's linked worktree. When the path of a still-listed worktree is replaced by another repository's root (a symlink to it, a fresh git init or a clone), the status read reads that foreign tree: clean, the branch counts as a clean carrier and the branch it carries drops out of owed; dirty, it is noted as being worked. A sibling case: a listed worktree path that resolves to this session's own root is dropped from the map and read as known clean without any read. Only the same account can do either, and it can already mark a branch as being worked by touching a file in the real worktree, so nothing new is granted; the stop hook's decision on the toplevel check overstates what the toplevel check covers.

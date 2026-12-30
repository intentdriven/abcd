---
schema_version: 1
id: "iss-2612230020203792"
slug: "abcd-can-offer-to-clear-away-a-worktree"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/merged.go"
remedy: "In worktree/merged.go, ask for open pull requests in a listing of their own (--state=open, with a high limit) and keep the present listing only as proof of a merge. Treat a listing that comes back full as not quiet. Asking once for each worktree that would otherwise be quiet also works, since there are few. Have the note for a missing forge say that open pull requests were not read."
resolution: "Open pull requests now have a forge call to themselves, so one older than the newest 500 of any state still counts for its branch. Prune calls a worktree quiet only if it can rule out an open pull request. If the new call gets an error, unreadable output or a full 1000 rows, it can rule that out for no branch. If neither call returns anything, there is no forge to go by, and the age of the last activity settles it as before. The run's note reports both situations."
impact: fix
resolved_by:
  commit: "c2b27f4df8"
---

abcd can offer to clear away a worktree whose pull request is still open. The check that keeps such a worktree reads only the newest 500 pull requests of any state and takes them for all of them, which is about a month here. An open pull request older than that reads as none, so its worktree is listed as quiet after 14 days without activity, and naming it with --yes removes the folder. The branch, its commits and the pull request stay, and uncommitted work still blocks the removal, so no work is lost. The check is older than December 2026.

---
schema_version: 1
id: "iss-2612181723503614"
slug: "abcd-ahoy-worktree-add-cannot-start-a"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "stacking spendcap-1218 on vertexoc-1218, 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Give ahoy worktree add a --from <ref> flag naming the start point of the new branch, refused when the ref names no commit, so a stacked lane is made by the verb with its start record and local tier."
---

abcd ahoy worktree add cannot start a new branch from another local branch: it makes a new branch from the default branch, or with --branch checks out one that already exists, so a lane stacked on an unlanded branch needs a raw git branch or git worktree add first. On 18 December spendcap-1218 was stacked on vertexoc-1218 with git worktree add -b, which also skipped the local tier the verb lays, so abcd reserve refused until it was made by hand. Recorded as a test of the missing function under the person's 18 December rule that a workaround is a test of what abcd lacks.

---
schema_version: 1
id: "iss-2612251829077535"
slug: "the-ahoy-pages-give-ten-minutes-as-the"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/ahoy.md"
remedy: "Say on both pages that the ten minutes bound the judging of whether branches are merged and that reading the status of a worktree carries no deadline, or give that read the time of the run and keep a worktree whose read is cut."
resolution: "The ahoy command page and brief page now say that the ten minutes bound the judging of whether branches are merged and that the read of a worktree's status has no deadline of its own."
impact: fix
---

The ahoy pages give ten minutes as the firm limit of a worktree listing or prune, while the read of the status of a worktree ignores it. commands/ahoy.md and the brief page on ahoy say the judging takes ten minutes at most. judgeAll in internal/core/ahoy/worktree/list.go checks the time before and after each worktree but reads its status with no deadline, so in a large repository one read can carry the run well past the limit. A person who waits longer than the page says may take the run for hung. This holds once the change that gives a listing its time limit is on main. Found by reading on 25 December 2026; no run has shown it.

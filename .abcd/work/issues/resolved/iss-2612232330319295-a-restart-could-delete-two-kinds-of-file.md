---
schema_version: 1
id: "iss-2612232330319295"
slug: "a-restart-could-delete-two-kinds-of-file"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of asidekeep-1223"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/restart.go"
remedy: "Stage into the scratch index each file the lane's own index holds that git add left out, and after the reset remove only the new files the patch holds instead of cleaning the whole worktree."
resolution: "A file staged by hand is now in the saved patch although git ignores it, and after the reset abcd removes only the new files the patch holds, so a file that was not saved stays on the disk. A file ignored only by a rule that was not committed is then untracked, and the next agent has to ignore or remove it before its work can land."
impact: fix
---

A restart, a take-over, a stop or a rate limit could delete two kinds of file a gone agent left, without saving them: a file git ignores that the agent had staged by hand, which the reset removes, and a new file ignored only by a rule the agent had not committed, which the clean after the reset removes once the old .gitignore is back.

---
schema_version: 1
id: "iss-2612230848571114"
slug: "during-a-drive-the-notice-that-the-last"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_worktree_kick.go"
remedy: "Give the hook the drive's error writer for the length of the run instead of os.Stderr, and restore it afterwards. Test: install the drive's writer, call the hook with a last trim that was over its limit, and check the line arrives through that writer."
---

During a drive, the notice that the last trim of the Go build cache had a problem is written into the live board and never reaches the drive's log. The drive sends standard error above its board by wrapping the command's error writer. The LaneOpened hook (ahoy_worktree_kick.go) writes to the process's os.Stderr, which bypasses that wrapper. The foreign line moves the cursor, so the next redraw starts too low, leaving a duplicated row and painting over the notice. That report is then gone; a later trim still over its limit is reported again, an hour or more later, and is lost the same way. It appears at most once an hour, and only when the last trim had a problem, when a lane opens under a board. It was read in the code and not seen to happen.

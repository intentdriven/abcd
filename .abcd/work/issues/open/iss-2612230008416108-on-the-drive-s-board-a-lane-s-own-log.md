---
schema_version: 1
id: "iss-2612230008416108"
slug: "on-the-drive-s-board-a-lane-s-own-log"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_board.go"
remedy: "Pass on whether the log was cut, and say so in place of that line and in the position line: older lines are in the log file, with its path. Then read the file in bounded pieces for a lane's own lines, outside the screen's lock, keeping the number already allowed. Test with a lane whose lines lie before the last 1 MiB."
---

On the drive's board, a lane's own log can read as empty when it is not. The view reads only the last 1 MiB of the drive's log and then keeps the lines that name the lane, so for a lane that ended some hours ago it says that the log has no lines yet. The whole-log view has the same limit and does not mention it. The logs on this machine run from 0.5 to 42 MB.

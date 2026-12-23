---
schema_version: 1
id: "iss-2612230848564885"
slug: "when-a-drive-s-terminal-has-stopped"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen.go"
remedy: "In driveExitRestoring, run the screen's leave and the terminal restore on a separate goroutine, restoring the terminal mode first since that does not block, and wait at most a short bound such as driveLeaveWait before exiting. Test: with a live region whose cursor is hidden and an output whose write never returns, the exit function must still be called after the kill."
---

When a drive's terminal has stopped reading, the second stop signal may not end the drive, which then keeps the checkout's drive lock until it is killed outright. The kill arms an exit that restores the terminal first. leave (drain_drive_screen.go) waits a bounded time for the screen lock, then calls ShowCursor whether or not it got it. ShowCursor writes to the same output file, and Go serialises writes on one file, so a stalled draw holds that write too and the exit is never reached. It needs a stalled terminal, such as a hung ssh link, and two stop signals. It was read in the code and not tried; the existing test checks that the exit is armed, not that it runs. Related records: iss-2612130557314051 named this hold first and keeps its other half, the cursor that stays hidden where no key session stands; dcn-2611070516323576 covers a different block.

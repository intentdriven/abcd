---
schema_version: 1
id: "iss-2612230008375254"
slug: "the-board-of-abcd-drain-drive-leaves-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_term.go"
remedy: "In driveAnswers.run (drain_drive_term.go), read the cursor answer and queue it before passing the input to the key handler. Test with a handler that needs the lock the asker holds: the ask must return the row, where it returns nothing today. Add a resize test. The four inline golden files will change, since the first draw becomes anchored again."
---

The board of abcd drain --drive leaves a stale copy of itself on screen each time the terminal window is resized. The drive asks the terminal where the cursor is while it holds the screen's lock, and the code that reads the answer first passes the input to a key handler that waits for the same lock. The answer therefore always arrives too late: the drive waits its 200 ms, assumes the terminal said nothing, and draws a second board below the old one. The first draw and a return from suspend are affected too. Only the display suffers. Introduced by 31e52303cb; the tests missed it because they set no key handler.

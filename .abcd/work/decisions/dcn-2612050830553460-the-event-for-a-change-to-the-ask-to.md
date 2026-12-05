---
id: dcn-2612050830553460
slug: the-event-for-a-change-to-the-ask-to
date: 2026-12-05
---
2026-12-05 — The event for a change to the ask to stop after the lane in hand (a stopping event for an ask, a note for a withdrawal) is handed on by a goroutine the drive starts for the purpose, as the change comes and at the change's own time, while the stop-after-lane lines on the lanes in progress and the drive's state with StopAfter are written by the loop before each step and each move, and by the renewal tick for the state. Ask and Withdraw only change the value and wake the drive, calling nothing back. Grounds: the lines and the lanes they go on are read from what the loop alone keeps, so writing them from another goroutine would race; the event and the state need no such read, and a surface may call Ask while holding its own locks. Cost: during an agent's call the record lines wait for the call to end and the stored state for the next renewal tick, though the event goes out at once. Reverse: write the lines and the state from the goroutine in afterlane.go under a lock over the lanes in progress.

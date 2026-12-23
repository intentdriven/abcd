---
schema_version: 1
id: "iss-2612230849002815"
slug: "when-a-drive-meets-a-usage-limit-while"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Hand the nested wait the outer drive's stop-after-lane ask, state, events, passed lanes and whether a lane is in hand. With the ask standing and no lane in hand, it ends with TerminalAfterLane before proving again, never as a passed proof. Make this with the fix for iss-2612230002579885, or cut waits become back-to-back probes. Test: a proof that returns a limit, then the ask; the wait must end with no further proof."
---

When a drive meets a usage limit while proving a replaced harness again, asking it to stop after the lane does not end the wait, so it can stay alive until the limit resets although it has no lane in hand. driveBeforeStage (drain_drive.go) waits through loop.WaitOutProof with options that lack the drive's stop-after-lane ask, passed lanes, state and events. The new terminal it builds therefore never cuts the sleep, applies no passed-lane filter when it renews, and writes drive state without the ask. The ask is not lost: the drive acts on it when the wait ends, and a stop now, a person's stop or the drive's time bound still ends the wait. It needs a harness replaced during a drive and a limit met while proving it, so it is rare. It was read in the code and not run. Related records: iss-2612230002579885, whose fix in limited alone would not cover this, and iss-2611070737139919, a different fault of the same wait, whose fix changes the same options.

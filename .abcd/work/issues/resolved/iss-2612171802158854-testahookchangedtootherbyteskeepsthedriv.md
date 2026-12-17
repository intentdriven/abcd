---
schema_version: 1
id: "iss-2612171802158854"
slug: "testahookchangedtootherbyteskeepsthedriv"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal_held_change_test.go"
remedy: "Give heldTerminal a clock that only its Sleep advances, as the terminal world's helper already does."
resolution: "heldTerminal now passes Options.Now from a clock its Sleep advances by the slept duration, so the drive's remaining wait is exact and Sleep is called once."
impact: internal
---

TestAHookChangedToOtherBytesKeepsTheDriveWaiting/put_back flakes: the held terminal's helper runs the drive on the real clock, which Options.now() rounds down to the second, so a wait set up across a second boundary leaves a one-second remainder and the test's no-op Sleep is called twice (sleeps == 2). It failed the loop race job on an unrelated pull request.

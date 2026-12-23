---
schema_version: 1
id: "iss-2612230849269903"
slug: "no-test-would-notice-if-the-plain-output"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen_test.go"
remedy: "Give the test a second screen that draws no board, and check that the note's sentence is printed there and the words for the host session are not. Keep the log assertion. Test: it fails when Feed.Apply appends a note's detail, where there is one, to its line."
---

No test would notice if the plain output of abcd drain --drive began to print, after a note, the words written for a host session, such as a command that is not for the person to type. The output is correct today. TestDriveScreenLogsTheWholeNoteItSaysWithoutHostWords uses a screen that draws the board, where a note is never printed, so its check that the words are absent says nothing about plain printing. It would still catch a note printed above the board again, and its check of the log works. Plain printing goes through drivescreen.Feed.Apply, and no test sends it a note that carries such words. Appending the detail to every note, even an empty one, would trip another test's expected output on a trailing space; appending it only where there is one leaves every test green. This was found by reading.

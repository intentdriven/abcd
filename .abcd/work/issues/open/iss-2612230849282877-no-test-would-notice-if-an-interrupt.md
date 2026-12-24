---
schema_version: 1
id: "iss-2612230849282877"
slug: "no-test-would-notice-if-an-interrupt"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_ask_test.go"
remedy: "Add a case that takes a narrow screen with a key reader, attaches stand-in stops, narrows it to 15 columns, lets the size settle and ticks. Test: the last thing attached to the stops must be nothing; deleting s.dropStopsLocked() in plainFromLocked fails it."
---

No test would notice if an interrupt stopped working after the window of abcd drain --drive is narrowed below 20 columns. It works today: plainFromLocked in drain_drive_screen.go detaches the screen from the drive's stops. The comment of TestAScreenThatStopsReadingKeysDetachesFromTheStops names that case, but the test only finishes a screen and never narrows one. If the detaching call were removed, the signal handling would still treat keys as read and ask a screen that reads none. A single interrupt would then do nothing and say nothing; only a second one within two seconds would act, stopping the drive at once. The person could no longer ask from the terminal for a stop after the run in hand. This was found by reading.

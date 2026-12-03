---
schema_version: 1
id: "iss-2612021451114687"
slug: "testahaltedrunisnotheldbyitsidledriver"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "v0.18.0 release run macOS suite"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/resume_test.go"
remedy: "Give every stand-in process a fixed start time and derive its age from the moment the table is read, as hook_session_name_test.go's nameFixture already does, and have TestAHaltedRunIsNotHeldByItsIdleDriver read the take-over's table hours after the claim's, so the test proves an idle live driver gives way however long the take-over comes after."
resolution: "procsOf now gives every stand-in process a fixed start (procsBoot) and measures its age to the moment the table is read, as a real table's age grows with the clock its read time comes from, so a live host read again later is the same process however long the test took between the readings. procsAt reads the table at a given moment, and TestAHaltedRunIsNotHeldByItsIdleDriver now reads the take-over's table three hours after the claim's: with the old fixture that failed every time with the CI message, and it passes with the new one. TestAStandInHostKeepsItsStart pins the fixture itself, which 60 tests in the package reach through procsOf and its helpers; it failed on the old fixture for both the host and its shell. The take-over is unchanged: Table.Alive judges a real table whose ages come from ps etime against a read time taken from the same clock, widened by each read's length."
impact: internal
---

TestAHaltedRunIsNotHeldByItsIdleDriver failed once in the v0.18.0 release run's macOS suite (race detector, internal/core/implement/loop alone on one runner): the take-over recorded "the driver session idle (process 4100) is gone; process 4300 took the run" where the idle driver was still in the stand-in process table. The cause is the test fixture, not the take-over. procsOf in internal/core/implement/loop/resume_test.go stamps each stand-in table with the moment it is called (ReadAt: time.Now()) but gives every host a fixed age, so each call moves a live host's start time (ReadAt minus age) forward by the wall time since the last call. The claim recorded host 4100's start from the first table; the take-over judged it against a second table built after the stop, halt and lift, and Table.Alive (internal/core/sessionname/host.go) allows two readings of one process to differ by only two seconds plus each reading's slack, which a stand-in table sets to zero. On a loaded runner the gap passed that, so the fixture's host 4100 read as a different process holding the same id, and the claim (claimDriverMade in control.go) replaced it as gone. A real table cannot drift this way: its ages come from ps etime, which grows with the clock its read time is taken from, and a slow read widens the tolerance by its own length. Every test that calls procsOf twice around a recorded driver shares the exposure (discard_unheld_test.go, drive_profile_test.go, undriven_save_test.go and resume_test.go's own).

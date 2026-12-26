---
schema_version: 1
id: "iss-2612260008163794"
slug: "two-tests-in-internal-core-implement"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "disktests-1225"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal_disk_test.go"
remedy: "Have each of the two tests call claimSameTable, which stands in one process table for every drive a test runs."
resolution: "Both failures were reproduced away from the working tree, on a discarded copy whose readProcs was made to return an error once a later drive had begun: with no table to judge the recorded driver by, that drive left each run alone. Each test now calls claimSameTable, and in the copy both then pass although the error is still injected. TestANewDriveOnTheSameStateStillWaitsForTheDisk, the file's third test with a later drive, needed no change to pass there."
impact: internal
---

Two tests in internal/core/implement/loop/terminal_disk_test.go, TestARunNoDrainListsWaitsForTheDiskWhereItStands and TestARunNoDrainListsWaitsInPlaceAtItsLanding, have a later drive take over a run that an earlier drive left and that no drain lists, with no stand-in process table. The later drive judges the recorded driver from the table of the machine (mayTake), and where that read is refused it leaves the run where it stands, so by the code both tests would fail there. The product does what it should; the fault is in the tests, the same one as iss-2612231124396447.

---
schema_version: 1
id: "iss-2612241445092013"
slug: "a-change-of-one-row-on-the-drive-s"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, twelfth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen_test.go"
remedy: "Name `ABCD_DRIVE_GOT` and what to do with the files it writes in the comparison's failure message; reading a drawn file before it replaces the stored one stays. A test fails a comparison and reads the variable's name in the message."
---

A change of one row on the drive's screen is four stored files, and the failing comparison does not say how to renew them. The tests of the command package compare what is drawn with the `inline-*.txt` files under `internal/surface/cli/drivescreen/testdata/` through `compareDriveGolden`, which has no `-update` switch. It writes what was drawn into a folder named by `ABCD_DRIVE_GOT`, to be read and copied over by hand, and its failure message does not name that variable. The drivescreen package's own comparisons take `-update`. Reported on 24 December 2026: four files of 12 rows each edited by hand for one changed row.

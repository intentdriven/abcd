---
schema_version: 1
id: "iss-2612231831480238"
slug: "while-free-space-is-under-the-load-gate"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "review of the drive on a nearly full disk"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "The drive reads the disk against `implement.DiskFloor`; unreadable counts as room. When low it waits and counts nothing, before a preflight and before any agent for a lane not yet at land. When a preflight fails, read again before its Go folder is removed; if low, return a typed error, opening no fix round, and rerun only above the floor plus `DiskPerPreflight`. Show the space to free as an act, and name it and the resume command if the drive ends waiting. Leave the check before each move alone. Tests, seen failing first: low before a preflight or agent; low only while that folder exists, exit 1 and 2."
deferred_after: v0.19.1
deferral_reason: "While free disk space is under the load gate's floor, an unattended drive takes the gate's refusal for a fault of the lane, hands the finished lane back and opens the next one; the code of the lane is kept. It is carried past this cut because the full repair changes three places in the drive's landing path and was found on the evening of the release, no drive log so far shows a lane lost this way, and the behaviour is as old as v0.16.2 (its fix round, v0.18.3), so the release makes nothing worse. Meanwhile a person can keep the disk above the floor before starting a drive, and a lane handed back this way is taken again once its record changes. It is the first thing built after the release."
resolution: "A drive reads the free space itself before a lane's preflight and before it pays a lane's agent. While it is under the load gate's floor the drive waits and counts nothing against the lane. A preflight that fails with the disk short is waited on until make itself fails twice in a row on one head, or the row of endings reaches four."
impact: fix
resolved_by:
  commit: "e4b9f32430"
---

While free space is under the load gate's floor, a person running `abcd drain --drive` loses finished lanes' landings and pays for more work. The drive reads nothing of a disk refusal but the preflight's exit status. The gate in front of make exits 1: after three refusals, 30 seconds apart, the lane is handed back as stuck, its preflight never run, and no drain takes the issue until its record changes. From a gate inside make, exit 2 opens a paid fix round (`preflightRunError`). The next lane, in abcd's repository, usually ends after up to three paid implementers; where tests skip the gate, reviewers are paid too. Since v0.16.2 (fix round v0.18.3). The disk was low on five December days; 24 drive logs hold no such refusal. Read in the code, not run. Separate from iss-2612051343365523 (reading free space) and iss-2612100008146974 (make's refusals).

## Deferral 2026-12-23

Deferred past v0.19.1: While free disk space is under the load gate's floor, an unattended drive takes the gate's refusal for a fault of the lane, hands the finished lane back and opens the next one; the code of the lane is kept. It is carried past this cut because the full repair changes three places in the drive's landing path and was found on the evening of the release, no drive log so far shows a lane lost this way, and the behaviour is as old as v0.16.2 (its fix round, v0.18.3), so the release makes nothing worse. Meanwhile a person can keep the disk above the floor before starting a drive, and a lane handed back this way is taken again once its record changes. It is the first thing built after the release.

## Note, 24 December 2026, tenth round

The disk can also fill in the middle of a run. On 21 November 2026 an unattended drive's preflight ran out of space (its log holds `No space left on device`); the drive reported only a failed preflight and ran the whole of it again, about 50 minutes of one check. Free space stood at 7 GB at 15:18 and at 37 GB at 15:23, so a reading taken after the failure can find room again. Read the run's own output for signs that the machine failed and not the change (no space left, a file missing under Go's cache, killed for memory) and name them in the line that reports the failure, for a drive and for a run through `implement load` alike (iss-2612231534317664 is the case of a lost cache). The line only informs: the run stays failed, and nothing is repeated or excused because of it.

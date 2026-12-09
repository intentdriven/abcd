---
schema_version: 1
id: "iss-2612080850213227"
slug: "the-drive-leaves-its-finished-child"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "live drive, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Wait on every child the drive starts on every path, the timeout and cancel paths included, and add a test that starts and ends several judges and finds no child of the drive left defunct"
resolution: "The hourly cache trim a lane's start kicks is now waited on, on a goroutine of its own, instead of released, so the drive leaves no finished child unreaped."
impact: fix
resolved_by:
  commit: "ae64f84ee"
---

The drive leaves its finished child processes unreaped. After 16 hours a live drive held 11 defunct children, one for roughly every judge or lane process it had started, each still in the process table. A drive that runs for its full week would keep adding them.

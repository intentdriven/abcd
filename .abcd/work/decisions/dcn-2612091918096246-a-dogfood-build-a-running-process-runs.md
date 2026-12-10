---
id: dcn-2612091918096246
slug: a-dogfood-build-a-running-process-runs
date: 2026-12-09
on_auto: true
---
2026-12-09 — A dogfood build a running process runs is held by a pin, not by widening keepBuilds or by copying the binary aside (iss-2612091906228672). The drive writes .pins/<commit>.<pid>.json in the repository's store at its start, naming its process by id and start time as sessionname.Host keeps it (the identity a run's driver record and a session's occupancy marker already use), and removes it as it ends; prune holds every build a live pin names outside the keepBuilds cap, removes the pin of a process that has ended so that build is capped as before, and keeps every pin when the process table cannot be read. Grounds: a larger cap only moves the failure to the fourth merge; a private copy of the binary would change the path the wall pinned and leave copies no prune knows; the wall check that stops a drive whose binary really changes stays as it is. Only the drive pins, since it is the long-running process the wall guards and a hook cannot afford a process-table read; a drive that re-executes keeps its pid and replaces its earlier pin. A pin chooses nothing, so Resolve is unchanged. To reverse: drop the livePins term from prune and the drivePinBuild call in runDrive, and delete any .pins folders left in the store.

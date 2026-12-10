---
schema_version: 1
id: "iss-2612092347496745"
slug: "a-drive-s-board-row-for-a-lane-handed"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "review of the stuck hand-back fix (iss-2612092210544262)"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/board_run.go"
remedy: "Give the opened run of a lane handed back as stuck or closed a command of the person's beside its ask, one that leads to the discard and to the kept worktree and branch, composed from the run's whole id as the issue's is; a test opens such a run and asks that its command names the run, never a host session's verb."
---

A drive's board row for a lane handed back as stuck or closed asks the person to finish its work by hand, change the issue's record, or discard the run, but the command beside it is `abcd <issue>`, which leads to none of these: the discard command is only in the run's record and the event's host detail, and the opened run does not show the run's command beside the ask (internal/surface/cli/drivescreen/board_run.go endLine; internal/core/implement/loop/driveevent.go handBackAsk gives issueCommand).

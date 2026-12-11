---
schema_version: 1
id: "iss-2612092211102670"
slug: "a-lane-the-drive-took-up-again-draws-the"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "drive screen review 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/model.go"
remedy: "On a took event, mark every lane stage before e.Stage as passed earlier (a mark of its own with no time, since this drive did not see it run), and draw it so; a test applies a took at validate and asserts worktree, brief and implement do not draw as to come."
resolution: "A take-up's event marks every stage before the one the lane is at as passed, with no time, and the run's screen draws each as done; the landing's stages follow where the landing stands."
impact: fix
---

A lane the drive took up again draws the stages it already passed as still to come. sayTook sends the lane's current stage with the took event (internal/core/implement/loop/driveevent.go:650-655), but the model's KindOpened and KindTook branch never reads e.Stage (internal/surface/cli/drivescreen/model.go:617-642), and stageLines draws a stage with no round as a grey dot (internal/surface/cli/drivescreen/board_run.go:147). So run-2612091013019824, taken up at validate on 2026-12-09 after an earlier drive had run worktree, brief and implement, read worktree, brief and implement as not run beside a done validate.

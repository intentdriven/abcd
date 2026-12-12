---
schema_version: 1
id: "iss-2612092211085085"
slug: "an-opened-run-on-the-drive-s-board-hides"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drive screen review 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/board_run.go"
remedy: "Draw the preflight in an opened run (as a row of its own between validate and land, with its rounds' failures), let a stage's start and end count toward Last, and show a one-line note in an opened ended run when another lane is in hand; a test applies preflight stage events to a run and asserts the row and the Last entry."
---

An opened run on the drive's board hides the stage that stopped it and freezes its Last list. The drive's own preflight is a stage of its own, DriveStagePreflight "preflight" (internal/core/implement/loop/driveevent.go:84), whose start and failure the loop sends as stage events (internal/core/implement/loop/preflightcheckout.go:449-462); the model files them, but stageLines draws only laneStages, worktree, brief, implement, validate and land (internal/surface/cli/drivescreen/board_run.go:112, 189), so three preflight runs and three failures over 2h40m draw nothing and land stays a grey dot. Last lists agent activities only (internal/surface/cli/drivescreen/model.go:547-553), so it showed 19:09 entries until the hand-back at 21:51. The view also stays on the ended run until the person backs out (internal/surface/cli/drivescreen/board_keys.go:223-235) with nothing to say that the next lane is running. Seen on run-2612091013019824 (iss-2610262031080269) on 2026-12-09.

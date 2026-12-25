---
schema_version: 1
id: "iss-2612231601155076"
slug: "a-person-who-stops-one-lane-from-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/board_run.go"
remedy: "Name the lane in the question by the issue's short id (`Frame.ShortID`), and in `askStopRun` set the selection to the target when the question opens, so that the mark stays on it. The keys, and which lane `y` stops, stay as they are. Test: with no row chosen, press `s`, open a further lane and draw; the question and the mark both name the first target. Hand the marked lane back before `s`; the question names the lane it is about. See both fail first."
---

A person who stops one lane from the lanes list of `abcd drain --drive` can stop another lane than the one they mean: the question is only `Stop this lane?`, and the mark on the list can move without a key press. In `internal/surface/cli/drivescreen`, `runStopPrompt` names no lane, and `askStopRun` stores the target but leaves the selection as it is. `Board.Selected` gives the first row, the lane opened last, where none was chosen or the chosen one is gone. So a lane that opens while the question waits takes the mark, and `y` still stops the first target. A lane handed back just before `s` moves the mark too. It needs the list to change at that moment. Not affected: the question in an opened lane's view, where the id is on screen, and a lane that has ended meanwhile, which is not stopped. The branch is kept. Read in the code, not seen, and no test ran.

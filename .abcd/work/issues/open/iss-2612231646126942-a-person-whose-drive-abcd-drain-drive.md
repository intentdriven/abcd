---
schema_version: 1
id: "iss-2612231646126942"
slug: "a-person-whose-drive-abcd-drain-drive"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "After a preflight passes, let the lane make exactly one more `Drive` call, which pushes, before `pastBound` is asked: a flag set on the pass and cleared by that call whatever it returns. One attempt, not a loop, so a push that is held ends the drive as now. Do not extend it to `s` or to a stop of the whole drive. Say it under \"The bound\" in `commands/drain.md`. Test, seen failing first: the end time passes inside a stand-in preflight; the lane is pushed and the drive ends at its end time; a second drive opens the pull request and the stand-in was called once."
---

A person whose drive (`abcd drain --drive`) reaches its end time while a lane's preflight runs pays for that preflight twice. The drive lets it finish, takes the pass, and ends before the push, so the next drive runs the whole preflight again. `driveLane` (internal/core/implement/loop/terminal.go) asks `pastBound` before the step that pushes, and the running preflight does not watch the end time. The case after `s` on the board is recorded in iss-2612231532157984. No drive log shows the end-time case; it was read in the code and no test was run. The figures of the `s` case show what a repeat costs: 1h47m42s of checking on 11 December.

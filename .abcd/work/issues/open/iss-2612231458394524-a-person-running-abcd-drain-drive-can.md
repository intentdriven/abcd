---
schema_version: 1
id: "iss-2612231458394524"
slug: "a-person-running-abcd-drain-drive-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/proc.go"
remedy: "Build the kill that step 12 of spc-2610161751056096 plans once, in `internal/procgroup`, for every launch, moving the helpers of `internal/gitutil/bounded_unix.go` there rather than copying them. On the killed path, before `group.kill`: freeze the harness, read its descendants by pid and start time, and end them with the group. Mark the lane only when one survives, counting an unreadable process table as that, and say so in the failure. Let the pause reuse the walk. Keep the normal-exit path, and never kill by name. Amend the spec's \"an unfenced launch is killed as today\" and `commands/drain.md`. Test: a stand-in harness starts a child in its own session, output to a file, and waits; after a short limit the child must be gone. Today it lives."
---

A person running `abcd drain --drive` can have a shell command go on after abcd ends its stage at the time limit, at a spending cap or by a kill of the drive. The next agent or drive may then work in the same worktree while it still writes there. `runProcess` kills only the harness's own process group, and the claude harness appears to start each shell command in a session of its own. With its output in a file, `awaitEOF` sees both pipes closed, sets no held mark, and the failure says only that the group was killed. By the same reading a pause (`procgroup.SignalLed`) does not stop such a command. It should be rare, since a stage must end while a command runs. The separate sessions were seen in the process tables of interactive sessions, not of a drive's stage; the rest was read in the code, and no test was run. A stage whose harness finishes normally is not affected. Neighbour: iss-2612230245037313. Step 12 of spc-2610161751056096 plans this kill for fenced launches only.

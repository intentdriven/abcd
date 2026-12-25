---
schema_version: 1
id: "iss-2612230245037313"
slug: "a-paused-abcd-drain-drive-says-its-lanes"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "At the least, say on the paused line and in commands/drain.md which work a pause does not stop. Better: have the pause also stop the processes below each group it leads, by process id, as internal/gitutil/bounded_unix.go does before it ends a tree, and continue the same ones afterwards, also when the drive is asked to end while it is paused. Compare each process's start time as well as its id before continuing it, since a pause can be long. A stopped go test keeps its own time limit running, as iss-2612230245017161 describes for a lane's stage, so a long pause can then fail a preflight that would have passed. A stopped preflight also keeps its place at this computer's load gate, so other checkouts' full runs can wait behind it for as long as the pause lasts. Say both on the paused line, or end such a preflight at the pause and start it again afterwards, which avoids both. A preflight ended by a pause then counts neither as stuck nor as failed, or it would open a fix round. A terminal stop with a hard stop right behind it is not safe, because the hard stop can arrive before precheck-audits has passed the first one on. Test with a leader that starts a child in a group of its own: the pause stops the child, and it runs again afterwards."
---

A paused abcd drain --drive says its lanes are stopped, but in this repository a full preflight it started goes on running. The pause stops the process groups the drive leads. cmd/precheck-audits starts the preflight's stages, and each audit run, in groups of their own, which the stop does not reach. So the build, vet, unit and race stages keep the processors busy until the pipe to the stopped drive is full, although the drive's log says the drive and its lanes are stopped. A person who pauses to free the computer does not get it back. The shorter preflight for a change of records alone stays in the drive's group and does stop. Any repository whose preflight starts such groups is affected in the same way. Found while checking iss-2612080850202953, which stopped the lanes' agents.

Added 23 December 2026: after Ctrl-Z the shell has the terminal, so C-c does not reach the stopped drive until `fg`. The paused screen (`PausedLines`), the refusal (`anotherDriveError`), the help in `drain.go`, `commands/drain.md`, `35-drain.md` and the generated CLI reference offer the two as alternatives; `drain_drive_board_test.go` and `testdata/board.txt` pin words. Say: `fg` resumes it; to stop it, `fg`, then C-c. Read in the code; not tried.

Added 24 December 2026, from a comparison of all the open records with each other: The walk over child processes moves to internal/procgroup under iss-2612231458394524, which also says the pause should reuse it. Correct the words on the paused screen now. Build the stop of child processes after that move, with the same function, not a copy. Test: a pause stops a child that runs in its own group, and it runs again afterwards.

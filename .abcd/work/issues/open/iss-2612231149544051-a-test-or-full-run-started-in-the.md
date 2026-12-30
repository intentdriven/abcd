---
schema_version: 1
id: "iss-2612231149544051"
slug: "a-test-or-full-run-started-in-the"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Give implement load a detached start that returns a ticket bound to the head it was queued for, with status, wait and cancel by ticket, where status says queued, running, passed or failed with the failing test's name."
---

A test or full run started in the background cannot say how it stands, cannot be cancelled by its ticket and is not tied to a commit. Agents write their own wrappers, exit lines and waiting loops. Seen by four sessions and builders on 23 December 2026. A failed full run was read as passed once that day and was caught only by reading the log. One builder had about a dozen waits of three minutes queued and could not read a message for some 25 minutes (measured). A queued run reads the working tree when it starts, not when it was queued, so two runs had to be stopped by hand before the files could be edited (about 2 minutes each, estimate). Related: iss-2610280910599224 (a wait that times out names no cause), iss-2611101320131523 (a waiter is not told its place) and itd-2611041531140641 (draft, a lane that keeps what it knows through a long wait). Any project whose checks outlast an agent's foreground limit has the same.

## Added 2026-12-23

A run stopped because its tests changed goes back to the end of the queue. Two builders asked on 23 December that a newer command from the same worktree keep the place.

## Figures 2026-12-23, afternoon

A queued run reads whatever the working tree holds when its turn comes, and its log names no commit. One run opened 23 minutes after it was started, six seconds before the last file of a newer commit was written; its log ended in ok, two reviewers worked out from file times that it had not tested the head, and the 4-minute run was repeated (measured from the log). On the same day earlier code was laid into a live tree on purpose, to see a new test fail, so a queued run of that tree would have judged it. Asked for: the gate prints the commit and whether the tree is clean when it opens and again when the command ends, says so when either changed, and can run from a snapshot, so that the builder can go on writing. A waiting run could also take a new command in its place while it stays a narrow one: reviews added a file in another package after two runs were queued, and the package list of a waiting run is fixed. The first narrow run of that session had waited 13 minutes 12 seconds for 283 seconds of testing (measured).

## Figures 2026-12-23, evening

A second part: no command says which stage and package a full run is on, whether it is working or waiting, and which time limit applies. On 23 December one session followed a full run for about 2 hours 40 minutes by searching its log and listing processes. In another run one race-stage command, running one package as a single process, had gone 26 minutes against 11 for the first pass of the same package; that session read that each `go test` command of the stage has a limit of its own, 1 hour 20 minutes, so the stage can run far past its 40 minute budget with nothing tripping (not checked).

## Figures 2026-12-23, fourth round

A run of several test groups has no one-line result. One queued run's log held `exit=0` for the first group and `exit=1` for the second, 200 lines apart, and only the first was read (the cost is in iss-2612231149501851).

In another session one branch's test list was queued at about 18:47 and first started at about 19:17. Reviews came back in between and the code changed four times, so the waiting run was stopped and queued again each time: about 30 minutes from the first queueing to the first result (measured from the logs' times). The first two runs then each showed something the readings had not, two faulty tests and a real fault that shows only in some runs. Asked for: a run of the same tests from the same worktree takes over the place of the one it replaces.

## Figures 2026-12-23, fifth round

A background run was again reported as passed although 2 of its 23 tests had failed: the command ended with a line that writes the exit code into the log, and that line succeeded. It was seen only by counting the results. Asked for: the load gate writes the log and a one-line result itself (passed, failed, skipped, exit code), so that no command has to be wrapped around it.

## Note, 24 December 2026, fifteenth round

Seen again: a background run was reported as finished with exit 0 although its log ended with exit=2, because the last command of its line was `tail`. It was seen in time, by reading the log. Asked for as well: a gated run's own last line says passed or failed. Test, failing first: a run with a failing test ends in a line that says failed.

## Note, 25 December 2026, twenty-fourth round

Seen again by several builders. A queued log names the commit of the moment it was queued, or none, while the run compiles what the worktree holds at its turn; two logs on one branch named a commit that their runs were not going to test (measured). The queue was joined and thinned by editing shell scripts that were still being read, and a watcher written by hand reported finished runs again each time it was restarted, about eight to ten wake-ups with nothing new. Widening a waiting command meant going to the back, in one case from 13 ahead to 42 (measured).

A full run also holds its worktree for as long as it waits and runs, more than 55 minutes in one case, because a moved commit or a changed file ends it. The receipt does not require that worktree: the run can be made in a second worktree detached at the same commit, and the receipt it mints there counts for the push. No abcd command makes such a worktree, and removing it removes the receipt, so it has to stay until the push is done. Asked for: a full run of a named commit in a worktree abcd makes and keeps until then.

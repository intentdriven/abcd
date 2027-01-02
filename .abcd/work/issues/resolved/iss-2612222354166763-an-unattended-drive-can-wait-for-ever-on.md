---
schema_version: 1
id: "iss-2612222354166763"
slug: "an-unattended-drive-can-wait-for-ever-on"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Use the order procgroup already provides: start, then procgroup.AwaitExit, which waits without reaping, then procgroup.KillLeft, then Wait, so a holder in the group is gone before the output is read to its end. Add a WaitDelay of about 10 seconds, as abcd land's preflight has, for a holder that left the group, and read exec.ErrWaitDelay with a successful exit as a pass, saying in one line that a process still held the output. The call at drain_drive.go:1916 has the wrong order too. Test with a shell that backgrounds a sleep holding the output and exits 0."
resolution: "The drive sees the preflight program exit before it reaps it, ends what is left of its process group and then reads the output to its end; a process that left the group is given ten seconds, and a preflight that exited 0 has then passed. A preflight is ended once six hours have been counted against it since its load gate let it through, its lane handed back at once and never as a pass. Neither a wait for a turn inside the run, at a gate or for the shared check directory, nor time a paused drive stood stopped is counted; what is left out for such waits is limited to thirteen hours for one and fourteen days for all of a run's, so a run that hangs behind one is still ended (dcn-2701020313183720)."
impact: fix
---

An unattended drive can wait for ever on a lane's preflight that has already finished. If the preflight leaves a process behind that still holds its output, such as a server a test started, drivePreflightCmd (drain_drive.go) keeps waiting for that process, because it sets no limit on the wait. The clean-up written for this case comes after the wait, so it never runs, and once the preflight itself has exited a stop from the board does nothing either; only a further signal ends the drive, after 5 seconds, and that skips removing the drive's preflight checkout. abcd's own preflight ends its own groups and cannot cause this, so it needs a managed repository whose checks leave such a process. This predates the commits reviewed.

Added 24 December 2026: A preflight that never ends (a hanging test) holds the drive too, past its end time and with its place at the load gate; only a stop works. Limit the run to six hours from the gate's opening (`preflightRaceGateWait` plus `preflightRunBound`), then hand the lane back at once, never as a pass. Do not cut at the end time (iss-2612231646126942). Test: a stand-in that never exits.

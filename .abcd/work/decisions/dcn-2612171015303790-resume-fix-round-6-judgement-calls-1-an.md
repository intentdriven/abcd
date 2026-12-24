---
id: dcn-2612171015303790
slug: resume-fix-round-6-judgement-calls-1-an
date: 2026-12-17
on_auto: true
---
2026-12-17 — Resume fix round 6 judgement calls. (1) An unscored copy a resume can score unattended (kept trial, a check abcd runs, the recorded clone) now holds a run unfinished (Progress.Scorable); a copy no resume can score does not, and the finished-run refusal names it without the by-hand copy command, which every lab an experiment minted refuses. The end screen names abcd experiment resume <run>. Reverse: drop Progress.Scorable from Finished. (2) The cannot-be-told refusal for a leader of its own group applies only where ages come from the boot clock (Linux, processTable.ageFromBootClock); on macOS a miss is another program's, and a group records kern.bootsessionuuid so a reboot ends it. Reverse: drop the ageFromBootClock condition in judgeGroup. (3) Finding C is fixed by Launcher.Start holding the run's launch lock while it hands copies off, not by a new marker, so a resume beside a start is refused with ErrLaunchHeld; a short gap between the start's release and its launch remains and is harmless, since a resume then finds only whole, not cut-short copies. Reverse: remove the lock in Launcher.Start. (4) Finding D is fixed by calling the began hook before the first write of a resume, so a stop or refusal after that point reports a resume that began.

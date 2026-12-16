---
id: dcn-2612162156302380
slug: while-an-experiment-run-is-going-abcd
date: 2026-12-16
on_auto: true
---
2026-12-16 — While an experiment run is going, abcd ignores the terminal's stop signal (SIGTSTP), so Ctrl-Z does nothing and Ctrl-C stays the way to stop. It is ignored from just before the run's quiet key mode starts until the run has ended and its last line is drawn, and the earlier disposition is put back on every way out; the questions before the run keep their Ctrl-Z. Grounds: pausing the groups instead would also need each try's limit and the spending cap credited for the time stopped, and the hidden tests and the local server are not tracked for a pause, so a stop would leave them running unwatched. Children started meanwhile inherit the ignored stop, which changes nothing for them: they lead groups of their own that the terminal's stop never reaches. Reversal: pause every group the run leads and credit the paused time to the limits and the cap, then drop the ignore.

---
id: dcn-2612162156302380
slug: while-an-experiment-run-is-going-abcd
date: 2026-12-16
on_auto: true
---
2026-12-16 — While an experiment run's tries go, abcd switches off the terminal's suspend character (VSUSP, and VDSUSP on macOS) for the run's quiet key mode, so Ctrl-Z reaches abcd as a key it drops, makes no signal and does nothing, and Ctrl-C stays the way to stop. The key session puts the terminal's settings back on every way out. No signal is ignored or caught, and only the run's own key mode asks for this: the questions before the run keep their Ctrl-Z, and every other caller of the quiet mode behaves as before. Grounds: stopping abcd would leave the harnesses, the hidden tests and the local server running with nothing reading costs or ending a try at its limit; pausing the groups instead would also need each try's limit and the spending cap credited for the time stopped, and the hidden tests and the server are not tracked for a pause; and an ignored signal is inherited by every check a try runs, so a project's own test of job control would fail or hang on good code. Catching and dropping the signal was refused too, since a git child in abcd's own process group would then be stopped and abcd would wait on it. Reversal: take the option off the run's key mode and pause every group the run leads, crediting the paused time to the limits and the cap. This replaces the first form of this decision, which ignored the signal for the run.

2026-12-16 (correction) — The sentence "No signal is ignored or caught" above is not true of the key session as a whole: the terminal's stop signal (SIGTSTP) is neither ignored nor caught, and only its key is switched off, but the key session still ignores SIGTTIN, and what the run starts inherits that. The decision itself stands.

---
schema_version: 1
id: "iss-2612232037319399"
slug: "an-agent-cannot-run-the-usual-line-that"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/script.go"
remedy: "Decide by where the file stands: the start script of a tool installed outside the repository stops a line only for a hazard spelled out in it. The decision sets the places and the limits. This needs a recorded decision: it amends decision 5 of adr-2610091150447054 and touches the ruling in iss-2609281134544802. Drop the advice to fix such a file. Test: the five real scripts as data, refused today, allowed after; the same text sourced from inside the repository stays refused; a hazard spelled out in an outside file stays refused."
deferred_after: v0.19.1
deferral_reason: "Can wait one release: the releases since at least v0.18.2 refuse the same lines, so this cut makes nothing worse, and a refusal stops a command and lets none through. The guard allows `conda run -n <env> <command>`, and nvm, sdkman and rvm where the agent's shell already holds them; for ESP-IDF this record names none. The repair makes the guard less strict about a file a line sources and amends decision 5 of adr-2610091150447054. It is made with a decision, every table of refused lines and a review of its own, as the first work after the cut."
---

An agent cannot run the usual line that starts nvm, conda, sdkman, rvm or ESP-IDF, for example `source ~/.nvm/nvm.sh && nvm use 20 && npm test`: the guard (`abcd guard hook`) refuses it before the project's own command. It reads the tool's whole start script (`readTarget`, `scriptSignals`), function bodies included, and judges its commands as if the agent had written them. Some it cannot read and some it misreads. The printed advice does not fit an installed tool. Seen with the tools' own files judged as text, none run, in v0.18.2 and on 23 December; by reading it is older (v0.13.4 to v0.14.1, sdkman v0.18.0). What the guard allows today (judged, not run): `conda run -n <env> <command>` or the environment's own python by its path; for nvm, node's own version folder in front on PATH; `nvm use`, `conda activate`, `sdk use` and `rvm use` where the agent's shell already holds them. This record names none for ESP-IDF. cargo, asdf and emsdk are not refused.

## Deferral 2026-12-23

Deferred past v0.19.1: Can wait one release: the releases since at least v0.18.2 refuse the same lines, so this cut makes nothing worse, and a refusal stops a command and lets none through. The guard allows `conda run -n <env> <command>`, and nvm, sdkman and rvm where the agent's shell already holds them; for ESP-IDF this record names none. The repair makes the guard less strict about a file a line sources and amends decision 5 of adr-2610091150447054. It is made with a decision, every table of refused lines and a review of its own, as the first work after the cut.

Added 24 December 2026, from a comparison of all the open records with each other: Decide this together with iss-2612232037339598: both amend decision 5 of adr-2610091150447054, and both change what `scriptSignals` carries out of a script. Build that one first, because this one can use its mark for a refusal that rests on a guess. For the row that stays refused inside the repository, use no tool's whole script. Use one short text with a hazard spelled out and one with a form that the guard refuses today because it cannot read it. `nvm.sh` v0.40.3 holds five deletes that the rule `rm-unguarded-variable-path` names. So the decision must say whether that rule counts as a hazard spelled out in a tool's own start script. If it counts, nvm stays refused and the test names four scripts, not five. iss-2612232149117754 leaves any change to that rule to the person, so put the question into the same decision.

## Note, 24 December 2026, thirteenth round

Two more cases from a plan reading of 24 December, not reproduced here. The everyday line `source ~/.nvm/nvm.sh && nvm use 20 && npm test > test.log`, and the same with `| tee ci.log`, is refused as `lab-matrix-store-write`. The start script on nvm's main branch is over the 256 KiB the guard reads (288 KB measured), so the guard warns that it has not read it; the released v0.40.3 is 150 KB and is read, which takes about 0.9 seconds.

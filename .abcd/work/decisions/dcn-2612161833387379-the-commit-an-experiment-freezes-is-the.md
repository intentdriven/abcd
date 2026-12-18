---
id: dcn-2612161833387379
slug: the-commit-an-experiment-freezes-is-the
date: 2026-12-16
door: two-way
risk: low
reverse: "Leave Answers.Commit empty in internal/surface/cli/experiment_screens.go and pass \"\" to Host.Work and matrix.ExperimentCheck: each then reads HEAD as it stands at that moment."
files: ["internal/surface/cli/experiment_screens.go"]
on_auto: true
---
2026-12-16 — The commit an experiment freezes is the one checked out when its command was typed. The work offered, the repository's own check and every try are read at that commit, whatever is checked out or committed while the questions are up, so the person starts what they were shown and no question need be asked twice. The work and the models are each read once, when their question is first reached, with the steps drawn and the step marked as being answered while they load.

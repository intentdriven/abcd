---
id: dcn-2612161833380649
slug: how-an-experiment-s-command-ends-a-run
date: 2026-12-16
door: two-way
risk: low
reverse: "Return an error of exit 1 where the run says Failed, in start of internal/surface/cli/experiment_screens.go, and say so on the command page and in the chapter."
files: ["internal/surface/cli/experiment_screens.go", "commands/experiment.md"]
on_auto: true
---
2026-12-16 — How an experiment's command ends. A run that came to its end exits 0 whether it says Finished or Failed, since Failed says that a try never ran or the run broke off, which the report explains, and a script that reads the status would otherwise take a try that did not pass for a fault of the command. A recorded run that could not be carried through says Failed and exits 1 with the reason. An interrupt exits 130, and so does a termination while the tries run, when each says how many tries are kept. A termination at a question ends the command by its own signal, as at any other of its lists. Anything that stops an experiment before its run is recorded exits 2 and says that nothing was started.

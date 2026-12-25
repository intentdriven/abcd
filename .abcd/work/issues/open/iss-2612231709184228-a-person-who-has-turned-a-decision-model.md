---
schema_version: 1
id: "iss-2612231709184228"
slug: "a-person-who-has-turned-a-decision-model"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_decide.go"
remedy: "In `decideDrainJudgement`, handle a `no` below a named floor as an adapter that did not answer: the host's request stands, with a receipt that names the number. Call 0.8 a guess until shadow pairs exist. A yes of either kind is taken at any number. Reword `adapterJudgement` and `adapterAskedClause`, which would say the model did not judge or answer. The setup's end screen says no comparison with the harness judge was made. Left open: a confident wrong `no` still opens a lane, and a number the model states about itself may be too high. Test, seen failing first: a `no` at 0.36 leaves the request standing, its receipt naming 0.36."
---

A person who has turned a decision model on for the drain can have `abcd drain` open a lane on an issue without asking them, on an answer the model was far from sure of. `decideDrainJudgement` takes a `no` at any probability and only writes the number into the reason; with three choices, `no` can win at 0.36. The question says to answer `trust-rule` when it cannot tell, but doubt that the model does not turn into that answer is lost. For a visible change that the remedy names, this judgement is the only step that asks whether a person should decide. How often a real model is unsure here was not measured; its live check is owed (iss-2609291925398978). The judge on the harness is not affected, and the lane's code and security reviews still run. Read in the code; no test was run.

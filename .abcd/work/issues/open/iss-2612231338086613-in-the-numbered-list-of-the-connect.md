---
schema_version: 1
id: "iss-2612231338086613"
slug: "in-the-numbered-list-of-the-connect"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ask/numbered.go"
remedy: "Give `ask.Terminal` a field of its own for the reason. Split `connectWizard.above` so that the reason's lines come from one function; `put` and the model list's `pickAbove` path pass them inside `Above`, as now, and in the new field. `numbered` prints that field once, before the question. Do not print all of `Above`. Test: with `ABCD_ACCESSIBLE=1`, answer the name step with `Bad Name` and then `good-name`: the reason is on stderr before the question is asked again. The model list asked again after a refused model says that the model isn't available. The arrow-key list still shows the reason once."
---

In the numbered list of the connect setup, an answer that the setup refuses, or a model that the service refuses, is asked again without the reason. A person gets the numbered list with `ABCD_ACCESSIBLE` or `ACCESSIBLE` set, with `TERM=dumb`, with `interview.list` set to numbered, or on a terminal that refuses raw mode. `connectWizard.above` puts the reason among the lines drawn above the question and clears it in the same call. Those lines reach the list as `ask.Terminal.Above`, and `numbered` in `ask/numbered.go` never reads that field. The arrow-key list shows the reason. The person can still pick a listed row, go back or type something else, and nothing wrong is written, but a typed value whose rule they cannot guess can be refused again and again with no hint. In v0.19.0 and v0.19.1. Read in the code; no test was run and no screen was seen. Related: iss-2610121224332411, a fault of the same kind in `ahoy install`.

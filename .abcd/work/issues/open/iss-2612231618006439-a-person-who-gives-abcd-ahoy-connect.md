---
schema_version: 1
id: "iss-2612231618006439"
slug: "a-person-who-gives-abcd-ahoy-connect"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_flow.go"
remedy: "After a refused key, set the models only when the list is empty. After a model that is not found, take out the refused one, keep the others behind the picked one and add no duplicate. Keep that a model picked from the list is not asked again. Test first: two `--model` values and a first key refused, and the block lists both in order; a 404 for the first model, and the block lists the pick and then the second, not the refused one."
---

A person who gives `abcd ahoy connect` several `--model` values loses all but one after one refused answer to the key question or a first model that is not found, and the setup still ends as ready. In `connect`, a refused key replaces the whole list with the one model that was tested, although the screen says the other answers are kept. A model that is not found clears the list and one replacement is picked. The setup does not change an existing provider block, so the lost models have to be added by hand. It happens only at a terminal, with two or more `--model` values and such a refusal. The key case was run once in a test: the block listed the first model alone. The other case was read in the code. A single `--model`, or a model picked from the list, is not affected. Since v0.19.0.

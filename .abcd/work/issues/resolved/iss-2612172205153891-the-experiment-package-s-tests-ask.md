---
schema_version: 1
id: "iss-2612172205153891"
slug: "the-experiment-package-s-tests-ask"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "heldclock-1217 preflight"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/experiment_test.go"
remedy: "Take every folder holding an opencode program off PATH in the experiment package's TestMain, so its tests run as they do where none is installed."
resolution: "The experiment package's TestMain drops every PATH folder holding an opencode program, so the tests no longer read the operator's own install."
impact: internal
---

The experiment package's tests ask whatever opencode is on PATH for its settings: since a cell's start checks the address its key would go to by running opencode debug config, an account with opencode installed fails three experiment tests (a plan changed after it was shown, an experiment at its answers' commit, a refused answer leaving no lab), which pass where none is installed, as in CI. It held every preflight on such a machine.

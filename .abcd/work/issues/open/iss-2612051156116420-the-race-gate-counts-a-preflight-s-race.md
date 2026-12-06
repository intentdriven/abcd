---
schema_version: 1
id: "iss-2612051156116420"
slug: "the-race-gate-counts-a-preflight-s-race"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "racegate-1205 landing security review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Count a preflight whose race waiter opened, by its marker or its make, as a live race unit until its race run shows or the preflight ends, instead of relying on the two-minute hold alone."
---

The race gate counts a preflight's race stage only once its go test -race process shows in the process table; if that takes longer than the two-minute hold after the gate opened (check-tests losing the per-repository lock and going back to the gate is one such delay), the next waiter counts one live run fewer and opens, admitting one race run over the limit. At load.race_runs 1 the window already admits a second run; racegate-1205's security review noted it at 2 as well.

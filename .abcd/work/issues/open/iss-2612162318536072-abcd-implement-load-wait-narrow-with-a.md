---
schema_version: 1
id: "iss-2612162318536072"
slug: "abcd-implement-load-wait-narrow-with-a"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/narrow.go"
remedy: "Say at once on stderr that the run counts as a whole run and which word of the command made it so; a test that a narrow request with an unknown test flag prints that line."
---

abcd implement load --wait --narrow with a go test flag the gate does not know (for example -update-experiment-pictures after the package) silently waits in the whole-run queue, behind every preflight, until its --timeout runs out: nothing says the run was counted as a whole run or which word made it so. A fault of behaviour only; no security claim. A neighbour of the -C case in iss-2612160446186779, which is one such flag.

---
schema_version: 1
id: "iss-2612301351406186"
slug: "fence-settings-three-things-to-settle"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "second round of reviews of the fence settings, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/offers.go"
remedy: "Print the load's diagnostics where the matrix reads the runner configuration without printing them, or narrow the sentence of the brief; and except a key written twice from the sentence on refusals."
---

Two small faults in how the settings of the fence are read and told.

1. The brief (05-internals/03-configuration.md, "The fence's settings are the person's alone") says one line tells of a block that was not read. A matrix run and an experiment print the load's diagnostics as they launch. The matrix's other reads of the runner configuration drop them, so they pass over the block in silence: the offers (internal/core/matrix/offers.go), the metric offers (metricoffers.go), the consent's check of a route (consent.go) and the launch's own reads (launch.go).
2. The same page and the comment in internal/core/runner/config_sandbox.go say no refusal repeats an unknown key of the block. A key written twice is refused by the duplicate check, which runs before the block is read and names the key.

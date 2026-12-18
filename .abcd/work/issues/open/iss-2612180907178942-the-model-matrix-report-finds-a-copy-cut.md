---
schema_version: 1
id: "iss-2612180907178942"
slug: "the-model-matrix-report-finds-a-copy-cut"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "review of the output-cap reason, 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/report.go"
remedy: "Carry the runner's finish reason on the trial record as its own field, set where the cell's failure becomes the trial, and let the report classify a copy by that field through runner.Sides instead of reading its reason text"
---

The model matrix report finds a copy cut short, or stopped at the harness's output cap, by matching the clause the writer appends to the copy's reason text; text a model chose that is written into the same reason, the refused path appended after the clause or a validator detail before it, can carry the whole clause and add a false limitation line to the report, though no score changes.

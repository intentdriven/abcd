---
schema_version: 1
id: "iss-2612240539314656"
slug: "make-precheck-gates-stops-at-the-first"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Run every gate of the target and then fail with the list of those that failed, as `make -k` does by hand today. A test gives two failing gates and reads both names."
---

`make precheck-gates` stops at the first gate that fails, so three faults cost three runs. The target lists its gates as prerequisites (`Makefile`), and make stops at the first one that fails, so the ones after it say nothing (seen on 24 December 2026). Any project whose checks are one make target has the same.

## Note, 24 December 2026, twelfth round

On 24 December an agent ran four record checks one after another after each commit of records; its own script that runs them side by side takes 24 seconds (measured; the time before was not). A run that goes through every gate could also start the record gates side by side.

## Note, 25 December 2026, twenty-fourth round

An expected record-lint failure kept `go build` and `go vet` from running at two commits, more than 3 minutes a pass (measured); the builder ran `make -k` and then both by hand. Asked for again: one line for each gate and its result at the end.

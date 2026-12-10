---
schema_version: 1
id: "iss-2612092211187886"
slug: "the-opened-run-s-l-key-stacks-the-same"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drive screen review 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_board.go"
remedy: "Print the hint once while it is the last line above the region (a repeat press redraws only), and answer the key inside the opened view as well, for example in its key line; a test presses l twice and asserts one line."
---

The opened run's l key stacks the same hint line once per press. BoardRunLog appends "this run's lines: grep <run> <log>" to the lines printed above the region on every press, with no check against the line last printed (internal/surface/cli/drain_drive_board.go:115-118; BoardLog likewise at :112-114), and the line lands above the region, away from the view the key was pressed in, so the first press looks like nothing happened and a second prints it again. Seen twice in a row on a drive on 2026-12-09 for run-2612091013019824.

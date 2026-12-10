---
schema_version: 1
id: "iss-2612092204430027"
slug: "statusline-doc-test-local-threshold-map"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Fable review of status-line lane ce61d0c (run-2612090641027245), 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/statusline/table_test.go"
remedy: "Derive the threshold names and ranges from thresholdBounds and the bundled table, and match each as a whole token in the bullet it belongs to."
---

TestTheConfigurationPageDocumentsTheTable ranges over a threshold map the test spells out itself, so a threshold added to thresholdBounds, Thresholds and table.json is never looked for on the page; its prefix checks also pass on the wrong bullet (context_pct 8 matches 80; 1 to 100 matches 1 to 1000; session, fast and presence occur more than once).

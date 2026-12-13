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
resolution: "The page test derives threshold names, values and ranges from thresholdBounds and the bundled table and matches each as a whole line."
impact: internal
resolved_by:
  commit: "484287a4a7a883c2431f2ac8bbfc635fd5667b4b"
---

TestTheConfigurationPageDocumentsTheTable ranges over a threshold map the test spells out itself, so a threshold added to thresholdBounds, Thresholds and table.json is never looked for on the page; its prefix checks also pass on the wrong bullet (context_pct 8 matches 80; 1 to 100 matches 1 to 1000; session, fast and presence occur more than once).

## Grounds

- pursued: a threshold added to the table is looked for on the page and a prefix-only match no longer passes; a detector test with near-miss lines would show it wrong

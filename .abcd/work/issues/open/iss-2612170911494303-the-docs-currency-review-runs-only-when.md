---
schema_version: 1
id: "iss-2612170911494303"
slug: "the-docs-currency-review-runs-only-when"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "2026-12-17 v0.19.1 cut timing comparison with the person"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows"
remedy: "Run the docs-currency review on the nightly schedule against the default branch and file what it finds as issues, so a cut's own docs review finds only the drift of the last day."
---

The docs-currency review runs only when a release is cut, so the user-facing docs that drifted since the last cut are found and fixed on the cut branch (14 fixes for v0.19.1), on the cut's critical path.

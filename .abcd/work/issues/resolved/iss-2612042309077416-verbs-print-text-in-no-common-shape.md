---
schema_version: 1
id: "iss-2612042309077416"
slug: "verbs-print-text-in-no-common-shape"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/summary/summary.go"
remedy: "draw every verb's text through one summary renderer: a title block, short warnings, one count per line with its context beneath, commands whole, at most 52 columns"
resolution: "the shared summary renderer (internal/surface/cli/summary) and its adoption by drain, capture, decide, intent, spec, record, the facilitator board, ahoy, sweep, status, peers, launch, lint, disembark and the bare group verbs"
impact: additive
---

abcd's verbs printed their text in a dozen shapes: long unstructured listings, counts beside counts, commands cut short at the window and no common title, so a person could not read at a glance what a verb found or what to run next

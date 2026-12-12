---
schema_version: 1
id: "iss-2612092204411890"
slug: "statusline-section-omits-single-view"
severity: "minor"
category: "inconsistency"
source: "impl-review"
found_during: "Fable review of status-line lane ce61d0c (run-2612090641027245), 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/03-configuration.md"
remedy: "Add to the What the row reads today bullet that only the facilitator-human view is drawn until step 2, and narrow the word slots to label and the model's fast word."
---

The brief's status-line table section says what the row reads today but not that the row draws only one view (compose.go sets ViewFacilitatorHuman), so every pt and tf_auto field it documents is inert until step 2 lands, and a tf_human-only false hides an element in every state; it also says the word slots are read where only label and the model's fast word are.

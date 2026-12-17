---
schema_version: 1
id: "iss-2612170030385817"
slug: "the-kept-decision-readiness-row-matches"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "keepanswer-1217 Fable review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent"
remedy: "Read the marker after the id's code span or link and across a soft line wrap within the same paragraph, with tests for each form."
---

The kept-decision readiness row matches the (kept) marker byte for byte on the citing line, so a citation written as a code span or a link followed by (kept), or with (kept) wrapped to the next line, still reads as in force. It fails closed (a build is held, never let through); the implementation review found a handful of such citations in the existing plans.

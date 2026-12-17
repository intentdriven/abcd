---
schema_version: 1
id: "iss-2612170545116524"
slug: "the-auto-plan-start-never-ran-the"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent/autoplan.go"
remedy: "Add the kept_decisions row to AutoPlanChecks so the auto-plan start refuses such a draft as the ordinary start does."
resolution: "AutoPlanChecks now ends with the build's kept_decisions row, read on the draft alone, and a test refuses a draft citing a kept decision and passes it once the mention is marked kept."
impact: fix
---

The auto-plan start never ran the kept-decisions row, so abcd build --auto-plan would plan a draft whose criteria still cite a decision the person kept.

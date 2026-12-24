---
schema_version: 1
id: "iss-2612181210273707"
slug: "testanearlierrunstextisdrawnmaskedonthed"
severity: "minor"
category: "observation"
source: "agent-finding"
found_during: "ci.yml history 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_details_test.go"
remedy: "wait for Results, a branch only the details screen draws, as the sibling details tests do"
resolution: "e8d9f6f239 makes the test wait for Results; the failing run's head predates it"
impact: internal
---

TestAnEarlierRunsTextIsDrawnMaskedOnTheDetailsScreen failed once, in the pull-request run of expresume6-1217 on 18 Dec: it waited for Builders, which the step tree also draws while the details are read, so it read the screen before the details screen was up and found no builder's name.

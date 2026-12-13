---
schema_version: 1
id: "iss-2612130557450045"
slug: "testabuildafterthesplitneverresumesthebu"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "merge queue of PR #2101"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_bundle_split_test.go"
remedy: "Read the test for an ordering or clock assumption and make it deterministic."
refines: [iss-2610161639025702]
---

TestABuildAfterTheSplitNeverResumesTheBundle failed once on the CI loop race job of PR #2101's queue entry, saying the bundle was superseded by the runs that carry its issues, and passed five times under -race locally on the same merge tree, so it likely depends on timing.

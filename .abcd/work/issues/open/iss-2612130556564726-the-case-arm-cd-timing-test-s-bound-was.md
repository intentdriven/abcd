---
schema_version: 1
id: "iss-2612130556564726"
slug: "the-case-arm-cd-timing-test-s-bound-was"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrix_walk_test.go"
remedy: "Read the ratio from the first CI race run with -v, log it in the test's output, and set the bound from both platforms' figures."
---

The case-arm cd timing test's bound (TestARelativeCdRepeatedOutsideALoopCostsWhatTheLineDoes) was measured on macOS (a ratio of about 4.3 under -race against a bound of 6) and never on Linux under the race detector, where CI runs it. Noted by the round-39 ruthless review of 39b3338; the ruling that landed round 39 without another round folds it into the first follow-up after this release.

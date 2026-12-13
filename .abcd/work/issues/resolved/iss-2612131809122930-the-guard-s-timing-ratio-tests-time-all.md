---
schema_version: 1
id: "iss-2612131809122930"
slug: "the-guard-s-timing-ratio-tests-time-all"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "preflight failure investigation, branch guardtime-1213"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrix_walk_test.go"
remedy: "Time the compared lines in turn, one run each per round, keeping each line's fastest and stopping once the bound holds, so a burst has to hit the same line in every round; cut the nested test's allowance to 10ms so a quadratic walk still fails"
resolution: "the timing-ratio tests time the compared lines in alternating rounds, each at its fastest, and the nested test allows 10ms over nine times, so load no longer skews them and a quadratic walk still fails"
impact: internal
resolved_by:
  commit: "8849cfea4ddeb087e64d1dd62094a1e76491f577"
---

The guard's timing-ratio tests time all runs of one line and then all runs of the other, so a burst of machine load that lasts through one line's runs skews the ratio. TestReadingANestedValueCostsWhatItsLengthDoes stopped a preflight at load about 70 with 335ms against 21ms for a line four times as deep, while the walk is linear: measured at load about 21 with the depths in turn, nested ${x:-…} takes 10.9ms at depth 2500 and 45.1ms at 10000, each doubling about 2x, and the work count grows exactly linearly. TestManyCdsOverOneWideValueReadItOnce is worse: it fails on the first slow run of its pwd line. The nested test's 50ms allowance also lets a quadratic walk pass on any machine where the shallow line takes under about 7ms.

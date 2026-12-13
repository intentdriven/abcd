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
remedy: "Time the compared lines in turn, one run each per round, keeping each line's fastest and letting a passing bound end the rounds only after three, so a burst has to hit the same line in every round to fail a healthy walk and a pass rests on three runs of each line; cut the nested test's allowance to 10ms"
resolution: "the timing-ratio tests check each compared line once untimed, then time them in alternating rounds, keep each line's fastest and let a pass end the rounds only after three; the nested test allows 10ms over nine times, so a burst of load has to hit the bounded line in every round to fail a linear walk, and a quadratic walk passes only where load slows every one of the shallow line's first three runs by 16/9 or more, or that line takes under 1.5ms"
impact: internal
resolved_by:
  commit: "8849cfea4ddeb087e64d1dd62094a1e76491f577"
---

The guard's timing-ratio tests time all runs of one line and then all runs of the other, so a burst of machine load that lasts through one line's runs skews the ratio. TestReadingANestedValueCostsWhatItsLengthDoes stopped a preflight at load about 70 with 335ms against 21ms for a line four times as deep, while the walk is linear: measured at load about 21 with the depths in turn, nested ${x:-…} takes 10.9ms at depth 2500 and 45.1ms at 10000, each doubling about 2x, and the work count grows exactly linearly. TestManyCdsOverOneWideValueReadItOnce is worse: it fails on the first slow run of its pwd line. The nested test's 50ms allowance also lets a quadratic walk pass on any machine where the shallow line takes under about 7ms.

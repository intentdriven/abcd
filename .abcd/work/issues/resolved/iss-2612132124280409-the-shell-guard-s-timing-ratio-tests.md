---
schema_version: 1
id: "iss-2612132124280409"
slug: "the-shell-guard-s-timing-ratio-tests"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/work.go"
remedy: "Let a count of work (workTally) decide each timing-ratio test, adding a tally wherever the reading in question has none. For the nested-value test, hold growth near 4.5 for a depth four times greater and show it fails the per-substitution rescan mutant in the guardtime-1213 evidence. For the two cd tests, bound the ratio of counts between the two lines each already compares, and show each fails when its reading is done once per cd. Keep the clock only for uncounted cost, with room for a slow runner, under sixteen times for the nested-value test, at figures the builder measures."
resolution: "the count of work decides all three timing tests, on the pair of lines each already compared: at most 4.5 times for a nesting four times as deep (measured 4.00), and at most twice between the two lines of each cd test (measured 1.01 and 1.21). The readings that had no count took one. Planted faults were caught by the count: 15.75 and 15.96 times for the nested values, 12.6 for the values read once per cd, 175 for the word splitting read once per cd. The clock stays for uncounted cost only: fourteen times plus 10ms, eight times plus 1s, and eight times plus 500ms. No verdict changes."
impact: internal
resolved_by:
  commit: "97fd5cb7316b23f41d0c86277bfbaf04d9cf410d"
---

The shell guard's timing-ratio tests (internal/core/guard/labmatrix_walk_test.go, reworked for iss-2612131809122930) compare two depths four apart against a 9x bound, so they catch a squared cost in the nested ${…}, $(…) and backtick walks only once it is at least about five-sevenths of the linear cost at depth 2500: on 13 Dec a mutant that rescanned the line once per $(…) raised the shallow cost from about 100 to 150 ms and passed. The guard already counts its own work (workTally in internal/core/guard/work.go), and in the depth probe that count grew exactly linearly for all five shapes, so a count-based assertion would catch a much smaller squared term and cannot be flaked by machine load.

## Evidence 2026-12-26

The timing comparison has now failed a healthy walk in CI, despite the alternating rounds brought in under iss-2612131809122930. A scheduled ci.yml run of commit 3d2a9f45b0 (51925082571, macOS shard 2) failed TestReadingANestedValueCostsWhatItsLengthDoes: in the shape nested ${x:-…}, 60,007 bytes took 2.762927584s where 15,007 bytes took 284.629333ms, 9.7 times as long after all seven rounds, with the limit at nine times and 10ms over. The log extract puts the remaining shapes between 3.4 and 4.9. A release cut runs this suite as its macOS gate, so a slow runner alone can hold a release back while the guard is sound.

The three tests do not measure the same thing, and the figures above come from only one, the nested-value test, which compares two depths. TestManyCdsOverOneWideValueReadItOnce times a line that opens with `pwd;` against the same line without it, at two sizes, allowing three times as long and 300ms. TestManyUnquotedNameCdsReadTheLineOnce times 9,000 cds with unquoted names against 7,000 quoted ones, allowing three times as long. Both ask whether a reading happens once for the walk or once per cd.

The technical facilitator settled the remedy on auto: in each test the count of work decides, taken on the pair that test already compares. Timing stays next to it for one purpose, to catch a cost the count misses, under limits with room for a slow runner. The builder picks the figures and gives the measurements behind them. Dropping the timing was rejected, since an uncounted cost would then pass; so was merely loosening it, which would let more slip through.

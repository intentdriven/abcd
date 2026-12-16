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
remedy: "Add a work-count assertion beside each timing-ratio test: walk the same shapes at two or more depths with workTally and require the count to grow linearly (for example deep count at most 4.5 times the shallow one for a fourfold depth), keeping the timing test for regressions outside what the count measures; watch each new assertion fail against the once-per-$(…) rescan mutant kept in the guardtime-1213 evidence."
---

The shell guard's timing-ratio tests (internal/core/guard/labmatrix_walk_test.go, reworked for iss-2612131809122930) compare two depths four apart against a 9x bound, so they catch a squared cost in the nested ${…}, $(…) and backtick walks only once it is at least about five-sevenths of the linear cost at depth 2500: on 13 Dec a mutant that rescanned the line once per $(…) raised the shallow cost from about 100 to 150 ms and passed. The guard already counts its own work (workTally in internal/core/guard/work.go), and in the depth probe that count grew exactly linearly for all five shapes, so a count-based assertion would catch a much smaller squared term and cannot be flaked by machine load.

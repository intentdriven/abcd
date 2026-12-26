---
schema_version: 1
id: "iss-2612051704269501"
slug: "a-whole-package-gated-run-of-internal"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "coordinating tonight's cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_narrow.go"
remedy: "Have the narrow gate refuse, or shard on its own, a whole-package run of a package whose recorded duration on two cores exceeds the -timeout given, naming the sharded form (ABCD_TEST_SHARDS) that preflight already uses, so a builder never spends 40 minutes on a run that cannot finish."
---

A whole-package gated run of internal/core/implement/loop under the narrow gate cannot finish within a 40-minute test timeout: the narrow mode holds each run to two cores and the package has over 2200 tests (2492 test functions counted on 23 December), so even a third of it times out with no failing test (reported). On 5 December several builders burned repeated 40-minute runs this way before falling back to filtered runs (reported); the lane definition of done still tells lanes to run changed packages whole.

## Figures 2026-12-23, fifth round

On the evening of 23 December the loop package needed over 70 minutes as one process on a loaded machine, while with three shards its last 452 tests took 15 minutes (both reported); a run started by hand does not get the shards unless the person knows the variable for them.

## Note, 25 December 2026

The command line package is now in the same state. On 25 December 2026 a narrow run of `internal/surface/cli` waited about 15 minutes at the gate and was then cut off by its 25-minute test limit with no result, and the builder split it by hand into five runs by test name. Another session's plain run of the package took 42 minutes after about 30 minutes at the gate, to find one failing test (both reported). Asked for: when someone runs a single long package on its own, divide it into the same shards a full run would use (`ABCD_TEST_SHARDS`).

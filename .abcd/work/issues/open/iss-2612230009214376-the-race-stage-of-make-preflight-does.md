---
schema_version: 1
id: "iss-2612230009214376"
slug: "the-race-stage-of-make-preflight-does"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/testreuse/run.go"
remedy: "In internal/testreuse/run.go, run both parts under one shared limit on parallel jobs, longest first, starting the second part once the shared compile is done. If a fixed split of five is used instead, give two to the reused part and three to the other; three and two slows a stage that reuses nearly everything. Release the check directory's lock when the last reused job ends, take outputMu for the streamed output, and rewrite TestTheLockIsReleasedBeforeTheRerunLines to match. Before landing, time one race stage of the same commit with and without the change, and watch that the loop package keeps inside its limit."
---

The race stage of make preflight does two pieces of work one after the other that could run side by side. It first runs the packages whose earlier results may be reused, and only when all of those are done does it start the tests that must run every time, although these touch nothing the first part holds. Each part ends with one long package running alone. By the preflight logs of one machine, the stage took 56 minutes on 7 December 2026 and 85 on 20 December (the middle value of each day's full runs that passed). About half of that growth is in the second part, where the cli package's tests that must run every time went from 9 to 24 minutes (iss-2612230009226782). The saving is an estimate, not a measurement: two reviewers each worked it out from the package times in the logs and got 12 to 25 minutes for a stage that has to rerun the loop package, and less, or nothing, for one that reuses nearly everything. No run has been timed with the change. The savings here and in iss-2612230009226782 overlap, so they do not add up. iss-2611202032159749 is about the same stage.

Added 23 December 2026: `core/interview` runs alone before the second part (median 64 s). Put its path and test names into the one `go test` line, keeping the five places shared. In the first part the loop package, named seventh, waits for every package without always-run tests and starts at least 2.5 minutes late (calculated): name it first and start the split packages before the rest. Fix iss-2612230851503234 before the parts run side by side. Keep the early release of the lock, because another preflight's unit stage waits for it. Memory under the race detector was never measured; measure it first.

Added 24 December 2026: the comment in `ci.yml` says that the race line names the slowest packages first. It no longer does. In a full local run of 24 December, among the tests that always run, `internal/core/experiment` (459 s) and `internal/core/landing` (308 s) started 28th and 38th of 81. By that log's times, longest first would save about 40 seconds at three to five places and nothing at eight (calculated). When this record's change orders the packages, take the order from measured times and correct the comment. The weights in `cmd/ci-shard` lack `internal/core/experiment`.

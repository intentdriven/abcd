---
schema_version: 1
id: "iss-2611202032159749"
slug: "the-preflight-s-race-stage-takes-about"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "autonomous run of 20 Nov 2026, measuring step 3 of spc-2611012047503720"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/research/notes/2026-11-20-preflight-reuse-over-ten-landings.md"
remedy: "Time internal/core/implement/loop's cacheable tests the way the preflight runs them: through the load gate, with ABCD_TEST_SHARDS=3, -race -p 1 -count=1 -timeout 1h20m -v and no -skip, so the three shards stay and each shard's --- PASS lines carry every test's time (the 42 tests the classifier reruns, about 250s in all, appear under their own names and are left out of the count, since nothing prints the preflight's skip list); name the few tests that hold most of a shard's time, shorten them or move them out of the race stage, then time the race stage again on a landing that changes what loop's test binary reads."
---

The preflight's race stage takes about 39 minutes on a landing that changes anything loop's test binary reads, its own files or any of the 98 other internal packages its test binary builds in (`go list -deps -test`) (#1706 changed only `internal/core/site`), and about 30 minutes of that is loop's cacheable tests under `-race`. check-tests runs loop twice in the race stage: a cacheable run in the check directory that skips the package's always-rerun tests (`internal/testreuse/run.go:504`), and an always-rerun run with `-count=1` in the worktree (`internal/testreuse/run.go:537`). The per-package times the preflight logs print, and what git shows changed in loop's test binary since the previous log that ran tests:

| PR | Cacheable run | Always-rerun run | Race stage time | Changed since the previous test-running log |
|---|---|---|---|---|
| #1662 | 1802.820s | 252.322s | not printed | eight of loop's non-test files (against #1657's d37c28ce) |
| #1672 | 1735.326s | 251.534s | 38m41s | one of loop's test files, `handback_doc_test.go` |
| #1705 | 1962.647s | 255.908s | 43m16s | one of loop's test files, `itd50_verdicts_doc_test.go` |
| #1706 | 1813.441s | 251.280s | 40m46s | none of loop's files; seven non-test files of `internal/core/site`, which loop imports |
| #1707 | (cached) | 253.027s | 11m20s | nothing loop's test binary is built from |
| #1709 | 1794.410s | 245.846s | 39m35s | four of loop's non-test files: `narrow.go`, `reservation.go`, `schedule.go`, `widen.go` |
| #1710 | 1715.099s | 252.865s | 39m04s | loop's `queue.go` against #1707's head; against #1709's, those four files as well, since the two heads are on sibling branches |

Each comparison is `git diff --stat` between the two heads over `internal/core/implement/loop`. #1657 is the oldest log in the set and has no earlier one to compare with, and the records-only landings #1659 and #1702 ran no tests, so they filled no cache. For #1706, `go list -deps ./internal/core/implement/loop` at d0596e67 lists `internal/core/site` (imported through `capture` and `reading`), so a change to `site`'s non-test files changes loop's test binary. Between #1706's d0596e67 and #1707's 402f6e00 only `_test.go` files of `ahoy`, `interview`, `lint` and `surface/cli` changed, none of which enters loop's test binary, so #1707 replayed the run #1706 had just cached.

So the misses are Go's test cache doing its job, not a defect in the cache key: every miss follows a change to loop's own files or to a package it imports. The cost is structural. Loop's cacheable run takes 1715s to 1962s under `-race`, and in six of the seven landings above loop's test binary changed, five of them through loop's own files. The always-rerun run took about 250s in all seven, the cached one included, so it does not hold the difference.

A related finding: check-tests' reason line for `implement/loop` gives the same always-rerun reason whether or not the cacheable part reran ("42 always-rerun tests, as TestACommandPathIsOneAShellTakes undeclared" in both #1707 and #1709), so the line hides a full rerun of the package.

A second cost sits outside the package's printed seconds: go's cache step. On 2026-12-23 one cacheable `-race` run of loop (2911s, on a loaded machine) left a 4.74 GB test log of 83,657,711 lines, and after its tests had ended the go command was seen to spend about 10 minutes more of one core saving it, the race gate still held. cmd/go calls `EvalSymlinks` for every `stat` and `open` line that names a path outside the module (go1.27.5 `computeTestInputsID`), when it saves a result and, by the same code, when it checks a cached one. The change that resolves iss-2611070737220024 is estimated to take about half of those lines away; the 30 minutes this record is about are the tests themselves, which it does not shorten materially.

## Added 2026-12-23

The stage has grown since this was written, and not only in the loop package. By the preflight logs of 20 December 2026, on the same machine, it took about 85 minutes when the loop package had to be rerun and 36 when nearly everything was reused. In the table above those were about 40 and 11. The loop package's rerun now takes 43 to 54 minutes instead of 29 to 33.

The larger change is one this record does not cover. The cli package's tests that must run every time take 23 to 25 minutes in one process, and the stage ends by waiting for them. So it is no longer true of the stage as a whole that such tests do not hold the difference; loop's own take about 7 minutes. iss-2612230009226782 records that part, and iss-2612230009214376 the order in which the stage runs its two parts. What this record asks for, shorter tests in the loop package, still stands. Found by the review of the commits of 7 to 20 December 2026.

Added 23 December 2026: middle values of the passing full runs on 7, 20 and 23 December: whole run 62, 93 and 109 minutes, race stage 56, 85 and 100, load at the start 3.5, 4.7 and 18.5, so the first two compare best. By 20 December other packages had grown too: `core/runner` from about 400 to 1,060 s of package time, `core/guard` from 320 (12 December) to 690, `core/experiment`, which is new, to 430, and `core/matrix` from 280 to 480.

## Figures 2026-12-25, nineteenth round

On the night of 24 to 25 December two full runs of one account each did about 1 h 09 min of work and waited 2 h 38 min and 3 h 29 min, of which 2 h 12 min and 2 h 54 min at the race gate; a third had waited 4 h 30 min there and not started (reported). A run of the other account had waited 4 h 19 min before its race tests, by its log.

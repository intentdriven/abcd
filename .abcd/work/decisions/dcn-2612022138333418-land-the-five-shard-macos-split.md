---
id: dcn-2612022138333418
slug: land-the-five-shard-macos-split
date: 2026-12-02
---
2026-12-02 — Land the five-shard macOS split (macshard-1202 at 8563857) before the 3 Dec cut with two Low wording and log-visibility points found in its review deferred to a follow-up right after the cut: (1) release-gate README:94-96 and macos-suite.yml:80-82 say a shard waits about one shard ahead, but the concurrency group queues up to 100 in order; (2) the test count internal/testshard reports for each part goes to test output that go test drops for a passing package without -v, so a green shard log does not show how many tests each part ran. Grounds: both are prose or log visibility, not a gate weakness (macos-gate needs all five shards; a part it cannot narrow runs the whole package; the loop package has about 2100 tests, so no part is empty); amending now resets the 1h07m preflight and the hosted run and misses the 23:30 bound in dcn-2612021747382379, leaving tonight's cut on the four-shard layout that timed out today. Reverse: amend macshard-1202 with both fixes, re-run preflight and the dispatched run, and land it next week

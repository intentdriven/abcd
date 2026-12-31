---
schema_version: 1
id: "iss-2612311754316878"
slug: "check-tests-counts-an-unfinished-split"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/testreuse/report.go"
remedy: "Count a split package as unfinished until its always-rerun line has reported, and say so in the summary; a test feeds the tally a cached line with no second one."
---

The test-reuse summary can report no test run for a package whose tests were started and never finished. A split package runs in two lines: the reused part and then its always-rerun tests. Where the second line never prints a result, the tally holds only the cached first line and counts the package among those with no test run (internal/testreuse/report.go:76-81, printed at internal/testreuse/run.go:691).

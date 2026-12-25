---
schema_version: 1
id: "iss-2612231207312757"
slug: "after-a-review-round-changes-code"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/testreuse/report.go"
remedy: "Record the tree each gated run judged with its packages and result, and list for a head which results still hold and which are stale, judged by what each package's tests read."
---

After a review round changes code, nothing says which finished or queued test results still hold for the new head. Builders work it out by hand, a few minutes a round (estimate). The reuse tool does not answer it: cmd/check-tests records the commit and tree of each preflight test stage and Go's cache replays unchanged packages, but only when the run is made, and nothing lists beforehand what a new head leaves standing. A narrow run through the load gate records no result for a tree, and the reuse tool is abcd's own developer tooling, not part of a release. itd-2611011325421304 reuses results when a check runs and reports the counts. Any project with a review step between test runs has the same.

## Figures 2026-12-23, fifth round

The same evening, after runs were cut off or stopped, which packages had already passed whole was read from several logs by a script, and one run was made over the rest.

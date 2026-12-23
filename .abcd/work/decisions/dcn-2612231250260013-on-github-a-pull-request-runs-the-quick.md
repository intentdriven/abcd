---
id: dcn-2612231250260013
slug: on-github-a-pull-request-runs-the-quick
date: 2026-12-23
door: two-way
risk: low
reverse: "Revert the change of .github/workflows/ci.yml made with this record, together with the lint tests in internal/core/lint that hold its conditions, so the test steps and the loop job run on a pull request again."
files: [".github/workflows/ci.yml"]
on_auto: true
---
2026-12-23 — On GitHub a pull request runs the quick checks only: in .github/workflows/ci.yml the unit and race test steps of ubuntu-suite and the whole of ubuntu-loop-race stand down on a pull request, whatever the change touches, and the merge queue goes on running everything on the result that lands. The person decided it on 2026-12-23. Grounds: a pull request's run took a median of 59 minutes and the queue's 68, both full; the queue tests the result that lands, and the ruleset requires it on the default branch with no bypass actor; a code change pushed from the project's own machines has passed a full run there first, which the pre-push receipt holds. Cost: a failure only GitHub finds shows later and drops the entry from the queue; a change from outside the project, a dependency bump, or a records-only change whose preflight skipped the unit and race stages meets its first full run in the queue; and the review fact sheets, which charge a failed pull-request run to a review round, list a queue failure against no round. It refines adr-2611241456284353, which goes on requiring the merged result to be run in full. It does not keep, for this repository's pull requests, that record's note that a whole earlier run stays the answer for a change from outside the project, nor the matching bound of the principle that each check runs once where it is cheapest to trust.

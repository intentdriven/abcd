---
schema_version: 1
id: "iss-2612230850581213"
slug: "the-lab-matrix-report-can-show-a-smaller"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/launch.go"
remedy: "In Dispatcher.runOn, for a cell, put the harness's reported cost and usage on every failure that is the model's own: from the answer when validation refuses it, and from the transcript, as keepUsed reads it, otherwise (parseClaude returns an empty answer on an error result). In launchedTrial, set t.Cost and t.Usage from the failure for StatusFailed too. In costs(), count attempted metered copies with no cost, mark the row a lower bound and mark or omit the per-pass figure. Do not record settle()'s charge as the cost. Test: a killed copy that reported a cost, and one that ended with no valid receipt, both appear in the total; one with no cost marks the row."
---

The lab matrix report can show a smaller spend, and a smaller cost per passing build, than was paid. A model whose copies run long or fail then looks cheaper than it is. In launchedTrial (internal/core/matrix/launch.go), a launch with no answer puts what failureCost reports into the spending cap, but sets the trial's cost only for a copy recorded as not run. A killed copy that failed carries its spend on the failure, and the trial drops it. A copy that ends on its own and fails, most often with no valid receipt, carries none at all: runOn in internal/core/runner/dispatch.go replaces the answer with a failure, and keepUsed fills nothing for the model's own failure. costs() in report.go adds only the trials that carry a cost and says nothing about the others. A metered copy ended at its time limit is an ordinary failure, so this is not rare. It was found by reading the code. A claude copy killed before its result event reports tokens and no cost. The spending cap and spending records still count the money. Related: iss-2611021751406429 fixed killed launches in the drive and drain tallies, not in matrix trials; dcn-2612161632265257.

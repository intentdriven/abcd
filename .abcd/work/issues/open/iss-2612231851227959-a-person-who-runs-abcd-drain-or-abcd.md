---
schema_version: 1
id: "iss-2612231851227959"
slug: "a-person-who-runs-abcd-drain-or-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_move_summary.go"
remedy: "Give the sweep's answer its own field in `DrainResult` and `StepResult`. Draw one line in both plain summaries, outside the two-fact cap, when anything was removed or saved, or the sweep refused or cut off, else none. `Auto.Summary` has the counts, but its closing words must change, since `abcd sweep` cannot list what is gone. Name every deletion in `--json`, keep the last answer in the local tier beside the drain's state, and let the line say where. Removal is unchanged. Test, failing first: a sweeper answering six deletions, on an ended drain and a landing step; plain text shows the count, `--json` all six names."
---

A person who runs `abcd drain` or `abcd implement step` at a terminal is not told what abcd's own sweep removed or deleted, or that it was refused or cut off. A drain move that ends the drain or finishes a lane, and a step that lands one, add the sweep's report to the result's `next`, which `drainMoveSummary` and `stepSummary` never read. `--full` is a new move with at most a new sweep, so the first report is gone. The report shows five rows: from the sixth deletion on, abcd prints the name nowhere, `--json` included. Seen on an invented repository of 60,000 files: an empty drain waited about two minutes and answered in three lines, none about the sweep. The rest was read in the code; no test was run. The wait is iss-2612230106446889 and iss-2612161110146771.

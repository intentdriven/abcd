---
schema_version: 1
id: "iss-2612240537587591"
slug: "the-report-of-an-abcd-experiment-run-can"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/report.go"
remedy: "Where a trial is marked as made again, say among the limitations how many tries of that row were cut short and made again, and that what those had spent is not in the row but counts against the cap. Do not set `lower_bound` for it: that would mark the cost per pass too, which is right. Test, failing first: a resumed run whose cut-short try had spent names it in the limitations."
---

The report of an `abcd experiment` run can show less money than a builder cost, without saying so. When a try was cut short and a resume made it again, `costs` (`internal/core/matrix/report.go`) adds only the new try's cost. What the cut-short one had spent is in no builder's row and not among the limitations. For a try that did not run, the report does count what was spent, in the total and not in the cost per pass. The spending cap counts the cut-short try, and the resume's plan shows what is left of the cap. Pass counts and the cost per pass are not touched. Read in the code; not run.

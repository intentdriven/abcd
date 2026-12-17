---
id: dcn-2612161921264272
slug: how-an-experiment-s-findings-are-counted
date: 2026-12-16
door: two-way
risk: low
reverse: "Change ReadFindings in internal/core/matrix/findings.go; nothing it answers is written to a record."
files: ["internal/core/matrix/findings.go"]
on_auto: true
---
2026-12-16 — How an experiment's findings are counted (spc-2612160118357936 step 15). Passed and tried, and whether any pair of builders is ranked, are the lab report's own, added up over the run's code tasks. The median is of the time the models took, as the report reckons it, over the tries that count; a try that did not run, was set aside or was never started has no part in it. No defect found is counted only among the tries a reviewer read, and a try nobody read is listed with why. The reasons that are on no record (a reading the cap held, a try the launch left waiting) come from the launch's own answer. Reasons are given as they are held, for whoever draws them to mask. Grounds: one reckoning, so the end screen and the report cannot disagree; an unread try counted as clean would claim a review that never happened; and masking belongs to the reader, as the report's does.

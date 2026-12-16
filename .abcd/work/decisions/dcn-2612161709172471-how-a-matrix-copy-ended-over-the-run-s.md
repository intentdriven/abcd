---
id: dcn-2612161709172471
slug: how-a-matrix-copy-ended-over-the-run-s
date: 2026-12-16
door: two-way
risk: low
reverse: "Take atWork out of internal/core/runner/spend.go and its two callers, and only a copy with words, a tool call or a reported spend reads as begun."
files: ["internal/core/runner/spend.go", "internal/core/runner/notrun.go"]
on_auto: true
---
2026-12-16 — How a matrix copy ended over the run's own spending cap reads where the report ranks cells. It did not run, so it is in no rate, and its cell is drawn unranked on that task until the copy is made again, as for any copy something apart from its model ended once the model had begun. Its model had begun where its harness's output shows it at work, a step opencode had started or claude thinking or speaking included, since such a copy is cut off in the middle of a step neither harness has yet reported a spend of. One ended before its harness showed anything is named as not run and leaves the ranking alone, as a copy that was never started does. A copy ended at the time limit chosen is its model's failure: it is in the rates and its cell stays ranked. Other failures are not read by a started step, since a step also starts where its provider then fails it.

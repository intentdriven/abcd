---
id: dcn-2612161916304346
slug: an-experiment-runs-without-reviews-only
date: 2026-12-16
door: two-way
risk: low
reverse: "Drop the noReviewer call from prepare in internal/core/experiment/experiment.go and leave the rule to the Reviewer step."
files: ["internal/core/experiment/offers.go", "internal/core/experiment/answers.go"]
on_auto: true
---
2026-12-16 — An experiment runs without reviews only when its answers say so and no model on the machine can review; preparing one that leaves the reviews out where a model can is refused, naming the model (spc-2612160118357936 step 14). Grounds: dcn-2612160115345506 has a reviewer that can run never skipped, and a rule kept by the screen alone would be lost to a second caller; an empty reviewer by itself stays refused, so a forgotten answer is never read as no reviews.

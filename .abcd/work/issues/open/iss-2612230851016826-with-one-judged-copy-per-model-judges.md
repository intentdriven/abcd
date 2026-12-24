---
schema_version: 1
id: "iss-2612230851016826"
slug: "with-one-judged-copy-per-model-judges"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/stats.go"
remedy: "Leave unranked, as unrankModels does for a cut-short copy, any model with fewer than two judged copies and every model of a quick look. Report no interval for a one-copy model, and change the renderer, which prints a missing interval as a point. Give the reason on the row and in the limitations: the renderer names one only for cut-short copies and would otherwise print 'not separable from any other'. Widening intervals under full separation is a separate choice. Test: one copy per model and three agreeing judges yields no model marked separable, and a row and limitation naming the reason."
---

With one judged copy per model, judges who all agree give a rating interval of zero width and the report calls the models separable. Two equal models judged at random by three judges come out separable about one time in four, not one in twenty. rateModels in internal/core/matrix/stats.go resamples copies within each model and resamples judges. With one copy and unanimous judges every draw gives the same games, so the 95% interval is a point and excludes 0. Any full separation, every copy of one model above every copy of the other for all judges, also gives a point, but by chance only about 0.9% of the time at two copies each, so the wrong error rate is a matter of one copy. report.go asks only for enough judges and adds no limitation for this case. It needs a declared quick look with one copy a cell, or copies lost to failures, plus three member judges. Recomputed over all eight vote patterns; not seen in a real run.

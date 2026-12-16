---
id: dcn-2612161709170966
slug: the-start-screen-s-time-counts-metered
date: 2026-12-16
door: two-way
risk: low
reverse: "Drop takesTurns from estimateOf in internal/core/experiment/experiment.go, and each provider's tries count beside the others again."
files: ["internal/core/experiment/experiment.go"]
on_auto: true
---
2026-12-16 — The Start screen's time counts metered tries that take turns. A try on a harness that reports its cost only at its end holds all that is left of the spending cap until it ends, so no other metered try starts beside it. Where one metered builder is on such a harness, the ceiling is therefore the larger of the local tries times the limit and every metered builder's tries times the limit added together, in place of the busiest provider's alone. It stays a ceiling: a try that reports by step may still be at work as such a one starts, and the two then overlap. Metered builders that all report by step keep a lane for each provider, as before. Only builders count: the time one waits while a reviewer that reports at its end holds what is left of the cap is not in the figure. Criterion 4 of itd-2612141509467149 words the second part as the busiest other route's tries, which holds for that second case alone; its wording is the product thinker's.

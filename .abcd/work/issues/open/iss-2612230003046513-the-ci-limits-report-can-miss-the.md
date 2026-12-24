---
schema_version: 1
id: "iss-2612230003046513"
slug: "the-ci-limits-report-can-miss-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/cilimits/report.go"
remedy: "Carry the number of passed runs in the window beside the number read, and print both when they differ, for example 60 of 447 passed runs read. Word the slowest time and the margin as those of the runs read. Test with more than 60 runs."
---

The CI limits report can miss the slowest run and does not say so. It reads the jobs of at most 60 runs spread evenly over the window, but prints their count, slowest time and margin as if they were all of them. This repository merged about 450 changes in one 28-day window, so about one run in eight was read, and a run close to its limit is more likely missed than seen. Reading a sample was deliberate; saying nothing about it was not. The trend it draws is not affected.

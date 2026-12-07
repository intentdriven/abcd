---
id: dcn-2612070904135095
slug: the-adaptive-ci-limits-work
date: 2026-12-07
door: two-way
reverse: "Have the test steps write a per-package timing file the reader takes instead, if the log proves too large or too unstable to read."
on_auto: true
---
2026-12-07 — The adaptive CI limits work (iss-2612060929398072) reads each test job's duration from the forge's record of the workflow's recent runs, through the reader in internal/core/github that already asks for the scheduled runs, and counts only runs that passed on the merge queue, the schedule or a run started by hand on the default branch; it reads a job's log only once that job's trend is flagged, to name the slowest package from the per-package times go test prints. Grounds: the forge already keeps every job's start and end, so no workflow change and no stored series is needed, a failed or cancelled run measures the limit and not the suite, and a pull-request run stands lanes down so its durations are not comparable.

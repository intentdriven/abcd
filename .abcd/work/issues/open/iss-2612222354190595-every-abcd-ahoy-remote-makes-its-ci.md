---
schema_version: 1
id: "iss-2612222354190595"
slug: "every-abcd-ahoy-remote-makes-its-ci"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_cilimits.go"
remedy: "Find the owner and repository name once per reading, and read the runs' jobs with a small fixed pool of 4 to 6 at a time, still failing the whole reading on the first error, so a trend is never drawn from part of the record. Do not store per-run job times without first revisiting dcn-2612070904135095, which decided that the forge keeps that series. Measure abcd ahoy --remote before and after."
---

Every abcd ahoy --remote makes its CI limits reading one forge call at a time: about 71 gh processes in this repository, 60 of them for single runs' jobs, all under one 90-second budget. If the budget runs out, the whole reading is thrown away. Each job read also starts a git process to find the repository's address again, which is a small part of the cost. The wall time was not measured, and the command is one people type rarely.

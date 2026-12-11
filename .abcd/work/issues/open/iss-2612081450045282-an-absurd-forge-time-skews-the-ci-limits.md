---
schema_version: 1
id: "iss-2612081450045282"
slug: "an-absurd-forge-time-skews-the-ci-limits"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "CI limits duration reading, on branch cilimits-1208"
remedy: "Bound a sample's duration where samples are read."
---

The CI-limits slowest-run projection is unclamped, so an absurd completion time from the forge wraps the needed minutes negative. The output stays honest: no raise is proposed and the warning still shows.

The file the fix touches, as it stands on branch cilimits-1208 (not yet on main): `internal/core/cilimits/reading.go`, in `readSamples`, where a sample's duration is taken from the job's start and completion times.

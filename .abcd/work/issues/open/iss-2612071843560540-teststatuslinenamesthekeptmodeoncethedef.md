---
schema_version: 1
id: "iss-2612071843560540"
slug: "teststatuslinenamesthekeptmodeoncethedef"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "preflight of driveclose-1207"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/statusline_merging_test.go"
remedy: "Make the test wait for the status line's cached tip read to settle before counting git starts, or count only starts after the tip moved, so a background refresh under load is not counted"
---

TestStatuslineNamesTheKeptModeOnceTheDefaultBranchMoved failed once inside a whole preflight at load about 11, with the row starting 3 git processes over a moved tip where it wants none; the same test passed three of three runs alone through the narrow load gate, so the assertion depends on timing under load

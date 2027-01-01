---
schema_version: 1
id: "iss-2701011408209377"
slug: "no-test-that-a-later-release-is-called"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_newer_test.go"
remedy: "Add a candidate that claims a later release and one that claims an earlier one, through a seam for reading the claim if a built fixture costs too much, and expect newer only for the first; see it fail with the comparison removed."
---

No test holds that a drive calls a later release newer. The tests of the grey line use files that claim no release, or a stand-in for the verified tip (internal/surface/cli/drain_drive_newer_test.go), so neither reading the release a file claims nor comparing it (drain_drive_newer.go:88-89) is exercised. Either could break, and each later release would be reported only as a changed file.

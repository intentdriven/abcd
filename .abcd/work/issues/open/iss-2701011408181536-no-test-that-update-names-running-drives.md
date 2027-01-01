---
schema_version: 1
id: "iss-2701011408181536"
slug: "no-test-that-update-names-running-drives"
severity: "nitpick"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/update.go"
remedy: "Run a swapping abcd update with drivesOnReplaced replaced and expect drives_on_replaced in the --json receipt; see it fail with the line removed."
---

No test would fail if abcd update stopped naming the drives that still run the version it replaced. Tests that swap a binary do run the one line that fills that list into the receipt (internal/surface/cli/update.go:303, through runUpdateSwap in update_test.go), but none checks what it puts there; update_drives_test.go builds the list by hand and checks how it is drawn. A person would then update and never hear that a running drive has to be started again to take the new release.

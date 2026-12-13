---
schema_version: 1
id: "iss-2612130557336974"
slug: "the-race-gate-s-open-line-keys-on-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "autoscope-1211 reviews of 64ecf3b"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Branch the line on whether the one-slot shortcut was taken and give each branch its reason, with a test for the case that printed nothing."
---

The race gate's open line branches on res.Slots (internal/surface/cli/implement_load.go:1011), which is the run-lowered load.preflights (internal/core/implement/load_wait.go:782-783), while the one-slot shortcut that sets the line's reason keys on the person's own preflight count (pn <= 1, load_wait.go:811). So where a run lowers load.preflights to 1 under a person's value above 1, the shortcut is not taken, the line takes its one-slot branch anyway, and it prints an empty reason. Found by both reviews of autoscope-1211 at 64ecf3b.

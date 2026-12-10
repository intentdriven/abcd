---
schema_version: 1
id: "iss-2612092234042672"
slug: "host-handout-skips-denylist"
severity: "minor"
category: "bug"
source: "plan-review"
found_during: "ruthless plan review of itd-2612092118041024 at 20c8e33"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drive.go"
remedy: "Before the loop hands an awaiting role to the host or lists it for a host route (ListHostRole), hold its model to the denylist alone, as written and by the alias's line, and hand the lane back naming the entry when it matches; correct the configuration page's sentence on the host. The alias-line half reads step 1's modelname reader of itd-2612092118041024, never a matcher of its own, and is built once that step is on the default branch."
---

A reviewer the build loop hands to the host session's own agent tool is never held to oracle.denylist: the loop returns the awaiting role to the host without asking the runner configuration (drive.go, where the route is the host; CanLaunch is asked only on a drive), and the loop reads no denylist itself, so a model a denylist entry names, by full id or behind an alias, reads the lane on a host-session build. The brief's configuration page says the host keeps the provider allowlist, which this path does not ask either.

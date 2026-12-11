---
schema_version: 1
id: "iss-2612100546416813"
slug: "when-a-later-release-changes-what-a"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_update.go"
remedy: "On a resuming start, treat a carried set that fails the written check as not carried and print the existing notice, keeping the hard refusal for a typed start."
---

When a later release changes what a stored review set must hold, a drive moving onto that release refuses the set the old release carried and exits 2 before its could-not-start restore path, so the drive ends loudly and the person must type it again, where treating the set as not carried would let it continue with the existing notice that no set came across.

---
schema_version: 1
id: "iss-2612171000353412"
slug: "abcd-ahoy-does-not-report-when-the-host"
severity: "minor"
category: "security"
source: "plan-review"
found_during: "records review of autoplan-1217b"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ahoy.go"
remedy: "Add an ahoy gap that reads the host's settings at every scope that can set them (the person's own, the project's shared and local files, and any managed policy it can read), reports the shell sandbox configured off or its per-command way out open, and names the one setting that closes it, changing nothing itself; it says the reading is configured, not proven, since only a live probe proves it (itd-2610161710316538)."
---

abcd ahoy does not report when the host's own shell sandbox is off, or when its per-command way out is open, although dcn-2612170903281180 names that sandbox as the only cover for sub-agents a host session dispatches, which abcd's fence cannot wrap. A person therefore has no prompt from abcd that the cover the record relies on is missing.

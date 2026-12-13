---
schema_version: 1
id: "iss-2612130557297105"
slug: "a-drive-s-hold-on-its-copy-of-abcd-is"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "drivepin-1211 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/selfcopy.go"
remedy: "Key a hold on the pid, the process's start time and the machine's boot id, as the running-drive record does, and treat a hold from another boot id or host as alive until its own drive marks it."
---

A drive's hold on its copy of abcd is judged alive by its pid alone, through the local process table, which errs both ways. Where the home is shared across pid namespaces (a container bind mount, a network home) a live drive in another namespace reads as gone, so its hold is marked and its copy reclaimed a day later; and a killed drive whose pid another process takes before the next start keeps its hold, and its copy, for good. Found by the drivepin-1211 security review of 9a9b4f5 and its ruthless review.

---
schema_version: 1
id: "iss-2701020403409064"
slug: "newer-build-can-be-said-twice"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_newer.go"
remedy: "Remember every digest said, not only the last, or keep the behaviour and correct the comment."
---

A drive can announce the same newer build twice. It says that build B stands where it started, later says build C, and when B is put back it says B again, because driveNewer (internal/surface/cli/drain_drive_newer.go) remembers only the last digest it said. The comment at the head of that file says each newer build is said once. The person reads one line too many.

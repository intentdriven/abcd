---
schema_version: 1
id: "iss-2612130557300598"
slug: "a-drive-start-that-never-reaches-its-yes"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "drivepin-1211 ruthless review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/selfcopy.go"
remedy: "Never reclaim a copy any profile's settings name, or rewrite those settings to the current copy when reclaiming it."
---

A drive start that never reaches its yes runs removeDeadCopies first, and can remove a copy that a profile's settings.json still names as its hook binary, so a session the person later starts by hand on that profile gets a guard hook that exits 127. Found by the drivepin-1211 ruthless review.

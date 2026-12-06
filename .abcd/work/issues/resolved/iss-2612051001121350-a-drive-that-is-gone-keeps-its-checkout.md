---
schema_version: 1
id: "iss-2612051001121350"
slug: "a-drive-that-is-gone-keeps-its-checkout"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of drivekeep-1205 at 709035096"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drivestate_read.go"
remedy: "drop the checkout block when the reader shows a drive that no longer runs"
resolution: "the reader drops the checkout block for a drive that reads stopped, as dcn-2612051010141605 records"
impact: fix
---

a drive that is gone keeps its checkout block, so implement status goes on printing the checkout behind origin from the drive's last write after the person has pulled

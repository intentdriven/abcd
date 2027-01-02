---
schema_version: 1
id: "iss-2701020403396944"
slug: "update-names-wrong-version-for-drive"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/update.go"
remedy: "Say an earlier version unless the digest in the record is that of the file just replaced."
---

abcd update can name the wrong version for a running drive. A drive starts on v1, an update installs v2 and the drive carries on, and a later update installs v3. The second receipt says the drive still runs the version this replaced, which is v2, while it runs v1: drawUpdateDrives (internal/surface/cli/update.go) words every listed drive that way, and drives are listed by the path they started from (internal/core/runner/running.go). The record holds the digest of the copy and nothing compares it. The advice that follows is still right.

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

The receipt of abcd update can tell a person the wrong thing about which version a running drive is on. Suppose a drive began on v1 and two updates followed, first to v2 and then to v3, with the drive going on throughout. After the second, the receipt says of it that it runs the replaced version, meaning v2; in fact it is still on v1. drawUpdateDrives (internal/surface/cli/update.go) uses one wording for every drive it is given, and it is given all those started from the swapped path (internal/core/runner/running.go). Each record carries the hash of the drive's copy, which is never compared. The instruction for moving the drive to the new release is correct all the same.

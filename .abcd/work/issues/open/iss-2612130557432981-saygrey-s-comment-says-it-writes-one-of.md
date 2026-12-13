---
schema_version: 1
id: "iss-2612130557432981"
slug: "saygrey-s-comment-says-it-writes-one-of"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "drivepin-1211 security review of 70eb9d2"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen.go"
remedy: "Reword the comment to say what sayGrey writes and where."
---

sayGrey's comment says it writes one of the drive's lines as say does, but since the drivescreen-1211 change say only logs while the board is drawn, so the likeness no longer holds. Found by the drivepin-1211 security review of 70eb9d2.

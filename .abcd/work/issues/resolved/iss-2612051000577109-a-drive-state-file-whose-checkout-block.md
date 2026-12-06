---
schema_version: 1
id: "iss-2612051000577109"
slug: "a-drive-state-file-whose-checkout-block"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of drivekeep-1205 at 709035096"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drivestate_checkout.go"
remedy: "drop only the checkout block for an unknown kind, say so where the checkout line would be, and note at ffKinds that a new kind raises DriveStateVersion"
resolution: "an unknown checkout kind drops only the block, the status says why where its line would stand, and ffKinds says a new kind raises DriveStateVersion"
impact: fix
---

a drive state file whose checkout block names a kind this abcd does not know is refused whole, so an older abcd reading a newer kind written without a version bump shows no drive line at all

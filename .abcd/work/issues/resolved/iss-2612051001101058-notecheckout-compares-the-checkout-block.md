---
schema_version: 1
id: "iss-2612051001101058"
slug: "notecheckout-compares-the-checkout-block"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "review of drivekeep-1205 at 709035096"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drivestate_checkout.go"
remedy: "compare the block by value and rewrite the state only when a field changed"
resolution: "noteCheckout compares the block field by field, so a decline repeated for the same reason writes nothing"
impact: internal
---

noteCheckout compares the checkout block by pointer, so a fast-forward declined again for the same reason rewrites the drive's state at every boundary

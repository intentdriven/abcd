---
schema_version: 1
id: "iss-2612061251459532"
slug: "the-sweep-drops-a-branches-on-origin-row"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "drivetui-ma fd8ef0173 delta pair, 6 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/sweep.go"
remedy: "drop an origin row only when the reservations half returned a row for that same ref, and pin with a test that a prefix-matching non-reservation branch keeps its origin row"
resolution: "the sweep now drops a branches-on-origin row only for a ref the reservations half returned a row for, so a prefix-matching branch it does not list keeps its origin row"
impact: fix
---

The sweep drops a branches-on-origin row by its reservation prefix alone (abcd/reserve/ or abcd-reserved/), so a branch under either prefix whose name the reservations half does not list as a reservation (not a reservable id, or a tip read skipped) appears in neither the text nor the --json listing. Listing only: deletion decisions are unaffected. Found by the security half of the drivetui-ma fd8ef0173 delta pair.

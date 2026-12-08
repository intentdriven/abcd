---
id: dcn-2612071559380997
slug: fixes-found-on-7-dec-2026-land-in-three
date: 2026-12-07
on_auto: true
---
2026-12-07 — Fixes found on 7 Dec 2026 land in three batched pull requests rather than one per builder, so each batch takes one review pair, one preflight and one CI run: the CLI style batch (root help, plain drain, the board, the list verbs, rules and lint, the small verbs, and the one-version fix) merged into one integration branch; the drive batch (the expired-login and cap fixes and the nine live-test defects) as one branch, its live-test fixes built on top of the expired-login branch; and the drive-intent close as its own records change. Grounds: the person asked on 7 Dec to monitor the live drain, record what works and what does not, and build the fixes once recorded to save preflight and CI resources; each preflight runs about forty minutes under the load gate and the 6 Dec crash came from parallel whole runs. Reverse by landing any builder's branch on its own when its batch is held up by another member's failing gate.

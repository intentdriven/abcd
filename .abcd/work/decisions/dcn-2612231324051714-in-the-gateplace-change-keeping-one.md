---
id: dcn-2612231324051714
slug: in-the-gateplace-change-keeping-one
date: 2026-12-23
on_auto: true
---
2026-12-23 — In the gateplace change, keeping one narrow-queue place for the audit runs of a whole run is left undone and stays open in iss-2612042056121798. Grounds: a place in that queue is one waiter process's start time, which every account reads, an older abcd included, so a place kept across a run's commands is one an older reader would order differently; and a kept place goes ahead of a drive lane's short check that arrived after the run's first audit, so that check would wait longer than now, which this change must not do. To reverse: build the kept place under that issue, with a design an older abcd reads alike and a ruling on the drive lane's wait.

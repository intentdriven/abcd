---
schema_version: 1
id: "iss-2612230849065242"
slug: "a-lane-that-abcd-reports-as-held-with"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/hold.go"
remedy: "Before marking a lane with a pushed head and a pull request as held, unless adopted, read the forge whatever the record says, as the armed path does: pass a merged one to its landing, else withdraw any auto-merge or queue entry and confirm it. Make networkMove answer true for every such hold, so it waits while the network is down. Test: a fake forge reporting auto-merge on a lane recorded unarmed; the hold must disarm it."
---

A lane that abcd reports as held, with nothing merging until the person decides, can still merge. This happens when the forge accepted the auto-merge but the run never recorded it, for example because the reply was lost or the process stopped before saving. holdLane (hold.go) asks the forge only when the run records the lane as armed; otherwise it marks the lane held without looking, so the arming is never withdrawn and held lanes are not stepped again. It needs that lost record and then another lane of the same run handed back before this lane is stepped, so it is rare. The hold goes ahead even during the network outage that a lost reply opens, so the window lasts as long as that outage. It was read in the code and not seen to happen. Related records: iss-2611271715150765 covers the lost reply for re-arm counts only; dcn-2609300000000020 says an armed pull request is disarmed.

---
id: dcn-2612100557383103
slug: the-person-added-on-10-december-a-second
date: 2026-12-10
on_auto: true
---
2026-12-10 — The person added on 10 December a second repository setting, on by default: where the self-review rule is on and no allowed reviewer is available, the build carries on and the writer's own model reviews the change, but the change is marked as self-reviewed and does not land until another account has re-reviewed it (and fixed it where needed), through the cross-account hand-over of itd-2612100555112643. This replaces the stop that dcn-2612100550191154 set for that case, which now applies only when the new setting is off. Grounds: it keeps the best review available, keeps building, and still holds the repository's rule at landing. Consequence: the fallback needs the hand-over to exist, so the two intents are planned together, and a repository with no second account shows each held change as waiting for review, the label the person chose over naming the missing account. Reversal: turn the setting off per repository, or change its default, as its own decision.

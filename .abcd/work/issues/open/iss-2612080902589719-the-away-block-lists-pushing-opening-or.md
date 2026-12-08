---
schema_version: 1
id: "iss-2612080902589719"
slug: "the-away-block-lists-pushing-opening-or"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "away interview, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/question.go"
remedy: "With facilitator.mode auto, the away block's person-only list drops pushing, opening, arming and merging an agent's own pull request (the landing gates still hold) and says that auto grants it; land and the landing pages read the same mode, so an agent on auto lands without a queued step; when the mode is not auto the list stays until a decision settles what is sensible there"
---

The away block lists pushing, opening or merging a pull request as an act that waits for the person unless a standing instruction allows it, even while the technical facilitator is on auto. The person ruled (dcn-2612080902430433) that the facilitator on auto is itself that standing permission, so under auto the block makes an agent queue or ask about a landing the person has already allowed, and nothing in abcd grants or checks it.

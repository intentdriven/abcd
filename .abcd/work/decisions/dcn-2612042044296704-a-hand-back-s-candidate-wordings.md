---
id: dcn-2612042044296704
slug: a-hand-back-s-candidate-wordings
date: 2026-12-04
---
2026-12-04 — A hand-back's candidate wordings (spc-2610040741034208 step 8) come from the drain's judge: its yes may carry an optional wordings list, at most 3, each one line of at most 200 bytes, which the drain keeps masked through termsafe on that hand-back in its state (hand_backs[].wordings, drain state schema version 6) and never in the spot-check store's record. An answer past either cap, with an empty wording, or with wordings on a no is refused whole rather than cut, as the judgement's other fields are, so a judge's text is never silently shortened. Grounds: the judge is the one model that reads the hand-back's issue before it is handed back, and the dashboard's later choice records only the wording's number, so the list it chose from must stay as stored. To reverse: drop the wordings field from JudgementAnswer and DrainRoute (internal/core/implement/loop/drain_wordings.go holds the caps), or raise the caps there.

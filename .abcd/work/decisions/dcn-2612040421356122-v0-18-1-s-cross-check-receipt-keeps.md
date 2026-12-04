---
id: dcn-2612040421356122
slug: v0-18-1-s-cross-check-receipt-keeps
date: 2026-12-04
---
2026-12-04 — v0.18.1's cross-check receipt keeps judgeModel claude-opus-5-5+claude-sonnet-5-5 although Sonnet judged only the five surface-direction checkers and Opus all 55. Grounds: both models did judge the receipt's checkers; the receipt's _reviewProvenance states the split and cites dcn-2612040333296460; changing the field after the roll would need a new commit and a second whole preflight while the cut holds the race slot. Reverse: rewrite judgeModel to claude-opus-5-5 in the next cut's receipt, or capture a gate rule that judgeModel names only models that judged every checker.

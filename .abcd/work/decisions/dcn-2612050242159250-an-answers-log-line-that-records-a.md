---
id: dcn-2612050242159250
slug: an-answers-log-line-that-records-a
date: 2026-12-05
---
2026-12-05 — An answers-log line that records a chosen candidate wording (chose-wording) also holds the hand-back's routed time (hand_back) and the first 16 hex digits of the SHA-256 of the chosen wording's stored text (digest), both closed shapes and set on that outcome alone; a wording is read back from such a line only while the hand-back still keeps that number and the digest still matches (chosenWording in the drain), so a number whose wording changed, or that was never offered, is refused rather than read as another wording. In the same round: a judgement a drain move took and wrote is logged even when a later step of the move is refused, the append and the 256 KiB cut hold one lock file beside the log so a concurrent answer is never lost to the cut, and mode back logs every queued step it printed, also one the fitted record lets go. Grounds: the review of spec step 8 asked that a later reader can tell a stale choice, and that no answer taken goes unlogged. To reverse: drop hand_back and digest from autonomy.Answer and chosenWording from drain_wordings.go.

---
schema_version: 1
id: "iss-2612230824572484"
slug: "a-hand-back-handed-in-at-a-sync-round-or"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "code and security review of the intent lane's hand-back wording, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/sync.go"
remedy: "Have verifySync return once the receipt has handed the lane back, before it asks for the merged sha or the fix, so the hand-in records the hand-back as every other round does. One test for a conflicting sync and one for a preflight fix."
resolution: "verifySync returns once the receipt has handed the lane back, so a sync round and a preflight-fix round record the hand-back as every other round does"
impact: fix
---

A hand-back handed in at a sync round or a preflight-fix round loses the lane. The round's verifier (verifySync in internal/core/implement/loop/sync.go) takes the hand-back, which removes the lane's worktree and deletes its branch, and then asks that branch for the merged sha or for a fix, so the receipt is refused and nothing is saved: the lane still waits for a receipt it can no longer give, the reason and the discarded head are recorded nowhere, and the lanes beside it are not held. Both rounds send their implementer to the lane's brief, which on an issue's lane, and now on an intent's, offers the hand-back. Found by two reviewers reading the code; a test of each round fails without the fix.

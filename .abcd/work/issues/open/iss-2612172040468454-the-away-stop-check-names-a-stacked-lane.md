---
schema_version: 1
id: "iss-2612172040468454"
slug: "the-away-stop-check-names-a-stacked-lane"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "away-run"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Take the preflight need off a branch only while a branch that contains its head has an open pull request into the default branch, read from a complete listing that was really read, and a preflight receipt names that pull request's head; when the pull request closes, the branch is owed again. Start from the open pull requests, never from every local branch, since one receipt lookup lists every worktree. Name the sweep step for a lane already on the default branch."
---

The away stop check names a stacked lane as owing a preflight when its head already rides another pushed branch whose preflight passed, and repeats the demand every wake; in the 17 Dec away run it named records-1217c, whose one commit sits inside PR 2167, and said a wake no longer releases the stop, while the guard rightly leaves deleting the spent lane to the person. Related: iss-2612170941035327 and iss-2612172224219772.

The running half of this fault, and the receipt half first filed with it, came in as iss-2612200214065900. That record is resolved for the running half; the receipt half stays here, because a receipt never expires (dcn-2612232035317065).

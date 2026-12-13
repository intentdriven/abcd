---
schema_version: 1
id: "iss-2612131638030281"
slug: "a-drain-drive-ends-when-a-hooks-file-it"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/remoteid.go"
remedy: "A drive holding a hooks file accepts a change whose new content equals that file's blob at origin's default branch (a reviewed state), re-reads it and carries on; any other change pauses the drive with a resume line rather than ending it; and abcd's own fast-forward never rewrites a checkout whose hooks a live drive holds (see iss-2612131236513598)."
---

A drain drive ends when a hooks file it holds moves to the reviewed state of origin's default branch. The drive the person started at 12:36Z on 13 Dec 2026 (v0.19.0, from the worktree drive-1213) stopped after 3h28m with a move refused: at the config stage it found the main checkout's .githooks/pre-commit changed and refused (heldChangedRefusal in internal/core/implement/loop/remoteid.go), leaving lane 2 (iss-2612130557467643) on its branch with its reservation held. The main checkout's reflog shows a fast-forward from a60b2f56a to b184c685d at 15:56:55Z; that fast-forward rewrote .githooks/pre-commit to the content 8279603cf gave it on 11 Dec, a reviewed commit on main. Who made the fast-forward is unconfirmed: the reflog entry reads as a git pull, while abcd's own fast-forward of the checkout a drive starts in (checkoutff.go, iss-2612131236513598) runs git merge --ff-only. The drive already accepts a hold changed by its own boundary fast-forward when the change matches the tip it moved to (boundaryHold, same file), but a change made by anything else ends the drive outright, so bringing a checkout up to reviewed origin/main ended a drive meant to run for a week.

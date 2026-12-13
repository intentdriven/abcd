---
schema_version: 1
id: "iss-2612131638132865"
slug: "the-refusal-a-drive-prints-when"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/remoteid.go"
remedy: "Name only what changed (the file or key, and where it changed) and the one next step, in heldChangedRefusal and in remoteUnchanged, which prints the same list; register a refusal code for it (the loop's refusals carry none today) and put the full list of what a drive watches in that code's abcd explain entry."
---

The refusal a drive prints when something it holds changed buries the one change in thousands of characters. When the person's drive ended on 13 Dec 2026 on a single changed hooks file (the main checkout's .githooks/pre-commit), the message named that file once and then listed every class of git setting the drive watches (the whole remoteIdentityHeld text) and a long git config --show-origin --show-scope --get-regexp line built from heldPattern, about 5,000 characters as printed. Built by heldChangedRefusal in internal/core/implement/loop/remoteid.go; the drive's log carries the same text. remoteUnchanged (same file) prints the same long list at a lane's worktree stage.

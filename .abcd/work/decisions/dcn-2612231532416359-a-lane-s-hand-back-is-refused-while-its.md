---
id: dcn-2612231532416359
slug: a-lane-s-hand-back-is-refused-while-its
date: 2026-12-23
door: two-way
risk: low
reverse: "save what is uncommitted aside on a hand-back, as a take-over does, instead of refusing"
files: ["internal/core/implement/loop/receipt.go"]
on_auto: true
---
2026-12-23 — A lane's hand-back is refused while its worktree holds anything uncommitted, as a person's discard is. The refusal names what is there, and the way out: commit what is worth keeping on the lane's branch, where the hand-back saves it, remove the rest, and hand the receipt back again. Grounds: the changes may be a person's own, and saving them aside was tried first and dropped, since it runs the repository's filters and hooks over an agent's files, cannot hold a nested repository, and can leave a copy that no record names. The agent's brief says it beforehand, so a refusal should be rare; an unattended lane that meets it is held with everything in place. Reverse it by saving them aside as a take-over does (iss-2612230824596066).

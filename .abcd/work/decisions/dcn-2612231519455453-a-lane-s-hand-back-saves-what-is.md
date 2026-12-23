---
id: dcn-2612231519455453
slug: a-lane-s-hand-back-saves-what-is
date: 2026-12-23
door: two-way
risk: low
reverse: "refuse a hand-back whose lane worktree holds uncommitted changes, as `step --discard` does"
files: ["internal/core/implement/loop/receipt.go"]
on_auto: true
---
2026-12-23 — A lane's hand-back saves what is uncommitted in its worktree aside, as a take-over does, and is not refused for it. The patch and its list of files go under the lane's directory of the run, proved to apply to the lane's last commit, before the worktree is removed, and the run's record names them. Grounds: the agent has stopped, so a refusal would send it back to work only to tidy up, while the changes may be a person's own; the take-over's code does it already. A person's discard keeps refusing a worktree with changes, since the person is there to decide. Files git ignores are not saved, as with any discard. Reverse it by refusing as `step --discard` does (iss-2612230824596066).

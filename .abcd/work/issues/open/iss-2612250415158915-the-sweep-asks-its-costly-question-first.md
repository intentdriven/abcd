---
schema_version: 1
id: "iss-2612250415158915"
slug: "the-sweep-asks-its-costly-question-first"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/sweep.go"
remedy: "In the automatic sweep, ask the cheap question first in all three places, still probing dirty worktrees. The report must then count the branches not judged (dcn-2611161459048806). A person's sweep stays as it is."
refines: [iss-2612230106446889]
---

The sweep asks its costly question before the cheap one that would settle it. The automatic sweep looks for a process at work in a worktree before it asks whether the worktree is unmerged or outside the store, though such are kept anyway (`judge.row`, sweep.go). It judges a branch fully before asking whether it is a build lane's, the only kind the automatic sweep deletes (`sweepBranches`, branches.go; `sweepRemote`, remote.go). Those looks were calculated at about 80 seconds for 385 worktrees. Left over from iss-2612230106446889, whose repair is the reading of the default branch once a run.

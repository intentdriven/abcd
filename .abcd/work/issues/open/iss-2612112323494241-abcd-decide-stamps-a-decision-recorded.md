---
schema_version: 1
id: "iss-2612112323494241"
slug: "abcd-decide-stamps-a-decision-recorded"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "recwriters-1211 test fix"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide_gap.go"
remedy: "Have decideLiveRun find the lane's run in the checkout that started it, as the run's lane record names it, falling back to the main checkout, and add a test of a lane of a run started in a linked worktree."
---

abcd decide stamps a decision recorded in a build lane with its run only when the run was started in the main checkout: decideLiveRun reads the lane's run state from the main checkout behind the lane through its common git directory, so a lane of a run started in a linked worktree gets no run, intent or lane stamp at all. Agents now must write records from linked worktrees (dcn-2612111200395493), so this path becomes the common one. Found by the recwriters-1211 test fixer.

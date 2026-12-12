---
id: dcn-2612092256579582
slug: a-lane-s-detached-go-cache-trim-runs
date: 2026-12-09
door: two-way
risk: low
reverse: "Revert the change: loop.LaneOpened goes back to taking no argument, kickCacheTrim spawns from the home again, the verb loses --lane-checkout, worktree.TrimGoCache loses its held argument, and ~/.abcd.noindex/go-cache-trim.d/ can be removed by hand; the trim then skips again for a go under the home."
files: ["internal/surface/cli/ahoy_worktree_kick.go", "internal/core/ahoy/worktree/cachetrim.go", "internal/core/ahoy/worktree/cachetrim_run.go", "internal/core/implement/loop/lane.go"]
on_auto: true
---
2026-12-09 — A lane's detached Go cache trim runs from its own empty directory in the abcd home (go-cache-trim.d) and holds its go outside both the checkout the lane was opened from and the lane's own worktree, each passed to tools.LookPath as its dir in turn through a hidden repeatable --lane-checkout flag; a lane that names none, or one that is not absolute, starts no trim and records the skip (iss-2612092210441243). Grounds: started from the home, the trim refused every go installed under it, since LookPath holds the working directory itself and the home was that directory, so no hourly trim deleted anything; relaxing LookPath's home rule instead would reach every caller and would run a program inside a home that is itself a checkout, so LookPath and GuardForms are left untouched. The state directory holds no checkout, so on its own it would no longer refuse a go in the lane's checkout reached by an absolute PATH entry; the lane's checkout and worktree are therefore named explicitly, both, because the worktree lives in the store outside the checkout and a guard on one need not cover the other if git no longer lists the worktree. LookPath takes one dir, so goCachePath asks it once per held path and any refusal is the answer, rather than widening LookPath's signature for one caller. Failing closed on no absolute checkout matters because LookPath silently drops an empty or relative guard.

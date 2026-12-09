---
schema_version: 1
id: "iss-2612092219363989"
slug: "a-load-gate-waiter-in-one-worktree"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "drive screen review 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/renewruns.go"
remedy: "In another worktree, read only the runs whose lanes name the waiter's worktree before reporting: decide serves from what can be read without the whole state (the run's lane worktree paths), or drop the unreadable-run note for runs outside waiterRoot unless one of their lanes is known to sit in it; keep the note for waiterRoot's own runs; a test stands a newer-schema run in a sibling worktree and asserts RenewRuns from another worktree says nothing of it."
---

A load-gate waiter in one worktree reports a renewal failure for runs it would never renew, in other checkouts of the repository. RenewRuns visits every worktree git lists, the main checkout included (internal/core/implement/loop/renewruns.go:56-77), and renewalRuns reads every run in each and notes any it cannot read as "could not read the run to renew its reservation" (renewruns.go:217-238) before renewRunsAt applies the serves filter, which keeps only runs with a live lane in the waiter's own worktree (renewruns.go:63-70, 106). So a preflight on a branch cut before the state schema moved to 33 (reland-2029 at 1836ed060) printed the refusal, with its remedy to rerun from a newer checkout and its warning about the run directory, for the drive's runs run-2612091013019824, run-2612092151276404 and run-2612092216230355 in the main checkout, once per run while the note stands, as the waiter repeats a run's note only when it changes (internal/surface/cli/implement_load.go:779-785): six such lines in that preflight's log, two per run (lines 4, 1850, 1891, 1895, 1907 and 1909). No reservation is at risk from it: the waiter's serves filter would have skipped those runs had they read, and the drive renews its own; the cost is a false alarm in a gate log that names an act to take. origin/main e64feb3b5 keeps the same order, so the next schema move repeats it for any older branch's preflight while a drive runs.

---
schema_version: 1
id: "iss-2611101320131523"
slug: "a-load-gate-waiter-is-told-neither-its"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "autonomous run of 7 Nov 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Waits on a ruling first: then show each waiter its position and an estimate from past run times, drop a waiter whose holding process has ended, and read the race slot count from the person's own load settings."
---

A load-gate waiter is told neither its place in the queue nor when it may start, nothing notices a waiter whose session has ended, and race runs go one at a time per account. On 7 Nov at 12:58 five branches on one account had waited 2 to 4 hours while load sat near 10 against a limit of 32, and mapping waiters to their worktrees took a hand lsof pass; at 11:12 a pull request had waited three hours for a slot after a 40-minute run of its own; on 8 Nov at 08:46 seven preflights were queued at load 48. iss-2610230426248185 covers a waiter's misleading wait lines. A person must choose how many race runs an account may run at once, and whether the person can raise that number.

## Figures 2026-12-23, fourth round

On 23 December a waiting run was stopped and queued again after each of four changes to its code, and whether that lost its place could not be seen, since the waiting line does not name the run's position.

## Note, 25 December 2026

The waiting line should say what stands ahead, not only the position: for each run ahead, the branch, the stage it is on and the parts left, by name for runs of the reader's own account and by count for others. On 25 December 2026 three sessions reported that the line does not say whose run is ahead or what remains of it. One found that out by tracing processes and their folders, and its estimate of its start was wrong twice (reported). Test, failing first: a waiter behind one run of its own account and one of another reads the first by branch, stage and parts left, and the second only as a count.

## Note, 25 December 2026, twenty-fourth round

The load limit was the cause a second account supposed when, for hours on end, runs got through the narrow gate only singly. With the whole machine shared among two places for full runs, two full runs leave one place for small runs once the load nears the core count, and the waiting line prints that lowered figure as the limit without saying why it is lower (read in internal/core/implement/load_narrow.go and internal/surface/cli/implement_load.go). The same report held that a full run which only waits for the race stage still counts. By the code it does not where the person admits more than one full run; it does where they admit one. The lines also list every process ahead by number: one builder's two logs held 92 such lines, and a count would have been enough (measured).

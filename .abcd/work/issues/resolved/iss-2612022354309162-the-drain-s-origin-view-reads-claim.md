---
schema_version: 1
id: "iss-2612022354309162"
slug: "the-drain-s-origin-view-reads-claim"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "release-gate preflight, 2 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_origin.go"
remedy: "Bound the start itself, not only the command: procgroup.RunToEOF starts the child where a Start that has not returned within a bound is abandoned with an error the caller survives (the read answers as unknown, and the abandoned start is counted where a test or the drain can see it), pass the drain's context through originViewOf to claim.LastFetchedContext as well, and test with a start that never returns; why the fork never reached exec goes to the loop-package lab."
resolution: "procgroup.RunToEOF bounds the start itself: a start that has not returned when its context ends or the two-minute start bound passes is abandoned with ErrStartStalled and counted (AbandonedStarts), and one that succeeds late has its process group killed and reaped; the drain passes its context through movePlan and planFromOrigin to originViewOf, which reads claim.LastFetchedContext, so a stalled read answers the fetch time as unknown; why the fork never reached exec stays with Lab 6"
impact: fix
---

The drain's origin view reads claim.LastFetched, which binds its git start to context.Background, so nothing bounds the read. On 2 Dec a local preflight of the loop package lost a whole shard to the 1h20m test timeout because one drain test sat 70 minutes in that start's forkExec, waiting on a child that never reached exec (originViewOf, drain_origin.go:280, through localtier.UntrackedEach, gitutil.TrackedInTreeContext and procgroup.RunToEOF). A real drain reaches the same start and would wait as long.

A context deadline alone would not have ended this wait. The goroutine was inside os.StartProcess, reading the child's status pipe, and exec.Cmd watches its context only once Start has returned. So the bound has to sit around the start: a Start that does not return within it is abandoned, and the read answers as unknown.

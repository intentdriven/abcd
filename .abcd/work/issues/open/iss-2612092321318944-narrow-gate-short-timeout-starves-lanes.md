---
schema_version: 1
id: "iss-2612092321318944"
slug: "narrow-gate-short-timeout-starves-lanes"
severity: "minor"
category: "documentation"
source: "agent-observation"
found_during: "autonomous surge after the 2026-12-09 power cut"
origin: researcher-authored
production_mode: hand-written
found_at: "AGENTS.md"
remedy: "State in AGENTS.md and the lane brief template that the narrow gate's --timeout is the wait for a place, not the run's cap, and use a long one (the brief's 6h form); or make the gate keep a waiter's place across a timeout and retry."
---

The lane brief's narrow-gate form (implement load --wait --narrow --timeout 2m) makes a lane's test run time out and rejoin the back of the queue when the gate is saturated, so on 2026-12-09 a lane waited over two hours without its test ever starting while ten narrow runs sat ahead; a 6h timeout holds the run's place. The two-minute form is copied from AGENTS.md's drain-lane definition of done into every hand-written lane brief.

## Figures 2026-12-23, second round

Seen again on 23 December on the other account: a narrow run started with --timeout 2m lost its place at each timeout and went back to the end of the queue, 14 timeouts for one small test (measured, from one session's log).

## Figures 2026-12-23, afternoon

The same limit was misread another way on 23 December: a brief gave the gate nine minutes, meant for the test run, the gate took it as the longest wait, and the run gave up in the queue and lost its place: about 10 minutes and one place (measured, from the builder's report). Asked for: an option named for the wait, or a line as the run queues that says how long it will wait and that the place is lost afterwards.

## Figures 2026-12-24, eighth round

On 24 December, from 01:52 UTC, the narrow gate let one run through at a time. Runs that waited two minutes at most kept timing out and going to the back of the queue, and nothing of theirs ran for about 20 minutes; a wait of up to 60 minutes then held one place (reported).

## Figures 2026-12-24

Narrow runs waiting at the load gate were starved again on 24 December. Between 01:52Z and 02:09Z runs waited without starting; between 11:30Z and 11:57Z three runs ended at the gate's 9-minute timeout; at 13:15Z one with a 60-minute timeout ended without having run anything.

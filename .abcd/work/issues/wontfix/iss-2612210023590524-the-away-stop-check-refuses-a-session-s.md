---
schema_version: 1
id: "iss-2612210023590524"
slug: "the-away-stop-check-refuses-a-session-s"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "away run, 21 Dec, waiting on queueact-1220's preflight"
origin: researcher-authored
production_mode: hand-written
remedy: "Before refusing a stop as stalled, count work in flight as movement: a live preflight or test process the session started, a running sub-agent of the session, or an armed monitor; and name as the next item only one whose next act can start now (no preflight while another holds the slot, no preflight for a branch whose head changes under a running builder), saying which items wait and on what."
wontfix_reason: "The same gap is open as iss-2612092228165117; the 21 Dec sighting is added there with its cause."
duplicates: [iss-2612092228165117]
---

The away stop check refuses a session's stop when the owed set has not moved over two wakes, and names as the next item a branch that cannot move yet: on 21 Dec it named a branch as needing a preflight now while that branch's next fix round was still being built by a sub-agent and another branch held the one preflight slot. The session had a monitor armed on the running preflight and two wakes scheduled, so it was waiting correctly, yet every stop was refused and the only way out was busy work. Waiting on running work is not stalling, and a hold that cannot be satisfied teaches the agent to manufacture movement.

## Grounds

- declined: The same gap is open as iss-2612092228165117; the 21 Dec sighting is added there with its cause.

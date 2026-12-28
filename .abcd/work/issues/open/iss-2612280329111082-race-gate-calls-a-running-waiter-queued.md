---
schema_version: 1
id: "iss-2612280329111082"
slug: "race-gate-calls-a-running-waiter-queued"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Have RaceAhead also give the waiters running their command and set RunningWaiters for the race gate. Test first: a race waiter running its command ahead is reported as running."
---

At the race gate the waiting line names every waiter ahead as queued, one that is running its command included. The gate of whole runs sorts them into queued and running; the race gate takes one list from machineload.RaceAhead and leaves RunningWaiters empty, so waitersText reads them all as in the queue.

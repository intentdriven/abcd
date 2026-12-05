---
schema_version: 1
id: "iss-2612040543305126"
slug: "the-away-mode-s-stop-check-names-a"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.18.1 cut, waiting on two preflights"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy"
remedy: "Have the stop check treat a branch whose head has a live make preflight (the gate's waiter or the run's process group) as in progress, release the stop on a scheduled wake, and name the run instead of asking for it again"
refines: [iss-2611260001393033]
---

The away mode's stop check names a branch as needing its preflight while that branch's make preflight is already running, and after two wakes it refuses to release the turn at all, so an agent waiting on a live run is told to move an item it cannot move; it should read a live preflight for the branch's head (the run's lock or its load-gate waiter) as the item in progress and let a scheduled wake release the stop

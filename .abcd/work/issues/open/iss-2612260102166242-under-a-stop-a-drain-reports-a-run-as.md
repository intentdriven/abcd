---
schema_version: 1
id: "iss-2612260102166242"
slug: "under-a-stop-a-drain-reports-a-run-as"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the drain stop line"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/stop.go"
remedy: "Have haltRun read the run's control record first and return the mark where HaltedAt is already set, which writes nothing, before any save is judged; test a run at an older version that is already halted."
---

Under a stop, a drain can tell the person that a run was left unhalted although the stop is already in force on it: an earlier abcd wrote its mark and finished the halt. haltRun in internal/core/implement/loop/stop.go goes through saveRun, and for a run whose state file states another version saveRun returns the refusal of mayWholeSave (control.go) unless this session drives the run; that happens before the code that would see HaltedAt on the run's stop mark. drainStop then takes the refusal as a run it left, so the line says the run's own driver has yet to take the stop when the stop is already in place. Found by reading the code; no run has confirmed it.

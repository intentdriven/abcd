---
schema_version: 1
id: "iss-2612301245399737"
slug: "dropping-a-claim-that-has-run-out-loses"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the change that names who made a build review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/codex_place.go"
remedy: "Keep the runner and session of a dropped claim, and add a line to the run record in the same write."
---

Dropping a claim that has run out loses the trace of its runner. The run must keep what identifies a runner process that may still be running, and the run record must say that the claim was dropped.

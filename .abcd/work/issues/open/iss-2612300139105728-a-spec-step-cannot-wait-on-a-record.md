---
schema_version: 1
id: "iss-2612300139105728"
slug: "a-spec-step-cannot-wait-on-a-record"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "mending the points of a record review of the sandbox plan"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/spec/steps.go"
remedy: "Let a step name the records it waits on in a line the step parser reads, and have the readiness check and build next refuse the step while one of them is open."
---

A spec step cannot wait on a record: its needs: line names only steps of the same spec, so a wait on an open issue or an unmade decision is written in prose that nothing reads. Step 17 of spc-2610161751056096 waits on iss-2612300122521255 this way, and once the steps on its needs: line have landed it can be started with that issue still open. iss-2611011331010643 is the neighbouring gap, a wait on another spec's step.

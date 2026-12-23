---
schema_version: 1
id: "iss-2612231149538121"
slug: "a-test-run-that-takes-seconds-waits-as"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/queue.go"
remedy: "Record how long each test run took, keyed on its packages and test filter, and admit a waiter expected to take seconds ahead of longer ones in the same queue, with a bound so that a long run is not starved."
---

A test run that takes seconds waits as long as a long one, because the gate does not order waiters by how long they are expected to run. Seen by every session and builder that reported on 23 December 2026. Measured: one session's 31 queued runs waited 5 hours 8 minutes in all, about 10 minutes each, among them 20 minutes 44 seconds for 8 seconds of tests (some waits overlapped, so the sum is not elapsed time); another waited about 23 minutes for a run of 150 seconds; one builder's three runs of 1 to 3 seconds waited 8 to 19 minutes. This is not a double of iss-2610241920339387, resolved in October, which gave short runs a gate of their own: many sessions now share that gate, so what is missing is an order by expected length inside it, not another gate. itd-2612161124426010 (draft) sizes admissions from one pool and says nothing about that order; iss-2611101320131523 asks for a waiter to be shown its place and an estimate. Any project where several agents share one computer has the same.

---
schema_version: 1
id: "iss-2612232307461559"
slug: "the-load-gate-can-hold-small-runs-back"
severity: "minor"
category: "observation"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/gauges.go"
remedy: "Record processor use beside the load figure when the gate refuses, and where the processors are mostly idle admit one small run; a test gives the gate a high load with idle processors."
---

The load gate can hold small runs back on a load figure that is not work. On 23 December 2026 at 21:21 the one-minute load read 107 with one full run going and 94 per cent of memory free, and it was mostly macOS background processes standing in the run queue while using no processor time. The gate counts them, so it stopped small runs that the computer could have carried. Any project using the load gate on macOS may meet it.

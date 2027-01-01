---
schema_version: 1
id: "iss-2612301351411891"
slug: "load-gate-judges-by-load-average-alone"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "gated runs on two accounts, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go:1262"
remedy: "Read the idle share of the processor over some seconds beside the load, open where the idle share is high and memory is at or above its floor, one run at a time with a fresh reading before the next, keep a load above which nothing opens, and name in the waiting line what holds the gate; check the state of the art (pressure stall information, load-limited build tools) and the reasons in the LOAD rules before the remedy is fixed."
---

The load gate judges the machine by the load average alone. On 30 December 2026 it held one full run and five narrow ones on two accounts at a load average of 105 to 125 while the processor was 66 percent idle and no test ran; other programs were at work. The gate waits while the one-minute load is at or above the wait limit (internal/core/implement/load_wait.go line 1262), so runnable or blocked threads that leave processors free count like busy ones.

The gate is there so that a machine is not overloaded: the LOAD rules hold a load experiment under the core count and keep a memory floor, after orphaned processes starved a machine into a panic. A change has to keep that. Related: iss-2610161756384596 (admit from measured resources) and iss-2612041937584815 (name what holds the load).

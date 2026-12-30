---
schema_version: 1
id: "iss-2612300442068895"
slug: "guard-probe-process-can-leave-its-group"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "second reading of the guard probe"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/writewall/confine.go"
remedy: "Refuse the system calls that move a process to another group or session, once a run against the real confinement shows that the refusal holds and that the listed shells still work."
---

A line that guard probe runs can move a process into a process group of its own with the shell's job control. The command does not forbid the move, so such a process outlives the run and stays confined.

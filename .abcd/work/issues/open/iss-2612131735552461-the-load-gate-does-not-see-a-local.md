---
schema_version: 1
id: "iss-2612131735552461"
slug: "the-load-gate-does-not-see-a-local"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "local-model setup for the model matrix, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/localserver.go"
remedy: "Make lab matrix launch's local copies wait at the load gate (WaitLoad) as a narrow run does, and have the gate hold a test stage while a configured local server is loading or serving a copy, since memory pressure rises only once a model is resident and the GPU is not read"
---

The load gate does not see a local inference server, and a matrix launch's local copies do not ask the gate. The gate reads load, the process table, free disk and memory pressure (internal/core/implement/load_memory.go), but not the GPU, and memory pressure rises only once a model is resident, not while it loads; and lab matrix launch never calls WaitLoad, so a local copy can start while a preflight's test stage runs and a test stage can start in the middle of a local copy. lab matrix launch holds local copies only to the run's own load_cap and one local cell at a time (internal/core/matrix/localserver.go). On 13 Dec the machine had five make preflight or precheck processes alive across two accounts while a 35B model answered on 127.0.0.1:8000, and the person's next model is about 100 GB of a 128 GB machine.

Related, not the same: iss-2610161756384596 (admission counts from free memory) and iss-2610040758571292 (asking peers before loading a large local model).

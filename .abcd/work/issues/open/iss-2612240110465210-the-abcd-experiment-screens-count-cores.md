---
schema_version: 1
id: "iss-2612240110465210"
slug: "the-abcd-experiment-screens-count-cores"
severity: "nitpick"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_screens.go"
remedy: "Give the screens the count the launcher uses; a test sets a count that differs from the runtime's and finds the screens naming it."
---

The `abcd experiment` screens count cores in another way than the launcher. `experiment_screens.go` and `experiment_resume.go` in `internal/surface/cli` give the plan `runtime.NumCPU()`, from which the load cap shown is worked out, while the launcher judges that cap against the online core count of `currentMachine()` in `internal/core/matrix/run.go`. Where the two counts differ, as they can where a process is held to part of the processors, the screens name another number than the one that decides (read in the code, not reproduced). Any project that runs experiments on such a machine could see it.

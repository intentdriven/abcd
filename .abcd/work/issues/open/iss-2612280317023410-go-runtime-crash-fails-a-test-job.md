---
schema_version: 1
id: "iss-2612280317023410"
slug: "go-runtime-crash-fails-a-test-job"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "v0.19.3 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/every_step_test.go"
remedy: "Move go.mod to Go 1.27.6 once it is released, which has the backports golang/go 83798 and 83800 on its milestone; until then queue a run again when its log shows this exact message, and look further if it comes back on a version that holds the fix."
---

A Go 1.27.5 runtime crash can fail a test job at random. On 28 December 2026 the Linux suite of ci run 52208197655, on main at b92aa8812d, ended with the runtime's message 'found pointer to free object' while TestEveryStepWithAnotherProgramSaving in internal/core/checklist ran; the same tree had passed that suite in its merge queue run an hour before. The likely cause is golang/go issue 82394: while a panic or runtime.Goexit unwinds a frame that took a large argument by value, the garbage collector can mark an object already freed. This test stops the writer with a panic at every step, and the checklist is passed by value on that path. Not reproduced here, so the cause is a judgement: the package reaches no unsafe code of ours that keeps a pointer, and the race detector reported nothing. The stack in the log names only the goroutine that found the damage.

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
remedy: "Move go.mod to Go 1.27.6 once it is released, which has the backports golang/go 83798 and 83800 on its milestone; until then, a log of these tests with either message, 'found pointer to free object' or 'found bad pointer in Go heap', means looking for a stop the collector is not held off around before the run is queued again, and either message on a version that holds the fix means another cause."
resolution: "The checklist tests that stop a write by a panic, and those that end a held scan with runtime.Goexit, hold the collector off while they do, the latter until the scan's goroutine has finished unwinding; the sweep collects only between runs, with every run held off, and fails if a collection ends during one."
impact: internal
---

A Go 1.27.5 runtime crash can fail a test job at random. On 28 December 2026 it failed the Linux suite on main three times, each time while TestEveryStepWithAnotherProgramSaving in internal/core/checklist ran: ci runs 52208197655 (first attempt) and 52212081025 ended with 'found pointer to free object', and run 52119134347 (third attempt, on the older commit e176e8f667) with 'found bad pointer in Go heap'. In the third log the bad pointer lies in the list that checklist.writeKeeping takes by value, on the stack of a goroutine that was panicking out of the test's stop and running writeKeeping's deferred Root.Close. golang/go issue 82394 describes this case, on amd64: a collection that runs while a panic or runtime.Goexit unwinds a frame can follow a dead argument on the stack into freed memory, and ends with either message. With the collector held off around the stops, the suite passed in ci runs 52238372994 and 52237836337 that day; without the hold it had also passed twice that day (run 52198938848 and the second attempt of 52208197655), so two passes alone show little.

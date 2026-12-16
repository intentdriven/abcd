---
schema_version: 1
id: "iss-2612161015537268"
slug: "late-pipe-reader-is-never-answered"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "building step 1 of the experiment command"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gittest/answerpipe_unix.go"
remedy: "Have the helper answer again every few milliseconds until the test ends, with a test whose reader opens the pipe after the first answer."
resolution: "AnswerPipeAfter answers again every 10ms until the test ends; TestAnswerPipeAfterAnswersALateReader failed against the single answer and passes now"
impact: internal
---

The test helper `AnswerPipeAfter` in `internal/gittest` ends a read waiting on a named pipe by opening the pipe for writing once, at a fixed time. A reader that opens the pipe later finds nobody to answer it and waits until the whole test run times out. On 2026-12-16 `TestAnswerPipeAfterEndsAWaitingRead` hung for 8 minutes that way on a busy machine, with the package unchanged. Three other tests use the helper and judge a stopped git against its answer.

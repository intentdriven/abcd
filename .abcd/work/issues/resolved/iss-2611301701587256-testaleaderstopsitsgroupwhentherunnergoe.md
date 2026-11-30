---
schema_version: 1
id: "iss-2611301701587256"
slug: "testaleaderstopsitsgroupwhentherunnergoe"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "CI check of pull request 1919"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/precheck-audits/main_test.go"
remedy: "Wait for the whole pid (wrotePid) instead of the file's existence before closing the pipe, and fail on a pid that is not positive instead of signalling process group 0."
resolution: "Both tests wait for the whole pid, and the leader test fails on a file that holds no pid instead of asking after process group 0."
impact: internal
---

TestALeaderStopsItsGroupWhenTheRunnerGoes in cmd/precheck-audits/main_test.go failed on the Linux check of pull request 1919 (run 46461084236) with 'the run (pid 0) outlived its leader'. The test waits only for the pid file to exist, but the shell creates the file before it writes the pid into it. When the test closes the runner's pipe in that gap, the leader kills its group before the pid is written, the file stays empty, the test reads pid 0, and kill(0, 0) asks after the test's own process group, which delivers nothing and never reports ESRCH, so the loop times out. TestAnInterruptStopsEverything had the same gap and was fixed in 487e166f9. TestAFailingAuditRunStopsTheWholeRun has a narrower form of it: its gate waits only for the command's pid file to exist, and gone() then fails on an empty file if the stop lands before the pid is written.

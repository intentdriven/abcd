---
schema_version: 1
id: "iss-2612161641333900"
slug: "a-loop-test-fails-now-and-then-because"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "landing pull request 2152, 2026-12-16"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal_held_change_test.go"
remedy: "Give the test a clock that moves by what is slept alone; the drive's wait is as designed and does not change."
resolution: "heldTerminal, which every test of a wait on a held change starts from, has a clock of its own that moves by what is slept. With a clock that moved on a second at each reading the test failed as the queue run had."
impact: internal
---

A loop test fails now and then because it counts stretches slept where it means waits: TestAHookChangedToOtherBytesKeepsTheDriveWaiting/put_back wants one sleep, and ran on the machine's clock while its sleep returned at once. The drive reads whole seconds and cuts each stretch to the time left before the wait's end, so when a second turned as the wait started, a 30 second wait was slept as 29 and then 1. The drive waited once and said so once. It failed a merge queue run of a change that touches nothing the test uses, and the pull request fell out of the queue (run 49826558014, 2026-12-16).

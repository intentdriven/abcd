---
schema_version: 1
id: "iss-2612111249517667"
slug: "testthesuspendhookrunsaroundthestop"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "CI for PR 2079"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/term/keymode_child_test.go"
remedy: "Make the test wait for the child to be reported stopped (poll the wait status with a bound) before it asserts, instead of reading it once right after the suspend key; keep the assertion that the hook runs around the stop."
---

TestTheSuspendHookRunsAroundTheStop/suspend-hook-plain in internal/term failed on the CI ubuntu suite for #2079, a records-only change that touches no code (run 48782066629, 2026-12-11): the shell's wait status was 768, and the terminal showed the hook running around the stop and then the child reporting wait status 0 where it wanted stopped, so the child was not seen as stopped after the suspend key. It passes elsewhere, so it is a timing flake in the pty suspend test.

---
schema_version: 1
id: "iss-2612100614308777"
slug: "testthesuspendhookrunsaroundthestop"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/term/keymode_child_test.go"
remedy: "Make the test wait for the child to report stopped (for example poll the wait status with a bound) instead of reading it once after the hook prints, and run it under load to show it holds."
---

TestTheSuspendHookRunsAroundTheStop/suspend-hook-plain in internal/term failed on CI for pull request 2058, a docs-only branch that changes no Go code: after Ctrl-Z the hook ran but the child's wait status read 0 where the test expected stopped, so the shell exited with status 3. The job passed on other branches, so the test races the stop signal against the wait under load.

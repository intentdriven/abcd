---
schema_version: 1
id: "iss-2612130829585719"
slug: "testtheprompthookreturnsinsideitssecond"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.19.0 release cut macOS check"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/status_hook_test.go"
remedy: "Log each try's time on every CI run (t.Logf prints only on failure, since CI runs go test without -v; write the times to stderr or a job summary) for a week of macOS nightlies; if most tries sit near the second, as here, speed the announcement read the hook makes or widen the budget where a CI runner measures it, rather than widen the tolerance, which would only hide a uniformly slow runner"
---

TestThePromptHookReturnsInsideItsSecond (internal/surface/cli/status_hook_test.go) failed on macOS CI shard 2 of the ci.yml dispatch 49079451917 at main 132304fe8: its three tries took 993 ms, 1.12 s and 1.08 s against the prompt hook's one-second budget, and the two over it did not show the announcement, so the runner was slow throughout rather than hit by one spike; two over the second is past the one-spike tolerance iss-2610180735158998 set. The nightly of 12 Dec passed it. Related, not a duplicate: iss-2610251952042547, the production hook overrunning its second on a loaded machine. The wall-clock audit (internal/core/lint/wallclock_audit_test.go) counts this test's two elapsed-time bounds, not its tolerance; moving those bounds into internal/testtiming, the route that file names (iss-2612022218392055), is the alternative to widening anything.

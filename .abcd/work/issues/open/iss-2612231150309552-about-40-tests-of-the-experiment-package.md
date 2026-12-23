---
schema_version: 1
id: "iss-2612231150309552"
slug: "about-40-tests-of-the-experiment-package"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/experiment_test.go"
remedy: "Move the two recorded streams, keeping one copy, into a small test-helper package beside internal/gittest that embeds them, and have the runner, matrix, experiment and surface/cli tests read them there. The files must move, because go:embed cannot reach out of its folder. Do not loosen the classifier. Check that the unused-export audit accepts a package only tests import, and update the path named in a comment in internal/core/rules/fill.go. It was not checked that every one of these tests then becomes reusable. Test, failing first: a case in internal/testreuse that the verdict on the experiment package names no test for standInRunnerWith."
---

About 40 tests of the experiment package (41 by one count, 42 in a preflight's log) can never reuse a stored result, so they run again even when nothing they depend on has changed. Their helper standInRunnerWith (internal/core/experiment/experiment_test.go) reads two recorded streams in ../runner/testdata. internal/testreuse/classify.go takes a filepath.Join that climbs as a read of the repository tree, and in a package that starts programs that means always rerun. The reason does not apply here: the test itself opens the files inside the module, and Go's test cache tracks them. Measured from logs: these tests took 6 to 7 minutes in the race stage, beside longer packages, so less wall time is lost, and only 3 of 20 runs had an unchanged package. A change that only files a record runs no race stage; it pays only the audit run of these tests, mostly 35 to 50 seconds. make precheck pays that too, one narrow run at a time. New in the reviewed commits (39834ba52b).

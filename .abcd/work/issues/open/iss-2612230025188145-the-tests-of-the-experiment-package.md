---
schema_version: 1
id: "iss-2612230025188145"
slug: "the-tests-of-the-experiment-package"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/resume_test.go"
remedy: "Give stoppedRun (experiment/resume_test.go) the number of finished tries, and use one wherever a test does not count three; by estimate that saves up to half of the 157 seconds. In matrix/declaredcheck_test.go, build the frozen repository once per test function and only the clones per case. Do not share one built run by copying it before checking that its files hold no full path of the folder they were made in; the hand-off records do."
---

The tests of the experiment package nearly fill the time a lane has for a changed package: 395 of 420 seconds in one run on a busy machine. In that run 157 seconds went to the tests of resuming a stopped run. They build the same stopped run twelve times, each time with a new repository, a lab and three finished tries, though most of them never look at how many tries there are. A lane that touches the package risks being cut off, the problem iss-2612051704269501 records for the loop package.

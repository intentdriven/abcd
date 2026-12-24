---
schema_version: 1
id: "iss-2612230851492579"
slug: "two-things-an-experiment-tells-its"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/findings_test.go"
remedy: "Add a findings run whose reviewer cell has or-cheap's model, set in the declaration and cells together as launch_test.go does. Call serverNow's function over a laneRun: begin a local try, ask, end it, begin only a remote try, ask again. Test: SelfReviewed is true, which fails if f.SelfReviewed = readItsOwn(...) is deleted; the last answer is empty, which fails if serverNow returns the last local server."
---

Two things an experiment tells its person could break without any test failing. Both work today; only their tests are missing. First, ReadFindings (findings.go) marks a reviewer that read its own tries. The one test through it, TestTheFindingsSayWhenTheReviewerReadItsOwnTries, asserts only the false value, so deleting the assignment passes and the end screen would never say so. The function it calls and the screen are tested separately, the screen with the value set by hand. Second, TestTheServerReadIsTheRunningLocalTrys (loadtools_test.go) promises that no model server is read while only a remote try runs, but removes the empty answer before asserting. A serverNow (load.go) that remembered the last local server, or always answered one while no local try ran, would pass, and a remote builder could be shown the local model server's peak memory. Both were found by reading the code.

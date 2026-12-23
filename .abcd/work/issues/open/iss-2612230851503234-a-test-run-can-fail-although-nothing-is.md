---
schema_version: 1
id: "iss-2612230851503234"
slug: "a-test-run-can-fail-although-nothing-is"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/offers_test.go"
remedy: "Set TMPDIR to a t.TempDir() after machine(t) and before the first h.Work call, so the search sees only this test's folders; set before machine(t), gittest.Env would replace the test's HOME. Test: the test passes with a matching folder left in the outer temporary folder, and still fails if defer r.clear() is deleted from Host.Work."
---

A test run can fail although nothing is wrong, when other work on the same computer is using the temporary folder. TestTheWorkIsWhatIsReadyAtTheCommit (offers_test.go) fails if any folder named abcd-experiment-records-* exists in the shared temporary folder. Host.Work makes such a folder while it reads and removes it before returning (records.go, offers.go). The experiment screen tests of the command line package run a child that calls Host.Work, and go test runs the two packages at once. On macOS the child shares the temporary folder; on Linux CI those tests move to a folder of their own. A second test run or a real experiment can do the same, and a folder left by a killed process fails the test until removed. The window is short and no such failure was seen; this was read in the code.

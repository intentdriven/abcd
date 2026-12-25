---
schema_version: 1
id: "iss-2612230009256666"
slug: "a-test-in-the-runner-package-can-fail-on"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/ledger_dispatch_test.go"
remedy: "In internal/core/runner/ledger_dispatch_test.go, keep the one-second limit, and only when the entry comes back stopped with no spend run again with 5 and then 20 seconds, failing if the last still has none. Do not take the limit from testtiming's patience: the stand-in sleeps for 60 seconds, so the test would wait out whatever it is given, or see the program end by itself. Prove it with the race detector and -count=20 on a loaded machine."
---

A test in the runner package can fail on a busy machine. TestAKilledLaunchIsRecordedAsStoppedWithItsSpend gives its stand-in program one second to start and print what it spent, and then expects that figure in the ledger. If the start takes longer, the program is stopped before it prints and the test fails. That is the likely cause of the nightly run's failure on 21 December 2026; it was not reproduced.

## Further cases, added 2026-12-23

Seven more tests give another program a fixed short time and fail when a busy machine takes longer. None is known to have failed yet. The first two are the likeliest to:

- matrix/loadtools_test.go, TestAToolIsBoundedAndSaysHowItFailed: one second for two program starts and a first command.
- procgroup/supervise_test.go, TestASupervisedGroupEndsAtItsBackstop: a one-second backstop races the start of a shell and its child.
- runner/supervised_test.go, line 37: five seconds to start the test program again and write a file, which is read once with no wait.
- matrix/spending_test.go, line 339: three seconds for a script to start and have its first step read.
- runner/supervised_test.go, line 112: one second for a started shell to print a word.
- vertexai/client_test.go, line 391: a limit of 50 milliseconds.
- matrix/lanes_test.go, TestACopyPastItsLimitIsStoppedAndTheNextStarts: three seconds for the first copy's shell to write its process id. If it is slower, the second copy is stopped too and the test fails.

Use the same remedy: keep the short limit, and only when the sign is missing try again with a longer one. In the first, start the clock after the box has its group. In the one of 50 milliseconds, a few hundred are enough. Do not just raise the limits, because several of these tests always wait out the whole limit. iss-2612110846341051 is another case of the same kind. The check for time limits in tests does not see this shape, as dcn-2612022337510454 says. To learn how often they fail, run the first two under the race detector with GOMAXPROCS=3 and -count=20. Found by the review of the commits of 7 to 20 December 2026.

Added 24 December 2026: Skip the first test and `supervised_test.go` line 37: both use `launchUntilSpoken` since 4efb4ae82c. Skip line 112 of that file too: iss-2612230236268866 mended it. Five are left: loadtools, spending and lanes in matrix, supervise in procgroup, and the Vertex client's 50 milliseconds. The helper serves the runner package only.

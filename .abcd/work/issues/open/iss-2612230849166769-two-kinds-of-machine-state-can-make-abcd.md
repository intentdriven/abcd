---
schema_version: 1
id: "iss-2612230849166769"
slug: "two-kinds-of-machine-state-can-make-abcd"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrix_store_test.go"
remedy: "Unset CDPATH in a new TestMain for the package, which also covers direct NewFiles calls. In the budget test, count the walk's passes through workTally (lineWalk.spend), compare nests of four and eight loops, and keep only heldHangGuard on the clock. Test: the package passes with CDPATH=/opt/src exported, and giving each loop its own pass budget fails the count."
---

Two kinds of machine state can make abcd's guard tests fail on unchanged code. First, a developer who exports CDPATH: NewFiles takes CDPATH from the environment, and worktreeInStore, labWithState, labWalkRegistries and many other tests of the package call it, so rows such as `echo cdpath; cd proj && touch stamp` are refused. Nothing in the package or the Makefile clears it, and CI does not set it. On such a machine the failure is certain, so make preflight cannot pass. Second, a heavily loaded machine: TestTheWalkSpendsOneBudgetForTheWholeLine fails when one Check of eight nested loops takes more than one second of real time, under the race detector beside other packages. Other hang guards in the package allow a minute. Both were found by reading; neither has been seen to fail. One kept run shows that test taking 0.01 s without the race detector; it was not timed under it.

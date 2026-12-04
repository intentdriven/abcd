---
id: dcn-2612022221209950
slug: run-the-slow-runner-stress-lane-on-this
date: 2026-12-02
---
2026-12-02 — Run the slow-runner stress lane on this Mac on 3 Dec, after the fixes have landed and no release run or preflight is live: the loop package and the packages the flake census names, with -race, GOMAXPROCS=3 and go test -p 1 (the hosted macOS runner's 3 cores, under a third of this machine's 16), each package -count=5, through abcd implement load --wait, one process group the session owns. Grounds: the person approved it on 2 Dec for after the release work settles; at most 3 cores keeps it below the core count the LOAD rule asks; both flakes that failed v0.18.0 were slow-runner faults. Per-test timing of the loop package and a local rehearsal of the three-part split run first, when the machine is free. Reverse: do not run it, and rely on the census and CI

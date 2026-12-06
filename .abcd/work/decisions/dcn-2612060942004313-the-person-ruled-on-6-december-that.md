---
id: dcn-2612060942004313
slug: the-person-ruled-on-6-december-that
date: 2026-12-06
---
2026-12-06 — The person ruled on 6 December that drivetui-ma and cliout-1204 land as one bundled pull request in the 5 December cut. They share drain.go and the generated CLI reference, and landing them apart would cost a second preflight, CI run and queue run, with a likely regenerate between them. Once each branch's merge with main is done, cliout-1204's head is merged into drivetui-ma as its own merge commit (so either can still be reverted alone), the generated files are regenerated, and the bundle takes a delta review pair on that merge and one preflight before landing through PR #2015, whose body then covers both. The three self-optimisation fixes and the loop job stay separate. Reverse: land cliout-1204 on its own pull request after drivetui-ma.

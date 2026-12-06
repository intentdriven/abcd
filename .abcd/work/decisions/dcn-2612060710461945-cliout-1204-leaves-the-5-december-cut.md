---
id: dcn-2612060710461945
slug: cliout-1204-leaves-the-5-december-cut
date: 2026-12-06
---
2026-12-06 — cliout-1204 leaves the 5 December cut. Its head 2ae2c0e30 now conflicts with main in fourteen paths, and the person ruled before leaving that it is dropped for tonight if it needs a merge with main. Its preflight already running in the chain is let finish, since stopping it would mean signalling the chain's own process group. drivetui-ma, which is in the set without that condition, is merged with main once #1992 and #2014 have merged, because both touch files it conflicts on and a merge now would have to be made twice; the merge then takes a delta review pair and a fresh preflight before it lands. Reverse: merge main into cliout-1204 and land it in the next window, or merge drivetui-ma now if either pull request leaves the queue.

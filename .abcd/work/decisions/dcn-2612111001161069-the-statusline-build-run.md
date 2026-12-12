---
id: dcn-2612111001161069
slug: the-statusline-build-run
date: 2026-12-11
on_auto: true
---
2026-12-11 — The statusline build run (run-2612090641027245, itd-2611031342000215) stays idle after the v0.18.3 cut: its lane 2 landed by hand as pull request 2070 and the lane's head is in main, but no verb records that, and discarding the lane would have the run build spec step 2 again (iss-2612111001104271). Grounds: an idle host-driven run does no harm and holds no live agent, while a discard or a fresh build would redo landed work; the handover of 10 Dec gives new building to the other account. Reverse by discarding lane 2 and stepping the run from step 3 in a fresh session, or once iss-2612111001104271 lets step record the lane as landed.

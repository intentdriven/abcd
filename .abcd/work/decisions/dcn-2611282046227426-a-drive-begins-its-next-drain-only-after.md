---
id: dcn-2611282046227426
slug: a-drive-begins-its-next-drain-only-after
date: 2026-11-28
---
2026-11-28 — A drive begins its next drain only after a drain that ended at a cap of its own, not after one that stopped on an outage or on origin, though spc-2611251810508418 step 4 names both. Grounds: every drive a person starts is bounded, and a bounded drive's move waits out an outage and origin inside the drain it works (DrainOptions.KeepWaiting): it refuses the move and waits rather than stopping, so no drain such a drive works ends on either, and a branch for them could run only on a result the move never returns. An unbounded drive, one re-executed from a release that passed no --until, ends on them as it did before. Reverse: if a bounded move ever stops a drain on an outage or on origin, restore a branch in loop.terminal.drainEnded that waits as the outage schedule does and begins the next drain, with a test that drives the real move to that stop.

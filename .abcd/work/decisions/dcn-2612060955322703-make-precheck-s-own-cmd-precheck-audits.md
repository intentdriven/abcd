---
id: dcn-2612060955322703
slug: make-precheck-s-own-cmd-precheck-audits
date: 2026-12-06
---
2026-12-06 — make precheck's own cmd/precheck-audits run adds the golden tests of every package changed since the merge base with origin's default branch (committed, uncommitted or untracked Go and testdata files); a golden test is one whose body, or a same-package function it calls, names a path under testdata. The lane is covered through precheck, which AGENTS.md has it run first, rather than through a second detector in its gated run; make preflight's early audits are unchanged, since its unit stage runs every test. Only TestABundleOfOneIsTodaysDrain's failure was changed to name its golden and regeneration command. Grounds: one detector, no list, seconds of extra time for a lane's change; the beside-preflight plan is already bounded by the narrow gate. Reverse by dropping selectGoldens from precheckSelection.

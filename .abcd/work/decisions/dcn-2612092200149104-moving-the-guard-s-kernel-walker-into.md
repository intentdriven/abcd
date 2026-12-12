---
id: dcn-2612092200149104
slug: moving-the-guard-s-kernel-walker-into
date: 2026-12-09
on_auto: true
---
2026-12-09 — Moving the guard's kernel walker into internal/fsutil, shared with occupancy.landing (stagewrite-1209 ruthless note 2), is deferred to iss-2612092200075962 rather than folded into the follow-up branch stagewrite-notes-1209. Grounds: the two copies differ on purpose at the 40-link cap, where guard refuses the walk and occupancy.CheckPath stops following links and joins the rest as names; sharing one walker means choosing what CheckPath does with a walk past the cap, a behaviour change in the hook every session's file tool passes through, not a move; it would also widen the change to two more reserved footprints (internal/fsutil, internal/core/occupancy) while the branch it stacks on is in preflight for the cut. The guard's copy is now pinned by direct tests of its edges (walkpath_test.go), so a change to it shows as a failure. To reverse: do the move under iss-2612092200075962, with a test for CheckPath on a link loop.

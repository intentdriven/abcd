---
schema_version: 1
id: "iss-2612022203551074"
slug: "a-drive-cannot-start-in-a-main-checkout"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "treat a run with no live driver and no heartbeat within its lease as abandoned for the fast-forward check (say so and let it go, as the drive's start already lets go a run no drain lists), name the command that frees each run that really is held, and add the two-case start test described here to the drive's start tests"
resolution: "A drive's start lets go, for its fast-forward, a run with no live driver or agent that has not moved within a day, saying so on one line and releasing any reservation it still records, and names, for each run that still holds the fast-forward, the act that frees it"
impact: fix
resolved_by:
  commit: "61800576c"
---

A drive cannot start in a main checkout that is behind origin and holds old run state, and nothing in its refusal says how to get past it. On 2 December (v0.18.0) the person typed abcd drain --drive in the main checkout, which was 1130 commits behind origin/main. The drive rightly refused to run with hooks that differ from origin's tip, but it also declined to fast-forward because it counted eight runs as having a lane in progress. Those runs date from 23 October to 21 November, no driver has touched them for weeks, and the drain's own state lists every lane as done or handed back. The remedy says to settle that and names no command, so the person is stuck: the only route is a hand pull, after which the drive may try to take up the month-old runs. Test that would have caught it: a drive start in a fixture checkout behind its origin with a stale run state (a lane marked in progress, no live driver, last heartbeat days old, worktree clean) must either let the dead run go with a stated reason and fast-forward, or refuse naming the exact command that frees each run; a second case with a live driver must still hold off the fast-forward.

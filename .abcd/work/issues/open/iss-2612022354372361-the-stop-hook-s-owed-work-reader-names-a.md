---
schema_version: 1
id: "iss-2612022354372361"
slug: "the-stop-hook-s-owed-work-reader-names-a"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "release-gate fixes, 2 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Read a branch an open checklist item marks as being built (an owner-ref to the branch on an item in the working state), a worktree with a live sub-agent's process in it, or a branch whose preflight runs or waits at the gate as in progress, report it as waiting on that rather than owed now, and count it as moved while its head or its run moves; and take a branch as another's base only where it holds a commit the default branch lacks and a commit the other branch did not itself bring in, so a lane cut from a branch is never read as that branch's base."
---

The stop hook's owed-work reader names a branch's preflight as owed now while a sub-agent the session started is still committing to that branch, and after two wakes with nothing moved it refuses to release the stop. The session then answers the same notice turn after turn with nothing to do until the sub-agent reports, as on 2 Dec for cutfix-a-1202 over about forty minutes.

## More evidence, 4 December

On 4 December, about 19:00 GMT, the reader named briefedit-pr1-1204's preflight as owed for well over an hour and refused to release the stop. Meanwhile four lane worktrees cut from that branch held uncommitted work from live builders. Two further faults showed.

- **A false stack.** The reader said briefedit-pr1-1204 is stacked on briefedit-s12-1204. In fact briefedit-s12-1204 was a lane branch just cut from an older commit of briefedit-pr1-1204, with nothing committed yet. A branch whose head is an ancestor of the other branch is not its base. The stack reading should need the base to hold a commit the stacked branch does not have.
- **The checklist does not count.** An open checklist item in the working state, with owner-refs to both branches, did not change the reading, so the remedy above is not yet built.

## More evidence, 16 December

Both faults showed again in one afternoon, with two bundles of finished lanes. The reader said a bundle's branch was stacked on a lane cut from it less than an hour earlier with nothing committed, and named its preflight as owed while that preflight was running and held the gate's queue. After two wakes it refused to release the stop, and in under an hour the session answered the same notice more than ten times with nothing it could start for that branch.

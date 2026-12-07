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
remedy: "Read a branch an open checklist item marks as being built (an owner-ref to the branch on an item in the working state) or a worktree with a live sub-agent's process in it as in progress, report it as waiting on its builder rather than owed now, and count it as moved while its head moves."
---

The stop hook's owed-work reader names a branch's preflight as owed now while a sub-agent the session started is still committing to that branch, and after two wakes with nothing moved it refuses to release the stop. The session then answers the same notice turn after turn with nothing to do until the sub-agent reports, as on 2 Dec for cutfix-a-1202 over about forty minutes.

## More evidence, 4 December

On 4 December, about 19:00 GMT, the reader named briefedit-pr1-1204's preflight as owed for well over an hour and refused to release the stop. Meanwhile four lane worktrees cut from that branch held uncommitted work from live builders. Two further faults showed.

- **A false stack.** The reader said briefedit-pr1-1204 is stacked on briefedit-s12-1204. In fact briefedit-s12-1204 was a lane branch just cut from an older commit of briefedit-pr1-1204, with nothing committed yet. A branch whose head is an ancestor of the other branch is not its base. The stack reading should need the base to hold a commit the stacked branch does not have.
- **The checklist does not count.** An open checklist item in the working state, with owner-refs to both branches, did not change the reading, so the remedy above is not yet built.

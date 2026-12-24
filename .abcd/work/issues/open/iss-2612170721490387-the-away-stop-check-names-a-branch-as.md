---
schema_version: 1
id: "iss-2612170721490387"
slug: "the-away-stop-check-names-a-branch-as"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "away run 17 Dec, stop hook"
origin: researcher-authored
production_mode: hand-written
remedy: "Have the owed-work check read the preflight run lock or the running preflight's log for the branch head, and report such an item as in progress (waiting on a running preflight) rather than owed, so it neither names it as the next step nor counts it toward the no-movement refusal."
---

The away stop check names a branch as needing its preflight while a preflight for that very head is already running in its worktree, and after two wakes it refuses the stop until the item moves. On 17 Dec keepanswer-1217's preflight was running at ef84929415 (started 07:12Z) and the check kept blocking each turn end with the same next step, which no session can take without breaking the one-preflight-at-a-time rule. The session has nothing to do but wait, and the check gives it no way to say so.

## Figures 2026-12-23, evening

On 23 December, from 15:13 to 16:37 GMT, the check named the full run as the missing step at every turn's end while the full run of that very head was going: five extra turns (measured). A session that believed it would have started a second run of the same head. The head already stands in the waiting command's arguments (`--preflight-state`). Asked for: look for a running full run of the head before naming one, and name that run and its stage instead.

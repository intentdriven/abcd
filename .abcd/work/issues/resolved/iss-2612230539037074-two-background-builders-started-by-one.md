---
schema_version: 1
id: "iss-2612230539037074"
slug: "two-background-builders-started-by-one"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "away run 23 Dec, two builds"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/defaults/rules.json"
remedy: "SCRATCH says that every agent a session starts shares the host's scratchpad, and that a working file an agent reads back, such as a commit message, goes in its own worktree's .abcd/.work.local/; the briefs rendered in internal/core/implement/loop/brief.go and issuebrief.go say the same, and that after each commit the builder reads the message back with git log -1 --format=%B, compares its subject and its Assisted-by, Refs and Resolves lines with what it meant, and makes a wrong commit again before anything is pushed; scratch_test.go and the brief tests pin it."
refines: [iss-2609091829549814]
resolution: "SCRATCH says every agent a session starts shares the host's scratchpad and that a file an agent writes and reads back stays in its own worktree's local tier; the intent, issue and bundle briefs say the same and have the builder read each commit message back and make a wrong commit again before anything is pushed."
impact: internal
resolved_by:
  commit: "fd56046d47153be69306680d190dbadd1e81693c"
---

Two background builders started by one session wrote their commit-message files into the host's shared session scratchpad under the same file name. One builder's message overwrote the other's, and one builder committed twice with another builder's message before it noticed and committed again. Nothing was pushed. The SCRATCH rule allows the host's scratchpad for a turn's throwaway files and does not say that every agent a session starts shares it, so two agents that choose one name collide. Two earlier records hold the same cause: iss-2609091829549814 (two agents chose one name for a copy they tested on) and iss-2611040712338963 (parallel stages reused one another's names).

## Grounds

- pursued: no builder commits with another builder's message; shown wrong by a commit whose subject or trailers belong to another lane

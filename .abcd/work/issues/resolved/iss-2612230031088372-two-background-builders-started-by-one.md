---
schema_version: 1
id: "iss-2612230031088372"
slug: "two-background-builders-started-by-one"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "away run, 23 Dec, parallel builders"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/defaults/rules.json"
related_issues: ["iss-2609091829549814", "iss-2611040712338963", "iss-2612230539037074"]
remedy: "Apply dcn-2612230037513028 to all six texts TestVerifierCopyGoesOutsideEveryWorkingTree (internal/core/lint/conventionsfile_test.go) holds to the verifier's-copy wording, which are AGENTS.md's verifier bullet, the CONCURRENCY domain in .abcd/rules.json, itd-193's protocol example, the principle the-users-directory-is-theirs.md, and the bundled SCRATCH and OPINIONS rules in internal/core/rules/defaults/rules.json, and to the release gate's hand-run procedure in .abcd/development/release-gate/README.md: widen the verifier's copy to every agent run (a directory of its own under ~/.abcd.noindex/<root-sha>/, which the agent creates with a mkdir that fails if the name exists, names in its brief and removes by exact path afterwards), drop the scratchpad exception for a same-turn copy, say the scratchpad is shared by all of the session's agents, and update that test and internal/core/rules/scratch_test.go to the new words; prove it with a record-lint banned token refusing the shared <scratch>/mut example; have abcd's lane briefs tell a builder to check each commit with git log -1; and resolve iss-2609091829549814 and iss-2611040712338963 in the same change."
resolution: "Every text that gives the rule now says that a copy, or anything else an agent writes to read back, goes in a directory of its own that the agent makes under the abcd home, never in the host's shared scratchpad, not even for one turn, while a file for a lane's own work, such as a commit message, stays in that lane's worktree tier (dcn-2612231137007899): AGENTS.md, the CONCURRENCY domain, itd-193, the users-directory principle, the bundled SCRATCH and OPINIONS rules and the release gate's procedure (f040222a31), and the brief a lane is given (63b0273ad4). record-lint refuses the shared example path, and the two older records of the same cause are resolved. The same event is iss-2612230539037074. The two helpers that collided on 24 December ran with the rule of an older release."
impact: internal
resolved_by:
  commit: "f040222a31"
---

Two background builders started by one session wrote their commit-message files into the host's scratchpad, which every agent of that session shares, and one overwrote the other's: on 23 Dec one builder committed twice with another builder's message before it noticed and recommitted the same tree (nothing was pushed). The SCRATCH rule says the scratchpad holds only the turn's throwaway files, but a builder's commit message is written in one step and read in the next, and the rule never says that every agent of the session shares that one folder. It allows a file for a worktree's own work in that worktree's tier, and names a place of its own for a verifier's copy only, with an exception that still sends a copy the same turn makes and discards to the shared scratchpad; no other agent that writes a file and reads it back has a place named. The same root cause is open twice already, for a verifier's copy (iss-2609091829549814) and for parallel release-gate stages (iss-2611040712338963), each of which proposed a place of its own (a private directory the agent makes for its copy, and a directory per stage named in each stage's brief) until this record's remedy replaced both with one place for all three. This record is the builder's case of it, and its remedy names one place for all three, so the ledger does not land three conventions for one hazard.

## Note, 24 December 2026, twelfth round

On 24 December two helpers of one session overwrote each other's script in the shared scratch folder, after the SCRATCH wording of iss-2612230539037074 had shipped in v0.19.2.

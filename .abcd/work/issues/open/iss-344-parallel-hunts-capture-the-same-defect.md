---
schema_version: 1
id: "iss-344"
slug: "parallel-hunts-capture-the-same-defect"
severity: "minor"
category: "architectural-insight"
source: "user-observation"
found_during: "hunt-A round-1 reconciliation"
remedy: "Build the draft itd-2612260936345078, so that a finding being filed is compared with other sessions' unlanded issues too; the proof is a test in which the match names a near-duplicate that a fixture's sibling worktree minted"
related_intents: [itd-2612260936345078]
---

Parallel hunts capture the same defect twice: iss-306 (hunt A round 1, landed late) and iss-339 (hunt B round 2) record the identical githubRemoteRe case-sensitivity bug, minted independently on unmerged branches invisible to each other. Collision-proof ids (itd-114) do not solve this class — it is the semantic sibling of the id collision, sharing the root cause that parallel minters cannot see each other's unmerged mints. Candidate rungs: a capture-time similarity check (itd-84's validator rung), hunt briefings that read open PRs' ledgers, or a shared mint registry as a side effect of itd-114's forge-backed option

## Remedy grounds (2026-09-29)

Why: abcd peers already enumerates what sibling worktrees hold, so the match needs a second input, not a new registry. Rejected: a shared mint registry through the forge, which ruling J12 (2026-09-29) parks as decide later for forge-backed numbering.

## Seen again 2026-12-24

One fault, a checklist field that older releases refuse, was filed twice within about a day: on 23 December, in a record that stood only on branches that had not landed, and on 24 December as iss-2612241552008275. So the match at filing did not name it. `abcd peers --list` did, three times, in a list of about 3,500 lines. The double came to light before a second fix was built. This speaks for the first answer to the question this record waits on: the match at filing also reads the records peers hold. iss-2612231150006766 asks for a search over the same branches, and one reader of those records could serve both.

## Note, 26 December 2026

Settled (dcn-2612260936408283): the product thinker wants a new finding compared with what other sessions have filed and not yet landed, as well as with this checkout's own. Nothing here waits for a decision now. What is left is the building, which the draft itd-2612260936345078 holds and nobody has planned. This record had been put off past v0.11.1 for want of that answer, so the deferral and its reason are removed.

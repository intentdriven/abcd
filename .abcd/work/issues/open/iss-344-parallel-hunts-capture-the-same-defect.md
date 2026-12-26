---
schema_version: 1
id: "iss-344"
slug: "parallel-hunts-capture-the-same-defect"
severity: "minor"
category: "architectural-insight"
source: "user-observation"
found_during: "hunt-A round-1 reconciliation"
remedy: "Build the draft itd-2612260936345078: the match at filing also reads the issues that other sessions hold on branches that have not landed, proven by a test in which a near-duplicate minted in a sibling worktree fixture is named by the match"
related_intents: [itd-2612260936345078]
---

Parallel hunts capture the same defect twice: iss-306 (hunt A round 1, landed late) and iss-339 (hunt B round 2) record the identical githubRemoteRe case-sensitivity bug, minted independently on unmerged branches invisible to each other. Collision-proof ids (itd-114) do not solve this class — it is the semantic sibling of the id collision, sharing the root cause that parallel minters cannot see each other's unmerged mints. Candidate rungs: a capture-time similarity check (itd-84's validator rung), hunt briefings that read open PRs' ledgers, or a shared mint registry as a side effect of itd-114's forge-backed option

## Remedy grounds (2026-09-29)

Why: abcd peers already enumerates what sibling worktrees hold, so the match needs a second input, not a new registry. Rejected: a shared mint registry through the forge, which ruling J12 (2026-09-29) parks as decide later for forge-backed numbering.

## Seen again 2026-12-24

One fault, a checklist field that older releases refuse, was filed twice within about a day: on 23 December, in a record that stood only on branches that had not landed, and on 24 December as iss-2612241552008275. So the match at filing did not name it. `abcd peers --list` did, three times, in a list of about 3,500 lines. The double came to light before a second fix was built. This speaks for the first answer to the question this record waits on: the match at filing also reads the records peers hold. iss-2612231150006766 asks for a search over the same branches, and one reader of those records could serve both.

## Note, 26 December 2026

The product thinker ruled that the match at filing also reads the issues that other sessions hold on branches that have not landed (dcn-2612260936408283), so this record no longer waits on a ruling. The work is the draft itd-2612260936345078, not yet planned. The deferral this record carried past v0.11.1, whose stated reason was the ruling owed, is taken off with it.

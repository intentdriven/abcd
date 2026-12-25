---
schema_version: 1
id: "iss-2612250401291874"
slug: "abcd-land-record-review-rests-on-refuses"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/delta.go"
remedy: "Record such a pair as waiting on that commit, and let the merge gate count it only once the commit is on origin's default branch, judged again there. A test records a pair over a join of an unlanded commit, sees the gate refuse it, pass it once the commit lands, and refuse it where another commit lands in its place."
refines: [iss-2611040337082034, iss-2610161639025702]
decision_needed: "May land record a delta pair over a join of a commit not yet on origin's default branch, to count only once that commit is on it?"
---

`abcd land --record-review --rests-on` refuses a delta pair over a join of a commit that is not yet on the default branch, so the review of a join of the merge queue's commit waits for the landing. The rule asks that a merge's second parent is already on origin's default branch (internal/core/landing/delta.go). On 24 December 2026 one session waited 45 minutes (reported).

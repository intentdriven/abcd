---
schema_version: 1
id: "iss-2612230708465714"
slug: "for-a-branch-stacked-on-another-the-stop"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "landing a lane-brief fix with the person away, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Where landing needs review receipts, have the stacked rule read them for the branch's head as it reads the preflight's, name the review first and the preflight after it. A test gives the check a stacked branch with neither receipt and finds the review named before the preflight."
refines: [iss-2610161639025702]
---

For a branch stacked on another, the stop check asks for the preflight and never says that a review is missing. The rule it applies (stacked in internal/core/autonomy/owedread.go) reads a review only for a lane of a run or a pull request with changes requested; a branch a session made itself, with no review receipt for its head, is said to need only the preflight. Landing needs both, and a review that asks for a change makes a new head, so a preflight run first is run again. A full preflight takes hours here and one checkout runs few at a time.

## Figures 2026-12-23, fifth round

A related wish for the same check: where a branch waits for its base and holds changes that no reviewer has read, suggest that reading in place of the full run. On 23 December one branch was read early by hand, with a note that the reading gave no receipt: two extra readings of about 3 and 6 minutes (measured) found small points while there was still time, against changes after the last approval that would have meant another full run of an hour or more (estimate).

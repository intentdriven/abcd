---
schema_version: 1
id: "iss-2612222313445941"
slug: "an-intent-lane-s-brief-never-offers-the"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "aligning abcd with current best practice on specifications and agents, 22 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/brief.go"
remedy: "Print the hand-back in the intent lane's brief as the issue lane's brief does, bounded to a spec that contradicts itself, the code or a decision in force; anything merely unsettled stays the implementer's to settle. A test finds the hand-back and its kinds in a rendered intent brief."
resolution: "An intent lane's brief now says when to hand the work back: only where the record contradicts itself, the code at the lane's base, a decision in force or a rule the conventions state. It lists the two kinds that fit an intent's step and shows the receipt's field; what the record only leaves open stays the implementer's to settle."
impact: fix
---

The brief for an intent's lane never says the implementer can hand the work back. An issue lane's brief explains the hand-back and lists its kinds (internal/core/implement/loop/issuebrief.go), while the intent lane's brief (renderBrief in internal/core/implement/loop/brief.go) tells the implementer to settle whatever the record leaves open and gives a receipt shape with no hand-back. The receipt reader already takes one from an intent lane (internal/core/implement/loop/receipt.go, takeHandBack), so an implementer who finds that the spec contradicts itself or the code can only build something and explain it in the report, and the fault is met by the reviewers or the audit after the build.

## Grounds

- pursued: a lane that meets a contradiction hands the work back before building, so a person replans it; shown wrong if lanes hand back points the record only left open, or still build one side of a contradiction and explain it in the report

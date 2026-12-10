---
schema_version: 1
id: "iss-2612090850190295"
slug: "when-the-lane-preflight-fails-on-the"
severity: "major"
category: "bug"
source: "agent-observation"
found_during: "autonomous build run-2612090107083784"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "When the lane preflight fails at the landing head, implement step opens a fix round on the lane (brief naming the failing preflight log), takes the fix commit on top through a review round of its own, re-cuts the records commit above it, and asks for a preflight receipt at the new head; and the validate stage runs the lane's gated tests against the landing commit before handing it to preflight, so a test that depends on the intent's status folder fails in the loop, not at the gate"
refines: [iss-2611011943357182]
resolution: "A preflight that fails at a lane's landing head now opens a fix round on the lane: the failure is noted with its output, by the drive on its own preflight or by implement step --preflight-failed <log>; the landing's next step hands a fresh implementer a brief naming that output and the landing head, the fix goes on top of the records commit (kept, not re-cut, dcn-2612091934560186) through a round of its own, and the push asks for a receipt at the new head. The validate-stage half is deferred to iss-2612091937119043 (dcn-2612091937205607)."
impact: fix
---

When the lane preflight fails on the build loop's own landing commit, the run dead-ends: implement step refuses any branch past the landing head, and offers no fix round, so an unattended run cannot land the lane. Seen on run-2612090107083784 (itd-50): the landing commit moved itd-50 from planned/ to shipped/, a test the lane added read planned/ only, the preflight failed, and the one-line test fix committed on top was refused with restore the branch to that head. The lane was landed by hand outside the loop, from a second worktree, as PR #2048.

## Grounds

- pursued: a lane whose preflight fails on its own records commit lands through a fix round with no hand work; shown wrong if implement step still refuses or waits at the push after the failure is noted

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
---

When the lane preflight fails on the build loop's own landing commit, the run dead-ends: implement step refuses any branch past the landing head, and offers no fix round, so an unattended run cannot land the lane. Seen on run-2612090107083784 (itd-50): the landing commit moved itd-50 from planned/ to shipped/, a test the lane added read planned/ only, the preflight failed, and the one-line test fix committed on top was refused with restore the branch to that head. The lane was landed by hand outside the loop, from a second worktree, as PR #2048.

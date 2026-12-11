---
id: dcn-2612111200261008
slug: every-critical-blocks-a-release-cut-and
date: 2026-12-11
door: two-way
risk: low
reverse: "Record a later ADR that names which criticals an agent may clear, and narrow rule 1 of adr-2612111049468239, invariant 34 and the criteria of itd-2612111051111897 to match, citing this decision."
on_auto: true
---
2026-12-11 — Every critical blocks a release cut, and only the person may clear it. A record graded critical, in any category and whoever graded it (the technical facilitator, an agent or the capture itself), refuses every release cut while it stands, however long ago it entered (the standing-backlog exemption does not apply to it); a security major is held the same way. Only the person, by their own act at their terminal, may clear such a record, and clearing covers deferring it, recategorising it, grading it down, resolving it without a landed fix, and closing it as wontfix. A landed fix is a commit on the default branch that the RS001 gate accepts as resolving the record. Applied to adr-2612111049468239, brief invariant 34 and itd-2612111051111897. Grounds: the round-3 reviews of records-1211b found that a critical outside the security category that no facilitator had graded fell under no rule, so it was looser than a non-security major, and that a resolve with no fixing commit cleared a block only by effect; one rule for every critical closes both gaps.

---
id: dcn-2612111200261008
slug: every-critical-blocks-a-release-cut-and
date: 2026-12-11
door: two-way
risk: low
reverse: "Record a later ADR that names which criticals an agent may clear, and narrow rule 1 of adr-2612111049468239, invariant 34 and the criteria of itd-2612111051111897 to match, citing this decision."
on_auto: true
---
2026-12-11 — Every critical blocks a release cut, and only the person may clear it. A record graded critical, in any category and whoever graded it (the technical facilitator, an agent or the capture itself), refuses every release cut while it stands, however long ago it entered (the standing-backlog exemption does not apply to it). A security major shares only who may clear it: it keeps the standing-backlog exemption, so it blocks a cut, as a major does today, only when it entered since the anchor. Only the person, by their own act at their terminal, may clear such a record, and clearing covers deferring it, recategorising it, grading it down, resolving it without a landed fix, and closing it as wontfix. A landed fix is a commit on the default branch that moves the record into resolved/ and that the RS001 gate accepts as resolving it; for a record in the embargo store it is the recorded fix commits, every one reachable from the commit being cut (dcn-2612111216234553). Applied to adr-2612111049468239, brief invariant 34 and itd-2612111051111897. Grounds: as first drafted, adr-2612111049468239 left a critical outside the security category that no facilitator had graded under no rule, so it was looser than a non-security major, and let a resolve with no fixing commit clear a block by effect alone; one rule for every critical closes both gaps.

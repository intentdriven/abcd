---
schema_version: 1
id: "iss-2612112144233474"
slug: "a-resumed-build-verifies-a-landed-line"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "review of the resume-1211 fix round"
origin: researcher-authored
production_mode: hand-written
found_at: "the resumed build's landed-line check in the implement loop"
remedy: "Add one case each to the resume-landed tests: a seventeen-id line, a branch named like a seven-character hex id pointing elsewhere, an ambiguous abbreviation, and a good id beside a bad one; each must keep the lane and its step."
---

A resumed build verifies a landed line before dropping a lane, but four of verifyLanded's guards have no test of their own: the cap of sixteen ids, the check that a resolved commit begins with the given id (so a ref named like a short hex id is refused), an ambiguous abbreviation, and a line naming one good id and one off the default branch. Each fails safe, keeping the lane, so nothing would catch a regression that loosened one. Raised by the first reviewer of resume-1211 at 1e9b5b684.

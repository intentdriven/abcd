---
schema_version: 1
id: "iss-2612191313450933"
slug: "the-findings-count-and-the-cap-disagree"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "run-2612190544023730 lane-2 round 3 security review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/findings.go"
remedy: "Give the findings count the cap's end-of-section rule, so an indented heading under Findings no longer ends the section for the count (the cap's wider reading is deliberate and wins; never narrow the cap), and test that an untagged finding after an indented heading is counted and held by both."
---

The findings count and the cap disagree on an indented heading. The loop's findings-section reader (eachSectionLine in internal/core/implement/loop/findings.go) ends a reviewer's Findings section at an indented heading such as two spaces then '## Notes', while the cap reader in capdefer.go reads on past it, so the cap can hold a lane on findings the recorded count leaves out. Only a reviewer's own return can carry the line, and the code behaved this way before the review-sheet work moved the reader; found by the Opus security review of round 3 of lane-2 of run-2612190544023730.

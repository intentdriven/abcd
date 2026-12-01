---
schema_version: 1
id: "iss-2609300536230889"
slug: "abcd-decide-writes-an-empty-record-an"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "teachingprep-autonomous-run-2026-09-23"
origin: researcher-authored
production_mode: hand-written
resolution: "Fixed by ec5d1cad4, first released in v0.15.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.15.0
resolved_by:
  commit: "ec5d1cad417965a6c3d17ebb877d9f2079655f68"
---

abcd decide writes an empty record: An unattended run then filled each record and wrote the matching DECISIONS.md line by hand, 262 times. One verb should write the proposed decision record and its DECISIONS.md line together.

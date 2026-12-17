---
schema_version: 1
id: "iss-2612171112330697"
slug: "a-copy-whose-unattended-scoring-never"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/resume.go"
remedy: "Record a scoring attempt that reached no outcome so the copy stops counting as scorable after the resume that tried it (or after a fixed number of tries), and mirror scoreByAbcd's preconditions in scorableUnattended."
---

A copy whose unattended scoring never reaches an outcome stays scorable, so its run never counts as finished and every resume reruns the check to its deadline. scorableUnattended also does not mirror scoreByAbcd's preconditions (no status, a tree digest, the same check), so a copy failing those loops the same way.

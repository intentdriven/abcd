---
schema_version: 1
id: "iss-2610230851451788"
slug: "27-implement-md-361-says-three-sub-verbs"
severity: "minor"
category: "documentation"
source: "review-followup"
found_during: "v0.15.2 release review"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/27-implement.md"
remedy: "Correct the count to four."
refines: [iss-2609091956001547, itd-2609201916151817]
resolution: "Fixed by f8de4f61c, first released in v0.16.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.16.1
resolved_by:
  commit: "f8de4f61c5543c1fc33db5a8540bde03eb59cdc0"
---

27-implement.md:378 says three sub-verbs drive the loop, then describes four, and the binary ships four (status, step, receipt, record).

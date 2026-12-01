---
schema_version: 1
id: "iss-2611070737236155"
slug: "commands-implement-md-says-a-failed-save"
severity: "minor"
category: "documentation"
source: "user-observation"
found_during: "follow-up list from a release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/implement.md"
remedy: "Reword the page to say the hold lasts only while a renewal runs."
resolution: "Fixed by 81d996889, first released in v0.17.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.0
resolved_by:
  commit: "81d996889fe2b22e862a9331a0365f1f96556a4f"
---

commands/implement.md says a failed save holds the lane and the claims; under a stop that holds only while something renews it.

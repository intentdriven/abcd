---
schema_version: 1
id: "iss-2610252215217559"
slug: "06-delivery-readme-md-10-gives-the-build"
severity: "nitpick"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S12"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/06-delivery/README.md"
remedy: "Rewrite the row as 'The dependency order of the build milestones and what each stood up'."
resolution: "Fixed by 333216ac7, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "333216ac78adf8cd9257e2b6a2fc17a93a50ff36"
---

06-delivery/README.md:10 gives the build sequence as 'MVP → the companion harness → Claude Code'. 01-build-sequence.md has milestones 0-6 and no such order.

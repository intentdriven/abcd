---
schema_version: 1
id: "iss-2610252215183541"
slug: "the-press-release-s-out-of-scope-line"
severity: "nitpick"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S12"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/01-press-release.md"
remedy: "Replace the count at 01-press-release.md:33 with the pointer alone."
refines: [iss-2609091956001547]
resolution: "Fixed by 45b6f5594, first released in v0.16.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.16.0
resolved_by:
  commit: "45b6f5594baef9dd89b41639654537d058df4a41"
---

The press release's out-of-scope line hand-counts '13 more items' against a generated list of 119 drafts whose own page says it is not hand-counted.

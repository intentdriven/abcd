---
schema_version: 1
id: "iss-2610252214535837"
slug: "19-identity-md-41-48-reproduces-abcd-s"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/19-identity.md"
remedy: "Use an illustrative block with a reserved example name, or point at 01-product/README.md:3."
resolution: "Fixed by 38bbe70c8, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "38bbe70c8039b9e40cbaed8fd6da74c80aa8ed04"
---

19-identity.md:41-48 reproduces abcd's canonical identity block verbatim, a second copy of the tagline that no registered surface check covers, in the chapter about keeping one copy.

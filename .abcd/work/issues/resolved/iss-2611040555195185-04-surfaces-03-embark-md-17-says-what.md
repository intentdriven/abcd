---
schema_version: 1
id: "iss-2611040555195185"
slug: "04-surfaces-03-embark-md-17-says-what"
severity: "minor"
category: "inconsistency"
source: "user-observation"
found_during: "the v0.16.1 release gates"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/03-embark.md"
remedy: "Add the lessons to the callout."
refines: [iss-2610151422058515, iss-2609091956001547]
resolution: "Fixed by 16ee4f7ec, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "16ee4f7ecaee91cd094263ebad11b22f79416452"
---

04-surfaces/03-embark.md:17 says what ships is the unpack and the probe. abcd embark also ships lessons (abcd embark --help), which the chapter's own table at :41 and bullet at :57 record as shipped.

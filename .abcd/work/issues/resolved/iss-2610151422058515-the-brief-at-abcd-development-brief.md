---
schema_version: 1
id: "iss-2610151422058515"
slug: "the-brief-at-abcd-development-brief"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "v0.14.2 release review, iss35 brief-surface crosscheck, content commit 87513ff33"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/03-embark.md"
remedy: "Rewrite .abcd/development/brief/04-surfaces/03-embark.md:17 to match the shipped surface: Three embark sub-verbs ship: `abcd embark --help` lists from, lessons and probe; the chapter's own Sub-verbs table (line 42) and generated appendix list `lessons` as shipped too. The callout's enumeration omits `embark lessons`."
resolution: "Fixed by 16ee4f7ec, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "16ee4f7ecaee91cd094263ebad11b22f79416452"
---

The brief at .abcd/development/brief/04-surfaces/03-embark.md:17 says: "What ships is the unpack and the probe" — the shipped-surface callout enumerates two sub-verbs. The shipped surface differs: Three embark sub-verbs ship: `abcd embark --help` lists from, lessons and probe; the chapter's own Sub-verbs table (line 42) and generated appendix list `lessons` as shipped too. The callout's enumeration omits `embark lessons`. (v0.14.2 release crosscheck, false-claim, raised by opus in a02.)

---
schema_version: 1
id: "iss-2610262031524510"
slug: "the-personas-page-forbids-generic"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 189 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/05-personas.md:5"
remedy: "Ruled 2026-10-27, the recommended answer accepted (dcn-2610271112330536): May a press-release quote be attributed to one of abcd's own roles ('a product thinker', 'a technical facilitator') instead of a registry persona? Answers: (a) yes, amend 05-personas.md and itd-79; (b) no, rewrite every such quote to the registered name. Recommended (a): 'a product thinker' is one of the framework's two named roles and about 47 intents already do this."
related_intents: [itd-2609221009495079]
finding_ref: cfk-01ae78f50d7e3022
resolution: "Fixed by 4df597146, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "4df597146abbdf7b795918df2728b0e1b152b843"
---

The personas page forbids generic, unnamed quote attributions, but itd-2609221009495079's quote is credited to 'a product thinker'.

A premise contradiction (severity nitpick) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/05-personas.md:5` — "never use generic "a hypothetical user" phrasing (loses voice)"
- End B: `.abcd/development/intents/planned/itd-2609221009495079-abcd-s-typed-judgements-can-run-through.md:24` — "said a product thinker reading a run's cost"

05-personas codifies that press-release quotes use named placeholders from the registry, picked by role, and never generic phrasing, because that loses voice. itd-2609221009495079's press-release quote is credited to 'a product thinker' with no registered name.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 189.

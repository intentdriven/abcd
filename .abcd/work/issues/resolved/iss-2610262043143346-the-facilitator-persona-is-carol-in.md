---
schema_version: 1
id: "iss-2610262043143346"
slug: "the-facilitator-persona-is-carol-in"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 1124 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-115-abcd-managed-repos-merge-prs-without-the.md:29"
remedy: "itd-115 line 29: change 'said Carol, a facilitator' to 'said Nia, a facilitator'"
related_intents: [itd-115, itd-120]
finding_ref: cfk-e87b36002a8c58fd
refines: [iss-371]
resolution: "itd-115 credits its facilitator quote to Nia, the registry's facilitator (ruling dcn-2612080923545653)"
impact: internal
resolved_by:
  commit: "3764ae11af36089601fa6711426a7ef5cfbd667e"
---

The facilitator persona is Carol in itd-115 and Nia in itd-120.

A naming conflict (severity nitpick) found by the cross-document consistency pass.

- End A: `.abcd/development/intents/drafts/itd-115-abcd-managed-repos-merge-prs-without-the.md:29` — "said Carol, a facilitator"
- End B: `.abcd/development/intents/shipped/itd-120-a-resolved-issue-points-at-what-fixed-it.md:23` — "says Nia, facilitator"

Under the persona registry rule the role's registered name is used, so the facilitator has one name. itd-115 attributes its quote to 'Carol, a facilitator'; itd-120 (and itd-121) attribute theirs to 'Nia, facilitator'. Two names are in use for one role.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 1124.

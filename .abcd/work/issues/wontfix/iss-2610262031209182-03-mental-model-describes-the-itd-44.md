---
schema_version: 1
id: "iss-2610262031209182"
slug: "03-mental-model-describes-the-itd-44"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 116 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/03-mental-model.md:74"
remedy: "Edit 03-mental-model.md (the fourth-capture-verdict paragraph): mark the itd-44 classifier as staged, a draft not yet planned, matching the out-of-scope list and the naming register."
finding_ref: cfk-69e39ea08041a000
wontfix_reason: "Duplicate of iss-2610252215189954, which carries the finding; checked against main at 6f268a0 on 2026-12-01."
duplicates: [iss-2610252215189954]
---

03-mental-model describes the itd-44 capture-time classifier as running; 03-out-of-scope lists itd-44 as an uncommitted draft.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/03-mental-model.md:74` — "The capture-time classifier (`intent classify-capture-kind`, itd-44) recognises this signature"
- End B: `.abcd/development/brief/06-delivery/03-out-of-scope.md:54` — "`itd-44` — A Capture-Time `decision` Verdict That Routes Infrastructure Choices Into The Existing ADR Store"

03-mental-model states in the present tense, with no staged mark, that 'The capture-time classifier (`intent classify-capture-kind`, itd-44) recognises this signature' and emits a decision verdict that routes capture to the ADR store. 03-out-of-scope lists itd-44, the capture-time decision verdict, in the drafts/ corpus, the uncommitted bench of work not yet under way. A classifier cannot both be current behaviour and the subject of an intent that has not been planned.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 116.

## Grounds

- declined: Duplicate of iss-2610252215189954, which carries the finding; checked against main at 6f268a0 on 2026-12-01.

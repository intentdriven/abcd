---
schema_version: 1
id: "iss-2610262031278962"
slug: "the-framing-chapter-already-exists-under"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 132 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/06-framing.md:3"
remedy: "Ruled 2026-10-27, the recommended answer accepted (dcn-2610271112330536): Is itd-143 delivered, since the chapter 06-framing.md and the lifeboat mapping row exist, or does it stay a draft narrowed to its remainder? Answers: (a) ship it and carry criterion 3 (interview landing) to itd-142; (b) keep it a draft, rewritten to what is unbuilt. Recommended (a): criteria 1, 2 and 4 are met by the tree and the mapping, and criterion 3 depends on itd-142's interview, which this intent says it does not own."
finding_ref: cfk-a347d173fe8b7906
---

The framing chapter already exists under 01-product/; 03-out-of-scope lists itd-143, which promises that chapter, as work not yet under way.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/06-framing.md:3` — "The macro-why home: the frame the project reasons inside"
- End B: `.abcd/development/brief/06-delivery/03-out-of-scope.md:90` — "`itd-143` — The brief gains a framing chapter under 01-product/"

06-framing is the chapter itself: 'The macro-why home: the frame the project reasons inside', opening with a construal. 03-out-of-scope lists '`itd-143` — The brief gains a framing chapter under 01-product/', with the matching brief-lifeboat mapping row, on the drafts/ bench of uncommitted later work. The chapter cannot both be in the brief and be the deliverable of an intent that has not entered work.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 132.

Carried over from iss-2610262031376538 when it was closed as a duplicate: itd-143's own scope (drafts/itd-143-the-brief-gains-a-framing-chapter-under.md:47) still says the new section's position and filename are fixed at the planning interview, while the product chapter's index (01-product/README.md:29) already lists 06-framing.md as the macro-why home. The ruling above settles this end too. The consistency pass of 2026-10-26 filed it as finding 155 (cfk-d732acde039dc375). iss-2610262034068157, closed earlier as a duplicate of iss-2610262031376538, rests on this record now.

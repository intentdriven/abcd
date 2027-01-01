---
id: itd-2612311747126330
slug: abcd-holds-to-the-promises-a-person
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: major
impact: additive
origin: researcher-authored
production_mode: hand-written
blocked_by: [itd-2610161621364075]
related_issues: [iss-2701011750421797]
---

# abcd holds to the promises a person accepted

## Press Release

> abcd holds to the promises a person accepted. When you accept an intent's acceptance criteria, abcd keeps that list, numbered, in its first wording, where any later edit shows. Before the intent ships, abcd compares each accepted criterion with what the record now says: the same, different or gone. Where one is different or gone and your yes to that change is not on record, the work can still land and be released, and the intent stays planned with that criterion in view, delivered in part. Every count starts from the accepted list and shows two facts apart: whether the accepted wording was met, and whether the words changed.

## Why This Matters

[adr-2609151513118583](../../decisions/adrs/2609151513118583-an-intent-owns-one-or-more-specs-and-it.md) rules that delivery never rewrites an intent, and it rejects both narrowing the criteria and splitting the unmet ones off into another intent. Brief invariant 17 says an intent stands as written, and commands/build.md says criteria are a person's. Nothing checks any of it.

Three intents now shipped departed from that rule when their work was found not to meet a criterion: itd-50 had two criteria moved to another intent (dcn-2612090409472166), itd-2610240823055889 had its question budget changed (dcn-2610241228598485, dcn-2611201429114791, dcn-2612111428163372) and itd-2611041636196213 had a criterion narrowed (commit 7207a5bd99). Each change is on record, and no count of met criteria shows it: the audit of itd-50 counts three criteria of three, that of itd-2611041636196213 eight of eight, and itd-2610240823055889 is not yet audited.

A comparison of the record's history on 31 December 2026, ignoring spacing and link targets, found that of 180 intents ever shipped the criteria of 64 differ somewhere after planning. That count does not separate departures from the person's own decisions or harmless edits, which is why a reader cannot either.

Two intents show the form this asks for: itd-2610222215485265 keeps a criterion's first wording with a dated note under it, and itd-2611150636498012 strikes a moved criterion through, keeps its number and names where it went.

The fault is known elsewhere. A study of trials published in journals that endorse a reporting standard asking for outcome changes to be declared found that [58 of 67 reports needed a correction](https://doi.org/10.1186/s13063-019-3173-2). Holding changes against a kept baseline is established practice in [requirements management](https://swehb.nasa.gov/spaces/SWEHBVC/pages/50888907/SWE-053+-+Manage+Requirements+Changes).

## Mechanism

We expect a kept first wording and a comparison before shipping to stop a promise changing unnoticed, because the change is then in front of the person at the moment it would otherwise count as delivery, and needs no reader to remember the earlier words. The claim is shown wrong if an intent ships under this with an accepted criterion different or gone and no yes on record, or if the yes is asked so often for harmless edits that it is given without reading.

## Scope Conditions

- Intents whose acceptance criteria a person accepted as a list of Given-When-Then bullets.
- The comparison sees changed words, not changed meaning: the same words read more loosely, or a changed definition elsewhere, pass it.
- A yes given from an account that a person and agents share is no proof the person gave it.
- A list no person accepted says so, and an intent older than this says that no accepted list was kept.

## Acceptance Criteria

- **Given** a draft whose criteria a person accepts, **when** the acceptance is recorded, **then** abcd keeps that list, numbered, in its first wording, and a later edit to the kept list shows as a change.
- **Given** a planned intent with an accepted criterion whose words differ, or which is gone, and no yes of the person to that change on record, **when** its last spec closes, **then** the work can land and be released, the intent stays in planned, and the output names the criterion and says it is delivered in part.
- **Given** the same change and a ruling in which the person saw both wordings and agreed, **when** the last spec closes, **then** the intent can ship, wherever the person gave that ruling.
- **Given** a change made while the person was away, **when** the last spec closes, **then** a decision recorded in that time does not count as the person's agreement.
- **Given** a change to spacing or to a link target alone, **when** the comparison runs, **then** it is not listed; any other change is.
- **Given** an intent with an accepted list, **when** its audit runs, **then** the audit judges the accepted wording, and every count of met criteria starts from that list and shows separately whether the accepted wording was met and whether the words changed.
- **Given** an agent's reason for a change, **when** it is shown to the person, **then** it is shown as the agent's claim.
- **Given** an intent with no accepted list, or a list no person accepted, **when** its counts are shown, **then** they say so.

## Open Questions

- resolved: What happens to the three intents above: back to planned, first wording restored with a note, or left as they are with the person's yes recorded. Answered 2027-01-01: they stay shipped, with the first wording restored and a dated note ([dcn-2701011734478773](../../../work/decisions/dcn-2701011734478773-the-product-thinker-ruled-that-criteria.md), [dcn-2701011734481437](../../../work/decisions/dcn-2701011734481437-the-product-thinker-ruled-on-criterion-5.md), [dcn-2701011734488331](../../../work/decisions/dcn-2701011734488331-the-product-thinker-ruled-that-criterion.md)).
- On which surface the person sees both wordings and answers.
- How this meets itd-2612010758290896 (a verdict per criterion at each release cut), itd-2612090409554137 (a build that cannot meet an intent hands it back) and iss-2612230851210885 (criteria under a sub-heading are not counted).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

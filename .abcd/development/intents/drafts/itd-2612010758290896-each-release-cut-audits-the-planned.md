---
id: itd-2612010758290896
slug: each-release-cut-audits-the-planned
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-165]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Every unmet acceptance criterion is listed at each release cut

## Press Release

> At each release cut, abcd audits every planned intent whose work changed since the last tag and records in that intent a verdict for each of its acceptance criteria, with the evidence the auditor read and the tag it was judged at. `abcd intent criteria --unmet` then lists every criterion across the record that is not yet met, intent by intent, so the next piece of work starts from a list instead of a reread of every intent and the code behind it. A criterion the previous cut judged met and this cut judges not met has regressed: it is filed in the issue ledger as a defect, linked to its intent and criterion, once, however many later cuts find it again. A criterion that was never met is unfinished work and stays in its intent.
>
> Iris, a product thinker, reads the list after a cut and sees which planned intents are one criterion from shipping and which have drifted from what they promised. Nia, a facilitator, hands one intent's unmet criteria to a build, and the regressions reach the drain like any other defect.

## Why This Matters

> Today the intent-auditor judges acceptance criteria only when a spec closes and its intent ships. A planned intent whose work lands across many changes carries no verdict until that close, so what is met and what is not is found by rereading the intent and the code, and on the default branch at 6f268a0 the 45 planned intents hold about 546 Given/When/Then lines between them. Once an intent ships, nothing judges its criteria again, so a criterion that stops holding has no detector unless someone notices. The audit is model work over the tree, not test compute, so the cut, which already reads the whole record for the changelog, the findings gate and the docs-fidelity review, is a cheap place to keep the list current.

## Mechanism

We expect a per-cut audit to keep the unmet list current because the auditor already returns a per-criterion verdict with file-and-line evidence for a shipping intent (`abcd intent audit`, ingested into the intent's `## Audit Notes`), and the cut is the one point in a cycle where every change since the last tag is known. The claim is shown wrong if a criterion met between two cuts still shows as unmet after the second, or if, on inspection, more than a small share of the criteria the list shows as unmet turn out to be met, so that the list is too often wrong to act on.

## Scope Conditions

- Intents whose acceptance criteria are Given/When/Then bullets the auditor can judge against the tree.
- A host, or a configured route, that runs the intent-auditor at the cut. The audit is host-delegated, so a cut with no auditor lists the intents it could not judge as unaudited, never as met.
- A record the size of abcd's own: tens of planned intents and hundreds of criteria at one cut.

## Acceptance Criteria

- **Given** a planned intent whose work changed since the last tag, **when** a release cut runs, **then** the cut asks for an audit of that intent and, once the verdict is ingested, the intent's `## Audit Notes` carries a verdict for each of its criteria with the evidence and the tag it was judged at.
- **Given** a planned intent whose work did not change since the last tag, **when** the cut runs, **then** it is not audited again and its last verdicts stand, each still naming the tag it was judged at.
- **Given** intents whose Audit Notes carry verdicts, **when** a person runs `abcd intent criteria --unmet`, **then** every criterion whose latest verdict is `NOT_MET` is listed by intent with its verdict, the tag and the evidence; a criterion judged `INCONCLUSIVE` or never judged is listed apart as not judged; `MET` and `MET_WITH_CONCERNS` are left out; and `--json` carries the same rows.
- **Given** a criterion judged `MET` or `MET_WITH_CONCERNS` at the previous cut, **when** this cut judges it `NOT_MET`, **then** one issue is filed naming the intent and the criterion, and a later cut that judges it `NOT_MET` again adds to that issue instead of filing another.
- **Given** a criterion judged `NOT_MET` at the previous cut and at this one, **when** the cut runs, **then** no issue is filed: it stays in the intent and on the list.
- **Given** a criterion whose words changed since its last verdict, **when** the list is rendered, **then** that verdict is shown as stale, not as current.
- **Given** a cut at which no auditor runs, or one that runs for only some of the intents asked, **when** the cut completes, **then** the intents not judged are listed as unaudited for that tag and nothing about them is reported as met.
- **Given** unmet, unaudited or regressed criteria at a cut, **when** the cut runs, **then** the cut is not refused on the criteria's account, and the cut's summary states how many of each there are; an issue filed for a regression is a ledger record like any other, and the cut's findings check judges it by its severity.

## Decisions

Settled on 2026-12-01, when the product thinker chose among three shapes (status kept in the intent, an issue per unmet criterion, or a report per release):

1. **A criterion's status lives in its intent.** The verdicts go into the intent's Audit Notes and the list is derived from them; no new record family holds them.
2. **Only a regression becomes an issue.** A criterion that was met and is now unmet is a defect and goes to the ledger; one never yet met is unfinished planned work and stays in its intent, so the ledger is not filled with work that was never done.
3. **List, never refuse.** As with the owed fidelity reviews (itd-2609150819445595, decision 1), the count is shown and the work is listed; the cut does not block on it.

## Open Questions

- How "changed since the last tag" is decided: the spec's footprint, the paths the intent's criteria name, or auditing every planned intent at every cut.
- Whether shipped intents are audited again, and how often: all of them at each cut, those whose code changed, or a rotating sample.
- Criterion identity. Verdicts name criteria by position (`ac-1`, `ac-2`), which shifts when a criterion is inserted; a verdict carried from one cut to the next needs an identity that survives edits, which itd-165's fingerprint addresses for the regression record.
- Whether the audit runs inside `launch ship` or as a step the cutting session runs before it, since the audit is host-delegated and spends model tokens.
- Where the release-level counts land: the release page, the reflection seed (`abcd reflect`), or both.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

---
id: itd-2701011259527572
slug: when-an-approved-plan-still-rests-on-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609212137128014, itd-2610040822131032]
severity: minor
origin: researcher-authored
production_mode: hand-written
related_intents: [itd-2612030715435652]
---

# A trial build settles the guess an approved plan rests on

## Press Release

> A plan someone has approved can still lean on a question that no amount of reading will answer. abcd answers it first, with the least building that will. The plan says what the open point is. Where the person has earlier turned trials on and set what one may use, abcd builds in a lab just enough to find out: a single step, a single interface or one real input, and the whole thing from end to end only when the doubt is about the pieces working together. Nothing written for the trial reaches the project, and the agent that does the real build never sees it. What is handed back is a short list of what was found, with the evidence. Technical ones are written into the spec, where the agent that builds will have them. What would alter the promise is taken back to the one who approved it. A plan may well leave nothing of this kind open, which is ordinary, and then there is no trial.

## Why This Matters

Approval does not show that an assumption holds. If the full build is where it fails, the cost is at its highest: the code has grown around it, and the promise may have to change. Trying the doubtful piece by itself finds this out early. Because the code of the trial is thrown away, the builder works from the spec and the findings and inherits no rough draft.

abcd already has labs where a trial runs apart from the project (itd-2609212137128014), and a principle that prefers a run to an argument (`prefer-the-experiment-to-the-inference`). itd-2612030715435652 has abcd test claims with its own tools before it gives advice; this draft takes up what is still unsettled after a plan has been approved and can only be settled by building.

It leans on one thing that is not built. The lab verbs cover the stages of a lab, but having abcd take one from its question to its result without someone working each stage by hand is only drafted so far (itd-2610040822131032), and the trial described here needs that.

The draft also draws a line round a broader idea, that the way from plan to build may use abcd's own tools as stages. A trial is one such stage. Approving, capping what is spent, making something public and the checks that gate a change are never handed to one.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

These are proposals written when the draft was filed. The product thinker has not confirmed them.

- **Given** an approved plan naming a point only building can decide, with trials switched on and a budget set by the person in advance, **when** the build is due, **then** a lab trial settles the point before any builder starts.
- **Given** the doubt sits in a single step, interface or input, **when** the trial is shaped, **then** that alone is built; the parts are built together only when the doubt is about their combination.
- **Given** trials are off or no budget exists, **when** a plan names such a point, **then** abcd runs nothing and reports the point as still open.
- **Given** the budget runs out first, **when** the trial ends, **then** abcd reports the point as still open.
- **Given** a plan with nothing of the kind, **when** the build is due, **then** no trial happens and no gap is reported.
- **Given** a trial has finished, **when** the real build begins, **then** neither the project nor the builder's material holds any of the trial's code, and the return is a handful of findings, each with what supports it.
- **Given** a finding of a technical kind, **when** the trial hands it over, **then** it is entered in the spec and passed on to whoever builds.
- **Given** a finding under which the promise would have to differ, **when** it comes back, **then** the approver gets it, and the promise stays as it is until they say.
- **Given** any trial result, **when** it is used, **then** no approval, spending cap, publication or gate is skipped or counted as met because of it.

## Open Questions

- May the real input a trial is run on be private, or come from outside the project? If it may, what keeps its content out of the findings, out of a spec that is published and out of what the builder is instructed to do?
- A finding is either a technical matter or a change to the promise. Who makes that call?
- Where are the switch for trials and their budget kept, and may a file committed to the repository set either of them?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

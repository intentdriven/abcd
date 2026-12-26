---
id: itd-2612260936345078
slug: when-you-file-a-finding-abcd-also-tells
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-344]
---

# Filing also checks for a double on branches not yet landed

## Press Release

> **When you file a finding, abcd also tells you whether another session already holds it on a branch that has not landed.** The check for a likely double reads those issues beside the ones in your own checkout, and names the branch where a likely one sits. Your finding is still written, and you decide whether the link stays.
>
> "I run several sessions at once, and two of them filed the same fault because neither could see the other's record," said Maya, an autonomous-development practitioner. "Now the second one is told which branch already has it."

## Why This Matters

The check made at filing (itd-2609212137116617) reads only the issues and
intents of the checkout that files. An issue another session wrote and has not
landed is not among them, so one fault is filed twice, and can be fixed twice.
iss-344 records two hunts doing this on two branches, and a later case on 24
December 2026, where `abcd peers --list` did name the first record, three times
in a list of about 3,500 lines. `abcd peers` already reads the records of the
other worktrees and of the local branches no worktree has checked out
(itd-2609091416295622), so the check needs a further input and no new shared
store.

The product thinker ruled for it on 26 December 2026
(dcn-2612260936408283), having been shown the cost: a small build, filing that
may be slower, and at times a match to a record that never lands.

**Beside iss-2612231150006766.** That issue asks for a search, `capture find`,
that a person or an agent runs before writing anything, over open, resolved and
wontfix issues, intents, reserved ids and local branches not yet landed. This
intent is the check that runs unasked while a finding is being filed. Neither
covers the other: the search spares the writing, and the check catches what
nobody searched for. Both need the records on branches not yet landed, so one
reader of them should serve both, whichever is built first. That issue's note
also asks the check at filing to name open issues and decisions that name the
same file; that is not part of this intent and stays with the issue.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Required (the itd-1 discipline): add at least one Given-When-Then bullet describing the verifiable bar for "shipped" before this draft can be planned._

## Open Questions

- Does the check read only what this computer holds, the linked worktrees and
  local branches `abcd peers` reads today, or also branches pushed from other
  computers, which would mean fetching while filing?
- Are intents on those branches compared too? The ruling names issues.
- How much slower may a filing become before the check reads less, and says
  what it did not read?
- What does a link say when the record it names never lands, so that no checkout
  of the default branch will ever hold that id, and does a record gate accept
  such a link?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

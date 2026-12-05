---
id: itd-2612030705280559
slug: github-changes-its-rules-from-time-to
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd adapts to a forge policy change, asking only for a yes

## Press Release

> GitHub changes its rules from time to time, and a change can stop abcd's work without warning: on 2 December 2026 GitHub began refusing, by default, a kind of workflow event that one of the repository's required checks runs on, and for over seven hours no pull request opened or updated in that time could merge. With the technical facilitator set to auto, abcd now handles such a change itself. It notices the work that stopped and why, from GitHub's own message and documentation; finds the smallest change that restores the work without weakening any protection; checks that change against GitHub before anything is sent; and asks the product thinker one plain question: GitHub changed a rule, so to keep this work running abcd needs to change one setting, yes or not now. On yes, abcd makes the change, proves the stopped work runs again, starts what was waiting, and records what happened and how to undo it. The product thinker never needs to know what the setting is called, where it lives, or how to set it.

## Why This Matters

A forge's rules are not abcd's to fix in advance: they change on the forge's schedule, and a change
that refuses a workflow before it starts stops every pull request behind a required check at once. On
2 December 2026 the forge's new default refused `pull_request_target` on public repositories unless an
Actions event policy allows it. The repository's `external-review` check runs on that event by design,
so from 23:31Z every pull request opened or updated sat armed and unmergeable. The fix took one
setting, scoped to one workflow, but finding it took a person: the change was diagnosed, the policy
drafted, the first request refused by the forge for its shape and corrected, and the stuck pull
requests re-triggered by hand, about seven and a half hours after the work stopped.

With the technical facilitator on auto, every step of that is mechanism, and the product thinker's
part is one judgement: whether the repository should change a setting to keep working under the
forge's new rule. Asking them anything more, or leaving the work stopped until someone notices, is
the cost this intent removes.

A lab of the release pipeline on 3 December read the forge's record of the stop: eleven runs of the
workflow that ended before starting since 1 November, every one inside the forge's announced
brownout windows or between enforcement and the policy, and none anywhere else in 33 days. It also
found the policy that restored the work mirrored nowhere in the repository: neither the committed
ruleset mirror nor the remote-settings file records it, so a repository set up from them would stop
the same way.

The decision to keep `external-review` on `pull_request_target` is recorded in the workflow's own
header: the event runs the base repository's copy of the check, which a pull request cannot
rewrite, and the workflow checks out no code.

The same morning showed the opposite failure. Reading the workflow files, the agent reported two
other workflows as stopped by the same rule, and the product thinker approved a change for them
too; their run history, which one command reads, showed both running all night on events the rule
does not touch. A claim about what the forge stopped is checked against what the forge ran before
anyone is asked about it.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Agent-seeded proposals, not confirmed by the product thinker: each is walked in the planning
> interview and accepted, edited or struck._

- Given the technical facilitator is on auto and a workflow that ran before is now refused by the
  forge before it starts, with a message naming one of the forge's rules, when abcd next looks at
  the work it owns, then it names the stopped work, when it last ran, when it was first refused and
  the forge's own message, and it holds back no work that does not depend on it.
- Given abcd names a workflow as stopped by a forge rule, when it says so to anyone, then the claim
  rests on that workflow's own run history (a run the forge refused before it started), never on
  reading the workflow's file alone.
- Given such a stop, when abcd proposes a change, then it has first read the forge's primary
  documentation for the rule (its changelog or docs page) and records the cause with those sources,
  and a proposal resting only on the refusal message is not put to anyone.
- Given more than one change would restore the work, when abcd chooses one, then it chooses the
  narrowest (scoped to the workflows that stopped, allowing only events they already listen to) and
  never one that loosens a protection the committed remote-settings mirror holds; where no such
  change exists it says so and hands the case back instead of proposing a wider one.
- Given a proposed change, when abcd is about to ask the product thinker, then it has already read
  the forge's current state and checked the change against the forge's documented request shape, so
  a request the forge would refuse for its shape is corrected before the question, never after the
  yes.
- Given a checked change, when abcd asks the product thinker, then the one question says what the
  forge changed, what stopped, what the change does and how it is undone, in product terms with no
  setting names, paths or ids, and offers yes or not now.
- Given the product thinker says yes, when abcd applies the change, then it applies it through the
  repository's confirmed remote apply, reads it back, refreshes the committed remote-settings mirror
  in the same change, re-triggers the stopped work, shows that it started and finished, and re-arms
  each pull request the stop had held.
- Given the product thinker says not now, when abcd carries on, then nothing changes on the forge,
  the stopped work is listed as waiting on that answer, and the question is not asked again until
  the product thinker asks or the forge's state changes.
- Given a change was applied, when someone reads the record, then a decision names the forge's
  change and its sources, the change made, the proof that the work runs again, and the command that
  undoes it.

## Open Questions

- Ahead of time or only after: the 2 December default was announced on 17 September with its
  enforcement date. Does abcd read the forge's announced changes and raise the question before the
  work stops, or only react once it has stopped?
- resolved: One change or a class: does the product thinker's yes cover the one change asked about,
  or a class of changes (for example, re-allowing an event a workflow already listens to)? Answered
  by the person on 2026-12-04 (dcn-2612041633535392): each change gets its own yes, and a yes never
  covers a class, so invariant 10 and adr-44's confirmed apply stand as they are and no new ADR is
  needed. The routing above, FILE-AS-IS, was confirmed at the same time.
- Workflows that are not required checks: a stop of a workflow no ruleset requires holds no pull
  request back at once. Is it raised in the same question as a required one, separately, or only
  when its own work is missed?
- While the person is away the question tool is refused, so the question waits in the away queue.
  Does a stop that blocks every pull request warrant reaching the person some other way?
- Forges other than GitHub: in scope from the start, or GitHub first?

## Decomposition (itd-84, for the person to confirm)

| Part | Type | Home |
| --- | --- | --- |
| notice a forge-rule stop, diagnose it from primary sources, choose and check the narrowest change, ask one yes, apply, prove, restart, record | capability | this intent |
| a forge change abcd makes to restore work stays a confirmed apply, through the dedicated verb, with the committed mirror refreshed | trust rule | invariant 10 and adr-44 as they stand; a new ADR only if the yes becomes standing (open question 2) |
| the product thinker is asked for outcomes, never mechanism | stance | the asking rules already hold it; no new principle |
| reading start-refused workflow runs, and reading and writing the forge's event policies in the remote baseline | plumbing | the brief's ahoy remote chapter, at planning |

Verdict at filing: FILE-AS-IS. Typed links: none asserted. Beside it, itd-2611262009343940 lets an
agent apply a ruleset change that only tightens protection with no confirmation; this intent covers
changes that restore work under a new forge rule, which keep the product thinker's yes.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

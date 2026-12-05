---
id: itd-2612030715435652
slug: when-abcd-plans-an-intent-or-answers-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610040822131032]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd checks its claims with its own instruments before it recommends

## Press Release

> When abcd plans an intent, or answers a question the product thinker asked, it checks what it can check before it recommends. It names the claims the decision turns on and runs its own instruments on them: the ideate gauntlet on a big, unproven idea, a lab on how abcd or the repository actually behaves, a state-of-the-art pass on outside practice, a read of the forge's own record on what the forge did. The planning brief and the answer the product thinker reads say which claims were checked, how, and what was found, apart from what is still judgement. Where a check would cost more than the decision is worth, or needs the product thinker's money or say-so, abcd says what the check would settle and what it costs, instead of running it quietly or skipping it silently. What the product thinker reads rests on what abcd checked wherever a check was possible.

## Why This Matters

abcd carries instruments built to replace guessing with evidence: `ideate` runs an idea through
primary-source research, a grill of the record and adversarial reviewers, and `lab` runs a question
against a pinned snapshot with recorded probes and a harvest. Today they run only when a person
reaches for them. When abcd itself plans an intent or answers the product thinker, it reasons from
what it read and remembers, and a claim it could have checked in a minute arrives looking exactly
like one it checked.

Two instances from the record show the difference:

- A recorded issue asked abcd to add checks that stop a session waiting on a technical question
  while the facilitator is on auto. A lab run the same day (recorded on
  iss-2611211700231699) found the checks already existed and hung on another switch, the away mode.
  The resolution added one line to every prompt rather than a second set of checks, because a probe
  replaced a belief.
- On 3 December 2026 an agent, reading two workflow files, told the product thinker both were
  stopped by a new forge rule, and the product thinker approved a change for them. The forge's run
  history, one command away, showed both had run all night. The change was not needed, and the
  product thinker's time and trust were spent on a guess (the companion forge-policy draft,
  itd-2612030705280559, records that case).

The product thinker asked for recommendations that rest on evidence rather than on guesses. The
value is not more research for its own sake. It is that every recommendation says which of its
claims rest on evidence abcd gathered and which are still judgement, so the product thinker can
weigh a recommendation instead of trusting it whole.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Agent-seeded proposals, not confirmed by the product thinker: each is walked in the planning
> interview and accepted, edited or struck._

- Given abcd prepares a planning brief for a draft whose design turns on how abcd or a repository
  behaves, when the brief is written, then abcd has run a lab on that claim (minted, preflighted,
  probed and harvested) or recorded why it did not, and each finding the brief uses cites the
  lab's probe record.
- Given a draft whose premise no shipped, planned or decided record covers and whose being wrong
  would be costly, when abcd prepares its planning brief, then it has run the ideate gauntlet on
  it, recorded privately, and the brief carries the verdict, the kill attempts that landed and the
  rejected alternatives.
- Given the product thinker asks a question, when abcd answers, then each claim the answer's
  recommendation rests on is marked checked (naming the instrument and its record) or judgement,
  and a claim a single read could settle (a run history, a file at a commit, a command's output) is
  checked before the answer is sent.
- Given a check would spend money, need the product thinker's approval (a matrix run's approval, a
  public verdict), or exceed the run's time or load budget, when abcd would run it, then it does
  not run it, and the brief or the away queue names the check, what it would settle and what it
  costs.
- Given abcd decided a recommendation needed no instrument, when someone reads the record, then
  the reason is there: nothing in it is checkable, no instrument fits, or the check costs more than
  the decision is worth.
- Given an instrument abcd ran on its own, when its record is written, then it lands where that
  instrument's own rules put it (an ideate verdict private, a lab's evidence in the lab store, a
  finding entering the record only through capture), and nothing is made public or committed that
  the person would have had to approve.

## Open Questions

- Which decisions earn an instrument: every planning brief, or only those above a blast-radius bar
  (the principle that adversarial review scales with blast radius)? And who sets the bar?
- The budget: a per-decision cap in time, tokens and load-gate slots, and whether the product
  thinker sets it once or per run.
- A lab in the real repository rather than a snapshot is not covered by the lab discipline yet
  (iss-2610040758486433). Does abcd stay on snapshots until that is settled?
- Should the ideate gauntlet run on every new draft, or only when a draft's premise is unproven?
- When the product thinker asks a research question while away, do the instruments run at once and
  the answer wait in the away queue, or does the question wait for their return?
- How the calibration is measured: the share of a brief's findings that rest on a check, and how
  often a checked claim changed the recommendation.

## Decomposition (itd-84, for the person to confirm)

| Part | Type | Home |
| --- | --- | --- |
| abcd picks and runs its own instruments (ideate, lab, a state-of-the-art pass, a forge read) on the claims a plan or an answer turns on, and carries the evidence into the brief or the answer | capability | this intent |
| an instrument that spends money, needs approval or publishes stays the person's | trust rule | already held: ideate verdicts private by default (adr-2610300908239458), the lab discipline (itd-2609251624540864) and the matrix run's approval; no new ADR |
| check before you recommend: a claim one read can settle is checked, and an answer says which claims are checked and which are judgement | stance | a candidate principle, held for the person: close to prefer-sota and guidance-carries-its-evidence-and-its-purpose, and may be an extension of the latter |
| where the pre-pass calls the instruments, the budget keys, how a harvest or verdict feeds a brief | plumbing | the brief's intent chapter (the pre-pass) and lab chapter, at planning |

Verdict at filing: SPLIT, one intent now and one stance held for the person. The person adopted the
split on 2026-12-04 (dcn-2612041633538451): the stance is filed as the candidate principle
[check-before-you-recommend](../../principles/check-before-you-recommend.md). Typed links: builds on
itd-2610040822131032 (a lab runs end to end from a question the product thinker asks), which is
the narrower case; this draft has abcd choose the instrument itself.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

---
id: itd-2612100555112643
slug: a-change-one-account-builds-reviews-and
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A change one account builds, reviews and commits waits at

## Press Release

> A change one account builds, reviews and commits waits at landing until another account has taken it over, reviewed it again and fixed what needs fixing, so no single account both builds and releases a change. A repository setting, the cross-account sign-off, off by default, turns the wait on for every change; independently of it, the self-review fallback of dcn-2612100557383103 always holds a change its writer's model reviewed and releases it through this same hand-over, so that fallback depends on this intent. abcd enforces the hand-over itself, through the shared remote and its review receipts, so it works while every account pushes as the same forge user. While every account pushes as one forge user, the re-review by another account guards against mistakes, not against anyone who holds the shared credentials, who could write the second review themselves; it becomes a trust boundary only once the accounts push as different forge users and the forge's own required-approval rule backs it. Related to itd-2610290858115394 (maintainers hold the quality gate) and to itd-2612100550191217 (a repository decides whether a writer may review its own change). The person asked for it on 10 December as something to consider after the self-review setting, and plans a second forge account with fewer rights for some autonomous work; the hand-over must be reliable and cheap to run, or the forge rule alone serves.

## Why This Matters

> _Why this matters to the user — replace before planning._

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Required (the itd-1 discipline): add at least one Given-When-Then bullet describing the verifiable bar for "shipped" before this draft can be planned._

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

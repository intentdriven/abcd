---
id: itd-2612090654196059
slug: the-race-hold-record-that
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
related_issues: [iss-2612051423519544]
origin: extracted-from-record
production_mode: hand-written
---

# The race-hold record that racegate-hold-1205 adds (load-wait-race-opened.json, read by every race gate and race-command waiter) has three edges its landing review found. First, no test pins four of its claimed behaviours: the one-hour expiry just before and at the cap, an untrusted record falling back to the two-minute hold, a failed write refusing to open, and a race-command waiter counting an entry. Second, a transient miss reading a live waiter's arguments drops its entry for good on the next locked look, so the next waiter counts one race run fewer, the behaviour before the change. Third, a directory left at the record's name makes every race gate of the account fail, and the error does not say to remove it.

## Press Release

> _Seeded by promotion from iss-2612051423519544. Expand into the full press-release narrative before planning._

## Why This Matters

Graduated from `iss-2612051423519544`: The race-hold record that racegate-hold-1205 adds (load-wait-race-opened.json, read by every race gate and race-command waiter) has three edges its landing review found. First, no test pins four of its claimed behaviours: the one-hour expiry just before and at the cap, an untrusted record falling back to the two-minute hold, a failed write refusing to open, and a race-command waiter counting an entry. Second, a transient miss reading a live waiter's arguments drops its entry for good on the next locked look, so the next waiter counts one race run fewer, the behaviour before the change. Third, a directory left at the record's name makes every race gate of the account fail, and the error does not say to remove it. Read that issue record for the source observation.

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

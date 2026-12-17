---
id: itd-2612170858136445
slug: a-person-who-wants-to-try-what-was-just
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# Try what was built safely, and say what you think

## Press Release

> A person who wants to try what was just built, a command line, a terminal screen, a web page or an app, starts it with one abcd command in a sandbox where nothing it does can reach their real work, and tries it as a user would. While they try it they may speak their thoughts aloud; abcd records their voice on their own machine, turns it into text with a local speech model, and files what they said as feedback beside the try, timed against what they were doing. The technical facilitator uses it most, the product thinker too. abcd carries the basic way itself; the Testimony tool, which already records screen and voice and lines them up, joins later as an adapter, and a best-of-breed outside tool is a further option.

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

## Decisions

- 2026-12-17: Filed as one draft at the product thinker's word, after the decomposition was put to them: the basic sandboxed try-it and voice feedback built into abcd, the person's own voice-feedback tool as a later adapter, a best-of-breed tool as a further option. Planning waits until usage allows. It builds on the sandbox (itd-2610161621364075) and must take in the confinement findings the second account reported on 17 Dec before its design is settled. The approved experiment mock of 14 Dec was a throwaway build, not an abcd feature, so nothing of this exists yet.

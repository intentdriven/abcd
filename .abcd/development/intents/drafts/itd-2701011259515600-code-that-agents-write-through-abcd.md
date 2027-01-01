---
id: itd-2701011259515600
slug: code-that-agents-write-through-abcd
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# Comments in code written through abcd stay true

## Press Release

> Comments in code built with abcd can be believed. An agent puts one in only where reading the code would leave something out: why it is so, what bounds it, what can go wrong, what a caller may count on, or a line that some tool, a licence or the published reference has to find there. Each is brief. What the code does is left to the code, how it got there is left to git, and nothing disused is parked behind comment marks. A change that makes a comment false mends it or takes it out, and one that slips through is named when the code is reviewed. In a repository that belongs to someone else, abcd writes as the files there already do, until that owner asks for the tighter rule. The abcd repository takes the rule up ahead of the others, and holds to it whatever is written or touched from then on.

## Why This Matters

A reader takes a comment at its word. When it has stopped matching the code, a person or an agent acts on something false, and no build step says so. Comments also weigh heavily in what an agent has to read: by a count of abcd's Go sources outside the tests, made on 2027-01-01, they are 43 percent of the text by size, and comment lines are 26 percent of all lines.

The ledger already holds two kinds of false comment: one that calls a gap open after its record was resolved (iss-2612240539286907), and one that claims a rule holds everywhere while a sibling file breaks it (iss-2609120441199164). A check on record ids cited in code comments is planned and not built (itd-2612231258074417, step 4 of its spec), and once built it would catch one narrow kind only (dcn-2612231503299925). Whether a comment in plain words still holds is left to whoever writes the change and whoever reviews it, so this intent gives both of them a rule.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

These are proposals written when the draft was filed. The product thinker has not confirmed them.

- **Given** the tighter rule is on in a repository, **when** an agent writing through abcd puts a comment in, **then** it says what could not be read off the code: a why, a bound, a hazard, a promise to callers, or text that some tool, licence or published reference looks for.
- **Given** the same repository, **when** a comment is added or reworded, **then** it stays brief, repeats nothing the code says, narrates no past and holds no disused code.
- **Given** a directive, a licence header or the documentation of an exported name, **when** the rule is applied, **then** it stays where it is.
- **Given** an edit after which a comment, near it or far from it, no longer holds, **when** the change is made, **then** that same change rewrites the comment or takes it out.
- **Given** such a comment slips through, **when** the code is reviewed, **then** the review names the comment and its place.
- **Given** someone else's repository whose owner has not asked for the rule, **when** an agent writes code in it, **then** its comments follow what the files there already do.
- **Given** the abcd repository with the rule on, **when** code is written or changed, **then** that code alone is held to it, and no older comment is rewritten just to meet it.

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

---
id: itd-2612160144594427
slug: a-person-whose-models-come-with-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612141509467149]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A person compares their subscription models with local ones in an experiment

## Press Release

> A person whose models come with a subscription compares them in the same experiment as their local ones. abcd experiment offers the subscription models as reviewer and as builders, runs each on the separate login the person made for an unattended drive, and shows their findings beside the local models'. Nobody needs a paid key to find out whether a local model is good enough to replace the one they already pay for.

## Why This Matters

The comparison most people want is the model they already pay for against one that runs on their own machine. `abcd experiment` (itd-2612141509467149) offers a reviewer or a builder of that kind only on a paid key of its own, so a person with a subscription and no key sees those rows grey and cannot make the comparison. Everything needed to run such a model with nobody's session open exists already for the unattended drive: a separate login, a wall around it, and a proof of that wall before each start.

## Mechanism

We expect the drive's wall to serve an experiment unchanged, because a try is launched as a drive's stage is: one agent, one folder, one brief, one receipt, and a person who typed the start. Shown wrong if a try needs something the wall keeps out, or if one login cannot carry a comparison's tries without reaching its limit before the local models are done.

## Scope Conditions

- The person has a subscription whose vendor lets them run its own unmodified harness under their own login, and has made the separate login a drive uses.
- The start is typed by the person at a terminal; each yes covers one experiment and is never remembered.
- No key is set in the environment, so nothing can be billed through one by accident.

## Acceptance Criteria

- **Given** an enabled harness, one separate login and no key in the environment, **when** the person reaches the Reviewer and Builders steps, **then** their subscription models can be chosen in both; where any of the three is missing, those rows are grey with the reason and the command to run.
- **Given** an experiment with a subscription builder, a local builder and a subscription reviewer, **when** the person types `y`, **then** every wall is proved live before the run is recorded, each try and each review runs on its own route and on no other's login or environment, and the run's record names the route as a subscription.
- **Given** a wall that fails, a login refused or a limit reached, **when** a subscription try would start, **then** it is reported as not run with the reason, nothing is handed to the host session, and the other builders' tries go on.
- **Given** a repository's own configuration, **when** it names a subscription model for an experiment, **then** it can neither offer nor start one.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| subscription models offered and run in an experiment | capability | this intent |
| the drive's four conditions applied to a second command | trust rule | dcn-2612160134342588, then an amendment of adr-2610222222326104, the runner's chapter of the brief, and the repository's boundary that calls the drive the one written exception |

Verdict: FILE-AS-IS. Typed links: builds on itd-2612141509467149; refines the third part of itd-2612131718202044. Advisory reversal flag, for the product thinker to confirm: decision 2 of itd-2610161733316518, that frontier models run on the host only.

## Open Questions

- resolved: Does the product thinker agree that an experiment may run their subscription as an unattended drive does, under dcn-2612160134342588? This draft is not planned until they say yes. Settled on 17 Dec: the product thinker said yes in session (dcn-2612170853051210), and asked that the draft be planned through the build's auto-plan route (dcn-2612170858250619).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the product thinker approved it on 17 Dec so an experiment can compare the models they already have through their subscription beside their local ones, with no key bought for it; the expectation is that a subscription try runs unattended inside the drive's four walls at no cost beyond the subscription, and it is shown wrong if such a try cannot start without a person, or runs outside a wall

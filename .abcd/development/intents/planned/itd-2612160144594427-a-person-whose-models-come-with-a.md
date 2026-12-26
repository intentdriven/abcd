---
id: itd-2612160144594427
slug: a-person-whose-models-come-with-a
spec_id: spc-2612170936366099
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612141509467149]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
held: "Waits for the person to mark dcn-2612241549285141 accepted: its spec follows their answer 8 there, that they choose the login each time an experiment starts"
---

# A person compares their subscription models with local ones in an experiment

## Press Release

> A person whose models come with a subscription compares them in the same experiment as their local ones. abcd experiment offers the subscription models as reviewer and as builders, runs each on the separate login the person made for an unattended drive, and shows their findings beside the local models'. Nobody needs a paid key to find out whether a local model is good enough to replace the one they already pay for.

## Why This Matters

The comparison most people want is the model they already pay for against one that runs on their own machine. `abcd experiment` (itd-2612141509467149) offers a reviewer or a builder of that kind only on a paid key of its own, so a person with a subscription and no key sees those rows grey and cannot make the comparison. Everything needed to run such a model with nobody's session open exists already for the unattended drive: a separate login, a wall around it, and a proof of that wall before each start.

## Mechanism

We expect the drive's wall to serve an experiment unchanged, because a try is launched as a drive's stage is: one agent, one folder, one brief, one receipt, and a person who typed the start. Shown wrong if a try needs something the wall keeps out, or if one login cannot carry a comparison's tries without reaching its limit before the local models are done.

## Scope Conditions

- The person has a subscription whose vendor lets them run its own unmodified harness under their own login, and has made the separate login a drive uses. Today that harness is the claude runner, the one the drive's walls cover; no other route is offered as a subscription, since abcd cannot tell which login another tool uses (dcn-2612170918259932, dcn-2612170927295470). <!-- cond: cond-2612170936366999 -->
- The start is typed by the person at a terminal; each yes covers one experiment and is never remembered. <!-- cond: cond-2612170936362947 -->
- No key is set in the environment, so nothing can be billed through one by accident. <!-- cond: cond-2612170936368521 -->

## Acceptance Criteria

- **Given** an enabled claude harness, one separate login and no key in the environment, **when** the person starts an experiment, **then** their subscription models are checked before the first question, and can be chosen on the Reviewer and Builders screens; where any of the three is missing, that is named before the first question, and the rows sit below a grey line with one short reason each and the one thing to do said once under the list (dcn-2612170850473379, dcn-2612170855207979).
- **Given** a route on a runner that needs a key, other than the claude runner's separate login, **when** abcd holds no key for it, **then** its row is grey with a short reason and it is never started; as reviewer such a route stays refused until the sandbox confines a reviewer there (dcn-2612170850460975, iss-2612170927133953).
- **Given** more than one separate login, **when** the person starts an experiment, **then** the up-front check names the login it will use and the one command that chooses another (dcn-2612170927295470).
- **Given** a key exported only in the shell, **when** the subscription rows are grey for it, **then** the line under the list says to keep the key in abcd's credential store instead, so the paid rows stay usable (dcn-2612170927295470).
- **Given** an experiment with a subscription builder, a local builder and a subscription reviewer, **when** the person types `y`, **then** the plan the yes answers names the subscription route and how many subscription agent runs, tries and reviews alike, it allows (adr-2610222222326104, condition 2), every wall is proved live before the run is recorded, each try and each review runs on its own route and on no other's login or environment, and the run's record names the route as a subscription.
- **Given** a wall that fails, a login refused or a limit reached, **when** a subscription try or review would start, **then** it is reported as not run with the reason, nothing is handed to the host session, a review not made counts neither as a defect nor as clean, and the other builders' tries go on.
- **Given** a stopped experiment with subscription tries, **when** the person resumes it, **then** every wall is proved live again before any subscription try restarts.
- **Given** a repository's own configuration, **when** it names a subscription model for an experiment, **then** it can neither offer nor start one.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| subscription models offered and run in an experiment | capability | this intent |
| the drive's four conditions applied to a second command | trust rule | dcn-2612160134342588; this intent's shipping change carries the amendment of adr-2610222222326104, the runner chapter of the brief (34-build.md), the repository boundary that calls the drive the one written exception, and a note widening the key-only rule dcn-2610020000000016 (dcn-2612170918259932) |

Verdict: FILE-AS-IS. Typed links: builds on itd-2612141509467149; refines the third part of itd-2612131718202044. Reversal of decision 2 of itd-2610161733316518, that frontier models run on the host only: settled by the product thinker's approval (dcn-2612170853051210).

## Decisions

- 2026-12-17: The second auto-plan's design review asked that the draft name only states abcd can check; settled by dcn-2612170927295470, with the keyless launch it found filed as iss-2612170927133953. The plan was made before the fix; the spec's steps 2 and 5 are written to wait on it, an ordering nothing enforces, since a build's start check reads only intents (dcn-2612170943170783).
- 2026-12-17: Both plan reviews of the first auto-plan asked for fixes; each is settled by dcn-2612170918259932 and written into the scope, the criteria and the decomposition above.

## Open Questions

- resolved: Does the product thinker agree that an experiment may run their subscription as an unattended drive does, under dcn-2612160134342588? This draft is not planned until they say yes. Settled on 17 Dec: the product thinker said yes in session (dcn-2612170853051210), and asked that the draft be planned through the build's auto-plan route (dcn-2612170858250619).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the product thinker approved it on 17 Dec so an experiment can compare the models they already have through their subscription beside their local ones, with no key bought for it; the expectation is that a subscription try runs unattended inside the drive's four walls at no cost beyond the subscription, and it is shown wrong if such a try cannot start without a person, or runs outside a wall

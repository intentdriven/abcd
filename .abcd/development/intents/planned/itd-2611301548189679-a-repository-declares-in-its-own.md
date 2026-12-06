---
id: itd-2611301548189679
slug: a-repository-declares-in-its-own
spec_id: spc-2612041635288904
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612021227269051, itd-2612021227368994]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A repository cuts its own release on a schedule it declares

## Press Release

> A repository declares in its own configuration that abcd cuts a new release on a fixed schedule, such as once a week on a chosen day and time, and the cut then runs unattended through the same steps a person-started cut takes: the release reservation and merge hold, the dry run, the docs-fidelity review, the findings gate on major and critical records, the release pull request and the tag. Only a person sets the schedule: abcd reads it from the committed configuration of the default branch as the shared remote holds it, never from a local branch, and never merges a change that sets, changes or removes it, as with the technical facilitator's mode, so the schedule is the person's standing permission for automatic cuts and no agent can grant it to itself.
>
> A schedule may also name when the release must be published, such as by Thursday 08:00. abcd then starts the cut as early as the measured forecast of a cut's length says it must, never before the earliest start the schedule declares, and says before it starts when a cut is forecast to miss. Before each freeze, abcd rehearses on the default branch: it runs the macOS suite and the docs reviews there, so that at the cut only what changed since is reviewed.
>
> Iris, a product thinker running abcd across several repositories, sets one to cut weekly and another daily, leaves the sessions working, and reads afterwards how long each cut held merges, which cuts the findings gate refused, and what the sessions working beside it waited on. They decide from that whether the cut itself needs to change.

## Why This Matters

> Today a release is cut when a person tells one session to cut it, so the cadence depends on who remembers to ask, and the release procedure is tested only at the rare moments someone does. The merge hold a cut takes, the findings gate and the sessions working beside a cut each have a cost that grows or shrinks with the cadence, and nobody can measure it without cutting at that cadence. A declared schedule makes the cadence a property of the repository, the same in every session and on every computer, and turns each cut into an observation of what the current procedure costs.

## Mechanism

We expect a declared schedule to cut releases at that cadence without a person present because the cut is already a fixed sequence a session can run unattended (the release reservation, `launch --dry-run`, the docs-fidelity review, the findings gate, the release pull request and the tag the release workflow pushes), and a standing permission for automatic cuts the person gives already stands (dcn-2610181003477194), which the away mode neither adds nor takes away. The claim is shown wrong if a scheduled cut needs a person's answer at a step the person-started cut does not, or if scheduled cuts at a weekly cadence fail more often than person-started ones for reasons the schedule introduced.

We expect a rehearsal before the freeze to shorten the cut, because much of what the v0.18.0 cut did after its freeze could have run before it. The freeze was at 01:00, but the cut waited about 3 h for two docs pull requests; the docs reviews and four re-rolls of the release commit took about 3 h; and in the release run one macOS shard failed on a flaky test. A rehearsal some hours before the freeze dispatches the macOS suite on the default branch and runs the docs reviews on the same commit, which is nearly the tree the cut will release. A failure or a finding then turns up while there is time to fix it before the freeze, and the reviews at the cut read only the change since the rehearsed commit. The nightly cannot stand in for the rehearsal: a cut does not read its verdict (iss-2611061059497955), and GitHub has been starting the `ci` nightly, scheduled for 02:41 UTC, 8 to 17 h late. The claim is shown wrong if, over the first cuts with a rehearsal, the time from the freeze to the tag is no shorter than before, or the docs reviews at the cut take as long as they do without one.

## Scope Conditions

- A repository whose release workflow tags from a merged release pull request, as abcd's own does. <!-- cond: cond-2612041635289797 -->
- At least one session or runner able to act at the scheduled time; the schedule names when, never which machine. <!-- cond: cond-2612041635286203 -->
- Cadences from daily to monthly; a cadence shorter than one cut's own duration is out of scope. <!-- cond: cond-2612041635288624 -->
- A deadline is kept only as well as the forecast it rests on (itd-2612021227269051). A run that loses its runners or fails a test may still miss it, and the watch of itd-2612021227368994 says so. <!-- cond: cond-2612041635285949 -->
- The rehearsal adds to the release run's own macOS suite on the commit it tags and never replaces it (dcn-2611042202509334). <!-- cond: cond-2612041635280760 -->

## Acceptance Criteria

- **Given** a repository whose configuration declares a weekly release schedule on a day and time, **when** that time arrives and something shipped since the last tag, **then** a cut starts unattended, takes the release reservation, runs the dry run first, and proceeds through the same steps a person-started cut takes, recording when it held merges and for how long.
- **Given** a scheduled cut whose findings gate refuses on a major or critical record, **when** the gate refuses, **then** nothing is tagged, the merge hold is released, no unattended stage defers or wontfixes a record to let the cut through, and the refusal reaches the person through a channel that is not outward (the session's own pull request, or the away mode's queue for the person's return) with each record listed.
- **Given** a pull request that sets, changes or removes the release schedule, **when** any abcd land step or lane reaches it, **then** abcd does not arm its merge and says the change is the person's to merge, as it does for the technical facilitator's mode.
- **Given** a release schedule present only on a branch or in an uncommitted configuration, **when** its time arrives, **then** no release is cut: only the default branch's committed configuration is read.
- **Given** a scheduled time at which nothing shipped since the last tag, **when** the time arrives, **then** no release is cut and the skip is recorded.
- **Given** a repository with no schedule declared, **when** any time passes, **then** no release is cut except by a person's word, as today.
- **Given** a scheduled time at which another copy already holds the release reservation, **when** the schedule fires, **then** it backs off without cutting and records that it did.
- **Given** a schedule that names when the release must be published, such as by Thursday 08:00, and a forecast of a cut's length from recorded cuts (itd-2612021227269051), **when** the next cut is due, **then** abcd starts it no later than the deadline less the forecast and no earlier than an earliest start the schedule itself declares, so the forecast moves the start only inside a window a person set, and records the deadline, the forecast it used and how many cuts that forecast rests on. A schedule that names a deadline and declares no earliest start is refused when it is read, naming the missing bound.
- **Given** a schedule with a deadline whose forecast says the release would be published after it, **when** the cut is about to start, **then** abcd says before it starts that the cut is forecast to miss, naming the deadline, the forecast time of publishing and how many cuts the forecast rests on, through the same channel a refusal takes.
- **Given** a schedule with a deadline and too few recorded cuts to forecast from, **when** the cut is due, **then** abcd starts at the schedule's earliest start and says that no measured forecast backs the deadline; it never presents an estimate as a measurement.
- **Given** a scheduled cut, **when** the time the schedule sets for the rehearsal before the freeze arrives, **then** abcd dispatches the macOS suite on the default branch's tip and runs the docs reviews on that commit, records both results against that commit, and says before the freeze whether either failed, naming each failure and finding.
- **Given** a rehearsal whose docs reviews passed on a commit the cut's commit descends from, **when** the cut runs its docs reviews, **then** they read only what changed since the rehearsed commit and their receipt names both commits; where the cut's commit does not descend from it, or no rehearsal passed, the full reviews run as they do today.

## Open Questions

- Who answers a scheduled cut the findings gate refuses, and how the refusal reaches them (iss-2611050840341934). Whatever is settled, a deferral or wontfix that lets a scheduled cut through stays the person's judgement; no unattended stage grants it to itself.
- The first declared cadence is dcn-2612021215358635: weekly, starting at 01:00 GMT each Thursday, the first on 2026-12-03, with the start to move once measured cut durations show when it must begin for a binary to be published by Thursday morning. It is a decision record, not the configuration this draft would read: until the schedule is built, nothing starts a cut at that time by itself.
- What runs the schedule when no session is open at the time: a session's own wake, a forge workflow on a timer, or a drive. The records settle part of it. A no-host drive starts only from a command the person typed, and a repository's configuration can never start or widen one (adr-2610222222326104), so a schedule in the committed configuration cannot itself start a drive; a drive the person started could carry a cut only inside its own end time, which nothing extends (adr-2611251746361324, proposed), and only where the yes at its start named the cut, since a repository's configuration can never widen a drive. A forge timer or a machine timer that starts the cut's agent steps with no session open would start agents on no typed command, so choosing either reverses adr-2610222222326104 and is the person's to confirm. The product thinker ruled that abcd registers nothing to start a drive again by itself, no login item, timer, service or scheduler entry (itd-2611041656024409, decision 1); whether that ruling also rules out a machine timer for a scheduled cut is not recorded. The rest stays open. A forge timer alone does not keep time: GitHub has been starting the `ci` nightly, scheduled for 02:41 UTC, 8 to 17 h late.
- What a cut forecast to miss does. A deadline always comes with an earliest start, so a forecast can push the start to that bound and still miss: start anyway and say so, or skip the cut and say so.
- How long before the freeze the rehearsal runs: long enough for the macOS suite and for a fix to land, which the timeline of itd-2612021227269051 can measure.
- Where the permission lives: the repository's committed configuration under the technical facilitator's mode rule (read from the default branch, never merged by abcd when changed), or the person's own home, as the trusted-roots and dogfood-roots opt-ins are. If both are read, a repository can only narrow a schedule the person's home allows, never grant one it withholds.
- What the cut records about each run for comparing cadences: hold length, merges waited, refusals and skips, and where that record lives. The phases and gaps of each cut are the timeline of itd-2612021227269051; what a comparison of cadences needs beyond it is open.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

---
id: itd-2611301548189679
slug: a-repository-declares-in-its-own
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

# A repository cuts its own release on a schedule it declares

## Press Release

> A repository declares in its own configuration that abcd cuts a new release on a fixed schedule, such as once a week on a chosen day and time, and the cut then runs unattended through the same steps a person-started cut takes: the release reservation and merge hold, the dry run, the docs-fidelity review, the findings gate on major and critical records, the release pull request and the tag. Only a person sets the schedule: abcd reads it from the committed configuration of the default branch as the shared remote holds it, never from a local branch, and never merges a change that sets, changes or removes it, as with the technical facilitator's mode, so the schedule is the person's standing permission for automatic cuts and no agent can grant it to itself.
>
> Iris, a product thinker running abcd across several repositories, sets one to cut weekly and another daily, leaves the sessions working, and reads afterwards how long each cut held merges, which cuts the findings gate refused, and what the sessions working beside it waited on. They decide from that whether the cut itself needs to change.

## Why This Matters

> Today a release is cut when a person tells one session to cut it, so the cadence depends on who remembers to ask, and the release procedure is tested only at the rare moments someone does. The merge hold a cut takes, the findings gate and the sessions working beside a cut each have a cost that grows or shrinks with the cadence, and nobody can measure it without cutting at that cadence. A declared schedule makes the cadence a property of the repository, the same in every session and on every computer, and turns each cut into an observation of what the current procedure costs.

## Mechanism

We expect a declared schedule to cut releases at that cadence without a person present because the cut is already a fixed sequence a session can run unattended (the release reservation, `launch --dry-run`, the docs-fidelity review, the findings gate, the release pull request and the tag the release workflow pushes), and a standing permission for automatic cuts the person gives already stands (dcn-2610181003477194), which the away mode neither adds nor takes away. The claim is shown wrong if a scheduled cut needs a person's answer at a step the person-started cut does not, or if scheduled cuts at a weekly cadence fail more often than person-started ones for reasons the schedule introduced.

## Scope Conditions

- A repository whose release workflow tags from a merged release pull request, as abcd's own does.
- At least one session or runner able to act at the scheduled time; the schedule names when, never which machine.
- Cadences from daily to monthly; a cadence shorter than one cut's own duration is out of scope.

## Acceptance Criteria

- **Given** a repository whose configuration declares a weekly release schedule on a day and time, **when** that time arrives and something shipped since the last tag, **then** a cut starts unattended, takes the release reservation, runs the dry run first, and proceeds through the same steps a person-started cut takes, recording when it held merges and for how long.
- **Given** a scheduled cut whose findings gate refuses on a major or critical record, **when** the gate refuses, **then** nothing is tagged, the merge hold is released, no unattended stage defers or wontfixes a record to let the cut through, and the refusal reaches the person through a channel that is not outward (the session's own pull request, or the away mode's queue for the person's return) with each record listed.
- **Given** a pull request that sets, changes or removes the release schedule, **when** any abcd land step or lane reaches it, **then** abcd does not arm its merge and says the change is the person's to merge, as it does for the technical facilitator's mode.
- **Given** a release schedule present only on a branch or in an uncommitted configuration, **when** its time arrives, **then** no release is cut: only the default branch's committed configuration is read.
- **Given** a scheduled time at which nothing shipped since the last tag, **when** the time arrives, **then** no release is cut and the skip is recorded.
- **Given** a repository with no schedule declared, **when** any time passes, **then** no release is cut except by a person's word, as today.
- **Given** a scheduled time at which another copy already holds the release reservation, **when** the schedule fires, **then** it backs off without cutting and records that it did.

## Open Questions

- Who answers a scheduled cut the findings gate refuses, and how the refusal reaches them (iss-2611050840341934). Whatever is settled, a deferral or wontfix that lets a scheduled cut through stays the person's judgement; no unattended stage grants it to itself.
- What runs the schedule when no session is open at the time: a session's own wake, a forge workflow on a timer, or a drive.
- Where the permission lives: the repository's committed configuration under the technical facilitator's mode rule (read from the default branch, never merged by abcd when changed), or the person's own home, as the trusted-roots and dogfood-roots opt-ins are. If both are read, a repository can only narrow a schedule the person's home allows, never grant one it withholds.
- What the cut records about each run for comparing cadences: hold length, merges waited, refusals and skips, and where that record lives.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

---
id: itd-2612021227269051
slug: every-release-cut-records-when-each-of
spec_id: spc-2612041635294220
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A release cut keeps its timeline and forecasts the next

## Press Release

> Every release cut records when each of its phases started and ended, and abcd forecasts from the last few cuts how long the next one will take, so a person can set the schedule's start for the binary to be out by a time they choose. The phases are the freeze, the release reservation, the docs reviews, the emit and compose, the roll, the receipts, the preflight, the pull request's checks, the merge queue, each job of the release run with every re-run, the tag, the publish and the site. The cut also records the gaps where nothing ran, such as a wait for a pull request or for a runner. The forecast says how many cuts it rests on and how far they spread, and it never shows an estimate as a measurement: a phase no clock timed is reported as not measured.
>
> Iris, a product thinker, wants each weekly release out by Thursday morning. After a few cuts they read where the hours went, phase by phase and gap by gap, and ask abcd for the latest start that meets their deadline. They move the schedule's start to it. While the forecast rests on only two cuts it says so, and they leave a margin.

## Why This Matters

Releases are now cut weekly, starting at 01:00 GMT each Thursday, and the start is to move once measured cut durations show when it must begin for a binary to be published by Thursday morning (dcn-2612021215358635). abcd keeps the times of a cut's phases in no one place, so that start can only be guessed. The two cuts before v0.18.0 took 30.4 h and 17.4 h from cut to tag.

The v0.18.0 cut shows where the time goes, and that the gaps matter as much as the phases:

- The freeze was at 01:00, but the cut waited about 3 h for two docs pull requests.
- The docs reviews and four re-rolls of the release commit took about 3 h.
- The release commit's preflight took 1 h 09 min, and the pull request's checks and the merge queue about 2 h.
- In the release run, verify took 1 h 25 min. Two macOS shards were cancelled because GitHub gave them no runner within 15 min, one shard failed on a flaky test, and the shard that runs the implement loop's tests alone ran past 94 min against its usual 36 or so. The run was cancelled and its failed jobs re-run.

Several of these are waits in which nothing ran. A start chosen without them is a guess, and a deadline set on a guess is missed without warning. A timeline per cut makes a cut's length something the repository measures, and a forecast from the last few cuts turns it into a start a person can set. The scheduled cut of itd-2611301548189679 builds on this forecast for the deadline a schedule may name.

## Mechanism

We expect a forecast from the last few cuts to place a cut's start well enough to meet a deadline, because most of a cut runs the same steps each week on a tree of similar size, and the parts that vary (a wait for a pull request, a re-roll, a job with no runner) are recorded as phases and gaps of their own, so a person sees them and can act on them instead of finding them folded into one total. The claim is shown wrong if, over the first several recorded cuts, the spread between the shortest and the longest is wider than any margin a person would accept, so that a start set from the forecast misses the deadline about as often as a start set by guess; or if most of a cut's length falls in gaps that no phase and no recorded cause explains.

## Scope Conditions

- A release cut that follows the steps `commands/launch.md` describes: a release reservation, `launch ship`, the receipts, a release pull request through its checks and a merge queue, and a release workflow that tags, publishes and deploys the site. A repository without one of these phases records nothing for it, never a zero. <!-- cond: cond-2612041635296864 -->
- Times come from the clock that saw them: the machine's for the steps run there, and the forge's for its checks, its queue and its runs. <!-- cond: cond-2612041635297004 -->
- Cuts under one release procedure. A change to the procedure, such as a new gate or a new macOS shard, makes the cuts before it a weaker ground for the forecast. <!-- cond: cond-2612041635291876 -->
- The forecast is of a cut's length, not of whether its gates pass. <!-- cond: cond-2612041635291072 -->

## Acceptance Criteria

- **Given** a release cut that reaches its tag, **when** it ends, **then** its timeline holds the start and end of each phase it ran: the freeze, the release reservation, the docs reviews, the emit and compose, the roll, the receipts, the preflight, the pull request's checks, the merge queue, each job of the release run, the tag, the publish and the site.
- **Given** a release run in which a job was cancelled, failed or was re-run, **when** the timeline is reported, **then** each attempt of that job has its own start, end and outcome, and the time taken by attempts that did not count is shown as such.
- **Given** a stretch of a cut in which no phase ran, such as a wait for a pull request, for a runner or for a person, **when** the timeline is reported, **then** the stretch shows as a gap with its start, end and length, and with its cause where one was recorded, and the phases and gaps together cover the whole time from the freeze to the site.
- **Given** a phase whose start or end no clock recorded, such as a step a person ran by hand outside abcd, **when** the timeline or a forecast is reported, **then** the phase is shown as not measured, no time is filled in for it, and it is not counted in a forecast as if it had been measured.
- **Given** recorded cuts in the repository, **when** a person asks for a forecast, **then** abcd gives the forecast length of the next cut from the freeze to the published release and of each phase, names how many cuts it rests on and which releases they were, and gives the shortest and the longest of them beside it.
- **Given** fewer recorded cuts than the forecast needs, **when** a person asks for a forecast, **then** abcd gives no forecast, says how many cuts it has and how many it needs, and shows the cuts it has as the measurements they are.
- **Given** a deadline a person names, such as Thursday 08:00, **when** they ask for a forecast, **then** abcd gives the latest start the forecast allows for that deadline and the number of cuts it rests on, so the person can set the schedule's start from it.
- **Given** a cut that stopped before its tag, refused at a gate or abandoned, **when** the next forecast is made, **then** that cut's timeline is kept and reported with the phase it stopped at, and the forecast of a published release says how many such cuts it left out.
- **Given** any length of time abcd reports about a cut, **when** a person reads it, **then** it is marked either as measured on a named cut or as forecast from a named number of cuts, and an estimate never appears in the form a measurement takes.

## Open Questions

- Where a cut's timeline lives, so that a forecast made on any machine or account reads every cut: the release's reservation branch on the shared remote, the development record beside the release's retrospective (itd-24), or the published release itself.
- How many cuts the forecast needs, and how it is figured: the median, the longest, or a margin over them. Settle it once real cuts are recorded, not before.
- Which surface shows the timeline and the forecast: the launch preview, the retrospective's seed (itd-24), `abcd status`, or a verb of its own.
- How the release run's jobs and re-runs are read: from the forge's record of the run once it ends, or as the watch of itd-2612021227368994 follows it.
- When a cut with no schedule starts its clock. With no freeze, the release reservation is the likely start.
- Whether the timeline also carries the usage a cut spent, which iss-2611101321036534 asks a cut to set against the usage left.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

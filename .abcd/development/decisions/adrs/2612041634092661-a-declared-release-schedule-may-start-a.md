---
id: adr-2612041634092661
slug: a-declared-release-schedule-may-start-a
status: proposed
date: 2026-12-04
supersedes: null
superseded_by: null
related_intents: [itd-2611301548189679]
related_rfcs: []
related_adrs: [adr-2610222222326104]
---

# ADR-2612041634092661: A declared release schedule may start a cut unattended

## Context

[adr-2610222222326104](2610222222326104-abcd-drives-agents-with-no-host-session.md) lets abcd drive agents with no host session only on the person's own invocation. Its first condition says a no-host drive starts only from a command the person typed in a terminal, and a repository's configuration can never start one.

itd-2611301548189679 asks for the opposite for one kind of work: a repository declares in its own configuration that abcd cuts a release on a fixed schedule, and the cut then runs unattended through the same steps a person-started cut takes. Its decomposition flagged the conflict as a reversal for a person to confirm. On 4 December 2026 the person confirmed in their own session that a declared schedule may start a cut unattended (dcn-2612041633522217).

## Decision

We will let a release schedule declared in a repository's configuration start a release cut with no one at a terminal. This narrows adr-2610222222326104's first condition for the scheduled release cut alone:

- Only a release cut may be started this way. Every other no-host drive keeps adr-2610222222326104's first condition unchanged: a repository's configuration can never start one or widen one.
- The repository's schedule alone starts nothing. A scheduled cut runs only on a computer whose person has allowed scheduled cuts for that repository in their own home configuration, which no checkout writes; the repository's schedule can only narrow when such a cut runs, never widen it. A schedule merged into a repository, or brought in with a clone, therefore starts no cut on anyone else's computer.
- The cut runs on the account of the person whose home allowed it: their subscription, their forge login and their route, as adr-2610222222326104 requires of every no-host drive.
- A change to the repository's schedule reaches the default branch through the same review as any other change to the repository's configuration, and only narrows what the person's home already allows.
- The scheduled cut takes every step and gate a person-started cut takes: the release reservation and merge hold, the dry run, the docs-fidelity review, the findings gate on major and critical records, the release pull request and the tag. A gate that refuses stops the cut and tells the person; nothing is waived because no one is present.
- The cut publishes no security advisory. Publishing keeps its one yes from a person per release (dcn-2612041639531352), so the advisories a scheduled release makes ready wait for that yes after the tag.
- adr-2610222222326104's other conditions still hold for every agent the cut starts: behind a wall, through the person's own route, and the hand-back of what it cannot finish.

How the schedule and the home allowance are declared, and how a running cut tells the person it started, are settled in itd-2611301548189679's spec before it is built; the two conditions above bind that spec.

## Alternatives Considered

- **The schedule only proposes, and a person's terminal starts each cut.** This keeps adr-2610222222326104 whole, but a weekly cut then waits on a person, which is the delay the intent exists to remove. Rejected by the person's ruling.
- **A named exception inside adr-2610222222326104.** This has the same effect as this record, but it edits an accepted record's decision in place. A separate record keeps the narrowing visible and makes it reversible on its own. Rejected.
- **Chosen: a separate record that narrows the first condition for the release cut alone.**

## Consequences

- A repository can cut its releases on a calendar without a person present. A failed gate now has to reach a person off the machine, which itd-2612021227368994 (following a release run to the published release) provides.
- The schedule becomes a trust input in two places. The person's home allowance decides whether scheduled cuts run on their computer at all; the repository's schedule, which whoever can merge to the default branch can change, decides only when within that allowance, and never what a cut does.
- Where the repository's committed facilitator.mode is auto, a person typing the cut was the last person between an agent-landed change and a published binary. Under this record a scheduled cut removes that person too: the gates above, the review of what lands, and the person's home allowance are what remain.
- On acceptance, AGENTS.md's Boundaries, which name `abcd drain --drive` as the one written exception to host-delegated agent work, gain this record as a second one.
- To reverse: withdraw this record, remove any declared schedule and home allowance, and return itd-2611301548189679 to drafts. adr-2610222222326104's first condition then applies to release cuts again, and a declared schedule can only propose a cut.

## Amendment — 2026-12-25: on auto the yes after the tag is a session's

The cut still publishes no security advisory. Where `facilitator.mode` is auto,
a session gives the yes that publishes each advisory whose fix the release holds,
after the checks [`commands/embargo.md`](../../../../commands/embargo.md) names
(dcn-2612111025096591, dcn-2612251306097571). While it is not auto, the yes
stays a person's, as it does where a check would mean opening a report from
outside the project (adr-2612241302351648).

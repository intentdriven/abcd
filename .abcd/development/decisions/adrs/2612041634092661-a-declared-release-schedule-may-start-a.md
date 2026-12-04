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
- Only a person sets or changes the schedule. A change to it reaches the default branch through the same review as any other change to the repository's configuration.
- The scheduled cut takes every step and gate a person-started cut takes: the release reservation and merge hold, the dry run, the docs-fidelity review, the findings gate on major and critical records, the release pull request and the tag. A gate that refuses stops the cut and tells the person; nothing is waived because no one is present.
- adr-2610222222326104's other conditions still hold for every agent the cut starts: the person's own account, behind a wall, through their own route, and the hand-back of what it cannot finish.

How the schedule is declared, who may change it, and how a running cut tells the person it started are settled when itd-2611301548189679 is planned.

## Alternatives Considered

- **The schedule only proposes, and a person's terminal starts each cut.** This keeps adr-2610222222326104 whole, but a weekly cut then waits on a person, which is the delay the intent exists to remove. Rejected by the person's ruling.
- **A named exception inside adr-2610222222326104.** This has the same effect as this record, but it edits an accepted record's decision in place. A separate record keeps the narrowing visible and makes it reversible on its own. Rejected.
- **Chosen: a separate record that narrows the first condition for the release cut alone.**

## Consequences

- A repository can cut its releases on a calendar without a person present. A failed gate now has to reach a person off the machine, which itd-2612021227368994 (following a release run to the published release) provides.
- The schedule in the repository's configuration becomes a trust input. Whoever can merge a change to it can change when cuts start, though not what a cut does. Its review is the guard.
- To reverse: withdraw this record. adr-2610222222326104's first condition then applies to release cuts again, and a declared schedule can only propose a cut.

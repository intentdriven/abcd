---
id: adr-2612100728177286
slug: every-runner-abcd-starts-meets-a
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-23T18:59:42Z
date: 2026-12-10
supersedes: null
superseded_by: null
related_intents: [itd-2612100728152309, itd-2609201916056194, itd-2612081252093459, itd-2610222215485265]
related_rfcs: []
related_adrs: [adr-2612081326465073, adr-2610222222326104, adr-42, adr-2610161621415708]
---

# ADR-2612100728177286: Every runner abcd starts meets a fail-closed guard, or gets no write access to a lane

## Context

A runner (itd-2609201916056194) starts a command-line agent harness headless
in a lane's tree. No person is there to answer a prompt, so what holds the
agent is the set of tools it is granted and abcd's guard. Three records
already bind parts of this:

- [dcn-2610161624025493](../../../work/decisions/dcn-2610161624025493-a-headless-claude-run-whose-role-s.md)
  has the claude runner hand each permission prompt of a role granted the
  shell to abcd's guard, through the harness's own approval callback. A launch
  of such a role is not started without the approver
  (`TestAShellLaunchWithNoApproverIsNotStarted` in `internal/core/runner`).
- The amendment of 2026-11-04 to
  [adr-2610222222326104](2610222222326104-abcd-drives-agents-with-no-host-session.md)
  has every agent a no-host drive starts carry abcd's guard, inside a wall,
  whichever way its work is paid for. It is written for the drive.
- [adr-2612081326465073](2612081326465073-a-harness-whose-repository.md), still
  proposed, sets four terms for a harness whose repository customizations
  cannot be switched off. Its third term makes abcd's hook the only approver
  under the harness's strictest policy, and requires a live run to show that a
  failing hook leaves the call unrun before any shell or file grant. It is
  written for that kind of harness, with agy as its case.

Harnesses differ in the seam they offer abcd. Some have a per-launch approval
callback; some have hooks; some hold the agent only by their own permission
system. agy's hooks fail open by vendor design: its documentation says a hook
that fails is logged and the call goes on. No record states one rule that
every runner meets, in every context and on shell and file calls alike, so
each new harness (Codex next, then others) would decide it again.

On 2026-12-10 the person confirmed that a guard ADR carries this rule as part
of the routing for the umbrella intent itd-2612100728152309
(dcn-2612100728080195).

Under adr-42 the guard is a filter against mistakes, not a security
boundary. This record does not change that. It asks that every call reach the
filter, and that a failure of the filter stop the call rather than let it
through. An OS sandbox around unattended runs is a separate record
(adr-2610161621415708, proposed).

## Decision

We will start a runner on a lane's tree for a role that writes files or runs
the shell only where every tool call the agent makes meets abcd's guard
through a seam that fails closed.

1. **Fail closed.** A call the guard did not allow does not run. That holds
   when the guard denies it, and also when the guard crashes, times out, is
   missing, or answers something the harness cannot read.
2. **Seams that qualify.** A harness's approval callback answered by abcd
   (the claude runner, dcn-2610161624025493). abcd's hook in a home abcd owns,
   under the harness's strictest policy, on the terms of adr-2612081326465073.
   A later seam where each approval reaches abcd and nothing fails open, such
   as agy's agent client protocol (iss-2612081327385416). Each runner names its
   seam.
3. **Shown, not assumed.** A runner gains shell or write grants in a lane only
   once its seam is shown: a live run on the exact harness version shows that
   a failing guard leaves the call unrun, on shell and file calls alike. This
   holds for every runner, the claude runner included, and for every grant,
   file tools included. adr-2612081326465073 decision 3 is the pattern: a committed
   probe script, a log per version, and a version with no passing log
   refused.
4. **A harness that cannot meet it gets no write access to a lane.** A harness
   whose hooks fail open (agy by vendor design), or that holds the agent only
   by its own permission system, gets one of two things. Either abcd
   puts its own enforcement around it, meeting points 1 to 3, or abcd routes
   it no role that writes and runs the roles it does route where nothing they
   write reaches the lane. Which of the two, and how, is the runner's to state
   and its spec's to prove.
5. **Never skip permissions.** No launch passes a harness's flag that skips
   permission checks or approves every request, whatever a configuration, a
   route or a flag asks for (adr-2612081326465073 decision 4, made general).
6. **Every context.** The rule binds every runner abcd starts: in a drive, in
   `abcd build`, in `abcd intent interview`, and in any later verb. Sub-agents
   the host session dispatches on its own are not runners abcd starts. The
   host's guard hook judges their calls, but under adr-42 it is a filter
   against mistakes, not a seam that fails closed. Those sub-agents are
   therefore outside this record's guarantee until the host offers such a
   seam, and itd-2612100728152309 tracks it.

This extends adr-2612081326465073 from a harness whose customizations cannot
be switched off to every harness, and extends the amendment of 2026-11-04 to
adr-2610222222326104 from the drive to every context. It reverses neither.
adr-2612081326465073's four terms stay as they are, as the terms one kind of
harness meets this rule by.

## Alternatives Considered

- **Amend adr-2612081326465073 instead of a new record.** It is still
  proposed, and its third term is the heart of this rule. But its title,
  context and terms are about repository customizations, and a rule for every
  harness reaches well beyond them. Folding a general rule into it would make its
  agy-specific terms read as general. Rejected; this record cites it as the
  pattern.
- **Trust each harness's own permission system.** Most harnesses have one,
  and a person can set it strictly. But abcd cannot read what it allows,
  the person's own setting can change between launches, and a lane's work
  would then be held to a rule abcd neither sees nor records. Rejected.
- **Refuse every harness without an approval callback.** It is the simplest
  rule. But it would refuse agy, whose hook under a strict policy may well
  fail closed once shown, and it would refuse read-only roles that cannot harm
  the lane. Rejected in favour of points 3 and 4.
- **A fail-closed guard for writing roles, shown live per version, and no
  write access otherwise (chosen).** It carries adr-2612081326465073's
  pattern to every harness and gives every runner the same test before it
  gains a grant in a lane.

## Consequences

- Every runner a role can be handed to names its seam under point 2 and
  passes the probe of point 3 for its harness version before it gains shell
  or write grants in a lane, or takes point 4's answer. The umbrella intent
  itd-2612100728152309 carries that step for every runner abcd has.
- itd-2612081252093459's antigravity runner meets this rule through
  adr-2612081326465073 and needs nothing further.
- A Codex runner, and any later harness, names its seam, probes its failure
  behaviour per version, and inherits points 1 to 6 without restating them.
- An API builder (the last step of the umbrella) runs no external harness at
  all. It meets this rule by having abcd judge each tool call it runs, before
  it runs.
- This record adds no brief invariant. The person's routing of 2026-12-10
  asked for an invariant for the spend rule only. An invariant for this rule
  is owed when the person accepts it.

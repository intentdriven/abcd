---
id: itd-2612310009080160
slug: a-model-from-another-vendor-can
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

# Another vendor's model challenges a plan before the build

## Press Release

> **Before anything is built, a person can have another vendor's model challenge the technical plan.** Once the product questions are answered, abcd sends the plan, and the code it has to read, to Codex or to a model the person has connected. The session checks each point that comes back against the code and the record before anything in the plan changes, and shows the person which points held, which did not and which it could not check. abcd says beforehand what will leave the computer and what it spends, and sends nothing the person's own settings have not allowed.
>
> "The plan read well to the model that wrote it and to the one that reviewed it," said Carol, a tech lead. "A second vendor asked how it would behave half-way through a change. We checked, found it had no answer, and fixed the plan before anyone wrote a line."

## Why This Matters

A fault in a plan is cheapest to remove before the build. abcd can already send a finished change to Codex or to a connected model for a code or security review (`abcd land review codex`, `abcd land review <provider>`, and the reviewers inside a build), but nothing in the record sends a plan. The plan reviews abcd has run on the host's own agents: the auto-plan lane of `abcd build` hands a draft to two of them, one for design and one for record discipline, and a runner or a reviewer route is not used there.

Two reviewers from one vendor can share blind spots. That is plausible, and it is not shown for this project.

## Mechanism

We expect a model from another vendor to raise faults in a plan that the same-vendor reviews missed, because it was trained differently. A comparison of three vendors' reviewers on code is planned, and a few plans can be added to it. The idea would be shown wrong if, on those plans, the other vendor raises no point that holds after checking and that the same-vendor reviews had not raised, or if so few of its points hold that checking them costs more than they are worth.

## Scope Conditions

- Technical plans whose product questions are answered; a model cannot settle an open product choice.
- A person who has a Codex sign-in or a connected model, and whose own settings allow the plan and the code it reads to be sent there.

## What's In Scope

- Sending one technical plan, and the files it has to be read against, to Codex or a connected model before the build.
- The session checking each point before the plan changes, and the result shown to the person.
- Saying beforehand what leaves the computer, and afterwards what the run used.

## What's Out of Scope

- Settling product questions.
- The review of a finished change, which `abcd land review` and a build already give.
- Comparing the vendors' reviewers on code.

## Acceptance Criteria

- **Given** a plan with a product question still open, **when** a challenge by another vendor's model is asked for, **then** nothing is sent and abcd names the open question.
- **Given** a plan whose product questions are answered, and a vendor the person's own settings allow for this repository, **when** a challenge is asked for, **then** abcd says what will be sent and to whom, and sends the plan and the files it is to be read against, with detected secrets blanked.
- **Given** a plan and the files it is to be read against, **when** they would be sent, **then** they go only under the refusals `abcd land review` applies to a change and, where a key pays for the call, under the spending limit adr-2612261157312670 requires for a connected review of a change.
- **Given** a vendor or a repository the person's own settings do not allow, **when** a challenge is asked for, **then** nothing is sent, and no setting in the repository can change that.
- **Given** points returned by the other model, **when** abcd reports them, **then** each is marked as held, not held or not checkable, with what the session looked at.
- **Given** a returned point with no mark, **when** the challenge is to be recorded as finished, **then** abcd refuses and names the point.
- **Given** a model that declines, fails or returns nothing usable, **when** the run ends, **then** abcd says which, and the plan is not reported as challenged.
- **Given** a finished challenge, **when** the person reads its result, **then** it states the model asked and what was sent, and the usage the vendor reported where it reported one.

## What It Costs

The other vendor's allowance or money, time, false alarms to be checked, and the plan and the code it reads leaving the computer. A vendor may also refuse: in a comparison made in December, one refused every security review asked of it.

## Prior Art

- [itd-2612090324132384](../planned/itd-2612090324132384-a-team-that-works-in-codex-can-have-abcd.md): Codex reviews a finished change on the person's own sign-in. Its terms for what is sent are the starting point here.
- [adr-2612261157312670](../../decisions/adrs/2612261157312670-a-connected-review-may-send-a-change-s.md): the accepted rule for sending a change's files to a provider with a key, for a lane's code or security review. It does not cover a plan, so planning has to say what permission a plan needs.
- [itd-2612241131523235](../planned/itd-2612241131523235-a-person-points-one-of-a-build-s-two.md): a connected model as one of a change's reviewers. It reviews no plan.
- [itd-2612100728152309](itd-2612100728152309-a-person-assigns-each-role-the-builder.md): any role on any route the person chooses, the planner among them. It asks for no challenge to a plan.
- [itd-2612231258074417](../planned/itd-2612231258074417-a-reviewer-is-handed-the-decisions.md): hands a reviewer the decisions a change touches. A model challenging a plan needs the same for the decisions the plan rests on.
- [itd-22](../planned/itd-22-harness-portability.md): makes abcd run inside other hosts. It sends no plan anywhere.
- [Adversarial review scales with blast radius](../../principles/adversarial-review-scales-with-blast-radius.md): already asks for two reviewers with different lenses before a plan is carried out. What is new here is that one may come from another vendor, not that a plan is reviewed.

## Open Questions

1. When does it run: always, for plans above some size, or when the person asks?
2. Can a finding hold the plan?
3. Where is the answer kept?
4. Is it one of the two reviews planning already has, or a third?
5. May Codex be sent a plan, above all one for abcd's public repository? dcn-2612261148211457 covers reviews of changes there, and itd-2612090324132384 gives Codex the code and security review of a change and no other role.

## Decomposition

| Part | Type | Home |
|---|---|---|
| sending a plan to another vendor's model, checking each point, showing the result and the cost | capability | this intent |
| what may leave the computer for a plan | trust rule | an ADR at planning, beside adr-2612261157312670 |
| two reviewers with different lenses before a plan is carried out | stance | the principle already written |
| the request's shape and the kept answer | plumbing | the brief, at planning |

Verdict: FILE-AS-IS. Typed links: none; it reuses the sending terms of itd-2612090324132384 and waits on no part of it.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

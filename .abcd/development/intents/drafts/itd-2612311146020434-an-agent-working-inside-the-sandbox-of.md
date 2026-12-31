---
id: itd-2612311146020434
slug: an-agent-working-inside-the-sandbox-of
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610161621364075]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# An agent in the sandbox cannot start an installed background service

## Press Release

> **An agent working inside abcd's sandbox cannot start a background service that
> is installed on your account and not already running.** A project that builds
> and tests with ordinary tools still passes inside the sandbox, and where a tool
> cannot work without such a service, abcd names the tool and says what you can
> do.
>
> "I leave runs going overnight," said Maya, an autonomous-development
> practitioner. "Now I do not have to wonder whether an agent started one of my
> idle background services while I was away."

## Why This Matters

The sandbox
([itd-2610161621364075](../planned/itd-2610161621364075-a-person-who-leaves-abcd-to-run-on-its.md))
promises that the agents abcd launches can change their own work and nothing else
on the computer. A background service installed on the person's account runs
outside the sandbox, so work such a service does because an agent started it is
not held by the sandbox.

On 31 December 2026 the product thinker ruled that the sandbox may go out with
this one limit stated openly in its guide, and that closing the limit is filed as
a follow-up intent. This is that intent. The ruling covers this limit and no
other. Of the sandbox's promise, that an agent can change its own work and
nothing else on the computer, it qualifies this one point alone: what an
installed background service does when an agent starts it. It loosens nothing
else in that promise.
On macOS the agent cannot install a new service; for Linux that is still to be
shown. The limit concerns services that are already there.

Until this intent ships, the guide is to say that an agent inside the sandbox can
start a background service already installed on the person's account, and that
what the service does is not held by the sandbox. It may say that the agent
cannot install a new one for macOS, and not for Linux until that is shown. The
sentence is a condition of step 25, which writes the guide, of
[spc-2610161751056096](../../specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md);
step 10 of that plan says the limit with what a run already tells a person.

It was not done at once because closing the limit today would stop some ordinary
tools from working inside the sandbox.

## What's In Scope

- An agent inside abcd's sandbox cannot start a background service installed on
  the person's account.
- The ordinary tools a build needs go on working inside the sandbox.
- The sandbox's guide states the limit while it is open, and stops stating it
  once it is closed.

## What's Out of Scope

- Installing a new service. On macOS the agent already cannot; for Linux that
  is still to be shown.
- Which websites and services on the network an agent may reach
  ([itd-2610161710315026](itd-2610161710315026-a-person-who-lets-abcd-s-agents-run.md)).
- Windows, as the sandbox itself leaves it out.

## Mechanism

We expect that refusing a sandboxed agent the start of an installed service keeps
the work the agent sets going inside the sandbox, because what the agent runs
itself is already held there. It would be shown wrong if, with the limit closed,
a service the agent set going still ran outside the sandbox, or if people turned
the sandbox off because a tool they need had stopped working. (Agent-proposed,
2026-12-31; not confirmed by the product thinker.)

## Scope Conditions

- macOS and Linux, as for the sandbox this builds on.
- Agents working inside abcd's sandbox. A person's own session outside it is not
  covered.
- Services installed on the person's account.

## Acceptance Criteria

> _Agent-seeded proposals, not confirmed by the product thinker: each is walked in the planning
> interview and accepted, edited or struck._

- **Given** an agent inside the sandbox and a background service installed on the
  person's account that is not running, **when** the agent tries to start it,
  **then** the service does not start and the run records the refusal.
- **Given** a project whose build and tests use only ordinary tools and pass
  inside the sandbox before this limit is closed, **when** they run inside it
  afterwards, **then** they still pass.
- **Given** a build that needs a tool which cannot work without such a service,
  **when** a run reaches that tool, **then** abcd names the tool and says what the
  person can do, so that the failure is never left unexplained.
- **Given** a release of abcd in which the limit is open, **when** a person reads
  the sandbox's guide, **then** it states the limit in plain words; **given** a
  release in which it is closed, **then** the guide no longer states it.
- **Given** macOS or Linux, **when** abcd's checks run on that system, **then** a
  test there fails if a sandboxed agent can start an installed service.

## Prior Art

- [itd-2610161621364075](../planned/itd-2610161621364075-a-person-who-leaves-abcd-to-run-on-its.md),
  the sandbox this builds on, with its account of how others hold agents that run
  unattended.
- [adr-2610161621415708](../../decisions/adrs/2610161621415708-abcd-s-command-guard-steers-agents-an-os.md)
  (proposed): the boundary for an unattended run is the operating system's
  sandbox.
- [adr-42](../../decisions/adrs/0042-guard-parse-layer-is-a-mistake-filter.md):
  the command guard is a mistake filter and not a boundary, so it is not what
  closes a limit like this one.

How others close this particular limit was not researched for this draft; the
planning does that.

## Open Questions

- Which ordinary tools need such a service, and how do they go on working inside
  the sandbox? This one is settled first.
- May a person allow a named service for a project, and where is that choice
  kept?
- How is the limit shown until it is closed: in the guide alone, or also when a
  run starts?
- How is the promise proven on a Mac and on Linux?

## Decomposition

Routed by the agent on 2026-12-31; a person confirms it at the planning
interview.

| Part | Type | Home |
| --- | --- | --- |
| a sandboxed agent cannot start an installed background service | capability | this intent |
| nothing a sandboxed agent sets going runs outside the sandbox | trust rule | an ADR and a brief invariant, at planning |
| the ordinary tools a build needs go on working | capability | this intent |
| the guide states the limit while it is open | stated limit | the sandbox's guide, owed by step 25 of the sandbox plan, and what a run tells a person, from step 10 |

Verdict: FILE-AS-IS. Typed link: builds on itd-2610161621364075.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

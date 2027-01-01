---
id: adr-2612311222136255
slug: a-test-an-agent-wrote-runs-only-through
status: proposed
date: 2026-12-31
supersedes: null
superseded_by: null
related_intents: [itd-2612302121453261, itd-2610161621364075]
related_rfcs: []
related_adrs: [adr-22, adr-2610161621415708]
---

# ADR-2612311222136255: A test the feature's writer wrote runs only through the sandbox seam

## Context

[itd-2612302121453261](../../intents/planned/itd-2612302121453261-abcd-offers-a-test-for-each-thing-the.md) has abcd run tests that its writer agent wrote, on two versions of a project and with a behaviour broken on purpose. Such a test is code nobody has read, run on the person's computer. The product thinker ruled that it runs only inside abcd's sandbox, for new behaviour too, and that the feature waits until the sandbox holds it. The sandbox's seam, `fence.Fence`, already takes any command. The policies it derives today are for agents, and a lane's reaches the model's hosts.

## Decision

We will start a test this feature's writer wrote only as the command `Fence.Wrap` returns, from one package, under a launch kind of its own: no host, no port, no network, no credential, no git directory, an empty home folder, a time limit, and writes to a throwaway copy, its cache and its temporary folder alone. It needs a fence that passed its check, whatever the person's setting for agent launches says. Where there is none, nothing runs and the result reads "not proven here". The test stays outside the project's tree until the change that carries it has passed its two reviews. One that then joins the project runs outside the sandbox, as all the project's other tests do.

The rule covers that writer's tests. Outside it are two places that run tests an agent wrote: the model comparison's run of a project's check on a copy a model wrote (`internal/core/matrix`), which is no sandbox, and an implementer's own tests, which run under its lane's policy where the lane is fenced, and under none where it is not. The rule of no network and no credential is true of abcd's own runs of the writer's tests; an implementer that holds a test's text works in its lane's sandbox, which reaches the model's hosts.

## Alternatives Considered

- **A lane's policy.** No new kind, but the run would reach the network.
- **A bounded run without a sandbox**, as model comparisons do today. Works on every computer, and keeps the home folder and the network in reach. Refused by the ruling.
- **Follow the person's off switch.** One setting for everything, but the switch was offered for agent launches, and the ruling on tests has no exception.
- **Ports of the run's own**, as launches that run tests have. More tests would run, but a port is a way in that a run does not need.
- **A kind of its own through the seam**, with no port (chosen).

## Consequences

The feature does nothing on a computer with no sandbox. A test that needs a port or a sandbox of its own reads "not proven here". One limit of the sandbox bears on this (dcn-2612311146337555): what runs inside can start a background service already installed on the account, which the sandbox does not hold. The sandbox's spec, spc-2610161751056096, lists its other known limits. The launch kind, the package and the copy get a design review and a security review before they are built, and the brief states the rule as an invariant in the same change.

The product thinker ruled on 2027-01-01 that a reviewed test that has joined the project runs outside the sandbox, and that a new, unreviewed one runs only in it. A new test therefore cannot show anything that needs the internet, a sign-in or the person's own files, and such a promise reads "not proven". Whether all tests are to be held to the sandbox is an open question, to be looked at again later; this record undertakes no such change.

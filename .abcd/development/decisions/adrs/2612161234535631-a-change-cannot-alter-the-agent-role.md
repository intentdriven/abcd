---
id: adr-2612161234535631
slug: a-change-cannot-alter-the-agent-role
status: proposed
date: 2026-12-16
supersedes: null
superseded_by: null
related_intents: [itd-2612161234177016, itd-2612161229129789, itd-2612100728152309]
related_rfcs: []
related_adrs: [adr-2612100728170293, adr-2612100728177286]
---

# ADR-2612161234535631: A change cannot alter the agent role that judges it, and an assurance role keeps a floor

## Context

itd-2612161234177016 makes every agent abcd starts a role with a fixed
identity and a stated need, and lets a repository shape the roster: switch a
role on or off, add project context to it, lower its strength. A repository's
files are also what a change edits. Without a rule, the change under review
could lower the security reviewer to the smallest model, switch the
accessibility reviewer off, or rewrite a reviewer's added context to excuse
itself, in the same diff it wants approved. adr-2612100728170293 already keeps
spend and routes with the person's own layer, but it lets a repository lower a
class on a paid route, and lowering is exactly the cheap direction an author
would take to weaken a review. The reviewers of the ideate verdict on modular
agent roles of 16 December found this independently; the person confirmed it as
an architecture decision the same day (the split recorded with
itd-2612161234177016).

## Decision

We will read the role configuration that judges a change from the base of
that change, never from its head: the roster, each role's added context, its
strength and whether it runs come from the commit the change is measured
against, so a change that edits them takes effect for the changes after it,
not for itself.

We will give each assurance role (the security reviewer, and any role abcd
marks as assurance) a floor: a strength below which no repository layer, flag
or environment variable can take it, and a run in which it cannot be switched
off where the change touches what it guards. Only the person's own layer may
lower an assurance role below its floor, and the effective-role view and the
run record name every such lowering.

## Alternatives Considered

- **Base for the judging configuration and a floor for assurance roles
  (chosen).** Closes both ways a change could weaken its own review while
  leaving a repository its say for every later change.
- **Read the configuration from the head, and flag edits to it for a person.**
  Rejected: under the facilitator on auto nobody may read the flag before the
  change lands, and the review it would have weakened has already run.
- **No repository role layer at all.** Rejected: repositories do need different
  reviewers (a UX reviewer for a product with screens, none for a library), and
  the person confirmed the repository's say over which roles run.
- **A floor only, with the head's configuration.** Rejected: a change could
  still switch off or reword any role that is not an assurance role, the UX and
  accessibility reviewers among them.

## Consequences

- A change that edits the roster is reviewed by the roster it replaces; its own
  edit applies from the next change. The first change that adds a role
  therefore runs without it.
- Every place that resolves a role for a review (a build lane, a drain lane,
  the session's own review dispatch) reads the configuration at the change's
  base commit, and the run record names that commit.
- abcd keeps a list of assurance roles and their floors, owned by the person's
  layer and the bundled defaults, never a repository's.
- A host's own agent files are outside abcd's reading; a project agent file
  that shadows a shipped role is something abcd must detect at dispatch, as the
  role intent's criteria require.

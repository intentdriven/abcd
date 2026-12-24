---
id: adr-2612100728170293
slug: only-the-person-s-own-configuration
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-23T18:59:42Z
date: 2026-12-10
supersedes: null
superseded_by: null
related_intents: [itd-2612100728152309, itd-2611011230226453, itd-2611101419006280, itd-2609201916056194]
related_rfcs: []
related_adrs: [adr-2611011332427073, adr-2611011231015519, adr-2609300107513982, adr-2612081302311943, adr-2610222222326104]
---

# ADR-2612100728170293: Only the person's own configuration layer may make a route spend money

## Context

abcd runs an agent or calls a model on a route. Some routes bill the person
for each use: the claude runner's key route, a provider block that names a
key, and the antigravity and Vertex key routes now being built
(itd-2612081252093459, itd-2612081243126597). Other routes bill nothing per
use: the host session and a subscription sign-in. adr-2611011231015519 draws
the same line when it says a route that bills no money needs no budget.

Parts of the rule that a repository cannot spend the person's money are
written key by key, in rulings and code, and in no single record:

- Ruling AA(b) of 2026-09-29 makes the `runner` namespace and any provider
  block that names a key the machine layer's alone
  (`internal/core/runner/config.go`, `internal/core/oracle/config.go`;
  `TestRunnerBlocksAreTheMachines`, `TestAProviderBlockInTheRepositoryIsRefused`).
- Rulings RN2 and OC2 of 2026-10-02 let a repository route a role to `host`
  only; a repository route to a runner is skipped with a diagnostic
  (`TestRepoRouteToARunnerIsSkipped`).
- adr-2609300107513982 and invariant 29 keep a keyed block on the machine
  layer for every API kind.
- `models.classes`, `models.effort`, `review.max_reviewers` and
  `roles.<role>.timeout` are read from the machine layer or the bundled
  default alone, because each decides what the person's key spends
  (itd-2610240922461281 decision 3 for the class map, itd-2611101419006280
  decision 6 for effort; `TestTheRepositoryCannotSetTheCeilingOrTheClassMap`,
  `TestARepositoryEffortIsSkipped`, `TestARepositoryTimeoutIsSkipped`).

adr-2611011332427073, still proposed, states the general form: a repository
never grants capability or trust, and paid routes are the person's keys, read
from home and the invocation only. It also accepts that a repository's tier
table may raise what the person spends, because a tier adds no paid route.

The umbrella intent itd-2612100728152309 adds new keys: a class per role, a
per-context overlay for the drive, `abcd build` and in-session work, new
runners (antigravity, Codex) and an API builder. Each new key is a new way a
repository could turn spending on. No brief invariant states the rule. On
2026-12-10 the person confirmed that a trust ADR and an invariant carry it
(dcn-2612100728080195).

## Decision

We will let only the person's own configuration layer,
`~/.abcd.noindex/config.json`, make a route spend money, and only it assign a
role to a route that spends money or to a route other than `host` that runs
outside abcd's guard.

1. **What spends.** A route spends money when a launch or a call on it is
   billed to the person per use: a runner's key route, a provider block that
   names a key, and any later route billed the same way. The host session and
   a subscription sign-in route spend no money in this sense, though they draw
   on a usage window the person shares across roles. A route runs outside
   abcd's guard when the calls its agent makes do not meet abcd's guard
   through a seam that fails closed (adr-2612100728177286).
2. **What only the person's layer does.** Only the person's layer enables a
   runner, chooses a runner's route (sign-in or key), names a provider block
   that carries a key, and assigns a role, a class or a context to a route
   that spends money or to a route other than `host` that runs outside abcd's
   guard. Only it sets what such a route may spend: the class map, the
   effort per class, the reviewer ceiling, the timeout per role and the
   budget of adr-2611011231015519. A
   restriction from another layer may tighten any of these, never loosen or
   replace it. Whether a role that writes may go to a route outside the
   guard at all is adr-2612100728177286's to decide. This holds in every context: the drain and its
   drive, `abcd build`, and sub-agents a session dispatches.
3. **What a repository may do.** A repository's layer may name roles, routes
   and classes. A value it names takes effect only where it spends no money: a
   role kept on `host`, a keyless provider, or a class on a route that bills
   nothing. On a route that spends money, a repository's class may lower the
   class the person's layer resolves, never raise it. A repository value that
   would enable a spending route, raise a class on one, or assign a role to a
   route other than `host` that spends nothing but runs outside abcd's guard,
   is skipped or refused with a diagnostic that names the key and the
   person's file. It is never silently honoured. The rule covers the class keys that exist as well
   as those to come: `review.reviewers` and `review.judge`, which name the
   reviewers' and the judge's classes, are routing keys under it, so on a
   spending route a repository's value for either may lower the class the
   person's layer resolves and never raise it.
4. **What an invocation may do.** The person's consent to spend money, or
   to run a role outside abcd's guard on a route other than `host`, lives in
   their file, and neither a flag nor an environment variable carries any of
   its own. A flag or an
   environment variable read for one run may choose only among the routes the
   person's layer assigned to that role in that context; a route assigned to
   a role for `abcd build` is not thereby assigned to it for the drive. It
   never points a role at a route the person's layer did not assign that role
   in that context, never enables a runner or a route, and never raises a
   class on a route that spends money; it may lower one. On a route it keeps,
   it may ask only for a model the person's file assigns to that role on that
   route in that context, or the model the person's class map gives a class it
   lowered to. On a route that spends money, a model that resolves to no class
   in the person's class map is refused. A flag or an environment variable
   that asks for more is refused before any launch, with a diagnostic naming
   the role, the route and the person's file.
5. **No other layer stands in.** The gitignored per-repository file of
   adr-2611011332427073 and a repository the person trusted from their home
   are not the person's layer for these keys.
6. **Setting it is the person's act.** An agent does not write the person's
   file. The guard already refuses a shell line or a host file tool that
   writes, moves or removes it (invariant 28;
   `TestSettingTheFacilitatorIsThePersonsAct`). Under adr-42 that refusal is a
   filter against mistakes, not a lock on the person's own account.

This applies the third exemption of adr-2611011332427073, the keys that belong
to the person, to every routing key. For these keys an invocation chooses only
among the routes and models the person's layer assigned to the role in that
context, and never raises a class on a route that spends money.

## Alternatives Considered

- **Keep the rule key by key, in code comments and rulings (today).** Each
  key is right on its own. But a new key, such as a class per role or a
  context overlay, carries no rule until someone writes one, and the drive's
  key route and the API builder add several at once. Rejected.
- **Let a repository the person trusted from their home enable a spending
  route.** It would let a team share a paid setup. But trust in a repository's
  instructions is not consent to spend money on its behalf, and one change to
  a trusted repository would move every person's spend. Rejected.
- **Let the repository raise the class on a spending route, bounded by the
  budget alone.** adr-2611011332427073 accepts this for tiers. The budget
  bounds the total, but a repository could still move each launch to the most
  expensive model the person maps, and the person would learn of it only when
  the budget pauses the work. Rejected for spending routes; kept for routes
  that bill nothing.
- **Only the person's layer enables a spending route; a repository names
  routes and classes, and they take effect only where nothing is spent
  (chosen).** It keeps today's keys as they are, gives every new key the same
  answer, and leaves a repository free to shape the work on routes that cost
  the person nothing.

## Consequences

- The brief gains invariant 33, which names this rule and binds abcd as it
  builds itd-2612100728152309.
- `review.reviewers` and `review.judge` are read under point 3 wherever a
  reviewer or the judge runs on a route that spends money; the umbrella's
  class-per-role step reads them through the same rule as
  `roles.<role>.class`.
- Each step of the umbrella's build path that adds a key declares it under
  this rule when it lands: `roles.<role>.class` (a repository, a flag or an
  environment variable may lower it on a spending route, never raise it), `contexts.*` (a repository's overlay never moves a role
  onto a spending route), each new runner's route key and credential, and the
  API builder.
- Each new harness's credential is read only for a route the person's layer
  enabled. The drive's refusal of billing variables
  (`internal/core/runner/profile.go`) grows with each harness.
- The read view of the effective table (the umbrella's first step) shows, for
  each role and context, which layer set the route and the class, and names
  any repository value this rule skipped.
- adr-2611011332427073 is not reversed. Its order still puts the invocation
  over every file for an ordinary key. For a routing key under this rule, the
  invocation picks among the person's own assignments and never adds one, so
  a paid route read from the invocation is always one the person's file
  already gave that role. Its tier clause, where a repository's
  tier may raise spend, is narrowed for spending routes once tiers give way to
  classes (the umbrella's fourth step). That ADR is still proposed, so the
  person can fold these narrowings into it when they accept it.
- A second narrowing of adr-2611011332427073 is declared here. That ADR reads
  a spending cap as a restriction from any layer. Under this rule the budget
  of adr-2611011231015519 on a spending route is set in the person's layer
  alone: no other layer creates it, raises it or stands in for it, so a
  spending route with no budget in the person's layer has none from anywhere
  else. A cap from another layer still holds where it is tighter, as every
  restriction does.
- A team that wants a shared paid setup writes it as documentation each
  person copies into their own file. abcd does not carry it from the
  repository.

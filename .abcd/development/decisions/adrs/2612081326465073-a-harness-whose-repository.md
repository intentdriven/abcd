---
id: adr-2612081326465073
slug: a-harness-whose-repository
status: proposed
date: 2026-12-08
supersedes: null
superseded_by: null
related_intents: [itd-2612081252093459, itd-2609201916056194, itd-2610222215485265]
related_rfcs: []
related_adrs: [adr-2610222222326104]
---

# ADR-2612081326465073: A harness whose repository customizations cannot be switched off launches only from a tree with no executable customization roots, under a guard hook that fails to ask

## Context

A runner (itd-2609201916056194) starts a command-line agent harness headless
in the tree it works on. Two records already hold every such agent to abcd's
guard. [dcn-2610161624025493](../../../work/decisions/dcn-2610161624025493-a-headless-claude-run-whose-role-s.md)
has the claude runner hand each permission prompt to abcd's guard through the
harness's own approval callback, and keeps the target repository's hooks,
plugins and instructions out with the switches the harness offers for it.
[adr-2610222222326104](2610222222326104-abcd-drives-agents-with-no-host-session.md),
in its amendment of 2026-11-04, has every agent a no-host drive starts run
walled, in a home holding abcd's hooks and nothing of the person's, with abcd's
guard inside the wall.

itd-2612081252093459 adds a runner for the Antigravity CLI (agy, 1.5.26
checked on 2026-12-08), and agy breaks both assumptions. It reads the
repository's own customizations from the tree it starts in, and no switch turns
them off: `AGENTS.md` and `GEMINI.md` at every level up to the root, always on,
and the `.agents/` folder (with its aliases `.agent/`, `_agents/` and
`_agent/`) holding rules, skills, subagents, a `hooks.json` and plugins, each
plugin able to carry its own hooks and MCP server configuration. The first two
are text the model reads; the folder can run code, its hooks before any tool
call abcd's guard would see. agy has no approval callback in print mode either.
It offers a `PreToolUse` hook, read from its home or the workspace and never
from the per-launch settings, and documents that a hook which fails falls back
to the permission policy rather than to a refusal; and it has a flag that skips
every permission check. In print mode, an action that needs an approval it
cannot get is soft-denied: the run goes on and the action does not happen.

The question this record settles is the general one: what abcd requires before
it launches any harness whose repository customizations cannot be switched
off, so that the next such harness inherits the rule rather than re-deciding
it.

## Decision

We will launch a harness whose repository customizations cannot be switched off
only on these four terms.

1. **No executable customization root in the tree.** Before the launch, abcd
   looks for every folder the harness reads from the tree that can run code
   (for agy: `.agents/`, `.agent/`, `_agents/` and `_agent/`, wherever the
   harness reads them) and refuses the launch, naming the path, before
   anything starts. Customizations that are text alone and cannot be kept out
   (for agy: `AGENTS.md` and `GEMINI.md`) are accepted, and the run's record
   names each one as repository rules read; they can steer the model, but run
   nothing, and every tool call the model makes still reaches the guard.
2. **The harness's home is abcd's.** The harness runs with a home abcd built
   for the launch, or the person's drive profile under the wall of
   adr-2610222222326104: abcd's guard hook and nothing of the person's, no MCP
   server, and its settings passed inline on each launch.
3. **The guard is a hook whose failure falls to ask, and ask is denied
   headless.** The launch pins the harness to its asking mode with no allow
   rules of its own, so abcd's guard hook is the only approver of any tool
   call. A hook that crashes, times out or answers something unreadable leaves
   the call at ask, and a headless run cannot be asked, so the call is denied.
   The hook denies every tool it does not know.
4. **Never skip permissions.** No launch passes the harness's skip-permissions
   flag or an automatic approval mode, whatever a configuration, a route or a
   flag asks for.

## Alternatives Considered

- **Launch anyway and rely on the guard.** Rejected: a repository's hooks and
  plugins run as the harness starts and around its tool calls, outside the
  one seam the guard answers, so the guard would not see what they do.
- **Start the harness in an empty directory and add the tree as an extra
  workspace folder.** Not chosen yet: it may keep the customizations out, but
  the probe of 2026-12-08 could not test it, since the relocated home it ran
  under was not signed in. If a later probe shows that it keeps both the text
  and the folders out, the refusal of decision 1 narrows to what still loads,
  by a decision against this record.
- **Copy the tree without its customization roots and run there.** Rejected:
  the agent's changes would have to be carried back to the real tree, and the
  copy's git state would differ from the branch the lane builds.
- **Skip permissions inside a sandbox.** Rejected: the amendment of
  2026-11-04 to adr-2610222222326104 has every agent abcd starts carry its
  guard, and a sandbox fences the machine, not what the agent does in the
  tree.
- **Chosen: refuse a tree with executable customization roots, record the text
  ones, run in abcd's home, and make abcd's hook the only approver, with every
  failure falling to a denial.** It reuses the guard and the wall as they
  stand, and its cost is that a repository using those folders cannot be built
  on such a harness until the harness offers a switch or a seam where nothing
  fails open.

## Consequences

- itd-2612081252093459's antigravity runner refuses a tree holding `.agents/`,
  `.agent/`, `_agents/` or `_agent/`, and records `AGENTS.md` and `GEMINI.md`
  as repository rules read. abcd's own repository holds none of those folders,
  so it can be built on agy.
- A repository that uses agy's customization folders cannot have its work
  built on agy by abcd. The agent client protocol adapter, captured as
  iss-2612081327385416, is the later seam where every approval reaches abcd and
  nothing fails open.
- The brief's invariants gain the rule (invariant 30), binding abcd as it builds
  itd-2612081252093459; until that intent ships, no runner reads it.
- A further harness of this kind lists its own roots in its runner and inherits
  the four terms without restating them.
- This extends dcn-2610161624025493 and adr-2610222222326104 to a harness with
  no approval callback and no switch for the repository's customizations; it
  reverses neither.

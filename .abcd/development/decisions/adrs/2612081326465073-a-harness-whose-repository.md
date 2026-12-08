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

# ADR-2612081326465073: A harness whose repository customizations cannot be switched off launches only from a tree with no executable customization roots, under a guard hook that fails to a strict policy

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
checked on 2026-12-08), and agy breaks both assumptions. What follows is
marked as observed (a probe of 2026-12-08, by name) or as documented (agy's
bundled customization guide and `hooks.md`, version 1.5.26); anything else is
unconfirmed.

- **Customizations, documented.** agy reads the repository's own
  customizations and no switch turns them off: `AGENTS.md` and `GEMINI.md`,
  and the `.agents/` folder (with its aliases `.agent/`, `_agents/` and
  `_agent/`) holding rules, skills, subagents, a `hooks.json` and plugins, each
  plugin able to carry its own hooks and MCP server configuration, found by
  walking from its working directory up to the repository root, the folder
  holding `.git`. Its user-level configuration is `~/.gemini/config/`. The text
  files are read by the model; the folder can run code, its hooks before any
  tool call abcd's guard would see.
- **Customizations, observed.** Probe P4 found a rule in a `.agents/` folder
  above a git workspace not applied, and the same rule inside it applied.
  Whether agy reads a `.gemini/` folder inside the tree is unconfirmed.
- **The hook, documented.** agy has no approval callback in print mode. It
  offers a `PreToolUse` hook whose answer is `allow`, `deny`, `ask` or
  `force_ask`, may rewrite the call's arguments with a shallow `overwrite`, and
  is parsed strictly; a user or workspace hook that fails (a non-zero exit, a
  timeout, output it cannot parse) is logged and fails open to the permission
  policy.
- **The hook, observed.** Probes H1 to H3 found that a workspace `hooks.json`
  trusted only through the per-launch settings never ran. No hook has been
  observed allowing, rewriting, failing or timing out: a hook needs a
  signed-in home, and the first probe stopped at the sign-in.
- **The permission policy, observed.** Probes S1 and S2 ran one command
  headless: under `toolPermission` `request-review` it ran with no prompt;
  under `strict` it was soft-denied (the run went on, the command did not run,
  and the result named it).
- agy also has a flag that skips every permission check.

The question this record settles is the general one: what abcd requires before
it launches any harness whose repository customizations cannot be switched
off, so that the next such harness inherits the rule rather than re-deciding
it.

## Decision

We will launch a harness whose repository customizations cannot be switched off
only on these four terms.

1. **No executable customization root where the harness reads one.** Before
   the launch, abcd looks for every folder the harness reads that can run code
   (for agy: `.agents/`, `.agent/`, `_agents/`, `_agent/` and `.gemini/`) at
   every level the harness reads such folders from, and refuses the launch,
   naming the path, before anything starts. For agy that is the tree, at its
   root and at any depth inside it, and the tree's root must be a git working
   tree's root, where agy's documented walk stops: P4 showed a parent's rules
   not applied, and agy's user-level configuration lives in a home that is
   always abcd's (decision 2). The search widens to a level above the tree
   only if a probe shows the harness reads a folder there, by a decision
   against this record (dcn-2612081345361067). During the run, abcd's hook
   denies a file-tool write, and the guard a shell command, that creates or
   changes such a folder in the tree. Customizations that are text alone and
   cannot be kept out (for agy: `AGENTS.md` and `GEMINI.md`) are accepted, and
   the run's record names each one as repository rules read; they can steer the
   model, but run nothing, and every tool call the model makes still reaches
   the guard. Accepting them is a step down from the claude and opencode
   runners, which keep the repository's instructions out (dcn-2610161624025493
   and the opencode runner's seal), so on such a harness repository text
   reaches the model where on those runners it does not. It is accepted because
   the harness offers no switch, refusing the text would refuse abcd's own
   repository, whose `AGENTS.md` is its conventions file, and text runs nothing
   while every tool call still meets the guard (dcn-2612081327565946).
2. **The harness's home is abcd's, and is checked before every launch.** The
   harness runs on a sign-in route only in an abcd profile the person has
   signed in to once, in a drive or not, under the wall of adr-2610222222326104
   (dcn-2612081327556565), and on a key route in a home abcd built for that
   launch: abcd's guard hook and nothing of the person's, no MCP server, and
   its settings passed inline on each launch. abcd's hook lives only in that
   home's user-level configuration, never in a workspace file
   (dcn-2612081418385086). Before every launch on a profile, abcd compares the
   configuration files it owns there byte for byte with its rendering, refuses
   the launch naming any that differs or is missing, rewrites them, and refuses
   any other entry the harness would load from that home; during the run its
   hook and guard refuse a file write or a command line that reaches the
   profile, and the inline settings deny it (dcn-2612081418478749). No part of
   such a runner launches the harness before this home, the inline settings
   and the refusal of decision 1 are in place (dcn-2612081345251927).
3. **The guard is the only approver, and the policy a failure falls to is
   strict.** The launch pins the harness's permission policy to the mode that,
   headless, refuses whatever nothing allowed (for agy, `toolPermission`
   `strict`, never `request-review`, which S1 showed runs a command unasked),
   with no allow rules of its own, so abcd's guard hook is the only approver of
   any tool call (dcn-2612081418271920). The inline settings deny every tool
   the hook does not know; for a role granted neither the shell nor the file
   tools, those tools too; and reads and writes of the home the harness runs in
   and of the person's real home by absolute path, computed at each launch and
   never written into a record, less the paths to the tree and the directories
   the launch adds, which may sit under it. A hook that crashes, times out or
   answers something unreadable must leave the call unrun. For agy this binds
   the build and is unconfirmed: agy documents that such a hook fails open to
   the permission policy, and S2 observed `strict` soft-deny a command, so with
   `strict` pinned a failed hook should leave the call soft-denied, but no hook
   has been observed failing. Until a live run on a signed-in profile shows a
   hook that exits non-zero, one that times out and one whose output is
   malformed each leaving a shell call soft-denied, a hook allowing with an
   `overwrite` running the rewritten line, and an unknown tool denied, every
   launch's settings deny the shell and the file tools (dcn-2612081345355630).
4. **Never skip permissions.** No launch passes the harness's skip-permissions
   flag or an automatic approval mode, whatever a configuration, a route or a
   flag asks for.

## Alternatives Considered

- **Launch anyway and rely on the guard.** Rejected: a repository's hooks and
  plugins run as the harness starts and around its tool calls, outside the
  one seam the guard answers, so the guard would not see what they do.
- **Start the harness in an empty directory and add the tree as an extra
  workspace folder.** Not chosen yet: it may keep the customizations out, but
  no probe has tested it. If a later probe shows that it keeps both the text
  and the folders out, the refusal of decision 1 narrows to what still loads,
  by a decision against this record.
- **Copy the tree without its customization roots and run there.** Rejected:
  the agent's changes would have to be carried back to the real tree, and the
  copy's git state would differ from the branch the lane builds.
- **Skip permissions inside a sandbox.** Rejected: the amendment of
  2026-11-04 to adr-2610222222326104 has every agent abcd starts carry its
  guard, and a sandbox fences the machine, not what the agent does in the
  tree.
- **Pin agy's `request-review` mode and rely on it asking.** Rejected: S1
  observed it run a command headless with no prompt (dcn-2612081418271920).
- **Chosen: refuse a tree with executable customization roots where the
  harness reads them, record the text ones, run in abcd's home and check it
  before every launch, and make abcd's hook the only approver under a strict
  policy, with every failure required to end in a denial and shown live before
  any shell or file grant.** It reuses the guard and the wall as they stand,
  and its cost is that a repository using those folders cannot be built on
  such a harness until the harness offers a switch or a seam where nothing
  fails open.

## Consequences

- itd-2612081252093459's antigravity runner refuses a launch when `.agents/`,
  `.agent/`, `_agents/`, `_agent/` or `.gemini/` sits in the tree, and records
  `AGENTS.md` and `GEMINI.md` as repository rules read. abcd's own repository
  holds none of those folders, so its lane trees launch on agy even though
  they sit under the person's home, where the person's own agy keeps its
  `.gemini/`: that home is never agy's home on a lane, and the folders above
  the tree are not searched.
- A repository that uses agy's customization folders cannot have its work
  built on agy by abcd. The agent client protocol adapter, captured as
  iss-2612081327385416, is the later seam where every approval reaches abcd and
  nothing fails open.
- The brief's invariants gain the rule (invariant 30), binding abcd as it builds
  itd-2612081252093459; until that intent ships, no runner reads it, and the
  failure behaviour of decision 3 stays unconfirmed until the live run.
- A further harness of this kind lists its own roots, the levels it reads them
  from and its strict mode in its runner, and inherits the four terms without
  restating them.
- This extends dcn-2610161624025493 and adr-2610222222326104 to a harness with
  no approval callback and no switch for the repository's customizations; it
  reverses neither, though the agent on such a harness reads repository text
  those records keep out (decision 1).

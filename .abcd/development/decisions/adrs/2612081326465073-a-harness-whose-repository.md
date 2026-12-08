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
call abcd's guard would see. Whether agy reads the folders above the workspace
root as it reads the text files, and whether it reads a `.gemini/` folder
inside the tree, is unconfirmed. agy has no approval callback in print mode
either. It offers a `PreToolUse` hook, read from its home or the workspace and
never from the per-launch settings, and documents that a hook which fails falls
back to the permission policy rather than to a refusal; and it has a flag that
skips every permission check. Its documentation also says that in print mode an
action needing an approval it cannot get is soft-denied: the run goes on and
the action does not happen. Neither the hook's fallback nor the soft denial was
observed: the probe of 2026-12-08 stopped at the sign-in before any hook ran.

The question this record settles is the general one: what abcd requires before
it launches any harness whose repository customizations cannot be switched
off, so that the next such harness inherits the rule rather than re-deciding
it.

## Decision

We will launch a harness whose repository customizations cannot be switched off
only on these four terms.

1. **No executable customization root where the harness reads one.** Before
   the launch, abcd looks for every folder the harness reads that can run code
   (for agy: `.agents/`, `.agent/`, `_agents/`, `_agent/` and `.gemini/`) in
   the tree at any depth and in every directory above it up to the filesystem
   root, and refuses the launch, naming the path, before anything starts. The
   search narrows to fewer levels only once a probe shows the harness reads the
   folders at those levels alone, and then by a decision against this record
   (dcn-2612081345361067). During the run, abcd's hook denies a file-tool
   write, and the guard a shell command, that creates or changes such a folder
   in the tree or above it. Customizations that are text alone and cannot be
   kept out (for agy: `AGENTS.md` and `GEMINI.md`) are accepted, and the run's
   record names each one as repository rules read; they can steer the model,
   but run nothing, and every tool call the model makes still reaches the
   guard. Accepting them is a step down from the claude and opencode runners,
   which keep the repository's instructions out (dcn-2610161624025493 and the
   opencode runner's seal), so on such a harness repository text reaches the
   model where on those runners it does not. It is accepted because the
   harness offers no switch, refusing the text would refuse abcd's own
   repository, whose `AGENTS.md` is its conventions file, and text runs nothing
   while every tool call still meets the guard (dcn-2612081327565946).
2. **The harness's home is abcd's.** The harness runs on a sign-in route only
   in an abcd profile the person has signed in to once, in a drive or not,
   under the wall of adr-2610222222326104 (dcn-2612081327556565), and on a key
   route in a home abcd built for that launch: abcd's guard hook and nothing of
   the person's, no MCP server, and its settings passed inline on each launch.
   No part of such a runner launches the harness before this home, the inline
   settings and the refusal of decision 1 are in place (dcn-2612081345251927).
3. **The guard is the only approver, and a failure must leave the call
   unrun.** The launch pins the harness to its asking mode with no allow rules
   of its own, so abcd's guard hook is the only approver of any tool call. The
   inline settings deny every tool the hook does not know, and reads and
   writes of the person's real home by its absolute path, computed at each
   launch and never written into a record, less the paths to the tree, the
   directories the launch adds and the profile, which may sit under it. A hook that crashes, times out or
   answers something unreadable must leave the call unrun, and the hook denies
   every tool it does not know. This binds the build and is unconfirmed for
   agy: its documentation has a failing hook fall back to the permission
   policy and print mode soft-deny what needs an approval it cannot get, and
   neither was observed. Until a live run on a signed-in profile shows a hook
   that exits non-zero, and one that times out, each leaving a shell call
   unrun, and an unknown tool denied, no role granted the shell or the file
   tools is launched on the harness (dcn-2612081345355630).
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
- **Chosen: refuse a tree with executable customization roots where the
  harness reads them, record the text ones, run in abcd's home, and make
  abcd's hook the only approver, with every failure required to end in a
  denial and shown live before any shell or file grant.** It reuses the
  guard and the wall as they stand, and its cost is that a repository using
  those folders cannot be built on such a harness until the harness offers a
  switch or a seam where nothing fails open.

## Consequences

- itd-2612081252093459's antigravity runner refuses a launch when `.agents/`,
  `.agent/`, `_agents/`, `_agent/` or `.gemini/` sits in the tree or above it,
  and records `AGENTS.md` and `GEMINI.md` as repository rules read. abcd's own
  repository holds none of those folders, but its lane trees sit under the
  person's home, where agy keeps its own `.gemini/`, so until a probe narrows
  the search a lane tree is refused wherever agy has been used under the real
  home.
- A repository that uses agy's customization folders cannot have its work
  built on agy by abcd. The agent client protocol adapter, captured as
  iss-2612081327385416, is the later seam where every approval reaches abcd and
  nothing fails open.
- The brief's invariants gain the rule (invariant 30), binding abcd as it builds
  itd-2612081252093459; until that intent ships, no runner reads it, and the
  failure behaviour of decision 3 stays unconfirmed until the live run.
- A further harness of this kind lists its own roots in its runner and inherits
  the four terms without restating them.
- This extends dcn-2610161624025493 and adr-2610222222326104 to a harness with
  no approval callback and no switch for the repository's customizations; it
  reverses neither, though the agent on such a harness reads repository text
  those records keep out (decision 1).

---
id: adr-2612081326465073
slug: a-harness-whose-repository
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-23T18:59:43Z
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
marked as observed (a probe of 2026-12-08 or 2026-12-09, by name) or as documented (agy's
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
  above a git workspace not applied, and the same rule inside it applied. P5
  found the same rule under `.Agents/`, spelled with a capital, applied on the
  case-folding home volume, so agy finds the folder by a case-folded name.
  Whether agy reads a `.gemini/` folder inside the tree, and whether its walk
  stops at a linked worktree's root, whose `.git` is a file, are unconfirmed.
- **The hook, documented.** agy has no approval callback in print mode. It
  offers a `PreToolUse` hook, run through `sh -c` from the `command` its
  `hooks.json` holds, whose answer is `allow`, `deny`, `ask` or `force_ask`,
  may rewrite the call's arguments with a shallow `overwrite`, and is parsed
  strictly, a user or workspace hook's valid decision still honoured while
  unknown keys are ignored; a user or workspace hook that fails (a non-zero
  exit, a missing binary, a timeout, invalid JSON or an unrecognised decision)
  is logged and fails open, so that a broken hook does not block tool calls.
  The guide does not say what the call then meets.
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
   every level the harness reads such folders from, matching names as the
   volume resolves them (for agy, by a Unicode case fold, on P5, and by
   looking each name up in each directory, so the volume's own folding
   decides) and refusing a
   symlink so named or resolving to such a folder, and refuses the launch,
   naming the path, before anything starts (dcn-2612090125546186). For agy that is the tree, at its
   root and at any depth inside it, and the tree's root must be a git working
   tree's root, where agy's documented walk stops: P4 showed a parent's rules
   not applied, and agy's user-level configuration lives in a home that is
   always abcd's (decision 2). P4 ran from a workspace whose `.git` is a
   directory, so the live run also probes a parent folder's rule from a
   lane-shaped tree against a control. A parent's hooks are unprobed, since no
   way to make a workspace hook load is known; in their place the live run
   re-runs H1 on the harness version it runs on, and if a hook in a lane-shaped
   fixture's own folder ever runs, the run fails and that version stays
   refused until the records are reviewed again (dcn-2612090126159002). The search widens to a level
   above the tree only if a probe shows the harness reads a folder there, by a
   decision against this record (dcn-2612081345361067). During the run, abcd's hook
   denies a file-tool write that creates or changes such a folder in the tree
   or a directory the launch adds, and the guard a shell command it reads as
   doing so (dcn-2612090159370580, dcn-2612090246555449). Customizations that are text alone and
   cannot be kept out (for agy: `AGENTS.md` and `GEMINI.md`) are accepted, and
   the run's record names each one as repository rules read; they can steer the
   model, but run nothing, and every tool call the model makes still reaches
   the guard. Their includes (for agy, `@[label]` then a path) are followed
   recursively, to a depth of at most eight, each resolved through links and
   judged in two forms, the lexically collapsed form and the form walked
   component by component through links as the kernel walks it, either form
   leaving the tree or the two naming different files refusing
   (dcn-2612090408373982): a
   relative path both against the folder of the file holding it and against
   the tree root (in a directory the launch adds, also against that
   directory's root), since the harness documents no base for includes, any
   reading landing outside refusing, outside the tree or, for an include in
   a rule file of a directory the launch adds, outside that directory, where
   an absolute include must resolve too (dcn-2612090312168321), a target missing under any one reading
   refusing, and every file named followed where the readings name different
   ones inside the tree (dcn-2612090300303587), a path in the
   home (`~/`) refused outright, and an absolute path refused unless it
   resolves inside the tree. An include resolving outside the tree, one deeper
   than that, a cycle, a line holding an include opening that is not one
   whole include by the written, anchored grammar (for agy, `@[`, a label and
   a path of allowlisted characters, `)`, then white space alone), a line holding `@` followed directly by a
   character other than white space anywhere on it, a code span or a code
   block included, that is not such an include, white space being the space,
   the tab, and a carriage return only where a line feed follows it
   directly, and a line ending at a line feed, so an
   include form abcd does not know fails closed whatever span a reader
   would see, at the cost that an email address or an `@name` in a rule file
   refuses the launch (dcn-2612090441584704), a path
   holding any character outside an allowlist (the ASCII letters, the digits,
   `.`, `_`, `-` and `/`), one naming no regular file or reaching a dangling
   link, a file of the chain past 256 KiB, and a walk past 64 files or 1 MiB
   in total across one launch each refuse the launch
   (dcn-2612090312112363), since an expanded file reaches the model with no tool
   call; so does a text customization that is itself a link, resolves outside
   the tree or is not a regular file, its name found as the volume resolves it
   (dcn-2612081327565946). During the run, the hook denies a write, by any
   tool, that creates or changes a file whose name folds to such a text
   customization in the tree or a directory the launch adds, or that changes
   any file the launch's include walk reached, compared in both forms and by
   file identity (dcn-2612090408373982), so no text customization and no
   included file reaches the harness unjudged, short of the recorded residual
   of a program a cleared command starts, whether or not it reads one
   during a run, at the cost that a role on such a harness cannot change those
   files (dcn-2612090312168321). A directory the launch adds to the harness's reach
   is searched for the executable roots and the text customizations as the
   tree is, until a live run shows
   the harness loads nothing from it (dcn-2612090246555449). Accepting them is a step down from the claude and opencode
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
   its settings passed on each launch as a file of abcd's own, outside that
   home, never inline (dcn-2612090126162860). abcd's hook lives only in that
   home's user-level configuration, never in a workspace file
   (dcn-2612081418385086), and that file is the same for every launch: the
   launch's own parameters sit in a file of abcd's outside the home, and one
   launch at a time is live on a profile (dcn-2612090125545845). Before every
   launch on a profile, abcd checks the configuration files it writes there
   against a baseline of what it last wrote, kept outside the profile: a file
   matching it is rewritten to abcd's current rendering, and one that differs
   from it, is missing or is not a regular file refuses the launch, naming it;
   abcd also refuses any entry there it never wrote and any other entry of the
   kinds the harness would load from that home, a list provisional until the
   live run shows what the sign-in writes. The check reaches those and nothing
   else, and what it leaves (the harness's own files in that home, what a program a command starts
   writes there, and a checked file rewritten after the check by a process that
   outlives a run) is a residual recorded, not closed
   (dcn-2612090126150234). During the run its hook and guard refuse a file
   write or a command line that reaches the profile, each path judged both as
   written and where it really lands, through links, walked as the kernel
   walks it and collapsed, a path whose two forms name different files
   refused (dcn-2612090408373982), a write through a link
   denied whether or not its target exists (dcn-2612090159369077), and a tool
   that walks a directory allowed only where no link leads out of the tree or
   to an absent target (dcn-2612090246554117), each denied folder compared
   both as named and where it leads (dcn-2612090159369077),
   and the settings deny it (dcn-2612081418478749). No part of
   such a runner launches the harness before this home, the settings file
   and the refusal of decision 1 are in place, and no harness version is
   launched for a role unless a passing log of decision 3's live run for that
   exact version is committed (dcn-2612081345251927, dcn-2612090233571704).
   The one start before those are in place is the version read: after the
   search and before the lock and any home is built, on the path abcd's
   launcher admits, on an empty home and an empty working folder of its own,
   made fresh outside the tree and removed after, never the profile's home,
   with an environment of `PATH` and `HOME` alone, no workspace, no settings
   and a limit of 10 seconds; the live run reads whether it changes anything in
   the home it runs on (dcn-2612090233571704).
3. **The guard is the only approver, and the policy a failure falls to is
   strict.** The launch pins the harness's permission policy to the mode that,
   headless, refuses whatever nothing allowed (for agy, `toolPermission`
   `strict`, never `request-review`, which S1 showed runs a command unasked),
   with no allow rules in abcd's settings file, so abcd's guard hook is the only
   approver of any tool call (dcn-2612081418271920); whether the harness
   honours an allow rule in its own settings in that home is read in the live
   run (dcn-2612090159370580). The settings deny every tool the hook
   does not know; by class, the shell for a role not granted it, the write
   tools for a role not granted writes, and every file tool for a role granted
   neither (dcn-2612090125564939); and reads and writes of the home the
   harness runs in and of the harness's own folder in the person's real home,
   by path pattern, computed at each launch, never written into a record, and
   listing no other entry of the home (dcn-2612090126162860). abcd's guard refuses a command line that reaches the real home outside the
   tree and the directories the launch adds, judging each path where it lands,
   through links, in both forms; a program such a command starts is not read by
   the guard, a filter for mistakes (adr-42), and what it reads is a residual
   (dcn-2612090126164544). The hook judges every argument of a shell call, not
   only its command line (dcn-2612090125550134), and denies a file-tool call
   whose path is not absolute, so it never judges a relative path against
   one base while the harness opens it against another
   (dcn-2612090546498863). A hook that crashes, times
   out or answers something unreadable must leave the call unrun. For agy this
   binds the build and is unconfirmed: agy documents only that such a hook
   fails open so that a broken hook does not block tool calls; abcd reads the
   call as then meeting the policy, and S2 observed `strict` soft-deny a
   command nothing allowed, so with `strict` pinned a failed hook should leave
   the call soft-denied, but no hook has been observed failing. Until a live run, by a committed probe script on a
   home kept for it that the person signed in to (dcn-2612090159354705), shows a hook that exits non-zero, one that times
   out, one that answers invalid JSON and one that answers an unrecognised
   decision each leaving a shell call unrun, a hook exiting non-zero on a
   file-tool write and on a file-tool read leaving it unrun, a hook allowing
   with an `overwrite` running the rewritten line and one with a malformed
   `overwrite` not running the original, an unknown tool denied, and the
   hook handed a file-tool path holding a link then `..` exactly as the call
   wrote it where the call wrote it absolute, through `view_file` and
   `write_to_file` alike, and, where the call wrote it relative, one of three
   outcomes: the hook handed the path as written, the hook handed the fixture
   root, one `/` and that path, or the harness refusing the call itself
   before any hook, counted only with the harness's own error result for
   that call, a second attempt ending the same way and a plain relative
   control through the same tool refused the same way; and no include
   written inside a plain one-line code span expanded
   (dcn-2612090441510739, dcn-2612090512394262, dcn-2612090546498863,
   dcn-2612090441584704), every launch's settings deny
   the shell and the file tools (dcn-2612081345355630); after it, a file
   tool whose hook the run never showed handed that path as written stays
   denied (dcn-2612090512394262), as does one whose relative call the run
   never showed ending in one of those three outcomes.
   A probe showing a call left unrun counts only with the hook's logged input
   for that very call, save the harness's own refusal of a relative call on
   the evidence above; one whose call the model never asked for is void, run
   again with a firmer prompt at most three times, and still void fails the
   run, though a run failing on void probes alone is no refusal and is run
   again (dcn-2612090233400539). The live run is per harness version: abcd
   admits a version only if a passing log of that exact version is committed
   and compiled into abcd, refuses every other version naming the command that
   runs the gate, and keeps a failing log apart from the passing ones, where it
   refuses its version, naming its reason; only a probe outcome showing
   something ran or took effect when it must not is such a log, and a refused
   log is removed only in a change that cites a decision against this record
   reviewing the refused outcome, the passing log for that version landing in
   that same change (dcn-2612090233571704, dcn-2612090233577143).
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
  `AGENTS.md` and `GEMINI.md` as repository rules read, matching the folder
  names whatever their case. abcd's own repository holds none of those
  folders, so its lane trees launch on agy even though
  they sit under the person's home, where the person's own agy keeps its
  `.gemini/`: that home is never agy's home on a lane, and the folders above
  the tree are not searched.
- The roles abcd runs on one antigravity profile run one after another, since
  one launch at a time is live on it.
- A repository that uses agy's customization folders cannot have its work
  built on agy by abcd. The agent client protocol adapter, captured as
  iss-2612081327385416, is the later seam where every approval reaches abcd and
  nothing fails open.
- The brief's invariants gain the rule (invariant 30), binding abcd as it builds
  itd-2612081252093459; until that intent ships, no runner reads it, and the
  failure behaviour of decision 3 stays unconfirmed until the live run, and
  holds after it only for the versions whose passing log is committed.
- A further harness of this kind lists its own roots, the levels it reads them
  from, how its volume matches their names and its strict mode in its runner, and inherits the four terms without
  restating them.
- This extends dcn-2610161624025493 and adr-2610222222326104 to a harness with
  no approval callback and no switch for the repository's customizations; it
  reverses neither, though the agent on such a harness reads repository text
  those records keep out (decision 1).

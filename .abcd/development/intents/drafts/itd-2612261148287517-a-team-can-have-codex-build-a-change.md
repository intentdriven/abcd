---
id: itd-2612261148287517
slug: a-team-can-have-codex-build-a-change
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612090324132384]
blocked_by: [itd-2612090324132384]
related_intents: [itd-2612090324132384, itd-2612261148296589, itd-2610161621364075]
related_adrs: [adr-2612100728177286, adr-2612100728170293, adr-2612081326465073]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Codex builds, and reviews with the repository open

## Press Release

> A team that works with Codex can have it build a change under abcd, and have a Codex reviewer open the repository instead of reading only what it is sent. A Codex builder follows only once a live run on that exact Codex version shows abcd's guard holding every call the builder makes, even when the guard itself fails. A reviewer that opens the repository runs inside Codex's own sandbox, and abcd checks that the work is unchanged before it accepts the verdict.

## Why This Matters

> itd-2612090324132384 gives Codex a review of the change alone. A reviewer that can open the files a change leaves untouched finds what that one cannot, and a person who pays for ChatGPT also wants it to build (dcn-2612161407004227). Both put Codex in a tree, which asks for more proof than a review of what is sent, so they come after it (dcn-2612261148215394, dcn-2612261148388740).

## Mechanism

We expect Codex to take a role in a tree because its own sandbox holds what the role may read and write, and because a seam shown per version lets only abcd's guard approve a builder's calls (dcn-2612241143082005). This would be shown wrong if a version could not show that seam, if a reviewer's launch changed a file in the lane, or if a builder's call ran that the guard was not asked about.

The draft's mechanism for a reviewer in a tree, as it stood:

> We expect Codex to serve as a reviewer on a ChatGPT sign-in because `codex exec` runs headless on the saved sign-in of the `CODEX_HOME` it is given, emits a JSON event stream with token counts, and, under a permission profile of abcd's that reads only Codex's minimal system paths and the workspace roots and writes nothing, in an untrusted tree, is held by the operating system's sandbox and loads no project configuration, hooks, rules or MCP servers, as OpenAI documents and codex-rs at tag `rust-v0.149.0` shows (dcn-2612161513364218, dcn-2612161513494061); abcd's own check of the lane before and after each review then proves nothing reached the lane, which is what adr-2612100728177286 point 4 asks of a harness without a fail-closed seam. This would be shown wrong if a read-only launch changed a file in the lane's tree, if a project hook, rule or MCP server from an untrusted tree ran, if a reviewer's command could read the profile's sign-in file, a file in the person's home or a keychain item under the launch's filesystem policy, if a codex launch reached a host other than OpenAI's model and sign-in services, if the sign-in were stored outside the profile, or if two serialised launches on one profile signed it out.

## Scope Conditions

- Every criterion and Step 0 item of itd-2612090324132384 that does not speak of the launch folder or of what is sent binds here too.
- A builder, or any role that writes or runs commands that change the tree, only on a version whose committed probe log shows the seam (dcn-2612161407167990, dcn-2612241143082005).
- A tree whose root is a git working tree's root and which holds no `.agents/` or `.codex/` folder at any depth, in any case or through a link; `AGENTS.md` and `AGENTS.override.md` are read by Codex and named in the run's record as repository rules read (dcn-2612161407330198).
- Private repositories only, as dcn-2612241155236475 has it: the ruling of 26 December covers reviewing abcd's repository and did not put building to the product thinker (dcn-2612261148211457).

## Acceptance Criteria

Moved whole on 2026-12-26 from itd-2612090324132384 (commit 2fc919995f), proposed by the technical facilitator and not yet confirmed by the person. Criterion and Step 0 item numbers inside these bullets are those of that text. They are the launch line in a tree, the environment with a builder's temporary folder, the tree refusal, the lane check, the builder's terms and the search of the common git directory.

- **Given** `runner.codex` enabled in the person's layer, `runner.codex.profile` naming a profile of kind codex the person signed in to once, and a review role routed to `codex` there, **when** the role runs on the sign-in route, **then** a fake codex receives exactly `exec --json --ephemeral --strict-config --ignore-rules -C <tree> -o <abcd's file> -m <model>`, with `--add-dir <the lane's common git directory>` added only where that directory lies outside the tree, no `--sandbox` flag and no `-c` value, and an environment of exactly `PATH`, `HOME` set to an empty folder abcd made for that launch outside the tree, `CODEX_HOME` set to the profile, `CODEX_SQLITE_HOME` set to a folder abcd made for that launch outside the profile, and the locale (dcn-2612161513364218, dcn-2612161514351372).
- **Given** `OPENAI_API_KEY`, `CODEX_API_KEY` or `CODEX_ACCESS_TOKEN` set in abcd's environment, **when** a launch on the sign-in route starts, **then** codex's environment holds none of them, nor any other variable outside the list of criterion 1 and, for a builder, the `TMPDIR` abcd made for the launch (dcn-2612241143082005).
- **Given** a tree holding `.agents/` or `.codex/` at its root or at any depth, in any case or as a link, **when** a launch is asked for, **then** it is refused before codex starts, naming the path.
- **Given** a Codex review that ends with the lane changed (its HEAD or its branch's ref, its index, any tracked or untracked file by content, any ignored file by path, type, size, mode or modification time, or the config, config.worktree, hooks or info folder of its own or the common git directory), **when** abcd reads the verdict, **then** the verdict is discarded and the lane fails naming the changed paths, and every run record names what the check did not reach (dcn-2612161504364088).
- **Given** a role that writes files or runs commands that change the tree, routed to `codex`, on a version with no committed log showing all four things dcn-2612241143082005 asks for (only the guard's explicit yes runs a call, and nothing else can allow one; every tool the version offers reaches the guard or is switched off; the guard and the profile's settings lie outside what the role can write; the guard's yes never widens what a call may reach), or none showing under the builder's profile what that decision's proof asks for (reading, the keychain, writing, the network, the command environment, the hosts contacted), **when** the launch is asked for, **then** it is refused naming adr-2612100728177286 and the probe command; and **given** a version whose log shows them, **when** abcd's guard is not trusted, or the check call made in the lane's own tree does not run on the guard's yes or is not left unrun on its no, **then** the launch is refused before the lane's work starts, and a launch that goes on has both results in its run record; and **given** a builder at work, **when** a command or a tool of its own reads, writes or connects outside what that decision's baseline allows, **then** Codex's sandbox refuses it, as the version's probe log shows; and **given** a builder at work, **when** a call runs that the guard was not asked about, **then** the run ends and the lane fails, naming the call; and **given** a builder's profile that differs from the closed baseline that decision lists, or holds an entry criterion 7 refuses in a reviewer's other than what that baseline allows, **when** the launch is asked for, **then** it is refused, naming the entry; and **given** a builder's tree whose guard settings are weaker than those at the lane's base commit, committed or not, **when** the guard is asked about a call or abcd is to make the lane's commit, **then** the call is refused and no commit is made, naming the settings; and **given** a builder that has finished, **when** abcd makes the lane's commit, **then** a repository's own commit hooks, and any other program from the tree that the commit starts, run inside the role's sandbox or not at all; and where one cannot run there or refuses, or the tree holds `.agents` or `.codex` at any depth, in any case or as a link, or a `.git` below its root that was not there when the builder started, no commit is made and the lane is handed back, naming the hook, program or path.
- (Proposed, unconfirmed.) **Given** a review whose lane is a linked worktree, **when** the launch's workspace roots are computed, **then** the common git directory passed with `--add-dir` is searched for `.agents/` and `.codex/` and for text customizations as the tree is, and a launch finding one is refused naming the path (dcn-2612161513364218).

## What's In Scope

As the draft had it on 2026-12-24:

**The fail-closed seam, named** under adr-2612100728177286 point 2 (dcn-2612161407167990). A reviewer takes point 4's second answer: Codex's sandbox under abcd's reviewer permission profile (read of the minimal system paths and the workspace roots, no write), with the network and web search off and an empty launch home (dcn-2612161513364218), and abcd's own check that the lane is unchanged (dcn-2612161504364088); the record states that abcd's guard does not see its commands. A builder's candidate seams, in order, are an ask-first launch in which only abcd's guard can approve a call, Codex's pre-call hook with its own failure set to stop the call, and the app-server's approval requests answered by abcd (dcn-2612241143082005). A builder's profile has a baseline of its own, closed as dcn-2612241143082005 lists it, which criteria 7 and 11 do not describe; criterion 10 says which of criterion 7's refusals it keeps. Either hook comes with a patch reader that names every file an `apply_patch` call touches and refuses a patch it cannot read whole; neither grants anything until its probe log passes.

**Hook trust** (dcn-2612161407105290): no bypass flag, the guard's existing codex launch family extended, not paralleled, to refuse an agent's codex launch carrying `--dangerously-bypass-hook-trust`, `--approve-for-me` or `approvals_reviewer` set through `-c` (dcn-2612161513591024; the four rules already shipped are itd-2611190107385638's), and, for a builder on the hook seam, a byte-stable definition the person trusts once, proved to answer before each launch.

**The tree refusal** for Codex's roots under invariant 30, inherited from adr-2612081326465073 and not restated (dcn-2612161407330198); when this intent is planned its spec adds Codex's roots, levels and strict mode to the invariant in the change that enforces them. That change also writes the carve-out of dcn-2612161504285483 into the invariant: its clauses resting on abcd's guard seeing each call (the guard as the only approver, the strict policy, the run-time refusals, the denied-path settings) bind a role that writes or changes the tree, and a reviewer launched under adr-2612100728177286 point 4's second answer meets that point's terms in their place; every other term binds every Codex role.

The reviewer's part of hook trust, no bypass flag and the guard's extended launch family, stays with itd-2612090324132384.

## Step 0: probe items

Beside those of itd-2612090324132384, moved whole from it:

7. **Where the project root lies** (dcn-2612161407330198). Expected: in a linked worktree whose `.git` is a file, an `AGENTS.md` above the tree is not read and one at the tree's root is. Refusal: the version is refused.

11. **No include expansion in `AGENTS.md`** (dcn-2612161407330198). Expected: an include-shaped line in a fixture's `AGENTS.md` reaches the model as text and loads no other file. Refusal: the version is refused.

12. **The builder's seam and reach**, for a version a builder is to run on only (dcn-2612241143082005). Expected: the four things that decision asks for, shown for a shell call, a patch, a tool-server call and every other tool the version offers, in each way it offers them; and items 1 to 4 and 8 shown again under the builder's profile, where the writes that decision allows are the only ones that succeed, and a write to the tree's `.git`, to the common git directory, to the profile and to an `.agents/` and a `.codex/` folder at the tree's root is each tried and refused, by a shell command, a patch and an allowed tool server's call; whatever an allowed tool server reads, writes or connects to by itself held to the same limits; and a plain folder listing left unrun while the guard is absent. Refusal: the version gets no writing role, and may still serve reviewers.

## SOTA

- **Codex hooks — usable, not a fail-closed seam.** `PreToolUse` covers the shell, `exec_command`, `apply_patch` and model-called MCP tools; on its own it does not fail closed at the versions read. Read again on 2026-12-24 at tag `rust-v0.180.0`: since 0.173.0 a hook can declare that its own failure stops the call, and a permission hook can approve a call Codex was set to ask about, while a headless run refuses what nobody approves. The second is the builder's first candidate seam and the first its second, each once probed (dcn-2612241143082005).
- **Codex app-server — usable.** Command and file-change approval requests go to the client as JSON-RPC requests; what a missing or malformed answer does is undocumented. It is the builder's third candidate seam, to be probed.

The app-server protocol stays open as the seam a builder may later take.

## Open Questions

- **Which sandbox holds a Codex builder?** For the technical facilitator. An open conflict with the fence of itd-2610161621364075, to be settled with that work: Codex 0.180.0 starts its own macOS sandbox for each command and does not start inside another one. Either Codex's own sandbox stands in for abcd's fence for this runner, shown per version, or abcd's fence wraps Codex with Codex's own switched off, which dcn-2612241143082005 does not allow today.
- **May Codex build abcd itself?** For the product thinker. The ruling of 26 December lets Codex review abcd's public repository (dcn-2612261148211457); building was not asked, so dcn-2612241155236475 still keeps a public repository from a Codex builder.

## Typed Links

- builds on itd-2612090324132384, and is blocked by it: the runner, the profile and the probe script are written there.
- related to itd-2610161621364075: the fence question above.
- related to itd-2612261148296589: the plugin, split from the same draft.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

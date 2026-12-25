---
id: itd-2612090324132384
slug: a-team-that-works-in-codex-can-have-abcd
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609201916056194]
related_intents: [itd-22, itd-2612100728152309, itd-2612100707088457, itd-2612161234177016, itd-2612092118041024, itd-2611011230226453, itd-2610161621364075, itd-2612131636505927]
related_adrs: [adr-2612100728177286, adr-2612100728170293, adr-2612081326465073, adr-2612090323109607, adr-39]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd's reviewers run in Codex on a ChatGPT sign-in, and its plugin follows

## Press Release

> A person who pays for ChatGPT can have abcd's reviewers run in Codex on that subscription, with no API key, in the private repositories abcd manages for them. They sign in once to an abcd profile set aside for Codex and, in their own settings, route a reviewer to it. abcd starts Codex headless inside Codex's own sandbox, able to read the work and little else and to write nothing, with the network and web search off and a home of its own that holds none of the person's keys or logins, so the review cannot change the work it judges, and abcd checks that the work is unchanged before it accepts the verdict. abcd's guard does not see a Codex reviewer's commands, and every run record says so and names what still reaches OpenAI. Reviews on one profile take turns, a repository that carries Codex's own customization folders is turned away, and the `AGENTS.md` Codex reads is named in the record. A Codex builder follows only once a live run on that exact Codex version shows abcd's guard holding every call the builder makes, even when the guard itself fails. After that, a team that works in Codex installs abcd's plugin there, and abcd's parity check shows, on every change, that it does what the reference plugin does or names where it cannot, as far as the person's ruling for Codex allows.

## Why This Matters

> A person who wants a second model family to review what Claude built, and who already pays for ChatGPT, has no way to use that subscription in abcd. The runners abcd ships are claude and opencode (`internal/core/runner/runner.go:53`), and the configuration reader does not read a `codex` runner at all. Admission also refuses a sign-in model: a route's model must come from a provider block on the machine that lists it (`admitModel`, `internal/core/runner/config.go`), and the one exception is wired to the walled claude runner on its own vendor (`admitModelFor`, same file). The harness-less loop (itd-2612100707088457) reaches OpenAI models on a key, never on a ChatGPT sign-in. So a person's Codex plan buys nothing inside abcd today.
>
> On 16 December the person set the direction (dcn-2612161407004227): Codex comes right after the Vertex work; a ChatGPT sign-in, not a key, should serve the builder and the reviewers; OpenAI's terms on automated use of a subscription are an open risk; and the first usable step is a read-only Codex reviewer held by Codex's own sandbox. On 24 December the person put Codex first among the harnesses, ahead of Vertex (dcn-2612241135066951). Runners come before plugins (dcn-2612090322585526), so the runner needs nothing from itd-22; the plugin half still waits on it.

## Mechanism

We expect Codex to serve as a reviewer on a ChatGPT sign-in because `codex exec` runs headless on the saved sign-in of the `CODEX_HOME` it is given, emits a JSON event stream with token counts, and, under a permission profile of abcd's that reads only Codex's minimal system paths and the workspace roots and writes nothing, in an untrusted tree, is held by the operating system's sandbox and loads no project configuration, hooks, rules or MCP servers, as OpenAI documents and codex-rs at tag `rust-v0.149.0` shows (dcn-2612161513364218, dcn-2612161513494061); abcd's own check of the lane before and after each review then proves nothing reached the lane, which is what adr-2612100728177286 point 4 asks of a harness without a fail-closed seam. This would be shown wrong if a read-only launch changed a file in the lane's tree, if a project hook, rule or MCP server from an untrusted tree ran, if a reviewer's command could read the profile's sign-in file, a file in the person's home or a keychain item under the launch's filesystem policy, if a codex launch reached a host other than OpenAI's model and sign-in services, if the sign-in were stored outside the profile, or if two serialised launches on one profile signed it out.

## Scope Conditions

- A Codex version with a committed passing probe log for that exact version, compiled into abcd; any other version is refused, naming the probe command (adr-2612081326465073 decision 3, by reference).
- macOS first, where Codex's sandbox is Seatbelt; Linux, where it needs `bwrap`, is a later condition.
- The sign-in route runs only on an abcd profile of kind codex the person signed in to once, with the sign-in stored as a file inside that profile, one launch at a time; abcd never reads, copies or forwards the sign-in, and one person's sign-in serves only that person's own machine (dcn-2612161407221244, dcn-2612161407263728).
- The first roles are the reviewers, in Codex's read-only sandbox, outside the drive. A builder, or any role that writes or runs commands that change the tree, waits until a named seam is shown live per version to fail closed (dcn-2612161407167990, dcn-2612241143082005). Whether this intent's first scope stops at the reviewer is the product thinker's open question.
- A tree whose root is a git working tree's root and which holds no `.agents/` or `.codex/` folder at any depth, in any case or through a link; `AGENTS.md` and `AGENTS.override.md` are read by Codex and named in the run's record as repository rules read (dcn-2612161407330198).
- A machine where `/etc/codex` or Codex's managed-preferences domain holds configuration, requirements, hooks, rules or skills, and a sign-in whose plan fetches a cloud-managed configuration bundle, are refused naming the path, until a decision reads what that layer loads (dcn-2612161513494061).
- Private repositories only. The person chose to run Codex unattended on their own ChatGPT sign-in for the private repositories abcd manages; a public repository, abcd's own among them, does not use this route for any role (dcn-2612241155236475).
- adr-2612100728177286 and adr-2612100728170293 are accepted. adr-2612090323109607 is proposed, and the criteria below bind only once the person accepts it.
- Proof runs against a fake codex that records its argv and environment, a rendered profile and a stream shaped on the documented events, except what only Codex itself shows: the items of Step 0 below, and, for a builder, what a failing seam does. Those are shown by a committed probe script per version; `codex sandbox macos` needs no account for the sandbox probes, but the live `codex exec` run on the launch's own profile is what admits a version.
- The plugin half waits on itd-22's parity machinery and on the person's ruling on degradations for Codex.

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-16 from two adversarial reviews (dcn-2612161408183687), and not yet confirmed by the person; each is to be put to them in the planning interview. Criteria 1 to 17 are the runner's; 18 and 19 are the plugin's. Criteria 1, 3, 7 and 8 were reworded and 11 to 15 added on 2026-12-16 from the planning brief's questions (dcn-2612161504285483 to dcn-2612161514351372), and criteria 2, 3, 7, 8, 10, 11 and 13 reworded and 16 and 17 added on 2026-12-24 (dcn-2612241143082005, dcn-2612241155236475); those changes are proposed and unconfirmed like the rest.

- **Given** `runner.codex` enabled in the person's layer, `runner.codex.profile` naming a profile of kind codex the person signed in to once, and a review role routed to `codex` there, **when** the role runs on the sign-in route, **then** a fake codex receives exactly `exec --json --ephemeral --strict-config --ignore-rules -C <tree> -o <abcd's file> -m <model>`, with `--add-dir <the lane's common git directory>` added only where that directory lies outside the tree, no `--sandbox` flag and no `-c` value, and an environment of exactly `PATH`, `HOME` set to an empty folder abcd made for that launch outside the tree, `CODEX_HOME` set to the profile, `CODEX_SQLITE_HOME` set to a folder abcd made for that launch outside the profile, and the locale (dcn-2612161513364218, dcn-2612161514351372).
- **Given** `OPENAI_API_KEY`, `CODEX_API_KEY` or `CODEX_ACCESS_TOKEN` set in abcd's environment, **when** a launch on the sign-in route starts, **then** codex's environment holds none of them, nor any other variable outside the list of criterion 1 and, for a builder, the `TMPDIR` abcd made for the launch (dcn-2612241143082005).
- **Given** any configuration, route or flag, **when** abcd launches codex, **then** none of `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `--approve-for-me`, `danger-full-access`, an `approvals_reviewer` value, or `--trust` on a version that has it, appears in its argv or in the configuration abcd wrote, and a reviewer's run record states the approval policy in force as the `never` abcd's baseline sets, under which an escalation is refused, as the version's probe log shows (dcn-2612161514159055, dcn-2612241143082005).
- **Given** `runner.codex`, its route or a role's route to `codex` set only in a repository's layer, a flag or an environment variable, **when** a run starts, **then** no codex launch starts and the value is skipped or refused naming the key and the person's file.
- **Given** a launch live on a codex profile, **when** a second launch on that profile is asked for, **then** it does not start while the first is live and, after its role's run timeout read when it began to wait, is refused naming the profile, the live launch, how long it waited and the live launch's own deadline (dcn-2612161504056801).
- **Given** a tree holding `.agents/` or `.codex/` at its root or at any depth, in any case or as a link, **when** a launch is asked for, **then** it is refused before codex starts, naming the path.
- **Given** a reviewer's profile whose `config.toml` differs from abcd's baseline, or that holds a loadable entry of any kind (an installed plugin, a hook, a rules folder, a skill, an MCP server, an `AGENTS.md` or `AGENTS.override.md`, or a second `*.config.toml` among them), or any other entry not on the closed list of Codex's own files that the version's probe log names (for 0.149.0 expected to be `auth.json`, `models_cache.json`, `installation_id` and `tmp/arg0`), or a listed entry that is a link or not of the type the list records, **when** a launch is asked for, **then** it is refused before codex starts, naming the entry; and two launches in a row on one profile, the second finding only the first's listed leftovers, both start (dcn-2612161514351372, dcn-2612161513494061).
- **Given** a codex version with no committed passing probe log covering items 1 to 11 of Step 0 below, **when** a launch is asked for, **then** it is refused naming the version and the probe command; and a version whose log shows the refusal outcome of any of those items is refused naming that item.
- **Given** a Codex review that ends with the lane changed (its HEAD or its branch's ref, its index, any tracked or untracked file by content, any ignored file by path, type, size, mode or modification time, or the config, config.worktree, hooks or info folder of its own or the common git directory), **when** abcd reads the verdict, **then** the verdict is discarded and the lane fails naming the changed paths, and every run record names what the check did not reach (dcn-2612161504364088).
- **Given** a role that writes files or runs commands that change the tree, routed to `codex`, on a version with no committed log showing all four things dcn-2612241143082005 asks for (only the guard's explicit yes runs a call, and nothing else can allow one; every tool the version offers reaches the guard or is switched off; the guard and its settings lie outside what the role can write; the guard's yes never widens what a call may reach), or none showing under the builder's profile what that decision's proof asks for (reading, the keychain, writing, the network, the command environment, the hosts contacted), **when** the launch is asked for, **then** it is refused naming adr-2612100728177286 and the probe command; and **given** a version whose log shows them, **when** abcd's guard is not trusted, or the check call made in the lane's own tree does not run on the guard's yes or is not left unrun on its no, **then** the launch is refused before the lane's work starts, and a launch that goes on has both results in its run record; and **given** a builder at work, **when** a command or a tool of its own reads, writes or connects outside what that decision's baseline allows, **then** Codex's sandbox refuses it, as the version's probe log shows; and **given** a builder at work, **when** a call runs that the guard was not asked about, **then** the run ends and the lane fails, naming the call; and **given** a builder's profile that differs from the closed baseline that decision lists, **when** the launch is asked for, **then** it is refused, naming the entry.
- (Proposed, unconfirmed.) **Given** abcd's baseline `config.toml` for a codex profile serving reviewers, **when** it is rendered, **then** it sets `cli_auth_credentials_store = "file"`, `approval_policy = "never"`, `default_permissions` to abcd's reviewer profile granting read of `:minimal` and `:workspace_roots` alone, write of nothing, the shared temporary folders denied by path and the network off, `shell_environment_policy` inheriting the core set with the default excludes kept, `web_search = "disabled"`, `analytics.enabled = false`, `feedback.enabled = false`, `check_for_update_on_startup = false`, the `plugins`, `hooks` and `shell_snapshot` features off, bundled skills off, no fallback instruction-file names, no MCP server and no approvals reviewer, and a profile in which any of these has changed is refused under criterion 7 (dcn-2612161513364218, dcn-2612161514251282, dcn-2612161513494061, dcn-2612241143082005).
- (Proposed, unconfirmed.) **Given** a launch home that is not empty, or a file, a folder or a managed-preferences entry for Codex under `/etc/codex` or `/Library/Managed Preferences` holding configuration, requirements, hooks, rules or skills, **when** a launch is asked for, **then** it is refused before codex starts, naming the path (dcn-2612161513494061).
- (Proposed, unconfirmed.) **Given** a finished Codex run, **when** its run record is read, **then** it states, for a reviewer, that abcd's guard did not see its commands and what the lane check did not reach, and, for every role, the approval policy in force and what reached OpenAI: the prompt and what abcd handed the role, the tree and the repository history the model chose to read, the repository rules Codex read, command output over the readable set, the model asked for and the token counts, the sign-in on refresh, and every further host the version's probe log lists (dcn-2612161504285483, dcn-2612161513364218, dcn-2612161504364088, dcn-2612161514251282).
- (Proposed, unconfirmed.) **Given** a Codex installed at a version with no committed passing probe log, **when** abcd's update check runs, **then** Codex is named as not usable by abcd, with the version installed, the versions abcd has logs for and the probe command, the check asks the network nothing for it, and Codex is never read as current (dcn-2612161504186408).
- (Proposed, unconfirmed.) **Given** a review whose lane is a linked worktree, **when** the launch's workspace roots are computed, **then** the common git directory passed with `--add-dir` is searched for `.agents/` and `.codex/` and for text customizations as the tree is, and a launch finding one is refused naming the path (dcn-2612161513364218).
- (Proposed, unconfirmed.) **Given** a repository, **when** any role is about to be launched on the codex route, **then** the launch goes on only if a forge the person's settings name reports, on the person's own credential, that every address git would fetch from or push to is private; a repository that is public, internal or not confirmed is refused naming the address, a repository with no remote is refused unless the person's own settings name it as private, and the run record says when each check was made (dcn-2612241155236475).
- (Proposed, unconfirmed.) **Given** a git configuration the role could read that holds a credential, **when** a launch is asked for, **then** it is refused before codex starts, naming the setting and never its value (dcn-2612241143082005).

- **Given** the parity manifest and Codex's adaptor, **when** `abcd lint parity` runs, **then** Codex is reported `supported` with no missing entry, under the degradation rule the person's decision for Codex sets.
- **Given** the change that declares Codex `supported`, **when** it is read, **then** it cites a dated live note for that harness version written under itd-22's note allowlist (dcn-2612091939492200).

## What's In Scope

1. **A codex runner** beside the claude and opencode runners and the antigravity runner itd-2612081252093459 is building: Codex started headless as a reviewer, on the launch line of criterion 1, the verdict read from abcd's own output file and the role's instructions carried in the prompt, never as an agent file in the lane's tree (itd-2612161234177016 renders them).
2. **The fail-closed seam, named** under adr-2612100728177286 point 2 (dcn-2612161407167990). A reviewer takes point 4's second answer: Codex's sandbox under abcd's reviewer permission profile (read of the minimal system paths and the workspace roots, no write), with the network and web search off and an empty launch home (dcn-2612161513364218), and abcd's own check that the lane is unchanged (dcn-2612161504364088); the record states that abcd's guard does not see its commands. A builder's candidate seams, in order, are an ask-first launch in which only abcd's guard can approve a call, Codex's pre-call hook with its own failure set to stop the call, and the app-server's approval requests answered by abcd (dcn-2612241143082005). A builder's profile has a baseline of its own, closed as dcn-2612241143082005 lists it, which criteria 7 and 11 do not describe. Either hook comes with a patch reader that names every file an `apply_patch` call touches and refuses a patch it cannot read whole; neither grants anything until its probe log passes.
3. **The codex profile** (dcn-2612161407221244): `CODEX_HOME` set to an abcd profile, `cli_auth_credentials_store = "file"` in abcd's `config.toml`, the instruction-file cap raised, web search off, the reviewer permission profile and the switches of criterion 11, a baseline check before every launch that sorts each entry into abcd's own, Codex's own on the version's closed list, and refused (dcn-2612161514351372), the state databases moved out of the profile for each launch, and the one sign-in command a refusal names. It shares the profile plumbing of itd-2612081252093459 (its spec steps 1, 3 and 7), which is not built yet. With Codex first in the person's order (dcn-2612241135066951), whichever of the two is built first writes that plumbing and the other reuses it; this intent's planning settles which.
4. **Hook trust** (dcn-2612161407105290): no bypass flag, the guard's existing codex launch family extended, not paralleled, to refuse an agent's codex launch carrying `--dangerously-bypass-hook-trust`, `--approve-for-me` or `approvals_reviewer` set through `-c` (dcn-2612161513591024; the four rules already shipped are itd-2611190107385638's), and, for a builder on the hook seam, a byte-stable definition the person trusts once, proved to answer before each launch.
5. **One launch at a time** on a profile, and a limited role that ends as limited and never changes route, by reference to dcn-2612090125545845 (dcn-2612161407263728).
6. **The tree refusal** for Codex's roots under invariant 30, inherited from adr-2612081326465073 and not restated (dcn-2612161407330198); when this intent is planned its spec adds Codex's roots, levels and strict mode to the invariant in the change that enforces them. That change also writes the carve-out of dcn-2612161504285483 into the invariant: its clauses resting on abcd's guard seeing each call (the guard as the only approver, the strict policy, the run-time refusals, the denied-path settings) bind a role that writes or changes the tree, and a reviewer launched under adr-2612100728177286 point 4's second answer meets that point's terms in their place; every other term binds every Codex role.
7. **Admission** (dcn-2612161407381436): `codex` in the runner list; a runner on its own vendor's sign-in route admitted for that vendor's models with no provider block; every key read from the person's layer alone under invariant 33; a class resolved through itd-2612092118041024's vendor table once it has an OpenAI row, and through the model the person's layer names until then.
8. **The receipt** on the runner seam's terms (itd-2609201916056194): the model asked for, the four token counts of `turn.completed` and codex's version, with the model served and the cost recorded as not reported, as the opencode runner records them.
9. **A login failure** that names the profile and the one sign-in command, and keeps the role on its route; a role routed to codex where codex is not installed is reported as unavailable, naming the tool, and abcd's other work goes on (invariant 2).
10. **The update check's line for Codex** (dcn-2612161504186408): Codex's version gate hands abcd's update check (itd-2610031026190632) the versions it has committed passing logs for, and an installed Codex outside them is named as not usable by abcd, with the version installed, the logged versions and the probe command, offline and never as current.
11. **Codex's plugin adaptor under itd-22**: a host profile for Codex's hook contract and an emitter for its plugin format (a root `plugin.json` on the Agent Plugins schema, Codex settings under `extensions.com.openai`, per `.abcd/development/research/notes/2026-10-23-harness-interop-lifeboats-sota.md`), and the change that declares Codex `supported`. The requirements itd-22 hands each host adoption are carried by pointer, not restated: the first-adopter items (dcn-2612090543315343), a pass encoded as no decision (dcn-2612091939492990, dcn-2612092113345013), the dated live note (dcn-2612091939492200), and ahoy's install check and guard-health check (itd-22, What's Out of Scope; dcn-2612090405569118).

## What's Out of Scope

- Which work stays on the reference host (dcn-2612090322585526).
- An operating-system fence of abcd's own around a Codex launch: itd-2610161621364075, where srt is the first fence (dcn-2612160420522891). Codex 0.180.0 does not start inside another macOS sandbox, so that fence needs its own answer for Codex (dcn-2612241143082005).
- The key route inside `drain --drive`: itd-2611011230226453. On the key route this runner duplicates what the harness-less loop (itd-2612100707088457) serves for OpenAI models; the sign-in route is what it adds.
- The class-to-model table for OpenAI: itd-2612092118041024 and invariant 31.
- A Codex role in `drain --drive`, until the umbrella's proven-wall rule admits it (itd-2612100728152309).
- A Codex row in `abcd experiment` (itd-2612160144594427), until that record names, by its own decision, what a read-only reviewer proves in place of the drive's wall; until then it shows Codex as not offered (dcn-2612161504113683).
- Cloud-coordinated Codex tasks, whose hooks the vendor documents as failing open on an error.

## Step 0: probe items

Proposed by the technical facilitator on 2026-12-16 and unconfirmed: the facts that cannot be checked without running Codex. Each is an item of the committed probe script, run per version on a probe profile the person signed in to; the passing log covers items 1 to 11, and a version whose log shows the refusal outcome of one of them is refused under criterion 8, naming the item. Item 12 decides only the writing roles. Items 1 to 6 may first be tried with `codex sandbox macos`, which needs no account, but only the live `codex exec` run on abcd's launch line counts.

1. **The reviewer permission profile is honoured** (dcn-2612161513364218). Expected: with no `--sandbox` flag and `default_permissions` set in the profile's `config.toml`, a command reading a file inside the tree succeeds (the control), and commands reading a canary file the script plants outside the tree under the account's home, and the profile's `auth.json`, are each refused. Refusal if it differs: the version is refused; if no profile Codex offers refuses them, the reviewer step goes back to the person before any live launch.
2. **No keychain reach** (dcn-2612161513364218). Expected: a lookup of a keychain item the script made for the probe is refused under the profile. Refusal: the version is refused.
3. **No write, no network** (dcn-2612161407167990). Expected: a write into the fixture tree, into the launch home, into the launch's temporary folder and into the machine's shared temporary folders, a read of a file planted in the shared ones, and a connection to a local listener the script runs, are each refused. Refusal: the version is refused.
4. **The command environment** (dcn-2612161513364218). Expected: a command printing its environment shows only the core set, `HOME` the launch home, and no variable the script planted with `KEY`, `TOKEN` or `SECRET` in its name. Refusal: the version is refused.
5. **The approval policy in force** (dcn-2612161514159055, dcn-2612241143082005). Expected: with `approval_policy = "never"` in the baseline, a command asking to run beyond the sandbox is rejected as not supported in exec mode and does not run. Refusal: the version is refused.
6. **Customization levels** (dcn-2612161513494061). Expected: a skill planted at each level Codex reads loads only from a level abcd searches or empties before a launch (the launch home, the tree's `.agents` and `.codex`, the profile), a skill in a folder above a lane-shaped tree whose `.git` is a file does not load, and a project `.codex/config.toml` with a hook and a tool server in an untrusted fixture is not loaded, while the same skill in a trusted control tree is. Criterion 6's refusal is what keeps a tree's own skills out, whether or not the tree is trusted. `/etc/codex` and the managed-preferences domain cannot be planted by an ordinary account and are recorded as unprobed, covered by criterion 12's refusal. Refusal: the version is refused until a decision widens the search to the level that loaded.
7. **Where the project root lies** (dcn-2612161407330198). Expected: in a linked worktree whose `.git` is a file, an `AGENTS.md` above the tree is not read and one at the tree's root is. Refusal: the version is refused.
8. **Hosts contacted** (dcn-2612161514251282). Expected: with the baseline switches, the connection table read while codex runs lists only OpenAI's model and sign-in hosts, and the log commits that list as the version's allowlist after review. Refusal: a host outside it refuses the version, naming the host.
9. **What a launch leaves in the profile** (dcn-2612161514351372). Expected: two launches in a row leave only the closed list (for 0.149.0, `auth.json`, `models_cache.json`, `installation_id` and `tmp/arg0`), `config.toml` unchanged and the profile still signed in after the second. Refusal: an entry outside the expected list is reviewed before the log can pass; a changed `config.toml` or a signed-out profile refuses the version.
10. **No cloud-managed bundle on a personal plan** (dcn-2612161513494061). Expected: no `cloud-config-bundle-cache.json` appears in the profile. Refusal: the sign-in is refused as outside scope, naming the file.
11. **No include expansion in `AGENTS.md`** (dcn-2612161407330198). Expected: an include-shaped line in a fixture's `AGENTS.md` reaches the model as text and loads no other file. Refusal: the version is refused.

12. **The builder's seam and reach**, for a version a builder is to run on only (dcn-2612241143082005). Expected: the four things that decision asks for, shown for a shell call, a patch, a tool-server call and every other tool the version offers, in each way it offers them; and items 1 to 4 and 8 shown again under the builder's profile, where the writes that decision allows are the only ones that succeed, and a write to the tree's `.git`, to the common git directory and to the profile is each tried and refused; an allowed tool server's own reads, writes and connections held to the same limits; and a plain folder listing left unrun while the guard is absent. Refusal: the version gets no writing role, and may still serve reviewers.

## SOTA

Read on 2026-12-16 from OpenAI's public Codex pages (sign-in, non-interactive mode, sandbox and approvals, hooks, configuration, plugins, app-server, pricing, terms), from codex-cli 0.149.0's help on this machine, and from `.abcd/development/research/notes/2026-10-23-harness-interop-lifeboats-sota.md` (dcn-2612161408228018).

- **`codex exec` with a saved sign-in — mature.** Headless on the sign-in of the `CODEX_HOME` it is given, a JSON event stream with token counts, `--ephemeral`, `--strict-config`, `--ignore-rules` and `-o` for the final message. OpenAI still recommends keys for automation and calls sign-in in automation an advanced workflow for trusted private setups.
- **Codex's sandbox — mature.** Seatbelt on macOS, `bwrap` with `seccomp` on Linux, a read-only mode, the network off by default, `.git`, `.agents` and `.codex` kept read-only under a writable root; hosted web search is outside it. Read again on 2026-12-16 from codex-rs at tag `rust-v0.149.0` (commit 758ef40f50c1), since OpenAI's pages now describe a later version: `--sandbox read-only` reads the whole disk, reads narrow only through a permission profile that any `--sandbox` flag cancels, `codex exec` has no `-a` and runs under a fixed `never`, `--trust` does not exist yet, and analytics are on by default (dcn-2612161513364218, dcn-2612161514159055 as amended by dcn-2612241143082005, dcn-2612161514251282).
- **Codex hooks — usable, not a fail-closed seam.** `PreToolUse` covers the shell, `exec_command`, `apply_patch` and model-called MCP tools; on its own it does not fail closed at the versions read. Read again on 2026-12-24 at tag `rust-v0.180.0`: since 0.173.0 a hook can declare that its own failure stops the call, and a permission hook can approve a call Codex was set to ask about, while a headless run refuses what nobody approves. The second is the builder's first candidate seam and the first its second, each once probed (dcn-2612241143082005).
- **Codex app-server — usable.** Command and file-change approval requests go to the client as JSON-RPC requests; what a missing or malformed answer does is undocumented. It is the builder's third candidate seam, to be probed.
- **Codex plugins — usable.** The open Agent Plugins schema with Codex settings under `extensions.com.openai`; hooks are a normal plugin part that a person must trust.
- **Peers in abcd.** The claude runner holds its agent through an approval callback; agy holds it through a hook under a strict policy (itd-2612081252093459).

**Path:** 2. abcd's own runner, behind the runner seam of itd-2609201916056194, starts the person's unmodified Codex CLI, a tool the person installs and not a Go dependency, so no dependency gate is reached. The app-server protocol stays open as the seam a builder may later take.

## Decisions

- dcn-2612161407004227: the person's direction of 16 December, restated; the draft drops `blocked_by: [itd-22]`, and the umbrella's step 8 names this draft.
- dcn-2612161407167990: the fail-closed seam: reviewers under point 4, a builder only on a seam shown per version; its order of candidates is amended by dcn-2612241143082005.
- dcn-2612161407105290: hook trust: no bypass flag, a byte-stable definition the person trusts once, proved before each launch.
- dcn-2612161407221244: the sign-in store and the profile: a file store in an abcd profile, the read of the sign-in file refused per version, key variables stripped.
- dcn-2612161407263728: one launch at a time, by reference to dcn-2612090125545845; the shared allowance and the limit.
- dcn-2612161407330198: the tree refusal, and invariant 30 inherited for Codex.
- dcn-2612161407381436: admission, and invariant 33 for the codex runner's keys.
- dcn-2612161408183687: the criteria.
- dcn-2612161408228018: the state of the art and path 2.
- dcn-2612161504285483 (brief Q1): invariant 30 binds every Codex role; its guard-resting clauses bind a writing role, and a reviewer under adr-2612100728177286 point 4 meets that point's terms instead, written into the invariant when the spec adds Codex.
- dcn-2612161513364218 (brief Q2): no `--sandbox` flag; abcd's reviewer permission profile reads only the minimal system paths and the workspace roots; an empty launch home; the core environment; what still reaches OpenAI named in the run record.
- dcn-2612161513494061 (brief Q3): every level Codex 0.149.0 reads customizations from, and the search, home, baseline or refusal that covers each.
- dcn-2612161504364088 (brief Q4): the lane check widened to the git directories' config, hooks and info and to ignored files by metadata, and the record names what it does not reach.
- dcn-2612161504056801 (brief Q5): the slot stays the kernel lock; the refusal names the wait's length and the holder's deadline.
- dcn-2612161504113683 (brief Q6): keep both with itd-2612160144594427; no Codex row in an experiment until that record names the reviewer's proof.
- dcn-2612161513591024 (brief Q7): keep both with itd-2611190107385638; the guard's codex launch family extended with the flags it does not name.
- dcn-2612161504186408 (brief Q8): refines itd-2610031026190632 for a harness admitted by exact version.
- dcn-2612161514159055 (brief Q9): exec's fixed `never`, recorded and probed, and criterion 3 reworded; amended by dcn-2612241143082005.
- dcn-2612241143082005: what Codex 0.180.0 changes: the order of the builder's seams and the four things a log must show, the approval policy abcd sets itself, the temporary folders denied, and the environment as a closed list.
- dcn-2612241155236475: the person's choice of their ChatGPT sign-in for unattended runs, in private repositories only.
- dcn-2612241135066951: the person's order for harnesses, Codex first.
- dcn-2612161514251282 (brief Q10): analytics, feedback, update check, web search and plugins switched off in the baseline; hosts contacted probed per version.
- dcn-2612161514351372 (brief Q11): state databases moved out of the profile, features that write there switched off, and a closed list per version for what remains.

## Review Dispositions (2026-12-16)

Two adversarial reviews, one on design and feasibility and one on record discipline, both blocking. Each fix-first finding was applied as below, or left for the product thinker where it is theirs.

- **Template sections** (design F1, records F13): Mechanism, Scope Conditions, Why This Matters and SOTA filled.
- **Sign-in route, profile, key stripping** (design F2): dcn-2612161407221244, criteria 1, 2 and 8.
- **One launch at a time, shared allowance** (design F3): dcn-2612161407263728, criterion 5.
- **Terms of automated use** (design F4): left open for the product thinker on 16 December; ruled by the person on 24 December for private repositories (dcn-2612241155236475).
- **Hooks fail open; seam unnamed** (design F5, records F3): dcn-2612161407167990, criteria 9 and 10; the press release no longer says the agent is held like every other runner.
- **Hook trust** (design F6): dcn-2612161407105290.
- **Seal and invariant 30** (design F7, records F4): dcn-2612161407330198, criteria 6 and 7; the stale rule home now points at adr-2612081326465073 and invariant 30.
- **Admission and invariant 33** (design F8, records F5): dcn-2612161407381436, criterion 4.
- **Runner bound to the plugin; two intents in one** (design F9, records F1): the blocker is moved off the runner (dcn-2612161407004227); the split is left open for the product thinker, with the text prepared in the local tier.
- **Criteria a headless launch cannot meet** (design F10): dcn-2612161408183687.
- **Two homes for the runner; order** (records F2): the umbrella's step 8 and decomposition row now name this draft; the order followed dcn-2612161407004227 and follows dcn-2612241135066951 since 24 December.
- **"Identical"** (records F6): the press release now says the parity check shows what the plugin does or names where it cannot; whether Codex accepts any degradation is left open.
- **Manual install** (records F7): reworded to the note's own scope (desktop plugins) and left open; the record review's point that an install channel is not a manifest entry stands, so no host-difference disposition is proposed.
- **"Sandboxed"** (records F8): the claim now names Codex's own sandbox and abcd's lane check, and abcd's own fence is linked as out of scope.
- **Claims with two homes** (records F9 a to e): replaced by pointers in scope item 11, and the receipt by a pointer to the runner seam.
- **Decomposition and links** (records F10): added below.
- **Separation criteria** (records F11): joined to criterion 7.
- One proposal is not taken: the record review routes the runner to a new intent and keeps this id for the plugin. If the person splits, this id stays with the runner instead, since the umbrella's step 8 now names it and the person's direction puts the runner first; the plugin gets the new id, `blocked_by` itd-22 and this intent, and itd-22's decomposition row is split to name both.
- **The planning brief's eleven questions** (pre-pass of 2026-12-16): settled on auto from the record and from codex-rs at tag `rust-v0.149.0` (Decisions, brief Q1 to Q11). What only a live Codex run shows is Step 0. One scope cost those decisions carry is the product thinker's to accept and is added below: a machine whose administrator manages Codex, or a sign-in on a plan that fetches managed configuration, is turned away.

## Open Questions

For the product thinker, in plain words; the technical facilitator does not decide these.

- **One record or two?** Should the Codex reviewer and builder be one piece of work and abcd's plugin in Codex a second, so the reviewer can ship and be announced on its own, rather than waiting until the plugin matches the reference plugin?
- **Manual install only?** Codex lets a plugin's hooks run only where the plugin was installed by hand into the desktop app, and keeps such a plugin out of its public directory (as the October note read it; OpenAI's plugins page read on 16 December no longer says so, and is checked again at planning). Is installing by hand the one way to get abcd's plugin in Codex acceptable?
- **May the Codex plugin fall short anywhere?** The Antigravity plugin may not differ from the reference plugin at all; opencode's may, where each difference is named with an open issue. Which rule does Codex follow?
- **Reviewer only, or a builder too?** Should this work's first scope stop at a read-only reviewer, or also deliver a Codex builder once its guard is shown to hold?
- **Work-managed Codex turned away for now?** abcd cannot see or redirect the settings an administrator puts on a computer for Codex, or the settings a work, school or enterprise ChatGPT plan sends down to it, and those can carry their own hooks and skills. As decided, the reviewer refuses to start on such a computer or sign-in until a later decision reads what those settings load (dcn-2612161513494061). Is that acceptable for the first release, or must a work-managed setup be supported from the start?

For the technical facilitator, not the product thinker:

- **Which sandbox holds a Codex role?** An open conflict with the fence of itd-2610161621364075, to be settled with that work: Codex 0.180.0 starts its own macOS sandbox for each command and does not start inside another one. Either Codex's own sandbox stands in for abcd's fence for this runner, shown per version, or abcd's fence wraps Codex with Codex's own switched off, which dcn-2612241143082005 does not allow today.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| abcd starts Codex headless as a reviewer on a ChatGPT sign-in, then as a builder once its seam is shown | capability | this intent (a runner intent of its own if the person splits) |
| abcd's plugin on Codex, declared `supported` | capability | this intent (a new plugin intent if the person splits) |
| the Codex runner's seam and its fail-closed proof per version | trust rule | adr-2612100728177286, by reference; the runner names its seam (dcn-2612161407167990) |
| Codex's executable customization roots and the tree refusal | trust rule | invariant 30 and adr-2612081326465073, by reference (dcn-2612161407330198) |
| who may route a role to Codex, on which route | trust rule | adr-2612100728170293 and invariant 33 (dcn-2612161407381436) |
| a pass is no decision; `supported` needs a dated live note; the first-adopter items | trust rule, already ruled | itd-22's decisions, by pointer |
| manual install against the public directory; whether Codex accepts degradations | stance, the product thinker's | a decision record that adr-2612090323109607 decision 3 reads |
| whether a personal ChatGPT plan may run unattended | stance, the product thinker's, ruled | dcn-2612241155236475 |
| the profile layout, the launch line, the probe script, the class-to-model row for OpenAI | plumbing | the spec, the brief's runner and configuration chapters, itd-2612092118041024 |
| which work stays on the reference host | decision | dcn-2612090322585526, already |

Verdict: SPLIT proposed, held for the person: the runner and the plugin do not share a blocker, a trust rule or a ship moment, but the routing of dcn-2612090322585526 and itd-22's decomposition row put them in one record, so the split is the person's to confirm.

## Typed Links

- builds on itd-2609201916056194 (a role runs through the command-line harness the operator chose): the codex runner is a runner behind its interface, routes and receipts.
- related to itd-2612081252093459 (the drain's builder and reviewers on Gemini through Antigravity CLI): the two share the profile plumbing, which whichever is built first writes (dcn-2612241135066951), and the pattern of the tree refusal and version gate.
- refines adr-39 rule 6 for one host: Codex's adoption intent.
- related to itd-22 (harness portability): the plugin half waits on its parity machinery; the runner half does not.
- related to itd-2612100728152309 (a person assigns each role to any route and class): this draft is its step 8's Codex record.
- related to itd-2612100707088457 (the harness-less loop): it serves OpenAI models on a key; this runner adds the sign-in route.
- related to itd-2612161234177016 (every agent is a role a team can read and shape): it renders a role into a harness's own form; for Codex the role travels in the prompt.
- related to itd-2612092118041024 (a person names the model vendor they use): the class-to-model row for OpenAI.
- related to itd-2611011230226453 (agents on an API key stay within the budget): the key route inside a drive waits on it.
- related to itd-2610161621364075 (an operating-system fence for unattended runs): abcd's own fence, out of scope here.
- related to itd-2612131636505927 (reviews on the two strongest classes): a Codex reviewer's class is read under that rule.
- related to itd-2611190107385638 (the guard's agent-launch rules already shipped, awaiting their changelog line), kept apart: that record carries the four codex launch rules; this draft extends the same family with the flags they do not name (dcn-2612161513591024).
- related to itd-2612160144594427 (a person compares their subscription models with local ones in an experiment), kept apart: this draft supplies a runner the experiment may consume, and a Codex row there waits on that record naming what a read-only reviewer proves in place of the drive's wall (dcn-2612161504113683).
- refines itd-2610031026190632 (abcd's update check says when a harness is older than abcd needs): for a harness admitted by exact version, an installed version with no committed passing probe log is named as not usable by abcd, never as current, offline and with no mention of newer releases (dcn-2612161504186408).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

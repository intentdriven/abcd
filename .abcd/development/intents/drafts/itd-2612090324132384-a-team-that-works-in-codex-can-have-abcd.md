---
id: itd-2612090324132384
slug: a-team-that-works-in-codex-can-have-abcd
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609201916056194, itd-2612081252093459]
related_intents: [itd-22, itd-2612100728152309, itd-2612100707088457, itd-2612161234177016, itd-2612092118041024, itd-2611011230226453, itd-2610161621364075, itd-2612131636505927]
related_adrs: [adr-2612100728177286, adr-2612100728170293, adr-2612081326465073, adr-2612090323109607, adr-39]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd's reviewers run in Codex on a ChatGPT sign-in, and its plugin follows

## Press Release

> A person who pays for ChatGPT can have abcd's reviewers run in Codex on that subscription, with no API key. They sign in once to an abcd profile set aside for Codex and, in their own settings, route a reviewer to it. abcd starts Codex headless inside Codex's own read-only sandbox, with the network and web search off, so the review cannot change the work it judges, and abcd checks that the work is unchanged before it accepts the verdict. abcd's guard does not see a Codex reviewer's commands, and every run record says so. Reviews on one profile take turns, a repository that carries Codex's own customization folders is turned away, and the `AGENTS.md` Codex reads is named in the record. A Codex builder follows only once a live run on that exact Codex version shows abcd's guard holding every call the builder makes, even when the guard itself fails. After that, a team that works in Codex installs abcd's plugin there, and abcd's parity check shows, on every change, that it does what the reference plugin does or names where it cannot, as far as the person's ruling for Codex allows.

## Why This Matters

> A person who wants a second model family to review what Claude built, and who already pays for ChatGPT, has no way to use that subscription in abcd. The runners abcd ships are claude and opencode (`internal/core/runner/runner.go:52`), and the configuration reader does not read a `codex` runner at all. Admission also refuses a sign-in model: a route's model must come from a provider block on the machine that lists it (`internal/core/runner/config.go:369-386`), and the one exception is wired to the walled claude runner on its own vendor (`config.go:400-412`). The harness-less loop (itd-2612100707088457) reaches OpenAI models on a key, never on a ChatGPT sign-in. So a person's Codex plan buys nothing inside abcd today.
>
> On 16 December the person set the direction (dcn-2612161407004227): Codex comes right after the Vertex work; a ChatGPT sign-in, not a key, should serve the builder and the reviewers; OpenAI's terms on automated use of a subscription are an open risk; and the first usable step is a read-only Codex reviewer held by Codex's own sandbox. Runners come before plugins (dcn-2612090322585526), so the runner needs nothing from itd-22; the plugin half still waits on it.

## Mechanism

We expect Codex to serve as a reviewer on a ChatGPT sign-in because `codex exec` runs headless on the saved sign-in of the `CODEX_HOME` it is given, emits a JSON event stream with token counts, and under `--sandbox read-only` in an untrusted tree is held by the operating system's sandbox and loads no project configuration, hooks, rules or MCP servers, as OpenAI documents and codex-cli 0.149.0's help shows; abcd's own check of the lane before and after each review then proves nothing reached the lane, which is what adr-2612100728177286 point 4 asks of a harness without a fail-closed seam. This would be shown wrong if a read-only launch changed a file in the lane's tree, if a project hook, rule or MCP server from an untrusted tree ran, if a reviewer's command could read the profile's sign-in file under the launch's filesystem policy, if the sign-in were stored outside the profile, or if two serialised launches on one profile signed it out.

## Scope Conditions

- A Codex version with a committed passing probe log for that exact version, compiled into abcd; any other version is refused, naming the probe command (adr-2612081326465073 decision 3, by reference).
- macOS first, where Codex's sandbox is Seatbelt; Linux, where it needs `bwrap`, is a later condition.
- The sign-in route runs only on an abcd profile of kind codex the person signed in to once, with the sign-in stored as a file inside that profile, one launch at a time; abcd never reads, copies or forwards the sign-in, and one person's sign-in serves only that person's own machine (dcn-2612161407221244, dcn-2612161407263728).
- The first roles are the reviewers, in Codex's read-only sandbox, outside the drive. A builder, or any role that writes or runs commands that change the tree, waits until a named seam is shown live per version to fail closed (dcn-2612161407167990). Whether this intent's first scope stops at the reviewer is the product thinker's open question.
- A tree whose root is a git working tree's root and which holds no `.agents/` or `.codex/` folder at any depth, in any case or through a link; `AGENTS.md` and `AGENTS.override.md` are read by Codex and named in the run's record as repository rules read (dcn-2612161407330198).
- The product thinker's ruling on OpenAI's terms for automated use of a ChatGPT plan is recorded before the first live launch.
- adr-2612100728177286, adr-2612100728170293 and adr-2612090323109607 are proposed. The criteria below bind only once the person accepts them.
- Proof runs against a fake codex that records its argv and environment, a rendered profile and a stream shaped on the documented events, except what only Codex itself shows: the sandbox refusing a write and a read of the sign-in file, what an untrusted tree's `AGENTS.md`, skills and agent files load, the limit's shape, and, for a builder, what a failing seam does. Those are shown by a committed probe script per version; `codex sandbox macos` needs no account for the sandbox probes.
- The plugin half waits on itd-22's parity machinery and on the person's ruling on degradations for Codex.

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-16 from two adversarial reviews (dcn-2612161408183687), and not yet confirmed by the person; each is to be put to them in the planning interview. Criteria 1 to 10 are the runner's; 11 and 12 are the plugin's.

- **Given** `runner.codex` enabled in the person's layer, `runner.codex.profile` naming a profile of kind codex the person signed in to once, and a review role routed to `codex` there, **when** the role runs on the sign-in route, **then** a fake codex receives exactly `exec --json --sandbox read-only --ephemeral --strict-config --ignore-rules -C <tree> -o <abcd's file> -m <model>` with `CODEX_HOME` set to the profile.
- **Given** `OPENAI_API_KEY` or `CODEX_API_KEY` set in abcd's environment, **when** a launch on the sign-in route starts, **then** codex's environment holds neither.
- **Given** any configuration, route or flag, **when** abcd launches codex, **then** none of `--trust`, `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `danger-full-access` or an approval policy of `never` appears in its argv or in the configuration abcd wrote.
- **Given** `runner.codex`, its route or a role's route to `codex` set only in a repository's layer, a flag or an environment variable, **when** a run starts, **then** no codex launch starts and the value is skipped or refused naming the key and the person's file.
- **Given** a launch live on a codex profile, **when** a second launch on that profile is asked for, **then** it does not start while the first is live and, after its role's run timeout, is refused naming the profile and the live launch.
- **Given** a tree holding `.agents/` or `.codex/` at its root or at any depth, in any case or as a link, **when** a launch is asked for, **then** it is refused before codex starts, naming the path.
- **Given** a profile whose `config.toml` differs from abcd's baseline, or that holds a loadable entry abcd never wrote (an installed plugin, a hook, a skill, an MCP server or an `AGENTS.md` among them), **when** a launch is asked for, **then** it is refused before codex starts, naming the file.
- **Given** a codex version with no committed probe log showing, under the reviewer's launch policy, a write into a fixture tree and a read of the profile's sign-in file both refused, **when** a launch is asked for, **then** it is refused naming the version and the probe command.
- **Given** a Codex review that ends with the lane's tree changed (its HEAD, its index, or any tracked or untracked file), **when** abcd reads the verdict, **then** the verdict is discarded and the lane fails naming the changed paths.
- **Given** a role that writes files or runs commands that change the tree, routed to `codex`, on a version with no committed log showing its seam leave a call unrun when the guard crashes, times out, is missing or answers unreadably, **when** the launch is asked for, **then** it is refused naming adr-2612100728177286 and the probe command.
- **Given** the parity manifest and Codex's adaptor, **when** `abcd lint parity` runs, **then** Codex is reported `supported` with no missing entry, under the degradation rule the person's decision for Codex sets.
- **Given** the change that declares Codex `supported`, **when** it is read, **then** it cites a dated live note for that harness version written under itd-22's note allowlist (dcn-2612091939492200).

## What's In Scope

1. **A codex runner** beside the claude and opencode runners and the antigravity runner itd-2612081252093459 is building: Codex started headless as a reviewer, on the launch line of criterion 1, the verdict read from abcd's own output file and the role's instructions carried in the prompt, never as an agent file in the lane's tree (itd-2612161234177016 renders them).
2. **The fail-closed seam, named** under adr-2612100728177286 point 2 (dcn-2612161407167990). A reviewer takes point 4's second answer: Codex's read-only sandbox with the network and web search off, and abcd's own check that the lane is unchanged; the record states that abcd's guard does not see its commands. A builder's candidate seams are the app-server's approval requests, answered by abcd, and then Codex's `PreToolUse` hook, with a patch reader that names every file an `apply_patch` call touches and refuses a patch it cannot read whole; neither grants anything until its probe log passes.
3. **The codex profile** (dcn-2612161407221244): `CODEX_HOME` set to an abcd profile, `cli_auth_credentials_store = "file"` in abcd's `config.toml`, the instruction-file cap raised, web search off, a baseline check before every launch, and the one sign-in command a refusal names. It reuses the profile plumbing of itd-2612081252093459 (its spec steps 1, 3 and 7).
4. **Hook trust** (dcn-2612161407105290): no bypass flag, a guard rule refusing an agent's codex launch that carries one, and, for a builder on the hook seam, a byte-stable definition the person trusts once, proved to answer before each launch.
5. **One launch at a time** on a profile, and a limited role that ends as limited and never changes route, by reference to dcn-2612090125545845 (dcn-2612161407263728).
6. **The tree refusal** for Codex's roots under invariant 30, inherited from adr-2612081326465073 and not restated (dcn-2612161407330198); when this intent is planned its spec adds Codex's roots, levels and strict mode to the invariant in the change that enforces them.
7. **Admission** (dcn-2612161407381436): `codex` in the runner list; a runner on its own vendor's sign-in route admitted for that vendor's models with no provider block; every key read from the person's layer alone under invariant 33; a class resolved through itd-2612092118041024's vendor table once it has an OpenAI row, and through the model the person's layer names until then.
8. **The receipt** on the runner seam's terms (itd-2609201916056194): the model asked for, the four token counts of `turn.completed` and codex's version, with the model served and the cost recorded as not reported, as the opencode runner records them.
9. **A login failure** that names the profile and the one sign-in command, and keeps the role on its route; a role routed to codex where codex is not installed is reported as unavailable, naming the tool, and abcd's other work goes on (invariant 2).
10. **Codex's plugin adaptor under itd-22**: a host profile for Codex's hook contract and an emitter for its plugin format (a root `plugin.json` on the Agent Plugins schema, Codex settings under `extensions.com.openai`, per `.abcd/development/research/notes/2026-10-23-harness-interop-lifeboats-sota.md`), and the change that declares Codex `supported`. The requirements itd-22 hands each host adoption are carried by pointer, not restated: the first-adopter items (dcn-2612090543315343), a pass encoded as no decision (dcn-2612091939492990, dcn-2612092113345013), the dated live note (dcn-2612091939492200), and ahoy's install check and guard-health check (itd-22, What's Out of Scope; dcn-2612090405569118).

## What's Out of Scope

- Which work stays on the reference host (dcn-2612090322585526).
- An operating-system fence of abcd's own around a Codex launch: itd-2610161621364075, where srt is the first fence (dcn-2612160420522891).
- The key route inside `drain --drive`: itd-2611011230226453. On the key route this runner duplicates what the harness-less loop (itd-2612100707088457) serves for OpenAI models; the sign-in route is what it adds.
- The class-to-model table for OpenAI: itd-2612092118041024 and invariant 31.
- A Codex role in `drain --drive`, until the umbrella's proven-wall rule admits it (itd-2612100728152309).
- Cloud-coordinated Codex tasks, whose hooks the vendor documents as failing open on an error.

## SOTA

Read on 2026-12-16 from OpenAI's public Codex pages (sign-in, non-interactive mode, sandbox and approvals, hooks, configuration, plugins, app-server, pricing, terms), from codex-cli 0.149.0's help on this machine, and from `.abcd/development/research/notes/2026-10-23-harness-interop-lifeboats-sota.md` (dcn-2612161408228018).

- **`codex exec` with a saved sign-in — mature.** Headless on the sign-in of the `CODEX_HOME` it is given, a JSON event stream with token counts, `--ephemeral`, `--strict-config`, `--ignore-rules` and `-o` for the final message. OpenAI still recommends keys for automation and calls sign-in in automation an advanced workflow for trusted private setups.
- **Codex's sandbox — mature.** Seatbelt on macOS, `bwrap` with `seccomp` on Linux, a read-only mode, the network off by default, `.git`, `.agents` and `.codex` kept read-only under a writable root; hosted web search is outside it.
- **Codex hooks — usable, not a fail-closed seam.** `PreToolUse` covers the shell, `exec_command`, `apply_patch` and model-called MCP tools; an unsupported answer field fails the hook and the call continues; untrusted or changed definitions are skipped until a person trusts them.
- **Codex app-server — usable.** Command and file-change approval requests go to the client as JSON-RPC requests; what a missing or malformed answer does is undocumented, so it is the builder's first candidate seam, to be probed.
- **Codex plugins — usable.** The open Agent Plugins schema with Codex settings under `extensions.com.openai`; hooks are a normal plugin part that a person must trust.
- **Peers in abcd.** The claude runner holds its agent through an approval callback; agy holds it through a hook under a strict policy (itd-2612081252093459).

**Path:** 2. abcd's own runner, behind the runner seam of itd-2609201916056194, starts the person's unmodified Codex CLI, a tool the person installs and not a Go dependency, so no dependency gate is reached. The app-server protocol stays open as the seam a builder may later take.

## Decisions

- dcn-2612161407004227: the person's direction of 16 December, restated; the draft drops `blocked_by: [itd-22]`, and the umbrella's step 8 names this draft.
- dcn-2612161407167990: the fail-closed seam: reviewers under point 4, a builder only on a seam shown per version, the app-server first and the hook second.
- dcn-2612161407105290: hook trust: no bypass flag, a byte-stable definition the person trusts once, proved before each launch.
- dcn-2612161407221244: the sign-in store and the profile: a file store in an abcd profile, the read of the sign-in file refused per version, key variables stripped.
- dcn-2612161407263728: one launch at a time, by reference to dcn-2612090125545845; the shared allowance and the limit.
- dcn-2612161407330198: the tree refusal, and invariant 30 inherited for Codex.
- dcn-2612161407381436: admission, and invariant 33 for the codex runner's keys.
- dcn-2612161408183687: the criteria.
- dcn-2612161408228018: the state of the art and path 2.

## Review Dispositions (2026-12-16)

Two adversarial reviews, one on design and feasibility and one on record discipline, both blocking. Each fix-first finding was applied as below, or left for the product thinker where it is theirs.

- **Template sections** (design F1, records F13): Mechanism, Scope Conditions, Why This Matters and SOTA filled.
- **Sign-in route, profile, key stripping** (design F2): dcn-2612161407221244, criteria 1, 2 and 8.
- **One launch at a time, shared allowance** (design F3): dcn-2612161407263728, criterion 5.
- **Terms of automated use** (design F4): left open for the product thinker; a scope condition holds the first live launch until it is ruled.
- **Hooks fail open; seam unnamed** (design F5, records F3): dcn-2612161407167990, criteria 9 and 10; the press release no longer says the agent is held like every other runner.
- **Hook trust** (design F6): dcn-2612161407105290.
- **Seal and invariant 30** (design F7, records F4): dcn-2612161407330198, criteria 6 and 7; the stale rule home now points at adr-2612081326465073 and invariant 30.
- **Admission and invariant 33** (design F8, records F5): dcn-2612161407381436, criterion 4.
- **Runner bound to the plugin; two intents in one** (design F9, records F1): the blocker is moved off the runner (dcn-2612161407004227); the split is left open for the product thinker, with the text prepared in the local tier.
- **Criteria a headless launch cannot meet** (design F10): dcn-2612161408183687.
- **Two homes for the runner; order** (records F2): the umbrella's step 8 and decomposition row now name this draft; the order follows dcn-2612161407004227.
- **"Identical"** (records F6): the press release now says the parity check shows what the plugin does or names where it cannot; whether Codex accepts any degradation is left open.
- **Manual install** (records F7): reworded to the note's own scope (desktop plugins) and left open; the record review's point that an install channel is not a manifest entry stands, so no host-difference disposition is proposed.
- **"Sandboxed"** (records F8): the claim now names Codex's own sandbox and abcd's lane check, and abcd's own fence is linked as out of scope.
- **Claims with two homes** (records F9 a to e): replaced by pointers in scope item 10, and the receipt by a pointer to the runner seam.
- **Decomposition and links** (records F10): added below.
- **Separation criteria** (records F11): joined to criterion 7.
- One proposal is not taken: the record review routes the runner to a new intent and keeps this id for the plugin. If the person splits, this id stays with the runner instead, since the umbrella's step 8 now names it and the person's direction puts the runner first; the plugin gets the new id, `blocked_by` itd-22 and this intent, and itd-22's decomposition row is split to name both.

## Open Questions

For the product thinker, in plain words; the technical facilitator does not decide these.

- **One record or two?** Should the Codex reviewer and builder be one piece of work and abcd's plugin in Codex a second, so the reviewer can ship and be announced on its own, rather than waiting until the plugin matches the reference plugin?
- **Manual install only?** Codex lets a plugin's hooks run only where the plugin was installed by hand into the desktop app, and keeps such a plugin out of its public directory (as the October note read it; OpenAI's plugins page read on 16 December no longer says so, and is checked again at planning). Is installing by hand the one way to get abcd's plugin in Codex acceptable?
- **May the Codex plugin fall short anywhere?** The Antigravity plugin may not differ from the reference plugin at all; opencode's may, where each difference is named with an open issue. Which rule does Codex follow?
- **A personal ChatGPT plan for unattended work?** OpenAI's pages say the command-line tool reuses a sign-in when no one is watching, but also that keys are the recommended way to automate, that sign-in for automation is meant for trusted private setups and not public or open-source repositories, and that an account may not be shared or have its limits worked around. Nothing read says plainly yes or no for a personal plan. Should abcd run Codex unattended on the person's own plan?
- **Reviewer only, or a builder too?** Should this work's first scope stop at a read-only reviewer, or also deliver a Codex builder once its guard is shown to hold?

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
| whether a personal ChatGPT plan may run unattended | stance, the product thinker's | a decision record before the first live launch |
| the profile layout, the launch line, the probe script, the class-to-model row for OpenAI | plumbing | the spec, the brief's runner and configuration chapters, itd-2612092118041024 |
| which work stays on the reference host | decision | dcn-2612090322585526, already |

Verdict: SPLIT proposed, held for the person: the runner and the plugin do not share a blocker, a trust rule or a ship moment, but the routing of dcn-2612090322585526 and itd-22's decomposition row put them in one record, so the split is the person's to confirm.

## Typed Links

- builds on itd-2609201916056194 (a role runs through the command-line harness the operator chose): the codex runner is a runner behind its interface, routes and receipts.
- builds on itd-2612081252093459 (the drain's builder and reviewers on Gemini through Antigravity CLI): its profile kinds and the pattern of its tree refusal and version gate.
- refines adr-39 rule 6 for one host: Codex's adoption intent.
- related to itd-22 (harness portability): the plugin half waits on its parity machinery; the runner half does not.
- related to itd-2612100728152309 (a person assigns each role to any route and class): this draft is its step 8's Codex record.
- related to itd-2612100707088457 (the harness-less loop): it serves OpenAI models on a key; this runner adds the sign-in route.
- related to itd-2612161234177016 (every agent is a role a team can read and shape): it renders a role into a harness's own form; for Codex the role travels in the prompt.
- related to itd-2612092118041024 (a person names the model vendor they use): the class-to-model row for OpenAI.
- related to itd-2611011230226453 (agents on an API key stay within the budget): the key route inside a drive waits on it.
- related to itd-2610161621364075 (an operating-system fence for unattended runs): abcd's own fence, out of scope here.
- related to itd-2612131636505927 (reviews on the two strongest classes): a Codex reviewer's class is read under that rule.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

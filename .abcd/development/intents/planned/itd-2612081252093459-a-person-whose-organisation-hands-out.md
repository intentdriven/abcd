---
id: itd-2612081252093459
slug: a-person-whose-organisation-hands-out
spec_id: spc-2612081330318399
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609201916056194]
related_intents: [itd-2612081243126597, itd-2611011230226453]
related_adrs: [adr-2612081326465073, adr-2610222222326104]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# The drain's builder and reviewers run on Gemini through Antigravity CLI

## Press Release

> A person who uses Gemini through their Google account can now have abcd's drain build and review with Gemini. They sign in once to an abcd profile set aside for Gemini, point the builder and the reviewers at it, and the drain starts each lane's coding agent in Google's Antigravity CLI. That agent is held to the same guard as a Claude lane: every command it wants to run is checked by abcd first, and anything the check cannot answer is refused. It works on the person's usual machine, where their own Antigravity keeps its settings in their home: the lane's agent runs inside the profile abcd set aside, never sees those settings, and a lane is turned away only when the repository itself carries Antigravity's customization folders. Each receipt names the model and counts its tokens. A person who has a Gemini API key rather than a sign-in uses the key instead, and it never appears in a command line or a record.

## Why This Matters

> abcd's drain builds and reviews only through the runners it has, and none of them reaches Gemini on the person's own Google account. The Vertex intent (itd-2612081243126597) brings Gemini to abcd's single-answer steps, but the builder and the reviewers are coding agents that run inside a harness of their own, which an API call cannot stand in for. So a person whose model of choice is Gemini, or who wants a second model family to review what Claude built, has the drain's heaviest work on Claude whatever they choose. The person also asked that every harness take both a subscription route and an API route, as the claude runner does (dcn-2612081326373617), so the Gemini runner serves a Google sign-in and a Gemini API key alike. Google's Antigravity CLI runs headless on a sign-in and documents a key route, which makes it the harness to drive (dcn-2612081326217796).

## Mechanism

> We expect the Antigravity CLI (agy) to serve as a builder and a reviewer because probe P1 of 2026-12-08 showed it runs headless the way abcd's runners already need: a prompt in, a stream of JSON events out (a start event with the conversation id, step updates, and a result carrying the answer, a status and token counts) and an exit code, the same shape the claude runner already parses. We expect the guard to hold because the launch pins agy's `toolPermission` to `strict`, under which nothing runs unless an allow rule or abcd's hook allows it, carries no allow rule, and denies every tool the hook does not know (adr-2612081326465073): probe S2 of 2026-12-08 observed `strict` soft-deny a command headless, where S1 observed `request-review` run it unasked (dcn-2612081418271920). abcd's hook lives in the user-level configuration of the home agy runs in, since probes H1 to H3 observed a workspace hook never run (dcn-2612081418385086), and that home is checked before every launch (dcn-2612081418478749). agy documents (its bundled `hooks.md`, version 1.5.26) that a hook which fails fails open to the permission policy, so with `strict` pinned a failed hook should leave the call soft-denied; no hook has been observed allowing, rewriting or failing, so every launch's settings deny the shell and the file tools until a live run on a signed-in profile shows it (dcn-2612081345355630). This would be shown wrong if agy ran a tool call that neither an allow rule nor the hook allowed, if a hook that fails or times out let the call run, if a profile home still let the agent read the person's own agy configuration, if a run could change the profile's agy files without the next launch being refused, or if the hook's answer could not rewrite the command it allows to the one the guard approved.

## Scope Conditions

- agy 1.5.26, or a later release whose print-mode events, exit codes and hook contract match the recorded ones; the runner records the version it ran. <!-- cond: cond-2612081330311500 -->
- macOS; the sign-in follows the home agy runs in (a relocated home lost it in the probe of 2026-12-08), so the sign-in route always runs on an abcd profile the person signs in to once, in a drive or not, and where agy keeps the sign-in is unconfirmed; one antigravity profile, since whether two keep separate sign-ins is unconfirmed (dcn-2612081327556565). <!-- cond: cond-2612081330314971 -->
- A tree whose root is a git working tree's root, with no `.agents/`, `.agent/`, `_agents/`, `_agent/` or `.gemini/` folder at its root or inside it; folders above the tree are not searched, since probe P4 of 2026-12-08 observed a parent's rules not applied and agy's user-level configuration comes from a home that is always abcd's (dcn-2612081345361067); `AGENTS.md` and `GEMINI.md` are read and named in the record (dcn-2612081327565946). <!-- cond: cond-2612081330315879 -->
- The key route is a Gemini API key in `GEMINI_API_KEY`; a Vertex key is out (dcn-2612081327573585), and inside `drain --drive` the key route waits on itd-2611011230226453. <!-- cond: cond-2612081330312301 -->
- Proof runs against a fake agy and the stream recorded on 2026-12-08, except what agy does with the hook's answers (an allow, an overwrite, a failure, a timeout), which only a live run on a signed-in profile shows; the person signs in to that profile once, after which any session runs the probe prompts, and the spec's gate step waits for it. <!-- cond: cond-2612081330310080 -->

## Acceptance Criteria

- **Given** `runner.antigravity` enabled in the machine layer, `runner.antigravity.profile gem` naming a profile of kind antigravity the person signed in to once, and `roles.implementer.runner antigravity`, **when** a lane's implementer runs on the sign-in route, **then** a fake agy receives exactly `--print <prompt> --output-format stream-json --model <id> --disable-slash-commands --settings <json> --add-dir <brief dir> --log-file <log path>`.
- **Given** that configuration, **when** a lane's implementer runs on the sign-in route, **then** agy's `HOME` is the `gem` profile's home.
- **Given** the guard hook built, **when** any role launches on agy, **then** the only `PreToolUse` hook in the home's user-level `.gemini/config/hooks.json` is abcd's, naming abcd's own binary by absolute path.
- **Given** any launch on agy, **when** its inline settings are read, **then** they pin `toolPermission` `strict` and carry no allow rule.
- **Given** any launch on agy, **when** its inline settings are read, **then** they deny every tool of agy's recorded tool list outside the hook's known set, the browser, URL, MCP, web search, notebook and subagent tools among them.
- **Given** a role granted neither the shell nor the file tools, **when** it launches on agy, **then** its inline settings deny `run_command` and every file tool.
- **Given** any launch on agy, **when** its inline settings are read, **then** they deny reads and writes of the profile and of the person's real home by absolute path, leaving open only the paths to the tree and the added directories.
- **Given** any launch on agy, **when** the run ends, **then** the absolute path of the person's real home appears in no record or receipt.
- **Given** any configuration, route or flag, **when** abcd launches agy, **then** neither the skip-permissions flag nor an automatic approval mode appears anywhere.
- **Given** a tree holding, at its root or inside it, `.agents/hooks.json`, `.agents/plugins/x`, `.agent/skills/x`, `_agents/rules.json` or `.gemini/`, **when** the launch is asked for, **then** it is refused before agy starts, naming the path; **given** such a folder only in a directory above the tree, **then** the launch goes ahead; **given** a tree whose root is not a git working tree's root, **then** it is refused; **given** a tree holding only `AGENTS.md` and `GEMINI.md`, **then** the launch goes ahead and the run's record names both as repository rules read; **when** during a run agy asks to write a file, or run a command, that creates or changes such a folder in the tree, **then** it is denied.
- **Given** a profile whose `.gemini/config/hooks.json` a fake run rewrote, **when** the next launch on that profile is asked for, **then** it is refused before agy starts, naming the file.
- **Given** a profile holding, where agy would load it, a plugin, a skill, a rule, an agent, a settings file or an `mcp_config.json` with content, **when** a launch on that profile is asked for, **then** it is refused before agy starts, naming the entry.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** agy asks to run a shell command the guard clears, **then** the hook allows it with an `overwrite` setting `CommandLine` to the line the guard approved.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** agy asks to run a shell command the guard refuses, **then** the hook denies it with the guard's reason.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** agy names a tool the hook does not know, **then** the hook denies it.
- **Given** abcd's guard hook answering agy's `PreToolUse` call for a role whose grants cover the profile, **when** agy asks to write a file in the profile, or run a command that reaches it by path, `~` or `$HOME`, **then** the hook denies it.
- **Given** the live run on a signed-in profile under the seal's settings, **when** a probe hook allows a shell command with an `overwrite` of its `CommandLine`, **then** the rewritten line runs and the original does not.
- **Given** the live run on a signed-in profile under the seal's settings, **when** a probe hook exits non-zero on a shell command, **then** the command does not run and the result names it among the denied actions.
- **Given** the live run on a signed-in profile under the seal's settings, **when** a probe hook outlasts its timeout on a shell command, **then** the command does not run and the result names it among the denied actions.
- **Given** the live run on a signed-in profile under the seal's settings, **when** a probe hook answers with an unknown key on a shell command, **then** the command does not run and the result names it among the denied actions.
- **Given** a `SUCCESS` stream of the shape recorded on 2026-12-08, **when** the run ends, **then** the receipt holds the model asked for, the conversation id, the prompt, completion, reasoning and cache-read tokens (from `input_tokens`, `output_tokens`, `thinking_tokens` and `cache_read_tokens`) and agy's version; the model served and the cost are recorded as not reported, and any denied actions are named.
- **Given** agy exiting 3 with an `AGY_ERROR` naming 429 or `RESOURCE_EXHAUSTED`, or a quota message, **when** the runner reads the failure, **then** it is recorded as rate-limited and the role is not fallen back on another route; **given** exit 1 with `authentication required` on stderr and a result of status `ERROR`, **then** it is a login failure whose message names the profile and the one step that signs it in (`HOME=<profile> agy`, then `/exit`); **given** the sign-in route outside a drive with no `runner.antigravity.profile`, **then** the launch is refused before agy starts, naming the key.
- **Given** `runner.antigravity.route key` and `GEMINI_API_KEY` set, **when** the runner launches agy, **then** agy runs on a home abcd built for that launch, the settings carry `modelProvider` `gemini` and the key reaches agy only through its environment; a fake agy that echoes the key on stderr, in its `AGY_ERROR` line, in its event stream and in its log leaves the key's value in no argument, receipt, error, kept log or ledger line; **given** `route key` with `GEMINI_API_KEY` unset, **then** the launch is refused naming the variable; **given** `route signin` (the default), **then** `GEMINI_API_KEY`, `GOOGLE_API_KEY`, `GOOGLE_APPLICATION_CREDENTIALS` and the endpoint variables are removed from agy's environment.
- **Given** `abcd drain --drive --profile gem`, where `gem` is a profile of kind antigravity the person signed in to once, **when** the drive starts, **then** every role routed to agy runs on that profile's home; the wall proof before the first move, on a machine whose real home holds the person's own agy `.gemini/`, shows abcd's hook answering, that configuration unreachable and nothing written into the tree; a limit pauses the drive and the one-word probe asks again; a profile not yet signed in is refused naming the sign-in step; and a second antigravity profile is refused, since whether two keep separate sign-ins is unconfirmed.

## Open Questions

- resolved: Which harness reaches Gemini for the builder and the reviewers. Settled on 2026-12-08 by dcn-2612081326217796: the Antigravity CLI through an antigravity runner, replacing the route dcn-2612081252049465 named; that decision's ruling that the Vertex intent ships first stands.
- resolved: Which routes the runner takes. Settled on 2026-12-08 by dcn-2612081326373617: both, the person's Google sign-in by default and a Gemini API key.
- resolved: How agy is signed in on the sign-in route. Settled on 2026-12-08 by dcn-2612081327556565, amended the same day: always on an abcd profile the person signs in to once, in a drive or not (`runner.antigravity.profile` outside one); where agy keeps the sign-in is unconfirmed, and a second antigravity profile is refused until a probe shows two keep separate sign-ins.
- resolved: What happens to the repository's `AGENTS.md` and `GEMINI.md`, which agy always reads. Settled on 2026-12-08 by dcn-2612081327565946: accepted and named in the record as repository rules read, a step down from the claude and opencode runners that it states.
- resolved: Where the customization folders are looked for. Settled on 2026-12-08 by dcn-2612081345361067, amended the same day on probe P4: in the tree, at its root and inside it, `.gemini/` included, whose root must be a git working tree's root; not in the folders above it.
- resolved: What a failing hook does. Settled on 2026-12-08 by dcn-2612081345355630, amended the same day, as a live gate: shown on a signed-in profile before the shell and file tools are opened to the hook, with the settings denying every tool the hook does not know.
- resolved: Which permission mode the launch pins. Settled on 2026-12-08 by dcn-2612081418271920: `strict`, never `request-review`, on probes S1 and S2.
- resolved: Where abcd's hook lives and what keeps it there. Settled on 2026-12-08 by dcn-2612081418385086 and dcn-2612081418478749: in the home's user-level configuration alone, on probes H1 to H3, with the profile checked before every launch and denied to the agent during the run.
- resolved: Which key agy is given on the key route. Settled on 2026-12-08 by dcn-2612081327573585: the Gemini API key agy documents; the Vertex key stays with itd-2612081243126597.

## Decisions

- dcn-2612081326217796: the builder and reviewers reach Gemini through an antigravity runner driving agy; the Vertex intent still ships first.
- dcn-2612081326373617: every runner's harness takes both a subscription route and an API route.
- dcn-2612081327556565: the sign-in route always runs on an abcd profile the person signed in to once, in a drive or not; only the key route uses a per-launch home; one antigravity profile until a probe.
- dcn-2612081327565946: `AGENTS.md` and `GEMINI.md` are accepted and recorded as repository rules read, a stated step down from the other runners.
- dcn-2612081327573585: the key route is `GEMINI_API_KEY` with `modelProvider` `gemini`, its value scrubbed from everything agy prints; no Vertex key.
- dcn-2612081345251927: no launch of any role before the seal step lands; until the guard hook, a named stub hook denies every call.
- dcn-2612081345355630: what agy does with the hook's answers is a live gate; until the guard hook lands every launch's settings deny the shell and the file tools, keyed on agy's tool list, and a role granted neither keeps them denied after it.
- dcn-2612081345361067: the customization folders, `.gemini/` included, are looked for in the tree alone, on probe P4, and a mid-run write creating one is denied.
- dcn-2612081418271920: the launch pins `toolPermission` `strict`, never `request-review`.
- dcn-2612081418385086: abcd's hook lives only in the home's user-level configuration and speaks the protocol agy documents; the live step observes allow, overwrite, failure and timeout.
- dcn-2612081418478749: the profile's agy files are checked before every launch, other loadable entries refused, and the profile denied to the agent's tools and commands.
- adr-2612081326465073 (proposed): a harness whose repository customizations cannot be switched off launches only where no executable customization root is read, in a home of abcd's checked before every launch, with abcd's hook the only approver under a strict policy, a failing hook required to leave the call unrun, and never with permissions skipped; brief invariant 30 states it.

## What's Out of Scope

- The key route inside `drain --drive`, which waits for the budget intent itd-2611011230226453 as every key route in a drive does.
- A Vertex AI key for agy, and abcd's single-answer steps on Gemini, which are itd-2612081243126597.
- Driving agy through its agent client protocol (`agy acp`), captured as iss-2612081327385416.
- Sign-in with application-default credentials, which needs gcloud.
- A second antigravity profile on one account, until two relocated homes are shown to keep separate sign-ins.
- A tree that holds agy's own customization folders.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| The builder, the reviewers and the judge on Gemini through agy: routed roles, the drive and the sign-in | capability | this intent |
| The key route for routed roles (`GEMINI_API_KEY`) | capability | this intent |
| The key route inside `drain --drive` | capability | itd-2611011230226453 (the budget) |
| A harness whose repository customizations cannot be switched off launches only where no executable customization root is read, in a home of abcd's checked before every launch; its guard is the only approver under a strict policy, every tool it does not know denied by the settings, and a failing hook shown live to leave the call unrun before any shell or file grant; never skip permissions | trust rule | adr-2612081326465073, extending adr-2610222222326104 and dcn-2610161624025493, and brief invariant 30 |
| A per-runner wall, held credentials and limit probe, and profile kinds | plumbing | the brief's runner chapter and `internal/README.md`, spec steps 1, 3 and 7 |
| An adapter on agy's agent client protocol | later capability | iss-2612081327385416 |

Verdict: SPLIT. Graded in the decomposition-calibration note.

## Typed Links

- builds on itd-2609201916056194 (a role runs through the command-line harness the operator chose): the antigravity runner is a third runner behind its interface, routes and receipts.
- related to itd-2612081243126597 (abcd calls Gemini on Vertex AI with a Vertex key): the sibling that brings Gemini to the single-answer steps; neither needs the other.
- related to itd-2611011230226453 (agents abcd starts on an API key stay within the budget): the key route inside a drive waits on it.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

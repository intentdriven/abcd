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

> A person who uses Gemini through their Google account can now have abcd's drain build and review with Gemini. They sign in once to an abcd profile set aside for Gemini, point the builder and the reviewers at it, and the drain starts each lane's coding agent in Google's Antigravity CLI. That agent is held to the same guard as a Claude lane: every command it wants to run is checked by abcd first, and anything the check cannot answer is refused. Each receipt names the model and counts its tokens. A person who has a Gemini API key rather than a sign-in uses the key instead, and it never appears in a command line or a record.

## Why This Matters

> abcd's drain builds and reviews only through the runners it has, and none of them reaches Gemini on the person's own Google account. The Vertex intent (itd-2612081243126597) brings Gemini to abcd's single-answer steps, but the builder and the reviewers are coding agents that run inside a harness of their own, which an API call cannot stand in for. So a person whose model of choice is Gemini, or who wants a second model family to review what Claude built, has the drain's heaviest work on Claude whatever they choose. The person also asked that every harness take both a subscription route and an API route, as the claude runner does (dcn-2612081326373617), so the Gemini runner serves a Google sign-in and a Gemini API key alike. Google's Antigravity CLI runs headless on a sign-in and documents a key route, which makes it the harness to drive (dcn-2612081326217796).

## Mechanism

> We expect the Antigravity CLI (agy) to serve as a builder and a reviewer because the probe of 2026-12-08 showed it runs headless the way abcd's runners already need: a prompt in, a stream of JSON events out (a start event with the conversation id, step updates, and a result carrying the answer, a status and token counts) and an exit code, the same shape the claude runner already parses. We expect the guard to hold because the launch leaves abcd's hook as the only approver of any tool call and the settings deny every tool the hook does not know (adr-2612081326465073). agy documents that a hook which fails falls back to its permission policy and that print mode soft-denies what it cannot get approved; neither has been observed, so no role granted the shell or the file tools launches until a live run on a signed-in profile shows a failing hook leaving the call unrun (dcn-2612081345355630). This would be shown wrong if agy ran a tool call without asking the hook, if a hook that fails or times out let the call run, if a profile home still let the agent read the person's own agy configuration, or if the hook's answer could not rewrite the command it allows to the one the guard approved.

## Scope Conditions

- agy 1.5.26, or a later release whose print-mode events, exit codes and hook contract match the recorded ones; the runner records the version it ran. <!-- cond: cond-2612081330311500 -->
- macOS; the sign-in follows the home agy runs in (a relocated home lost it in the probe of 2026-12-08), so the sign-in route always runs on an abcd profile the person signs in to once, in a drive or not, and where agy keeps the sign-in is unconfirmed; one antigravity profile, since whether two keep separate sign-ins is unconfirmed (dcn-2612081327556565). <!-- cond: cond-2612081330314971 -->
- A tree with no `.agents/`, `.agent/`, `_agents/`, `_agent/` or `.gemini/` folder in it or in any directory above it up to the filesystem root, until a probe shows the levels agy reads (dcn-2612081345361067); `AGENTS.md` and `GEMINI.md` are read and named in the record (dcn-2612081327565946). <!-- cond: cond-2612081330315879 -->
- The key route is a Gemini API key in `GEMINI_API_KEY`; a Vertex key is out (dcn-2612081327573585), and inside `drain --drive` the key route waits on itd-2611011230226453. <!-- cond: cond-2612081330312301 -->
- Proof runs against a fake agy and the stream recorded on 2026-12-08, except what a failing hook does, which only a live run on the person's signed-in profile shows; that run is the person's to make, and the spec's gate step waits for it. <!-- cond: cond-2612081330310080 -->

## Acceptance Criteria

- **Given** `runner.antigravity` enabled in the machine layer, `runner.antigravity.profile gem` naming a profile of kind antigravity the person signed in to once, and `roles.implementer.runner antigravity`, **when** a lane's implementer runs on the sign-in route, **then** a fake agy receives `--print <prompt> --output-format stream-json --model <id> --disable-slash-commands --settings <json> --add-dir <brief dir> --log-file <log path>` with `HOME` that profile's home, whose `hooks.json` names abcd's own binary by absolute path; on the key route `HOME` is a home abcd built for that launch; the settings pin the asking mode with no allow rules and deny every tool the hook does not know (the browser, URL, MCP, web search, notebook and subagent tools among them) and the person's real home by its absolute path, which no record holds, leaving open only the paths to the tree, the added directories and the profile; and neither the skip-permissions flag nor an automatic approval mode appears anywhere.
- **Given** a tree holding `.agents/hooks.json`, `.agents/plugins/x`, `.agent/skills/x`, `_agents/rules.json` or `.gemini/`, or a directory above the tree holding one of them, **when** the launch is asked for, **then** it is refused before agy starts, naming the path; **given** a tree holding only `AGENTS.md` and `GEMINI.md`, **then** the launch goes ahead and the run's record names both as repository rules read; **when** during a run agy asks to write a file, or run a command, that creates or changes such a folder in the tree or above it, **then** it is denied.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** agy asks to run a shell command the guard clears, **then** the hook allows it with the command line rewritten to the one the guard approved; **when** the guard refuses the command, **then** the hook denies it with the guard's reason; **when** agy names a tool the hook does not know, **then** it is denied; and **when** the hook exits non-zero or times out, **then** the call does not run and the record names it among the denied actions, shown on the real agy by a live run on a signed-in profile before any role granted the shell or the file tools launches.
- **Given** a `SUCCESS` stream of the shape recorded on 2026-12-08, **when** the run ends, **then** the receipt holds the model asked for, the conversation id, the prompt, completion, reasoning and cache-read tokens (from `input_tokens`, `output_tokens`, `thinking_tokens` and `cache_read_tokens`) and agy's version; the model served and the cost are recorded as not reported, and any denied actions are named.
- **Given** agy exiting 3 with an `AGY_ERROR` naming 429 or `RESOURCE_EXHAUSTED`, or a quota message, **when** the runner reads the failure, **then** it is recorded as rate-limited and the role is not fallen back on another route; **given** exit 1 with `authentication required` on stderr and a result of status `ERROR`, **then** it is a login failure whose message names the profile and the one step that signs it in (`HOME=<profile> agy`, then `/exit`); **given** the sign-in route outside a drive with no `runner.antigravity.profile`, **then** the launch is refused before agy starts, naming the key.
- **Given** `runner.antigravity.route key` and `GEMINI_API_KEY` set, **when** the runner launches agy, **then** agy runs on a home abcd built for that launch, the settings carry `modelProvider` `gemini` and the key reaches agy only through its environment; a fake agy that echoes the key on stderr, in its `AGY_ERROR` line, in its event stream and in its log leaves the key's value in no argument, receipt, error, kept log or ledger line; **given** `route key` with `GEMINI_API_KEY` unset, **then** the launch is refused naming the variable; **given** `route signin` (the default), **then** `GEMINI_API_KEY`, `GOOGLE_API_KEY`, `GOOGLE_APPLICATION_CREDENTIALS` and the endpoint variables are removed from agy's environment.
- **Given** `abcd drain --drive --profile gem`, where `gem` is a profile of kind antigravity the person signed in to once, **when** the drive starts, **then** every role routed to agy runs on that profile's home; the wall proof before the first move shows abcd's hook answering, the person's own agy configuration unreachable and nothing written into the tree; a limit pauses the drive and the one-word probe asks again; a profile not yet signed in is refused naming the sign-in step; and a second antigravity profile is refused, since whether two keep separate sign-ins is unconfirmed.

## Open Questions

- resolved: Which harness reaches Gemini for the builder and the reviewers. Settled on 2026-12-08 by dcn-2612081326217796: the Antigravity CLI through an antigravity runner, replacing the route dcn-2612081252049465 named; that decision's ruling that the Vertex intent ships first stands.
- resolved: Which routes the runner takes. Settled on 2026-12-08 by dcn-2612081326373617: both, the person's Google sign-in by default and a Gemini API key.
- resolved: How agy is signed in on the sign-in route. Settled on 2026-12-08 by dcn-2612081327556565, amended the same day: always on an abcd profile the person signs in to once, in a drive or not (`runner.antigravity.profile` outside one); where agy keeps the sign-in is unconfirmed, and a second antigravity profile is refused until a probe shows two keep separate sign-ins.
- resolved: What happens to the repository's `AGENTS.md` and `GEMINI.md`, which agy always reads. Settled on 2026-12-08 by dcn-2612081327565946: accepted and named in the record as repository rules read, a step down from the claude and opencode runners that it states.
- resolved: Where the customization folders are looked for. Settled on 2026-12-08 by dcn-2612081345361067: in the tree and every directory above it up to the filesystem root, `.gemini/` included, until a probe narrows it.
- resolved: What a failing hook does. Settled on 2026-12-08 by dcn-2612081345355630 as a live gate: shown on a signed-in profile before any shell or file grant, with the settings denying every tool the hook does not know.
- resolved: Which key agy is given on the key route. Settled on 2026-12-08 by dcn-2612081327573585: the Gemini API key agy documents; the Vertex key stays with itd-2612081243126597.

## Decisions

- dcn-2612081326217796: the builder and reviewers reach Gemini through an antigravity runner driving agy; the Vertex intent still ships first.
- dcn-2612081326373617: every runner's harness takes both a subscription route and an API route.
- dcn-2612081327556565: the sign-in route always runs on an abcd profile the person signed in to once, in a drive or not; only the key route uses a per-launch home; one antigravity profile until a probe.
- dcn-2612081327565946: `AGENTS.md` and `GEMINI.md` are accepted and recorded as repository rules read, a stated step down from the other runners.
- dcn-2612081327573585: the key route is `GEMINI_API_KEY` with `modelProvider` `gemini`, its value scrubbed from everything agy prints; no Vertex key.
- dcn-2612081345251927: no launch of any role before the seal step lands.
- dcn-2612081345355630: what a failing hook does is a live gate before any shell or file grant; the settings deny every tool the hook does not know.
- dcn-2612081345361067: the customization folders, `.gemini/` included, are looked for up to the filesystem root, and a mid-run write creating one is denied.
- adr-2612081326465073 (proposed): a harness whose repository customizations cannot be switched off launches only where no executable customization root is read, with abcd's hook the only approver, a failing hook required to leave the call unrun, and never with permissions skipped; brief invariant 30 states it.

## What's Out of Scope

- The key route inside `drain --drive`, which waits for the budget intent itd-2611011230226453 as every key route in a drive does.
- A Vertex AI key for agy, and abcd's single-answer steps on Gemini, which are itd-2612081243126597.
- Driving agy through its agent client protocol (`agy acp`), captured as iss-2612081327385416.
- Sign-in with application-default credentials, which needs gcloud.
- A second antigravity profile on one account, until two relocated homes are shown to keep separate sign-ins.
- A tree that uses agy's own customization folders, or sits below a directory holding one, until a probe narrows the search.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| The builder, the reviewers and the judge on Gemini through agy: routed roles, the drive and the sign-in | capability | this intent |
| The key route for routed roles (`GEMINI_API_KEY`) | capability | this intent |
| The key route inside `drain --drive` | capability | itd-2611011230226453 (the budget) |
| A harness whose repository customizations cannot be switched off launches only where no executable customization root is read; its guard is the only approver, every tool it does not know denied by the settings, and a failing hook shown live to leave the call unrun before any shell or file grant; never skip permissions | trust rule | adr-2612081326465073, extending adr-2610222222326104 and dcn-2610161624025493, and brief invariant 30 |
| A per-runner wall, held credentials and limit probe, and profile kinds | plumbing | the brief's runner chapter and `internal/README.md`, spec steps 1, 3 and 7 |
| An adapter on agy's agent client protocol | later capability | iss-2612081327385416 |

Verdict: SPLIT. Graded in the decomposition-calibration note.

## Typed Links

- builds on itd-2609201916056194 (a role runs through the command-line harness the operator chose): the antigravity runner is a third runner behind its interface, routes and receipts.
- related to itd-2612081243126597 (abcd calls Gemini on Vertex AI with a Vertex key): the sibling that brings Gemini to the single-answer steps; neither needs the other.
- related to itd-2611011230226453 (agents abcd starts on an API key stay within the budget): the key route inside a drive waits on it.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

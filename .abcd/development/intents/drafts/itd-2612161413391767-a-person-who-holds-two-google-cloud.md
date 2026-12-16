---
id: itd-2612161413391767
slug: a-person-who-holds-two-google-cloud
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609201916056194, itd-2612081243126597]
related_intents: [itd-2612100707088457, itd-2612081252093459, itd-2612100728152309, itd-2611011230226453, itd-2612131636505927, itd-2612090324124914, itd-2610161621364075]
related_adrs: [adr-2612100728177286, adr-2612100728170293, adr-2612081302311943, adr-2612081326465073, adr-2609221017021499, adr-42]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# Builders and reviewers run on Gemini on Vertex through opencode, under abcd's command check

## Press Release

> A person who holds two Google Cloud accounts with Vertex AI adds each to abcd once, under a name of their choosing, and abcd checks that each one answers. They then point the builder, the reviewers, or both, at Gemini on either account, and abcd build and abcd drain hand those roles to opencode, which reaches Gemini through its own Vertex support. Two lanes can run on the two accounts at the same time, each billed to the account it names. Every shell command the agent wants to run is first put to abcd's own command check, the same check a Claude builder answers to, and a command the check refuses, cannot answer or never sees does not run: if the check is missing or breaks, the agent's commands are refused, not let through. An account's key or credential file reaches opencode for that launch alone, and never appears in a command line, a run record, a log, a commit or a pull request. The run record names the account and the model asked for, so the person can see how much of the work Gemini took and what it landed.

## Why This Matters

> The person wants more building, draining and reviewing capacity than one vendor's limits give, and holds two Vertex accounts to supply it. On 16 December the product thinker ruled that Gemini on Vertex reaches abcd's builders and reviewers first through the opencode runner, on opencode's own Vertex provider, with abcd's command check wired in, opencode's newer settings format, and one account per launch (dcn-2612161407042520). Four facts in the code stand in the way today.
>
> - A runner route to a provider block that is not of the OpenAI kind is refused when the configuration is read, because a runner was assumed unable to honour a Vertex block's key header and address (`internal/core/runner/config.go:376-384`, `TestARunnerRouteToAVertexProviderIsRefused` at `config_test.go:305`). The Vertex block itself already exists for abcd's single-call steps, written by `abcd ahoy connect` (`internal/core/oracle/connect.go:16-21`).
> - An opencode launch is not held by abcd's guard. It runs with `--pure`, which loads no plugin (`internal/core/runner/opencode.go:8-9`, `:94`), and its permissions are the person's own opencode configuration but for the folder grant (`opencode.go:20-27`), while the claude runner hands every shell prompt of a role granted the shell to `abcd guard approve` (`internal/core/runner/claude.go:13-28`, `:117`). The guard only refuses a launch whose environment names opencode's configuration variables (`internal/core/runner/pin.go:245-271`). This is captured as iss-2612161414455476; putting capacity on this runner without closing it would put far more work outside the guard.
> - The sealed configuration abcd writes uses opencode 1.x's key names, read against 1.18.31 (`internal/core/runner/opencode_grant.go:11`, `:85-94`); opencode 2.5.1 renames `permission` to `permissions` and `bash` to `shell`.
> - In run mode a permission question is answered with a rejection, which the sealed configuration turns into the tool call's error rather than the end of the session (`opencode_grant.go:41-47`). That is the property this intent builds the fail-closed check on.
>
> The drive puts every role on the claude runner whatever the person routed (`Config.Walled`, `internal/core/runner/config.go:1190-1198`), so this intent adds capacity first to `abcd build` and to drain lanes started from a session; the unattended drive is open question 1. abcd's own guarded loop for models with no harness (itd-2612100707088457) stays the later route (dcn-2612131637023499, refined in order only).

## Mechanism

We expect abcd's guard to hold every opencode launch because the sealed configuration sets every shell command and file write to ask, which opencode's run mode refuses unless abcd's plugin answers allow on the guard's clean verdict, so the guard's judgement is the only way a command runs; this would be shown wrong if, on the pinned opencode version, any shell command or file write ran in a launch whose plugin was absent, threw, timed out, could not reach abcd, or was handed a refusal by the guard.

## Scope Conditions

- opencode 2.x, on a version whose probe log and stub-lane log are committed for that exact version; every 1.x version is refused, naming the upgrade (dcn-2612161414146385, dcn-2612161414276359).
- macOS and Linux, on the person's own machine, where opencode is installed by the person.
- Gemini models on Vertex AI, reached through opencode's `google-vertex` provider; an account is a provider block of api `vertex` in the person's own configuration file, and its credential is a Vertex API key from a key home or a service-account credential file, each admitted only once the live check shows opencode honours it (dcn-2612161413472319, dcn-2612161413548919). Each account is a route that spends money, so only the person's own layer names, enables or routes to it (invariant 33).
- The roles are the implementer and the reviewers, in `abcd build` and in drain lanes started from a session. The judge stays where it is, and the drive keeps every role on the claude runner until open question 1 is answered.
- The guard is a filter against mistakes, not a security boundary (adr-42). This intent makes every shell command and file write reach it through a seam that fails closed (adr-2612100728177286) and adds no OS fence, which is itd-2610161621364075's.
- adr-2612100728177286 and adr-2612100728170293 are proposed; the criteria bind once the person accepts them. The narrowing of adr-2612081302311943 and brief invariant 29 for the opencode runner is folded into both only when the person confirms it (dcn-2612161413472319).

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-16 and not yet confirmed by the person; each is to be put to them in the planning interview.

- **Given** a role on the opencode route granted the shell, **when** the agent asks to run a command, or a file tool to write a path, that abcd's guard refuses, **then** the call does not run, the agent receives the guard's reason as the call's error, and a command the guard clears runs from the lane's tree.
- **Given** an opencode launch whose guard plugin is absent, throws, outlasts its time limit, cannot reach abcd or gets an answer it cannot read, **when** the agent asks to run any shell command or write any file, **then** the call does not run.
- **Given** an opencode version with no committed passing probe log and stub-lane log for that exact version, or any 1.x version, **when** a role is routed to opencode, **then** the launch is refused before opencode starts, naming the version and the command that runs the probe.
- **Given** any opencode launch, **when** its sealed configuration is read, **then** it uses version 2's key names (`permissions`, `shell`), names abcd's plugin by its absolute path with the digest the run record holds, sets the shell and every file-writing tool to ask, names each credential by its variable and never its value, and the launch passes no flag that approves every request.
- **Given** two Vertex accounts named in the person's own configuration file, the implementer routed to one and a reviewer to the other, **when** both run at once, **then** each opencode launch's environment holds only its own account's project, location and credential, no other Google credential variable is set, and the run record names each role's account and the model asked for.
- **Given** a fake opencode that echoes the account's credential on standard output, standard error, its event stream and its log, **when** a lane runs on that account, **then** the value appears in no argument, run record, kept log, transcript, commit or pull request, and abcd never reads a credential file's contents.
- **Given** an account whose credential does not resolve, or an account or a route to one named only in a repository's configuration, **when** a role is routed to it, **then** the launch is refused before opencode starts, naming the account and the person's own file, and never falls back to the machine's default Google sign-in.
- **Given** a person adding a Vertex account for opencode with `abcd ahoy connect`, **when** the connect finishes, **then** the account's block is in the person's own configuration file and the pinned opencode has answered one short prompt through the `google-vertex` provider on that account, keeping only the verdict, the account's name and opencode's version; and **given** an account whose probe failed or never ran, **when** a role is routed to it, **then** the launch is refused, naming the connect command.
- **Given** the pinned opencode and a stub Vertex server on this machine answering with recorded Gemini responses, **when** a review lane runs with a reviewer on the opencode route, **then** the reviewer's return is verified by the stage's verifier and recorded with its account and model, and a shell command the stub asks for that the guard refuses does not run.
- **Given** the same stub, **when** a build lane runs with the implementer on the opencode route, **then** the lane's commit passes the same gates and preflight as a lane the claude runner built, a hazard the stub asks for is refused, and no credential reaches the lane's tree.
- **Given** each of the person's two Vertex accounts connected and probed, **when** the person runs the live check on each, **then** a short review lane completes on that account with a verified return, and the committed log holds only the verdict, the account's name, opencode's version and the model asked for.

## What's In Scope

1. **The guard plugin and the sealed configuration in version 2.** One plugin abcd carries, loaded by path, with the shell and every file-writing tool set to ask, so an absent or failing plugin leaves the call refused (dcn-2612161414045762, dcn-2612161414146385).
2. **The version gate.** A committed probe script and log per opencode version, compiled into abcd, as the antigravity gate does (adr-2612081326465073 decision 3); a version without both logs gets no shell or write grant (adr-2612100728177286 point 4).
3. **Accounts by name.** A Vertex block in the person's own layer per account, mapped to opencode's `google-vertex` provider with that account's environment for one launch (dcn-2612161413472319, dcn-2612161413548919).
4. **Connect and probe.** `abcd ahoy connect` records the account and probes it through opencode (dcn-2612161414211172).
5. **Proof in three tiers.** Plain tests on a fake opencode, end-to-end review and build lanes on the real pinned opencode against a stub Vertex server, and one live check per account; nothing on this route ships in a release until all three pass (dcn-2612161414276359).
6. **The record.** Each role's account and model asked for in the run record; the model served is recorded as not reported, as opencode's run mode names none (`internal/core/runner/opencode.go:32-38`).

## What's Out of Scope

- ChatGPT sign-in through opencode, and Codex: later intents (itd-2612090324132384 for Codex as a host).
- The unattended drive on Vertex: open question 1, with the routing intent itd-2612100728152309 and the budget intent itd-2611011230226453.
- The drain's judge on Gemini.
- abcd's own guarded loop for models with no harness, and a Vertex key used directly: itd-2612100707088457, the later route.
- Gemini through Antigravity CLI: itd-2612081252093459.
- The OS fence around runner launches: itd-2610161621364075.
- opencode as the person's own host session, with abcd's plugin installed there: itd-2612090324124914.
- Sign-in through gcloud's default account; a launch never falls back to it.
- Windows.

## SOTA

Read from public documentation on 2026-12-16; the sources are the opencode and AI SDK pages named here.

- **opencode 2.5.1 (9 December 2026) — usable.** Its `google-vertex` provider takes application-default credentials or `GOOGLE_APPLICATION_CREDENTIALS`, with project and location variables ([providers](https://opencode.ai/docs/providers/)). Version 2 renames `permission` to `permissions` and `bash` to `shell` ([permissions](https://opencode.ai/docs/permissions/)). A server plugin's permission evaluate hook can set a denial ([plugins](https://opencode.ai/docs/build/plugins/server)); whether a throw from a tool's before hook blocks the tool is not documented, so the probe reads it. Two accounts side by side are not documented; environment variables apply to a whole process, so the launch is the unit.
- **AI SDK Vertex provider — mature.** The library opencode's provider is built on accepts an API key and per-instance credentials ([google-vertex](https://ai-sdk.dev/providers/ai-sdk-providers/google-vertex)); opencode's own documentation does not mention the key, so the key form waits on the live check.
- **Antigravity CLI — in progress in abcd.** Gemini on a Google sign-in or a Gemini API key, no Vertex key route (itd-2612081252093459).
- **abcd's own guarded loop — draft.** A loop over the shipped Vertex adapter for models with no harness (itd-2612100707088457).

**Path:** 1. Build on opencode, a harness the person installs and abcd's runner since itd-2609201916056194, using its own Vertex provider; no Go dependency is added and the plugin is a file abcd carries. The adoption gate is met by the product thinker's ruling (dcn-2612161407042520). abcd's own loop stays the native alternative, behind the same runner interface.

## Decisions

- dcn-2612161407042520: the product thinker ruled that Gemini on Vertex reaches the builders and reviewers first through the opencode runner, on opencode's own Vertex provider, with abcd's command check wired in and failing closed, opencode's version 2 settings, and one account per launch; abcd's own loop stays the later route.
- dcn-2612131637023499: Vertex reaches the builder and reviewers by more than one route; the 16 December ruling refines its order only.
- dcn-2612161413472319: an account is a vertex block in the person's own file, chosen by name; the opencode runner alone may route to one, which narrows adr-2612081302311943 and invariant 29, flagged for the person.
- dcn-2612161413548919: an account's credential is a key from a key home or a credential file by path, passed in the launch's environment, never a value in any file abcd writes, with no fallback to a default sign-in; corrected by dcn-2612161414276359 on which fallback is measured.
- dcn-2612161414045762: the guard seam is a plugin abcd carries, with the shell and file writes set to ask, so an absent or broken plugin refuses; the hook and loading under `--pure` are read by a committed probe per version.
- dcn-2612161414146385: the sealed configuration moves to version 2's key names for every opencode route, and 1.x is refused naming the upgrade.
- dcn-2612161414211172: `abcd ahoy connect` records the account and probes it through the pinned opencode.
- dcn-2612161414276359: proof in three tiers, fake, stub-provider lanes on the real opencode, and one live check per account, all before a release.
- dcn-2610161624025493: the claude runner's approver, the judgement the plugin reuses; it left opencode unchanged, which iss-2612161414455476 records and this intent closes.
- dcn-2612160133564383 and dcn-2612160516251989: the folder grant and the fenced launch's configuration, both carried into version 2.
- adr-2612100728177286 (proposed): every runner abcd starts meets a fail-closed guard, or gets no write access to a lane. It holds the trust rule this intent meets; no new ADR is written.

## Open Questions

1. **Whether the unattended drive may run lanes on Vertex before the budget for spending routes lands.** Today the drive puts every role on the claude runner, and a route that spends the person's money waits inside the drive for the budget intent (itd-2611011230226453). Letting the drive use Vertex sooner adds the most capacity, at the cost of Google charges with no cap abcd enforces; waiting keeps the cap rule and leaves the drive on Claude.
2. **How a Gemini reviewer counts under the rule that reviews run on the two strongest classes** (itd-2612131636505927): whether a reviewer the person routed to Gemini by name stands outside the class rule, or must map to one of those classes in the person's class map.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| Builders and reviewers on Gemini on Vertex through opencode, accounts by name, connect and probe | capability | this intent |
| Every runner's tool calls meet abcd's guard through a seam that fails closed, shown live per version | trust rule | adr-2612100728177286 (proposed), refined by nothing new; invariant owed on acceptance |
| A runner route to a vertex block, for opencode alone | trust rule narrowing | adr-2612081302311943 and brief invariant 29, flagged for the person |
| Only the person's layer enables a spending route | trust rule | adr-2612100728170293 and brief invariant 33, unchanged |
| The plugin file, version 2 keys, per-launch environment, probe and stub logs | plumbing | the brief's adapters and configuration chapters when it lands |
| The unguarded opencode launch today | finding | iss-2612161414455476 |

Verdict: SPLIT. The capability is filed here; the trust rules already have homes.

## Typed Links

- builds on itd-2609201916056194 (a role runs through the command-line harness the operator chose): the opencode runner this route extends.
- builds on itd-2612081243126597 (Gemini on Vertex AI with a Vertex key): the vertex block and the connect step accounts reuse.
- related to itd-2612100707088457 (a model with no harness builds and reviews through abcd's own loop): the later route.
- related to itd-2612081252093459 (Gemini through Antigravity CLI): the sibling runner route to Gemini.
- related to itd-2612100728152309 (each role to any route and class, per context): owns moving the drive off the claude runner.
- related to itd-2611011230226453 (agents on a person's key stay within a budget): a spending route inside the drive waits on it.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

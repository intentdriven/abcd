---
id: itd-2612161413391767
slug: a-person-who-holds-two-google-cloud
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609201916056194, itd-2612081243126597]
related_intents: [itd-2612100707088457, itd-2612081252093459, itd-2612100728152309, itd-2611011230226453, itd-2612131636505927, itd-2612090324124914, itd-2610161621364075, itd-2612161234177016]
related_adrs: [adr-2612100728177286, adr-2612100728170293, adr-2612081302311943, adr-2612081326465073, adr-2609221017021499, adr-2611011231015519, adr-2610222222326104, adr-42]
severity: minor
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612161414455476]
---

# Builders and reviewers run on Gemini on Vertex through opencode, under abcd's command check

## Press Release

> A person who holds two Google Cloud accounts with Vertex AI adds each to abcd once, under a name of their choosing, and abcd checks that each one answers through opencode. They then point the builder, the reviewers, or both, at Gemini on either account, and `abcd build`, and drain lanes started from a session, hand those roles to opencode, which reaches Gemini through its own Vertex support; the roles mix either way, a Gemini builder with Claude reviewers or a Gemini reviewer with a Claude builder. The unattended drive keeps its roles on Claude for now. Two lanes can run on the two accounts at the same time, each billed to the account it names. A Gemini reviewer reads the lane and writes only its verdict. A Gemini builder's every shell command is first put to abcd's own command check, the same check a Claude builder answers to, and a command the check refuses, cannot answer or never sees does not run. An account's key reaches opencode for that launch alone, and never appears in a command line, a run record, a log, a commit or a pull request. The run record names, for each role, the account and the model asked for. A person who already runs other roles on opencode moves to opencode 2: from the step that puts the command check on every opencode route, abcd refuses opencode 1, and their opencode builders' shell commands meet the same check.

## Why This Matters

> The person wants more building, draining and reviewing capacity than one vendor's limits give, and holds two Vertex accounts to supply it. On 16 December the product thinker ruled that Gemini on Vertex reaches abcd's builders and reviewers first through the opencode runner, on opencode's own Vertex provider, with abcd's command check wired in, opencode's newer settings format, and one account per launch (dcn-2612161407042520). Five facts stand in the way today.
>
> - A runner route to a provider block that is not of the OpenAI kind is refused when the configuration is read (`internal/core/runner/config.go:376-384`, `TestARunnerRouteToAVertexProviderIsRefused` at `config_test.go:305`). The Vertex block itself already exists for abcd's single-call steps, written by `abcd ahoy connect` (`internal/core/oracle/connect.go:16-21`).
> - An opencode launch is not held by abcd's guard. It runs with `--pure`, which loads no plugin (`internal/core/runner/opencode.go:8-9`, `:94`), and its permissions are the person's own opencode configuration but for the folder grant (`opencode.go:20-27`), while the claude runner hands every shell prompt of a role granted the shell to `abcd guard approve` (`internal/core/runner/claude.go:13-28`, `:117`). A launch is refused only when its environment names one of opencode's configuration variables (the list is `internal/core/runner/pin.go:245-271`; the guard registry mirrors it). This is captured as iss-2612161414455476.
> - The opencode runner reads none of a role's tool grants: the claude runner builds its flags from the request's tools and denials (`claude.go:152-186`), and `opencode.go` reads neither, so a reviewer on opencode has whatever the person's opencode configuration allows.
> - The sealed configuration abcd writes is opencode 1.x's, read against 1.18.31 (`internal/core/runner/opencode_grant.go:11`, `:85-94`). opencode 2.x differs in the places this route rests on: a plain run joins a shared background server when one is running, permissions are a rules array over a base policy that allows everything, providers have a schema of their own, plugins act through hooks, and `--pure` is gone (read in the 2.5.1 source by the probe of 16 December and run live the same day, step 0).
> - The run-mode property the 1.x seal relies on, an ask answered with a rejection the session survives (`opencode_grant.go:41-47`), was read on 1.18.31. The probe read the same in the 2.5.1 source, and the live run of 16 December confirmed it.
>
> The drive puts every role on the claude runner whatever the person routed (`Config.Walled`, `internal/core/runner/config.go:1190-1198`), so this intent adds capacity first to `abcd build` and to drain lanes started from a session; the unattended drive may review on Gemini from step 1, with the shell denied, and builds on Gemini only once opencode has a wall (open question 1, resolved; reversal flag 5).

## Mechanism

We expect abcd to hold every opencode launch on this route because the sealed rules deny every action the role's contract does not grant, a configured deny being final before any hook, and set the shell of a role granted it to ask, which run mode rejects unless abcd's plugin allows the exact line the guard cleared, so the guard's judgement is the only way a command runs and the path rules the only way a file is written; this would be shown wrong if, on the pinned opencode version, a denied action ran, or a shell command ran in a launch whose plugin was absent, failed to load, threw, timed out, could not reach abcd or was handed a refusal, or ran as text other than the text judged.

## Scope Conditions

- opencode 2.x, on a version whose probe log and stub-lane log are committed for that exact version; every other version is refused (dcn-2612161459475362). Each opencode release stops the route until abcd carries logs for it.
- Every launch runs on a private opencode server of its own, with a configuration home and a data home made fresh for it and cleared after it (dcn-2612161459329539, dcn-2612161459401962). Managed or device-management settings still outrank every file abcd writes; that residual is named in the record.
- macOS and Linux, on the person's own machine, where opencode is installed by the person. The probe and stub tiers run a scratch install with homes of its own, never by upgrading the person's opencode.
- Gemini models on Vertex AI, through one opencode provider per account (dcn-2612161500042483). An account is a provider block of api `vertex` in the person's own configuration file, with a Vertex key from a key home, at least privilege (a key restricted to the Vertex API, or bound to a service account holding only Vertex AI User). Each account is a route that spends money, so only the person's own layer names, enables or routes to it (invariant 33).
- The roles are the implementer and the reviewers, in `abcd build` and in drain lanes started from a session, mixed with Claude roles either way. The judge stays where it is, and the drive keeps every role on the claude runner except a Gemini reviewer, which it may start from step 1 with the shell denied (open question 1, resolved; reversal flag 5).
- The guard is a filter against mistakes, not a security boundary (adr-42). This intent puts every shell command on the route to the guard through a seam that fails closed, bounds file writes by path rules and denies every other action (adr-2612100728177286), and adds no OS fence, which is itd-2610161621364075's.
- adr-2612100728177286, adr-2612100728170293 and adr-2612081326465073 (whose decision 3 the version gate copies) are proposed; the criteria bind once the person accepts them. Every narrowing of an accepted rule this draft makes is a reversal flag under Open Questions, held for the person; none is folded into its record before they confirm it.
- Moving every opencode route to 2.x (step 3) is a breaking change for a person on opencode 1.x; the impact is stamped at planning.

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-16, revised the same day after two reviews and a source probe, and not yet confirmed by the person; each is to be put to them in the planning interview.

- **Given** any launch on the route, **when** it runs, **then** opencode runs on a private server that belongs to the launch's process group or to abcd, no shared background service is joined, started or configured, and when the launch ends no process or shell group of it survives, or the launch is recorded as failed.
- **Given** the person's own opencode configuration, a global plugin, a saved approval and a repository's `opencode.json`, each allowing the shell, **when** a launch on the route starts, **then** none of them is read, the shell stays as the sealed rules set it, and the launch's homes, made outside every working tree, are gone when it ends.
- **Given** any launch on the route, **when** its sealed configuration is read, **then** it is in version 2's shapes (a rules array that opens with a deny of every action on every resource, a `providers` entry for the launch's account alone with its models declared and that provider the only one enabled, a `plugins` array holding abcd's plugin or nothing), allows only what the role's contract grants, names each credential by its variable and never its value, and the launch passes no flag that approves every request.
- **Given** a reviewer on the route, **when** it asks to run a shell command or to write any path but its receipt, **then** the call does not run, and the review completes with its receipt written.
- **Given** a role on the route, **when** the agent asks for a tool outside its contract, a web fetch, a sub-agent, a skill or a tool of an MCP server the person configured, **then** the call does not run.
- **Given** a role on the route granted the shell, **when** the agent asks to run a command abcd's guard refuses, **then** it does not run and the agent receives the guard's reason as the call's error; and a command the guard clears runs as the exact text judged, from the lane's tree, under bash with no start-up files and an environment holding no credential variable.
- **Given** a launch whose plugin is absent, fails to load, throws, outlasts its time limit, cannot reach abcd or gets an answer it cannot read, **when** the agent asks to run any shell command, **then** the command does not run.
- **Given** a builder on the route, **when** it writes a path outside the lane's tree or a protected name, **then** the write does not run; a write inside the tree runs without the guard.
- **Given** the implementer routed to a Vertex account through opencode and the reviewers routed to claude, **when** `abcd build` runs, **then** the builder's every shell command passes abcd's guard through the plugin, the reviews run on claude, and the run record names each role's route and the model served (on the opencode route, as opencode reports it, or recorded as not reported under reversal flag 1).
- **Given** an opencode version with no committed passing probe log and stub-lane log for that exact version, **when** a role is routed to the Vertex route, **then** the launch is refused before opencode starts, naming the version and the command that runs the probe. **Given** a 2.x opencode before step 3 lands, **when** a role is routed to another opencode route, **then** it is refused naming the step that moves it; once step 3 lands, every 1.x is refused on every route, and every existing route (unpinned, provider pin, local pin, folder grant) has passed its live re-read on the pinned 2.x in that change.
- **Given** two Vertex accounts in the person's own configuration file and two lanes each routed to one, **when** both run at once, **then** each launch's environment holds only its own account's key, no other Google credential or project variable, and a gcloud configuration folder that is empty, and the run record names each role's account and the model asked for.
- **Given** a gcloud default sign-in on the machine and an account whose key is wrong or does not resolve, **when** a role is routed to it, **then** the launch fails or is refused before opencode starts, naming the account and the person's own file, and never answers through the default sign-in.
- **Given** an account, or a route to one, named only in a repository's configuration, **when** a role is routed to it, **then** it is skipped or refused with a diagnostic naming the key and the person's file, never honoured.
- **Given** a fake opencode that echoes the account's key on standard output, standard error, its event stream and its own log, **when** a lane runs on that account, **then** the key appears in no argument, run record, kept log, transcript, commit or pull request, and opencode's own log and database are gone with the launch's homes.
- **Given** a vertex route asked of the claude runner, the host or any runner but opencode, **when** the configuration is read, **then** it is refused, naming opencode as the runner that takes it; and a vertex block whose address is a gateway, routed to opencode, is refused naming the member.
- **Given** a Vertex account with no weekly limit set, **when** a role is routed to it, **then** it runs under the shipped default of USD 1 a week (dcn-2612181503259527, amending adr-2611011231015519 for Vertex accounts alone), and refuses to start once the week's recorded spend reaches the limit. Before each launch its per-run ceiling is reserved against what is left of the week, and a launch whose ceiling does not fit is refused, saying so; a run that passes its ceiling is stopped; and a run whose cost cannot be read is charged its whole ceiling (adr-2611011231015519's bound per launch, which its amendment keeps for these accounts; dcn-2612181440273922).
- **Given** a person adding a Vertex account with `abcd ahoy connect` and then probing it through opencode, **when** each finishes, **then** the block is written as connect writes it today and nothing is written on a failed verification, the probe keeps only its verdict, opencode's version and the account's name in the local tier, and a route to an account whose last probe failed or never ran is refused, naming the command.
- **Given** the pinned opencode and a stub Vertex server on this machine answering with recorded Gemini responses, **when** a review lane runs with a reviewer on the route, **then** the reviewer's return is verified by the stage's verifier and recorded with its account and model, the launch reaches no address but the stub's, and cost is recorded as not reported, never as zero, when opencode prices none, the week being charged the run's whole ceiling.
- **Given** the same stub, **when** a build lane runs with the implementer on the route, **then** the lane's commit passes the same gates and preflight as a lane the claude runner built, a hazard the stub asks for is refused, and no credential reaches the lane's tree.
- **Given** each of two Vertex accounts connected and probed, **when** the maintainer runs the live check on each for abcd's release, **then** a short review lane completes with a verified return, and the committed log holds only the verdict, opencode's version and the model asked for, no account name; a person using a managed repository runs the check locally and commits nothing.

## What's In Scope

The steps, smallest usable first (dcn-2612161500272737, dcn-2612161502029129):

0. **Step 0, the live probe run.** The opencode 2.x probe kit run on a scratch install of 2.5.1 with homes of its own: the private server and its teardown, ask and deny in run mode, the seal, the three hooks, and the credential forms on one account, including which kind of key each account holds. Committed as the first probe log, and this draft amended from what it shows. No abcd code, so it does not wait for a release cut.
   - landed: the person ran the kit (`probe.py all`) on 2026-12-16 against the 2.5.1 scratch install; all five logs written, no probe process left. P1 to P4 settled: `--standalone` isolates each launch and a launch-group kill left no survivor through the server's stdin lease (dcn-2612161657500911); ask is rejected and the session goes on, and deny hides the tool; only `OPENCODE_CONFIG_DIR` with project config off sealed against a planted home config and plugin; `execute.before` saw the whole line and refused it, and a throwing, hanging or missing plugin ran nothing (dcn-2612161658045354). P5 was inconclusive: neither Vertex id had a model, and the built-in hosted provider stayed reachable (dcn-2612161658117293). Its re-run, with the key kind each account holds, moves ahead of step 1, and the probe log the version gate reads is committed with that step. The logs and the results write-up stay in the probe folder of the machine store.
1. **Step 1, a reviewer on one account.** It waits on the provider probe's re-run (dcn-2612161658117293). A private server, the sealed homes, deny-first rules with the shell denied and edit allowed on the receipt path alone, no plugin, the key form, and the narrowing in the runner-aware admission (dcn-2612161459523031, dcn-2612161500042483, dcn-2612161500110238). Gemini reviews add review capacity at once.
2. **Step 2, a builder on one account, straight after the reviewer.** The builder waits only on the guard plugin and the live probe, because its shell commands must be judged, so this step brings the plugin for the Vertex route with it: the shell set to ask and judged in the plugin, file writes bounded by path rules (dcn-2612161459583292). Nothing else comes between steps 1 and 2.
3. **Step 3, the guard on every opencode route.** The plugin on every other opencode route, every route moved to 2.x in one change, each proved again live, and 1.x refused (dcn-2612161459475362). Resolves iss-2612161414455476.
4. **Step 4, connect and probe.** `abcd ahoy connect` as shipped, then a probe through the pinned opencode (dcn-2612161500154568).
5. **Step 5, two accounts at once, proven.** The concurrency and scrub tests, and the second account's live check.

Proof runs in three tiers, a fake opencode, stub-provider lanes on the real pinned opencode, and one live check per account, and nothing on this route ships in a release until all three pass (dcn-2612161414276359, refined by dcn-2612161500154568). The run record names each role's account and model asked for, the model served as opencode reports it or as not reported, and the cost as not reported when opencode prices none.

## What's Out of Scope

- Gemini building in the unattended drive, which waits for opencode's wall (open question 1, resolved).
- The service-account credential file, and a token minted from one: a later decision (dcn-2612161500042483).
- opencode's shared background service: never joined, started or configured.
- ChatGPT sign-in through opencode, and Codex: later intents (itd-2612090324132384 for Codex as a host).
- The drain's judge on Gemini.
- abcd's own guarded loop for models with no harness, and a Vertex key used directly: itd-2612100707088457, the later route (dcn-2612161407042520).
- Gemini through Antigravity CLI: itd-2612081252093459.
- The OS fence around runner launches: itd-2610161621364075.
- opencode as the person's own host session, with abcd's plugin installed there: itd-2612090324124914.
- Sign-in through gcloud's default account; a launch never falls back to it.
- Windows.

## SOTA

Read from public documentation and from the opencode 2.5.1 source on 2026-12-16, and run live the same day (step 0).

- **opencode 2.5.1 (9 December 2026) — usable, with changes.** `opencode run` joins a shared per-user server with its own environment when one is running; `--standalone` gives a private server that inherits the launch's, in a process group of its own held by a lease on its standard input. Permissions are a rules array of action, resource and effect over an allow-everything base, a configured deny is final before any hook and hides the tool from the model, and in run mode an ask is rejected with feedback while the session continues. `--pure` is gone; `OPENCODE_CONFIG` alone does not seal, `OPENCODE_CONFIG_DIR` with project config off does. A server plugin has `tool.execute.before` over the whole command, then `shell create.before`, which can set the command, shell, folder and environment, then an `evaluate` hook over parsed sub-commands, the last before the spawn; a throw in either refuses that call alone, a hook that never answers hangs the run, and a plugin path that does not exist loads nothing without a word. A sealed launch still offers opencode's built-in hosted provider unless the configuration enables only its own. Providers are `providers.<id>` with `package`, `settings` and `models` ([providers](https://opencode.ai/docs/providers/), [permissions](https://opencode.ai/docs/permissions/), [plugins](https://opencode.ai/docs/build/plugins/server)).
- **AI SDK Vertex provider — mature.** The library opencode's provider is built on accepts an API key and per-instance settings ([google-vertex](https://ai-sdk.dev/providers/ai-sdk-providers/google-vertex)); a project with no explicit credential falls back to gcloud's default sign-in.
- **Antigravity CLI — in progress in abcd.** Gemini on a Google sign-in or a Gemini API key, no Vertex key route (itd-2612081252093459).
- **abcd's own guarded loop — draft** (itd-2612100707088457).

**Path:** 1. Build on opencode, a harness the person installs and abcd's runner since itd-2609201916056194, using its own Vertex provider; no Go dependency is added and the plugin is a folder abcd carries. The direction is the product thinker's ruling as an agent recorded it on auto (dcn-2612161407042520); installing opencode 2.x on the person's machine stays the person's act (dcn-2612081252049465).

## Decisions

- dcn-2612161407042520: the product thinker ruled that Gemini on Vertex reaches the builders and reviewers first through the opencode runner, with abcd's command check wired in and failing closed, opencode's version 2 settings, and one account per launch.
- dcn-2612131637023499: Vertex reaches the builder and reviewers by two routes; the 16 December ruling adds the opencode route ahead of both.
- dcn-2612161413472319: an account is a vertex block in the person's own file, chosen by name, and the opencode runner alone may route to one; refined by dcn-2612161459329539 (its grounds), dcn-2612161500042483 (the mapping) and dcn-2612161500110238 (the narrowing in full).
- dcn-2612161413548919: the credential forms and no default sign-in; refined by dcn-2612161414276359 and dcn-2612161500042483 (the key form alone at first).
- dcn-2612161414045762: the guard seam; refined by dcn-2612161459523031 (deny first, writes by path), dcn-2612161459583292 (the hooks) and dcn-2612161459475362 (one outcome for an unproven version).
- dcn-2612161414146385: version 2 for every route, 1.x refused; refined by dcn-2612161459401962 (the seal), dcn-2612161459523031 (the rules array) and dcn-2612161459475362 (the sequence).
- dcn-2612161414211172 and dcn-2612161414276359: connect, probe and three proof tiers; refined by dcn-2612161500154568.
- dcn-2612161459329539: every launch on a private server, torn down whole.
- dcn-2612161459401962: the seal is a configuration home and data home per launch, and why the runner may move the homes the guard refuses to an agent.
- dcn-2612161459475362: one outcome for an unproven version, and the sequence of the move to 2.x.
- dcn-2612161459523031: deny-first rules from the role's contract; the reviewer's receipt; builder writes by path rule.
- dcn-2612161459583292: the guard plugin's three hooks.
- dcn-2612161500042483: one provider per account, the key form alone at first, no default sign-in.
- dcn-2612161500110238: the narrowing of adr-2612081302311943 and invariant 29 in full, and the record that will carry it.
- dcn-2612161500154568: connect as shipped, a separate opencode probe, no account name in committed logs.
- dcn-2612161500198123: the budget rule held in the criteria, its exemption a reversal flag.
- dcn-2612161500272737 and dcn-2612161502029129: the order of the steps, the builder straight after the reviewer.
- dcn-2612161657500911: after the live run, `--standalone`, with teardown proving the server's and each shell's own group gone; refines dcn-2612161459329539.
- dcn-2612161658045354: after the live run, the hook order and what a throwing, hanging or missing plugin does; refines dcn-2612161459583292.
- dcn-2612161658117293: after the live run, models declared and only the account's provider enabled, and the provider probe re-run before step 1; refines dcn-2612161500042483.
- dcn-2610161624025493: the claude runner's approver, the judgement the plugin reuses; it left opencode unchanged, which iss-2612161414455476 records.

## Open Questions

1. resolved 18 Dec (dcn-2612181440269224): the drive may review on Gemini from step 1, with the shell denied; Gemini building in the drive waits for the wall. **Whether the unattended drive may use Vertex before the spending budget lands.** Today the drive runs every role on Claude. Two rules keep it there: the drive starts only agents behind a proven wall, which opencode does not have yet (adr-2610222222326104, itd-2612100728152309), and a drive on a paid key waits for a spending budget, whose intent (itd-2611011230226453) leaves opencode out today. One answer: the drive stays on Claude until opencode has a wall and the budget covers opencode; the money rule stays whole, and the drive gains no capacity from this intent. The other: once opencode has a wall, the drive may use Vertex before the budget lands; the drive gains the most capacity, Google bills with no limit abcd enforces, and parts of two accepted rules would need reversal flags of their own. This intent changes nothing in the drive either way. It is asked first, because if the capacity is wanted in the drive, the answer decides whether this intent meets the need.
2. resolved 18 Dec (dcn-2612181440277656): a Gemini review counts once the person places Gemini in one of their review classes. **How a Gemini reviewer counts under the rule that reviews run on the two strongest model classes.** A review round needs reviews from the two strongest model classes (itd-2612131636505927). Gemini sits in no class unless the person puts it in one, and on a paid route a model in no class is refused (invariant 33). One answer: the person puts Gemini in one of their classes, and a Gemini review counts as any review of that class does. Another: a Gemini review is an extra review that never counts toward the two, so the round still needs both Claude reviews. A third: a Gemini review stands in for one of the two classes only when the person says so for a run. It is asked before step 1 is built, since step 1 adds a reviewer; the answer is recorded in the review intent, whose question 4 is its home.
3. resolved 18 Dec (dcn-2612181440273922, dcn-2612181503259527): step 1 carries abcd's own weekly limit per account, set in the person's machine config, with a shipped default of USD 1. **Whether a Vertex route may run with no spending limit set.** An accepted rule says abcd starts nothing billed per token unless the person has set a budget, and refuses otherwise (adr-2611011231015519). No such budget exists yet for any runner. One answer: the rule holds, and a Gemini route waits until the budget covers opencode; nothing spends without a limit, and step 1 waits too. The other: a Gemini route in `abcd build` and in drain lanes started from a session may run with no abcd budget until then, with a budget alert set in each Google account as the only limit; capacity comes sooner, and spending has no limit abcd enforces. The second answer is reversal flag 4.
4. resolved 18 Dec (dcn-2612181440269224): the reviewer step comes first and the builder's guard plugin is built in parallel. **Whether the builder step should come before the reviewer step.** Building is where most of the capacity goes, and the person wants roles mixed both ways. Today the reviewer comes first and the builder straight after it. Putting the builder first does not make it arrive sooner by much: a builder cannot run until the guard plugin is built and proven, because its shell commands must be judged, so it lands later than a reviewer whatever the order. A reviewer needs no plugin and can add review capacity first; putting the builder first holds that back until the plugin is done.

Reversal flags. Flags 1, 2 and 3 were confirmed by the person on 18 Dec (dcn-2612181440269224); flag 4 was declined (dcn-2612181440273922), with abcd's own weekly limit in its place; flag 5 follows from the person's ruling on open question 1 (dcn-2612181440269224). The provider probe's re-run settled what step 1 waited on (dcn-2612181442032772), and the second account is set aside with several accounts supported (dcn-2612181513139894).

1. **Gemini on a paid Vertex account may be reached through opencode.** Invariant 29 and adr-2612081302311943 (accepted) refuse to hand a Vertex block to a runner, and with that refusal they keep four promises about a Vertex key: abcd sends it to one fixed address and never follows a redirect; abcd sends it in one header only; the run record names the model that actually answered; and one shared scrub cleans the provider's replies. On this route opencode, not abcd, makes the call, so the first two pass to opencode, the third holds only if opencode reports the model, and the fourth becomes abcd cleaning the key out of everything it writes. What stays: Claude, the host and every other runner still refuse a Vertex block, and a block with an address that is not Google's is refused. If confirmed, the change that lands step 1 adds a dated amendment to the ADR and edits the invariant (dcn-2612161500110238). The agent roles draft's ruling dcn-2612162156532991, which the person reviewed on 16 Dec 2026, lifts the same refusal for every runner, each pairing still proven to keep the key safe; this flag is that ruling applied to opencode, held until the opencode pairing is proven.
2. **A runner may now use Vertex, which the first Vertex intent ruled out.** itd-2612081243126597 shipped with the condition that runner agents do not use Vertex and a runner route to it is refused (cond-2612081304322537), on the decision dcn-2612081252049465, which already foresaw an opencode route. This route lifts that refusal for opencode alone. If confirmed, the condition is recorded as narrowed, occasioned by this intent, when it plans.
3. **On this route abcd, not the person's own opencode settings, decides what opencode may do.** Ruling OC1 (dcn-2610020000000017) sealed opencode with `--pure` and three switches and otherwise left its permissions to the person's own opencode settings. Later decisions let the person's own rules decide over abcd's folder grant (dcn-2612160133564383), copied the person's permission block into a fenced launch (dcn-2612160516251989), and passed the person's home folders to opencode unchanged, so a role reads what their own opencode reads (dcn-2612100943315087); the command reference says the runner works under its own permission configuration (the `abcd implement step` entry of `docs/reference/cli/commands.md`). On the Vertex route abcd gives each launch fresh settings and data folders and writes the permissions itself, so the person's own opencode settings, plugins, sign-ins and saved approvals are not read there; from step 3, every opencode route's shell commands go to abcd's check. The command reference line changes with those steps.
4. **A Gemini route may spend without a budget, for a while.** adr-2611011231015519 (accepted) refuses any route billed per token that has no budget set. This flag would let a Gemini route in `abcd build` and in drain lanes started from a session run without one until the budget intent covers opencode, with Google's own budget alerts as the only limit (dcn-2612161500198123). It is open question 3's second answer. Declined on 18 Dec (dcn-2612181440273922): step 1 carries abcd's own weekly limit per Vertex account instead, and adr-2611011231015519 is amended for those accounts alone (dcn-2612181503259527).
5. **The unattended drive may start a Gemini reviewer with no wall.** adr-2610222222326104 (accepted) says every agent the drive starts is walled and keeps abcd's own guard hook (condition 2), and its amendment of 2026-11-04 says a drive on an API key refuses until itd-2611011230226453 covers what it may spend. The person ruled on 18 Dec that the drive may review on Gemini from step 1, the reviewer running with the shell denied and edits allowed only on its receipt path (dcn-2612181440269224); the step-1 weekly limit is not itd-2611011230226453. The change that lands the drive's Gemini reviewer amends both clauses of that ADR in the same change.

## Review Dispositions

Two reviews of 16 December, a design and feasibility review (FIX FIRST) and a record-discipline review (BLOCK), and the 2.5.1 source probe.

Design review:

- F1 shared server: applied, dcn-2612161459329539 and the private-server criterion.
- F2 version 2 schema: applied, dcn-2612161459401962 and dcn-2612161459523031; the criterion names the shapes, not two key names.
- F3 ask in run mode: applied; the probe read rejection with the session continuing, the rules lean on configured deny, and the live run of 16 December confirmed it.
- F4 binding the judged command: applied, dcn-2612161459583292 and the exact-text criterion.
- F5 plugin loading: applied; the launch's own configuration home holds abcd's plugin alone.
- F6 credentials: applied, dcn-2612161500042483; criteria for the fallback with a gcloud sign-in present, the shell's environment, the scrub and opencode's own log. Which kind of key each account holds is a fact the provider probe's re-run records, not a question (dcn-2612161658117293).
- F7 route name and provider id: applied, one provider per account under the block's name.
- F8 role grants: applied, deny-first rules from the role's contract and the criterion for other tools.
- F9 the reviewer's receipt: applied, edit allowed on the receipt path alone; builder writes by path rule.
- F10 the drive: applied, open question 1 asked first.
- F11 admission: applied, the runner-aware criterion. Its suggestion that a block opt in to runner use is rejected: routing a role to the block in the person's own file is already the opt-in under invariant 33.
- F12 upgrade sequencing: applied, dcn-2612161459475362 and the scratch install.
- F13 notes: applied, dcn-2612161500154568 (exact-version cost, no address but the stub's, cost not reported).

Record review:

- F1 the person's rules after the grant: applied; per-launch homes mean neither the person's nor an organisation's rules are read, the configuration abcd writes whole names the agent, and managed settings are a named residual.
- F2 OC1: applied, reversal flag 3.
- F3 invariant 29 in full: applied, reversal flag 1, dcn-2612161500110238 (high risk) and the criteria that keep the rest.
- F4 the shipped scope condition: applied, reversal flag 2; the condition's disposition is recorded when the intent plans.
- F5 the budget ADR: applied, open question 3, reversal flag 4, dcn-2612161500198123 and the budget criterion.
- F6 open question 1: applied, restated so each answer stands on the record.
- F7 three outcomes for an unproven version: applied, one outcome (dcn-2612161459475362); the issue's remedy now points here.
- F8 the credential file: applied, the file form leaves the first steps.
- F9 the press release: applied; drain qualified, the two-lane line matches a criterion, the view claim dropped, and the change for a person already on opencode stated.
- F10 the issue link: applied, `capture promote --intent` wrote both halves.
- F11 two homes for the guard step: applied as a typed link taking the opencode runner's part of itd-2612100728152309; the handover line in the umbrella is rejected here, since this revision edits no sibling, and the typed link carries it until the umbrella is next revised.
- Notes N1 to N12: typed links rewritten (N1); question 2 points at its home (N2); the order wording corrected (N3); stale siblings linked from here only (N4, N5); the seal re-read (N6); the 1.x property marked (N7); connect and committed logs (N8, N10); skipped or refused (N9); the lane-content opt-in of the loop draft (N11) is met here by the person routing a role to the account in their own file; repetitions and the adoption gate cut (N12).

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| Builders and reviewers on Gemini on Vertex through opencode, accounts by name, connect and probe | capability | this intent |
| The opencode runner's tool calls meet abcd's guard through a seam that fails closed, shown live per version | trust rule | adr-2612100728177286 (proposed); this intent takes the opencode runner's part of itd-2612100728152309's guard step |
| A runner route to a vertex block for opencode alone, and the four promises it suspends | trust rule narrowing | reversal flag 1; on confirmation a dated amendment to adr-2612081302311943 and an edit of invariant 29 in step 1's change |
| The shipped refusal of a runner route to Vertex | scope condition narrowing | reversal flag 2; cond-2612081304322537 recorded as narrowed when this intent plans |
| abcd writes the permissions on this route, not the person's opencode | ruling narrowing | reversal flag 3; OC1 and the decisions it names, the command reference line with steps 1 and 3 |
| A Vertex account with no weekly limit | trust rule amendment, ruled 18 Dec | flag 4 declined; adr-2611011231015519 amended for Vertex accounts alone (dcn-2612181503259527) |
| A Gemini reviewer in the drive with no wall | trust rule narrowing, ruled 18 Dec | reversal flag 5; adr-2610222222326104 amended in the change that lands it |
| Only the person's layer enables a spending route | trust rule | adr-2612100728170293 and invariant 33, unchanged |
| Private server, sealed homes, plugin folder, version 2 rules, probe and stub logs | plumbing | the brief's adapters and configuration chapters, as each step lands |
| The unguarded opencode launch today | finding | iss-2612161414455476 |

Verdict: SPLIT. The capability is filed here; each narrowing is held for the person and has a named home once confirmed.

## Typed Links

- builds on itd-2609201916056194 (a role runs through the command-line harness the operator chose): the opencode runner this route extends.
- builds on itd-2612081243126597 (Gemini on Vertex AI with a Vertex key): the vertex block and the connect step accounts reuse; reverses its scope condition cond-2612081304322537 and dcn-2612081252049465 in their refusal half, for opencode alone (reversal flag 2).
- refines adr-2612081302311943 and brief invariant 29: narrows the runner-route clause and decisions 2 to 4 for the opencode runner (reversal flag 1).
- refines dcn-2610020000000017 (ruling OC1), dcn-2612160133564383, dcn-2612160516251989 and dcn-2612100943315087: narrows each for this route (reversal flag 3).
- refines adr-2611011231015519 only if the person confirms reversal flag 4; otherwise it holds unchanged.
- refines itd-2612100728152309 (each role to any route and class, per context): takes the opencode runner's part of its guard step, the In Scope paragraph on every runner meeting adr-2612100728177286; the umbrella keeps that step for every other runner and keeps the drive.
- refines dcn-2612131637023499: adds the opencode route ahead of the two routes it named (dcn-2612161407042520).
- refines itd-2612081252093459's stamped scope condition on how a Vertex key reaches the builder and reviewers: this route now comes first; that record is not edited here.
- refines itd-2612131636505927's open question 4: its answer settles this draft's open question 2.
- No typed relation, listed for what bears on it: itd-2612100707088457 (abcd's own loop, the later route); itd-2611011230226453 (the budget intent open questions 1 and 3 depend on); itd-2612090324124914 (opencode as a host: its plugin is a different file, installed in the person's configuration, which this route's sealed homes never read); itd-2610161621364075 (the OS fence, whose fenced opencode launch moves to 2.x with step 3); itd-2612161234177016 (the security floor, which bears on open question 2); adr-2612100728177286, adr-2612100728170293, adr-2612081326465073, adr-2609221017021499, adr-2610222222326104 and adr-42, held unchanged.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

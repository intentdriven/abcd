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
impact: breaking
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612161414455476]
---

# Builders and reviewers run on Gemini on Vertex through opencode, under abcd's command check

## Press Release

> A person who holds two Google Cloud accounts with Vertex AI adds each to abcd once, under a name of their choosing, and abcd checks that each one answers through opencode. They then point the builder, the reviewers, or both, at Gemini on either account, and `abcd build`, and drain lanes started from a session, hand those roles to opencode, which reaches Gemini through its own Vertex support; the roles mix either way, a Gemini builder with Claude reviewers or a Gemini reviewer with a Claude builder. The unattended drive keeps every role on Claude except a Gemini reviewer, which it may start from step 1 with the shell denied, and it waits or hands the lane back, never falling back to Claude, when that account's budget, its rate table or its probe refuses it. Lanes can run on several accounts at once, each billed to the account it names and held to that account's own spending limit for every call abcd makes on it: an account nobody configured is held to USD 1 a week, every launch is reserved a bound before it starts and is stopped against it, and a launch that abcd cannot price is refused. A stop cannot take back a request already sent, so the record names how far a bill can pass the bound. Running two accounts live waits until a second account is connected. A Gemini reviewer reads the lane and writes only its verdict. A Gemini builder's every shell command is first put to abcd's own command check, the same check a Claude builder answers to, and a command the check refuses, cannot answer or never sees does not run. An account's key reaches opencode for that launch alone, and never appears in a command line, a run record, a log, a commit or a pull request. The run record names, for each role, the account and the model asked for. A person who already runs other roles on opencode moves to opencode 2: from the step that puts the command check on every opencode route, abcd refuses opencode 1, and their opencode builders' shell commands meet the same check.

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
- adr-2612100728177286, adr-2612100728170293 and adr-2612081326465073 (whose decision 3 the version gate copies) are proposed; the criteria bind once the person accepts them. Each narrowing of an accepted rule this draft makes is a reversal flag under Open Questions: flags 1, 2, 3 and 5 are resolved and flag 4 declined, and each is folded into its record in the change that lands it. The budget rules beyond the text of adr-2611011231015519 were decided by the technical facilitator on auto (dcn-2612230127078287).
- Every launch, and every other call abcd makes, on a Vertex account is bounded by its reservation, priced from a dated shipped table, and refused when its model, price or ledger cannot be named; the person's own limits are read from their machine config and never set, and past a cap the work pauses and never falls back to Claude, the host or another runner (dcn-2612202027342927 to dcn-2612202028137439, dcn-2612230127436092).
- A request is capped at an output of 8192 and a context of 128000 tokens with compaction off, so a session only grows: a brief over 64000 bytes is refused, and a lane whose prompt passes 96000 tokens goes back as too large for this route (dcn-2612230127429793).
- A launch needs a bound above twice the worst cost of one request. With no per-run figure set and the default weekly limit, only a model whose worst request is under an eighth of a dollar launches (dcn-2612230127403467).
- The route stops for a model whose rate entry is older than 90 days, with no override, until a release refreshes it, and an alias or preview name has no entry, so the preview models among the person's class equivalents cannot be routed here yet (dcn-2612230127447649).
- A bill can pass a launch's bound by the request already in flight at a stop and by a step seen to overrun, each as large as the model's true window at its highest rate, not the worst request the bound was sized on (dcn-2612230127403467).
- The caps hold per machine and per operating-system account: the same key used by abcd elsewhere, or by anything outside abcd, is not counted (dcn-2612230127436092, dcn-2612230127403467).
- Moving every opencode route to 2.x (step 3) is a breaking change for a person on opencode 1.x, and from step 1 the shipped single-call steps on a Vertex block are held to the limit and the rate table; the intent declares impact breaking.

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-16 and revised after reviews and a source probe, on 18 December from the person's rulings, on 20 December from two plan reviews and the money reviews, and on 23 December from a money review and a design and record review of that revision. The money criteria rest on decisions the technical facilitator took on auto (dcn-2612230127078287 gives the authority, dcn-2612201902128557), which spend no figure of the person's. Below, B is a launch's bound, W the worst cost of one request, and a step's whole prompt is its input, cache-read and cache-write tokens.

- **Given** any launch on the route, **when** it runs, **then** opencode runs on a private server that belongs to the launch's process group or to abcd, no shared background service is joined, started or configured, and when the launch ends no process or shell group of it survives, or the launch is recorded as failed.
- **Given** the person's own opencode configuration, a global plugin, a saved approval and a repository's `opencode.json`, each allowing the shell, **when** a launch on the route starts, **then** none of them is read, the shell stays as the sealed rules set it, and the launch's homes, made outside every working tree, are gone when it ends.
- **Given** any launch on the route, **when** its sealed configuration is read, **then** it is in version 2's shapes (a rules array that opens with a deny of every action on every resource, a `providers` entry for the launch's account alone and that provider the only one enabled, a `plugins` array holding abcd's plugin or nothing), declares exactly one model with an output limit of 8192 and a context limit of 128000, turns off every retry of a model request, allows only what the role's contract grants, names each credential by its variable and never its value, and the launch passes no flag that approves every request.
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
- **Given** a Vertex account with no weekly limit set, **when** a role is routed to it, **then** it is held to the shipped default of USD 1 a week (dcn-2612181503259527, amending adr-2611011231015519 for Vertex accounts alone), and before opencode starts the launch is reserved its bound B: the person's per-run figure for the account when they set one, otherwise a quarter of the week's limit (dcn-2612230127403467).
- **Given** a launch whose B is not above twice W (the output limit of 8192 tokens at the output rate plus the context limit of 128000 tokens at the highest input-side rate of the base tier), **when** it is due to start, **then** it is refused, naming the weekly and per-run settings; and **given** a B larger than a cap itself, **when** it is due, **then** it is refused naming both figures (dcn-2612230132351431).
- **Given** a weekly, day, month or per-run figure that is present but unreadable, not finite, negative or zero, **when** a launch or a call on the account is due, **then** it is refused naming the setting, and the figure is never read as unset (dcn-2612230127436092).
- **Given** an account ledger that cannot be read, written or locked, or that holds a torn line, **when** a launch or a call on the account is due, **then** it is refused and no line is skipped (dcn-2612230127423162, dcn-2612230127436092).
- **Given** two launches starting at the same moment, from two worktrees of one checkout, on one account whose remaining week fits only one reservation, **when** both reserve, **then** the reservations open together never exceed what remains of the week, and the second is told it is held by open reservations, a message distinct from a cap reached (dcn-2612202027342927, dcn-2612202028123714).
- **Given** a day cap or a month cap the person set for an account, **when** a launch reserves its bound, **then** the bound is reserved against every cap set, a launch whose bound does not fit one refuses naming it, and an unset day or month cap imposes nothing (dcn-2612202027524224).
- **Given** a launch reserved shortly before a period turns, **when** another launch reserves in the next period, **then** the first still counts against it: periods are the UTC calendar day, week from Monday and month, a reservation counts against every period from its start to its start plus its time limit, and its settled charge is put in full into each period it was open in; and **given** a ledger record dated more than five minutes ahead of the clock, or a clock earlier than the rate table's read date, **when** a launch is due, **then** it is refused (dcn-2612230127445072).
- **Given** a Vertex account, **when** abcd makes any paid call with its key (an opencode launch, the probe, the live check, connect's verification or a single-call step, the one-shot provider reviewer among them), **then** it reserves in that key's ledger before the call and settles after it, a retry reserves again, and a call that cannot be reserved or priced is not made (dcn-2612230127436092).
- **Given** two blocks holding one key, or a block that was renamed or whose key was replaced, **when** a launch reserves, **then** every ledger entry of its block or its key counts, the lowest cap among blocks sharing the key applies, and the ledger holds a one-way digest of the key and never the key (dcn-2612230127436092).
- **Given** a stub that answers a launch's requests with token counts, **when** the spend read from the step finishes exceeds B less twice W, **then** abcd ends the private server's process group and then the launch's at that step finish (a launch whose server group abcd has not recorded by its first step finish is stopped and fails), reads the rest of the stream, the stub (answering every later request at once with a tool call, and counted for longer than the teardown bound) receives at most one request after it, the account is charged B and the lane is handed back, not relaunched by abcd (dcn-2612202027534568, dcn-2612230127423162).
- **Given** a launch on the route, **when** it ends cleanly with no request in flight, **then** it is charged the priced spend read; **when** it times out, is killed or crashes, ends on an error event, reports a step with no input or output count, or leaves a step unfinished for ten minutes with its own tool calls not counted, **then** it is stopped and charged B, and the run record carries that charge marked as not read, with the priced spend read beside it (dcn-2612230127418367).
- **Given** the pinned opencode and a stub that cuts a stream after it starts, stalls past opencode's own time limit, answers 429 or answers 503, **when** a lane meets each, **then** the requests the stub received equal the step finishes read plus at most one; and a tool call longer than ten minutes is not stopped while a stalled response is; a version failing either is refused (dcn-2612230127418367).
- **Given** a brief whose bytes, with every attached file, counted as one token each, pass 64000, **when** it is routed to the route, **then** it is refused before opencode starts (dcn-2612230127429793).
- **Given** a step whose whole prompt passes 96000 tokens, **when** the launch reads it, **then** the launch is stopped and charged B, the account is not locked, and the lane is handed back as too large for this route and not relaunched there by abcd (dcn-2612230127429793).
- **Given** a step whose whole prompt passes 128000, whose output plus reasoning passes 8192 or whose priced cost passes W, or more than one step start after a stop, **when** the launch reads it, **then** the launch is stopped and charged the larger of B and the spend read, plus that step's price once more (the launch's dearest step where the overrun is a step start after a stop); the account records the overrun; its other running launches stop at their next step finish and are charged their bounds; its launches refuse until the person clears the record at a terminal with the setting command; and the run record names the overrun, marked flagged for the product thinker on the account's first, which the next refusal names too (dcn-2612230127429793, dcn-2612230127423162).
- **Given** abcd ended without warning in the middle of a launch, **when** the stub goes on counting, **then** no client and no server of the launch is left and the stub receives at most one more request; a version failing this is refused (dcn-2612230127423162).
- **Given** a reservation with no settlement whose owning process is gone, **when** the next command takes the ledger's lock, **then** it is charged B in every period it was open once the launch's groups are proven gone, and until then stays open and counted (dcn-2612230127423162).
- **Given** the shipped rate table, **when** its test runs and a launch is priced, **then** each entry is a name the provider's public page lists as a fixed version, with the kind of name, input, cached-input, cache-write and output rates (cache write at the input rate where the page lists none), any long-prompt tier, the date and the page; an alias, a latest name, a preview and a long-prompt tier starting below 128000 are refused; a model with no entry, or an entry older than 90 days, refuses before opencode starts naming the model and date; an announced price change takes the higher rate from the day before it; and a served model opencode names that differs from the model asked for stops the launch and charges B (dcn-2612202028111805, dcn-2612230127447649).
- **Given** a step's counts, **when** it is priced, **then** tokens are priced by kind at the tier of the whole prompt, reasoning at the output rate; a step with no reasoning count on a model marked as thinking is priced with reasoning filling the request's output limit less the reported output (dcn-2612230132351431); a missing cache count is zero; a kind the entry does not name takes the entry's highest rate; and each amount is rounded up to a whole micro-dollar (dcn-2612230127447649).
- **Given** the stub serving responses that carry every count, cached and thinking among them, **when** a lane runs, **then** abcd's priced total equals, to the micro-dollar, the total priced from the usage the stub served, kind by kind, and a response with a large cached count trips the ceiling; a version where they differ is refused (dcn-2612230127447649).
- **Given** the sealed configuration and a stub counting the requests it receives, **when** a lane runs on the pinned version, **then** title generation and automatic compaction are off, every model slot names the one model, the requests equal the step finishes and no two are open at once, no request's output limit passes 8192, no request declares a tool the provider runs, a model's ask for a sub-agent sends no request, and the log records whether a prompt past the context limit is sent or ends the run; a version failing any of these but the last is refused (dcn-2612202028111805, dcn-2612230127429793, dcn-2612230127447649).
- **Given** a person's limits in their machine config, **when** abcd runs, **then** it reads them and never writes or defaults them but for the weekly default, the setting command that changes them or clears an overrun is refused off a terminal as the shipped weekly-limit flag is (adr-42), and no limit of the person's appears in a committed file, record, test or doc (dcn-2612181503259527, adr-2611011231015519, dcn-2612230127436092).
- **Given** a probe of an account through opencode (step 4), **when** it runs, **then** it grants no tool, has an output limit of 64, is sized from the request the stub measures on the pinned version plus a quarter, reserves twice that request's worst cost from the same week and stops at its first step finish; a probe refused for budget, rate table or reservation leaves the account unprobed, and one that reports more input than it was sized for is charged what is priced, fails and locks nothing (dcn-2612230127457199).
- **Given** two connected Vertex accounts, each with its own key, weekly limit and ledger, **when** two lanes run at once, or one account has reached its limit, **then** each account's spend lands in its own ledger only and the account at its limit refuses while the other launches (dcn-2612181513139894).
- **Given** a person adding a Vertex account with `abcd ahoy connect` and then probing it through opencode, **when** each finishes, **then** the block is written as connect writes it today and nothing is written on a failed verification, and the probe keeps only its verdict, opencode's version and the account's name in abcd's machine home beside the ledger; and **given** step 4 has landed, **when** a role is routed to an account whose last probe failed or never ran, **then** it is refused naming the command (dcn-2612230127436092, dcn-2612230127457199).
- **Given** the pinned opencode and a stub Vertex server on this machine answering with recorded Gemini responses, **when** a review lane runs with a reviewer on the route, **then** the reviewer's return is verified by the stage's verifier and recorded with its account and model, the launch reaches no address but the stub's, and, the launch ending cleanly, the run record carries the cost priced from the tokens its steps reported at the table's rate, never zero and never guessed, charged to the account's ledger.
- **Given** the same stub, **when** a build lane runs with the implementer on the route, **then** the lane's commit passes the same gates and preflight as a lane the claude runner built, a hazard the stub asks for is refused, and no credential reaches the lane's tree.
- **Given** a connected Vertex account, probed once step 4 has landed, **when** the person runs the live check on it for abcd's release, **then** it is an ordinary review lane that reserves B like any launch and completes with a verified return within that bound; and a person using a managed repository runs the check locally and commits nothing (dcn-2612230127457199).
- **Given** a release of abcd carrying the route, **when** the release gate reads the committed live log, which holds opencode's version, the model asked for, the number of Vertex accounts the releasing machine has connected and a pass or fail for each checked account by number, never a name, **then** it refuses unless the passes equal the number connected; with one account connected one pass meets it, and a second is checked on the day the person connects it, gating nothing before (dcn-2612181513139894, dcn-2612230127457199).
- **Given** the drive and a reviewer routed to a Vertex account through opencode, **when** it starts that reviewer, **then** the reviewer runs on opencode with the shell denied and edits only on its receipt path, every other role stays on the claude runner, and the account's budget applies (dcn-2612181440269224).
- **Given** that drive, **when** the reviewer is refused or its launch ends early, **then** a refusal a reset lifts (a cap reached, a bound that does not fit what remains, open reservations) makes that lane wait for the reset; a refusal no reset lifts (no rate table entry or a stale one, an unprobed account, a bound no larger than twice W or larger than a cap itself, an overrun record) or a stop at the bound or the soft ceiling hands the lane back as stuck, naming it, and the run goes on; two launches in a row ended by a provider error hand it back the same way; and the drive never falls back to Claude (dcn-2612230127468867).
- **Given** a drive on a Claude API key, **when** it starts, **then** it still refuses, naming itd-2611011230226453 (dcn-2612202028123714).
- **Given** the pinned opencode at the start of step 2, **when** abcd's shell hook sets the shell's environment, **then** a launched shell sees none of the credential variables; and **given** the change does not take effect, **when** the probe's log is committed, **then** it records that, and the builder route is refused while the reviewer route stays (dcn-2612202028234338).

## What's In Scope

The steps, smallest usable first (dcn-2612161500272737, dcn-2612161502029129). Step 0, the live probe run, landed before any abcd code and is not numbered: the opencode 2.x probe kit run on a scratch install of 2.5.1 with homes of its own (the private server and its teardown, ask and deny in run mode, the seal, the three hooks, and the credential forms on one account). The person ran the kit (`probe.py all`) on 2026-12-16 against the 2.5.1 scratch install; all five logs written, no probe process left. P1 to P4 settled: `--standalone` isolates each launch and a launch-group kill left no survivor through the server's stdin lease (dcn-2612161657500911); ask is rejected and the session goes on, and deny hides the tool; only `OPENCODE_CONFIG_DIR` with project config off sealed against a planted home config and plugin; `execute.before` saw the whole line and refused it, and a throwing, hanging or missing plugin ran nothing (dcn-2612161658045354). P5 was inconclusive: neither Vertex id had a model, and the built-in hosted provider stayed reachable (dcn-2612161658117293); its re-run (P6, 18 Dec) settled it (dcn-2612181442032772), and the probe log the version gate reads is committed with step 1. The logs and the results write-up stay in the probe folder of the machine store.

1. **Step 1, a reviewer on one account, with the whole budget.**
   - needs: none
   - packages: internal/core/runner, internal/core/spendlimit, internal/core/oracle, internal/surface/cli
   - A private server, the sealed homes, deny-first rules with the shell denied and edit allowed on the receipt path alone, no plugin, retries off, the key form at Google's express address unless an account's key works only on the project address (dcn-2612181442032772), and the narrowing in the runner-aware admission (dcn-2612161459523031, dcn-2612161500042483, dcn-2612161500110238).
   - The budget machinery, all of it, on the landed ledger in internal/core/spendlimit (dcn-2612181722450753): one ledger per key, every paid call on a block reserving in it, the rate table, the reservation, the soft ceiling and overrun, the in-run stop and settlement, the supervision, the periods, the day and month caps, the held-by-reservations message, and the day, month, per-run and overrun-clearing parts of the setting command (dcn-2612202027342927, dcn-2612202028234338, dcn-2612230127418367, dcn-2612230127429793, dcn-2612230127423162, dcn-2612230127436092, dcn-2612230127445072, dcn-2612230127447649). The route opens only when all of it is in, and the spec may split this step into lanes (dcn-2612230127468867).
   - The drive's Gemini reviewer (dcn-2612181440269224): a reviewer routed to a Vertex account through opencode, shell denied, in the drive; the same change amends adr-2610222222326104's wall and key-route clauses for that reviewer alone, `.abcd/development/brief/04-surfaces/35-drain.md` (the lines on every role on the claude runner and on a billed credential naming itd-2611011230226453) and the key-route line of AGENTS.md; a drive on a Claude API key still refuses.
   - Offline tests run against two connected accounts, each with its own key, limit and ledger (dcn-2612181513139894). Gemini reviews add review capacity at once; until step 4 no probe is required.
2. **Step 2, a builder on one account, straight after the reviewer.**
   - needs: 1
   - packages: internal/core/runner, internal/core/guard
   - It opens with the probe that the shell hook's environment change takes effect; if it does not, Gemini building waits and the reviewer route stays (dcn-2612202028234338). The builder waits only on the guard plugin and the live probe, because its shell commands must be judged, so this step brings the plugin for the Vertex route with it: the shell set to ask and judged in the plugin, file writes bounded by path rules (dcn-2612161459583292). Nothing else comes between steps 1 and 2.
3. **Step 3, the guard on every opencode route.**
   - needs: 2
   - packages: internal/core/runner
   - The plugin on every other opencode route, every route moved to 2.x in one change, each proved again live, 1.x refused (dcn-2612161459475362), and the command reference brought up to date. Resolves iss-2612161414455476.
4. **Step 4, connect and probe.**
   - needs: 1
   - packages: internal/core/oracle, internal/surface/cli
   - `abcd ahoy connect` as shipped, then a probe through the pinned opencode, which is a call on the account's budget (dcn-2612161500154568, dcn-2612230127457199). From this step a route to an unprobed account is refused.

Proof runs in three tiers, a fake opencode, stub-provider lanes on the real pinned opencode, and one live check per connected account, and nothing on this route ships in a release until all three pass for the accounts that are connected (dcn-2612161414276359, dcn-2612161500154568, dcn-2612181513139894). The second account's live check is that same gate, applied on the day the person connects it, and is no step of this intent (dcn-2612230127468867). The run record names each role's account and model asked for, the model served as opencode reports it or as not reported and pinned by the sealed configuration, and the cost priced from the reported tokens, or the bound marked as charged when the cost was not read (dcn-2612202028111805, dcn-2612230127418367).

**Footprint.** `internal/core/runner/` (opencode runner, configuration and the walled-route code), `internal/core/spendlimit/` (the landed ledger, extended, with the rate table), `internal/core/oracle/` (connect and the single-call steps), `internal/core/guard/` (the judgement the plugin reuses), `internal/surface/cli/` (the setting and probe verbs), the plugin folder, `commands/ahoy.md`, `.abcd/development/decisions/adrs/` (the amendments), `.abcd/development/brief/02-constraints/03-invariants.md` (invariant 29), `.abcd/development/brief/04-surfaces/35-drain.md`, `.abcd/development/brief/05-internals/03-configuration.md` (the new keys), `AGENTS.md`, `docs/reference/cli/commands.md`, and the committed probe, stub-lane and live logs.

## What's Out of Scope

- Gemini building in the unattended drive, which waits for opencode's wall (open question 1, resolved); the drive's Gemini reviewer is in scope (step 1).
- A shipped cap for any period but the weekly USD 1 of dcn-2612181503259527 (the per-run bound of a quarter of the week is derived from it, and the person's own figure replaces it); a hook that holds the next request back until the spend is judged; the request in flight is a named residual instead (dcn-2612230127403467).
- The interim one-shot Gemini reviewer on the oracle seam, built elsewhere (dcn-2612181440277656); its calls on a Vertex block are held to the same ledger (dcn-2612230127436092).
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
- dcn-2612161500198123: superseded by dcn-2612181440273922 (flag 4 declined); kept as history.
- dcn-2612161500272737 and dcn-2612161502029129: the order of the steps, the builder straight after the reviewer.
- dcn-2612161657500911: after the live run, `--standalone`, with teardown proving the server's and each shell's own group gone; refines dcn-2612161459329539.
- dcn-2612161658045354: after the live run, the hook order and what a throwing, hanging or missing plugin does; refines dcn-2612161459583292.
- dcn-2612161658117293: after the live run, models declared and only the account's provider enabled, and the provider probe re-run before step 1; refines dcn-2612161500042483.
- dcn-2612181440269224, dcn-2612181440273922, dcn-2612181440277656, dcn-2612181442032772, dcn-2612181503259527, dcn-2612181513139894: the person's 18 December rulings (the drive reviewer, the builder order, abcd's own spending limit, Gemini in a review class, the provider probe's result, the USD 1 weekly default, the second account set aside).
- dcn-2612202027342927: the per-run bound, one quarter of the week, and the fit with the USD 1 default.
- dcn-2612202027524224: the day and month caps apply, read from the person's config.
- dcn-2612202027534568: a request in flight is bounded by reserving two worst-case requests; the stop and the settlement.
- dcn-2612202028111805: the served model pinned by the sealed configuration, the rate table, opencode's own calls turned off.
- dcn-2612202028123714: the budget ADR's overrun naming, held-by-reservations message and residuals carry over; the pause, never a fallback.
- dcn-2612202028137439: the probe's spend counts against the account's budget.
- dcn-2612202028234338: the plan reviews' non-money findings answered.
- dcn-2612201902128557: with the facilitator on auto a plan's design figures are technical; dcn-2612181722450753 and dcn-2612162215028741: the landed ledger and budgets per key.
- dcn-2612230127078287: that ruling is the authority for the money decisions; corrects dcn-2612202028123714 on what the ruling covers.
- dcn-2612230127403467: the person's per-run figure replaces the quarter whether higher or lower, and the residuals the bound does not cover; refines dcn-2612202027342927.
- dcn-2612230127418367: retries off, fault cases in the stub tier, and an error or silent step stops a launch.
- dcn-2612230127429793: the brief check, the soft ceiling, the overrun and its account lock; refines dcn-2612202027534568.
- dcn-2612230127423162: the stop takes the server first, the launch is supervised, an abandoned reservation is charged whole.
- dcn-2612230127436092: the landed ledger, one per key, every paid call reserves; the setting command; the probe verdict's home.
- dcn-2612230127445072: periods are UTC calendar periods and a launch counts in every one it spans.
- dcn-2612230127447649: fixed model names only, the pricing rules and the version gate's counts and reconciliation; refines dcn-2612202028111805.
- dcn-2612230127457199: the probe's size and the live check as an ordinary launch; supersedes the sizing of dcn-2612202028137439.
- dcn-2612230127468867: four numbered steps, the drive's pause and hand-back, impact breaking; refines dcn-2612202028234338.
- dcn-2612230132351431: four edges of the pricing and pause rules.
- dcn-2610161624025493: the claude runner's approver, the judgement the plugin reuses; it left opencode unchanged, which iss-2612161414455476 records.

## Open Questions

1. resolved: 18 Dec (dcn-2612181440269224) — the drive may review on Gemini from step 1, with the shell denied; Gemini building in the drive waits for the wall. **Whether the unattended drive may use Vertex before the spending budget lands.** Today the drive runs every role on Claude. Two rules keep it there: the drive starts only agents behind a proven wall, which opencode does not have yet (adr-2610222222326104, itd-2612100728152309), and a drive on a paid key waits for a spending budget, whose intent (itd-2611011230226453) leaves opencode out today. One answer: the drive stays on Claude until opencode has a wall and the budget covers opencode; the money rule stays whole, and the drive gains no capacity from this intent. The other: once opencode has a wall, the drive may use Vertex before the budget lands; the drive gains the most capacity, Google bills with no limit abcd enforces, and parts of two accepted rules would need reversal flags of their own. The person chose the second answer for a reviewer only, with the shell denied. It was asked first, because if the capacity is wanted in the drive, the answer decides whether this intent meets the need.
2. resolved: 18 Dec (dcn-2612181440277656) — a Gemini review counts once the person places Gemini in one of their review classes. **How a Gemini reviewer counts under the rule that reviews run on the two strongest model classes.** A review round needs reviews from the two strongest model classes (itd-2612131636505927). Gemini sits in no class unless the person puts it in one, and on a paid route a model in no class is refused (invariant 33). One answer: the person puts Gemini in one of their classes, and a Gemini review counts as any review of that class does. Another: a Gemini review is an extra review that never counts toward the two, so the round still needs both Claude reviews. A third: a Gemini review stands in for one of the two classes only when the person says so for a run. It is asked before step 1 is built, since step 1 adds a reviewer; the answer is recorded here (dcn-2612181440277656); the review intent's question 4, itd-2612131636505927, is its home and is not edited by this intent.
3. resolved: 18 Dec (dcn-2612181440273922, dcn-2612181503259527) — step 1 carries abcd's own weekly limit per account, set in the person's machine config, with a shipped default of USD 1. **Whether a Vertex route may run with no spending limit set.** An accepted rule says abcd starts nothing billed per token unless the person has set a budget, and refuses otherwise (adr-2611011231015519). No such budget exists yet for any runner. One answer: the rule holds, and a Gemini route waits until the budget covers opencode; nothing spends without a limit, and step 1 waits too. The other: a Gemini route in `abcd build` and in drain lanes started from a session may run with no abcd budget until then, with a budget alert set in each Google account as the only limit; capacity comes sooner, and spending has no limit abcd enforces. The second answer is reversal flag 4.
4. resolved: 18 Dec (dcn-2612181440269224) — the reviewer step comes first and the builder's guard plugin is built in parallel. **Whether the builder step should come before the reviewer step.** Building is where most of the capacity goes, and the person wants roles mixed both ways. Today the reviewer comes first and the builder straight after it. Putting the builder first does not make it arrive sooner by much: a builder cannot run until the guard plugin is built and proven, because its shell commands must be judged, so it lands later than a reviewer whatever the order. A reviewer needs no plugin and can add review capacity first; putting the builder first holds that back until the plugin is done.

Reversal flags. Flags 1, 2 and 3 were confirmed by the person on 18 Dec (dcn-2612181440269224); flag 4 was declined (dcn-2612181440273922), with abcd's own weekly limit in its place; flag 5 follows from the person's ruling on open question 1 (dcn-2612181440269224). The provider probe's re-run settled what step 1 waited on (dcn-2612181442032772), and the second account is set aside with several accounts supported (dcn-2612181513139894).

1. resolved: confirmed 18 Dec (dcn-2612181440269224). **Gemini on a paid Vertex account may be reached through opencode.** Invariant 29 and adr-2612081302311943 (accepted) refuse to hand a Vertex block to a runner, and with that refusal they keep four promises about a Vertex key: abcd sends it to one fixed address and never follows a redirect; abcd sends it in one header only; the run record names the model that actually answered; and one shared scrub cleans the provider's replies. On this route opencode, not abcd, makes the call, so the first two pass to opencode, the third holds only if opencode reports the model, and the fourth becomes abcd cleaning the key out of everything it writes. What stays: Claude, the host and every other runner still refuse a Vertex block, and a block with an address that is not Google's is refused. If confirmed, the change that lands step 1 adds a dated amendment to the ADR and edits the invariant (dcn-2612161500110238). The agent roles draft's ruling dcn-2612162156532991, which the person reviewed on 16 Dec 2026, lifts the same refusal for every runner, each pairing still proven to keep the key safe; this flag is that ruling applied to opencode, held until the opencode pairing is proven.
2. resolved: confirmed 18 Dec (dcn-2612181440269224). **A runner may now use Vertex, which the first Vertex intent ruled out.** itd-2612081243126597 shipped with the condition that runner agents do not use Vertex and a runner route to it is refused (cond-2612081304322537), on the decision dcn-2612081252049465, which already foresaw an opencode route. This route lifts that refusal for opencode alone. If confirmed, the condition is recorded as narrowed, occasioned by this intent, when it plans.
3. resolved: confirmed 18 Dec (dcn-2612181440269224). **On this route abcd, not the person's own opencode settings, decides what opencode may do.** Ruling OC1 (dcn-2610020000000017) sealed opencode with `--pure` and three switches and otherwise left its permissions to the person's own opencode settings. Later decisions let the person's own rules decide over abcd's folder grant (dcn-2612160133564383), copied the person's permission block into a fenced launch (dcn-2612160516251989), and passed the person's home folders to opencode unchanged, so a role reads what their own opencode reads (dcn-2612100943315087); the command reference says the runner works under its own permission configuration (the `abcd implement step` entry of `docs/reference/cli/commands.md`). On the Vertex route abcd gives each launch fresh settings and data folders and writes the permissions itself, so the person's own opencode settings, plugins, sign-ins and saved approvals are not read there; from step 3, every opencode route's shell commands go to abcd's check. The command reference line changes with those steps.
4. resolved: declined 18 Dec (dcn-2612181440273922). **A Gemini route may spend without a budget, for a while.** adr-2611011231015519 (accepted) refuses any route billed per token that has no budget set. This flag would let a Gemini route in `abcd build` and in drain lanes started from a session run without one until the budget intent covers opencode, with Google's own budget alerts as the only limit (dcn-2612161500198123). It is open question 3's second answer. Declined on 18 Dec (dcn-2612181440273922): step 1 carries abcd's own weekly limit per Vertex account instead, and adr-2611011231015519 is amended for those accounts alone (dcn-2612181503259527).
5. resolved: follows the ruling of 18 Dec (dcn-2612181440269224), built in step 1. **The unattended drive may start a Gemini reviewer with no wall.** adr-2610222222326104 (accepted) says every agent the drive starts is walled and keeps abcd's own guard hook (condition 2), and its amendment of 2026-11-04 says a drive on an API key refuses until itd-2611011230226453 covers what it may spend. The person ruled on 18 Dec that the drive may review on Gemini from step 1, the reviewer running with the shell denied and edits allowed only on its receipt path (dcn-2612181440269224); the step-1 weekly limit is not itd-2611011230226453. The change that lands the drive's Gemini reviewer, step 1, amends both clauses of that ADR in the same change, for a reviewer routed to a Vertex account through opencode alone, and the drive's refusal of a Claude API key stays (dcn-2612202028234338).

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

Money and plan reviews of 20 December (two plan reviews, FIX FIRST, and three rounds of money and record reviews on an earlier attempt), answered by decisions the technical facilitator took on auto, since a plan's design figures are technical and the person's own limits are only read (dcn-2612201902128557, dcn-2612230127078287):

- The per-run bound, the USD 1 week and the reservation: dcn-2612202027342927 and the first money criteria.
- Day and month caps: dcn-2612202027524224 and its criterion.
- A request already sent when a stop fires, the unread cost, the cap on one request: dcn-2612202027534568, with the stub's request count as the test.
- The served model, the rates (several tiers and token kinds, a 90-day age refusal, a refused unnamed model) and opencode's own calls: dcn-2612202028111805. A rate copied wrong is a named residual.
- The ADR's overrun naming, held-by-reservations message, residuals, pause and the Claude-key drive refusal: dcn-2612202028123714.
- The probe and the live check spend: dcn-2612202028137439.
- The drive reviewer, step 1's scope, the release gate, the step 2 hook probe, the stale step wording, the superseded decision and the stale typed link: dcn-2612202028234338.
- Record accuracy: the draft's own history is that an earlier attempt applied review findings to it and withdrew them; this revision is a fresh answer from decisions, and adr-2610310235000654 is proposed, not accepted.

A money review and a design and record review of the 20 December revision, both FIX FIRST, answered on 23 December:

Money review:

- B1 opencode's uncounted retries: retries off, fault cases in the stub tier, any error or silent step stops the launch (dcn-2612230127418367).
- B2 the context and output limits are declared, not enforced: the brief check, the soft ceiling, the output limit proven on the wire, the widened overrun and its charge, the other launches stopped, and the residual stated at its size (dcn-2612230127429793, dcn-2612230127403467).
- M1 cached tokens: the whole prompt is what ceilings and tiers test (dcn-2612230127429793).
- M2 no reconciliation: the priced total equals the stub's usage, and a missing reasoning count is priced (dcn-2612230127447649).
- M3 the server outlives the group kill: the server ends first, the stub answers at once after the crossing (dcn-2612230127423162).
- M4 abcd dying with the launch alive: supervision and the abandoned reservation (dcn-2612230127423162).
- M5 periods undefined: UTC calendar periods, a launch counted in each it spans (dcn-2612230127445072).
- M6 one-shot calls uncounted: every paid call on a block reserves (dcn-2612230127436092).
- M7 moving names and mid-window prices: fixed names only, announced changes carried, the residual's size named (dcn-2612230127447649).
- m1 the probe's size: sized from the measured request (dcn-2612230127457199).
- m2 the ledger's home and key: one per key per account of the operating system, shared by every worktree (dcn-2612230127436092).
- m3 an unreadable weekly figure: refused, figures in US dollars (dcn-2612230127436092).
- m4 provider-run tools: the stub refuses any declared (dcn-2612230127447649).
- m5 sub-agent requests: the stub receives none (dcn-2612230127447649).

Design and record review:

- M1 the live check sized as a probe: the live check is an ordinary launch (dcn-2612230127457199).
- M2 the bound rests on unshown opencode behaviour: the limits declared, gate criteria for what is unverified, reaching the soft ceiling an ordinary end (dcn-2612230127429793, dcn-2612230127447649). Its ask that a version sending past the context limit be refused is not taken: it could refuse every version, so the soft ceiling carries that guard.
- M3 step 5 held the intent open: it is no longer a step (dcn-2612230127468867).
- M4 the peer ruling cited unread and wrongly: read, re-aimed and the consistency claim withdrawn (dcn-2612230127078287), and the forward-looking marker removed.
- m1 the ledger fork and footprint: the landed ledger is used, no new package, footprint and decomposition brought up to date (dcn-2612230127436092).
- m2 three criteria not testable: split into Given, When and Then, and the release gate says what it reads.
- m3 a pause with no end: waits for a reset, else hands the lane back (dcn-2612230127468867).
- m4 flagged and clearing undefined, cost of an unclean launch: named in the criteria (dcn-2612230127429793, dcn-2612230127418367).
- m5 pricing criterion and decision differ: aligned, one declared model (dcn-2612230127447649).
- m6 limits missing from the scope conditions: added; the per-run figure no longer narrows dcn-2612181440273922 (dcn-2612230127403467).
- m7 step notation and dependencies: four steps, each need on its own line, the unprobed refusal from step 4.
- m8 step 1 is several lanes: the spec may split it (dcn-2612230127468867).
- m9 impact: declared in the frontmatter.
- m10 record points: the probe's grounds restated (dcn-2612230127457199), the one-shot reviewer listed out of scope, the scope condition on reversal flags brought up to date, the step 2 failure says what is committed.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| Builders and reviewers on Gemini on Vertex through opencode, accounts by name, connect and probe | capability | this intent |
| The budget arithmetic, one ledger per key, the rate table and the setting command | capability, trust rule | this intent, step 1, on `internal/core/spendlimit/` |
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
- refines adr-2611011231015519: its amendment of 18 December (dcn-2612181503259527) keeps the rest for Vertex accounts, and this intent applies the day, week and month caps, the reservation and the residuals to them (dcn-2612202027342927, dcn-2612230127436092, dcn-2612230127445072).
- refines adr-2610222222326104: step 1 amends its wall and key-route clauses for a Gemini reviewer routed to a Vertex account through opencode alone (reversal flag 5).
- refines itd-2612100728152309 (each role to any route and class, per context): takes the opencode runner's part of its guard step, the In Scope paragraph on every runner meeting adr-2612100728177286; the umbrella keeps that step for every other runner and keeps the drive.
- refines dcn-2612131637023499: adds the opencode route ahead of the two routes it named (dcn-2612161407042520).
- refines itd-2612081252093459's stamped scope condition on how a Vertex key reaches the builder and reviewers: this route now comes first; that record is not edited here.
- refines itd-2612131636505927's open question 4: its answer settles this draft's open question 2.
- No typed relation, listed for what bears on it: itd-2612100707088457 (abcd's own loop, the later route); itd-2611011230226453 (the budget intent open questions 1 and 3 depend on); itd-2612090324124914 (opencode as a host: its plugin is a different file, installed in the person's configuration, which this route's sealed homes never read); itd-2610161621364075 (the OS fence, whose fenced opencode launch moves to 2.x with step 3); itd-2612161234177016 (the security floor, which bears on open question 2); adr-2612100728177286, adr-2612100728170293, adr-2612081326465073, adr-2609221017021499, adr-2610222222326104 and adr-42, held unchanged.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: a Gemini reviewer on one Vertex account, reached through opencode 2.x under abcd's sealed rules and a reservation that bounds every launch's spend, adds review capacity without a launch spending past the account's limit; shown wrong if a stub-lane or live launch spends past its reserved bound other than through a residual the record names, or opencode makes a priced-nowhere request

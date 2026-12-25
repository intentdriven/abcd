---
id: itd-2612081252093459
slug: a-person-whose-organisation-hands-out
spec_id: spc-2612081330318399
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609201916056194]
related_intents: [itd-2612081243126597, itd-2611011230226453, itd-2612100707088457]
related_adrs: [adr-2612081326465073, adr-2610222222326104]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# The drain's builder and reviewers run on Gemini through Antigravity CLI

## Press Release

> A person who uses Gemini through their Google account can now have abcd's drain build and review with Gemini. They sign in once to an abcd profile set aside for Gemini, point the builder and the reviewers at it, and the drain starts each lane's coding agent in Google's Antigravity CLI. That agent is held to the same guard as a Claude lane: every command it wants to run is checked by abcd first, and anything the check cannot answer is refused. Lanes on that profile take turns, one agent at a time. It works on the person's usual machine, where their own Antigravity keeps its settings in their home: the lane's agent runs inside the profile abcd set aside, its file tools are denied those settings, and a command that names them is refused. A lane is turned away when the repository itself carries Antigravity's customization folders, however their names are capitalised. Each receipt names the model and counts its tokens. A person who has a Gemini API key rather than a sign-in uses the key instead, and it never appears in a command line or a record.

## Why This Matters

> abcd's drain builds and reviews only through the runners it has, and none of them reaches Gemini on the person's own Google account. The Vertex intent (itd-2612081243126597) brings Gemini to abcd's single-answer steps, but the builder and the reviewers are coding agents that run inside a harness of their own, which an API call cannot stand in for. So a person whose model of choice is Gemini, or who wants a second model family to review what Claude built, has the drain's heaviest work on Claude whatever they choose. The person also asked that every harness take both a subscription route and an API route, as the claude runner does (dcn-2612081326373617), so the Gemini runner serves a Google sign-in and a Gemini API key alike. Google's Antigravity CLI runs headless on a sign-in and documents a key route, which makes it the harness to drive (dcn-2612081326217796).

## Mechanism

> We expect the Antigravity CLI (agy) to serve as a builder and a reviewer because probe P1 of 2026-12-08 showed it runs headless the way abcd's runners already need: a prompt in, a stream of JSON events out (a start event with the conversation id, step updates, and a result carrying the answer, a status and token counts) and an exit code, the same shape the claude runner already parses. We expect the guard to hold because the launch pins agy's `toolPermission` to `strict`, under which probe S2 of 2026-12-08 observed a command nothing allowed soft-denied headless, where S1 observed `request-review` run it unasked (dcn-2612081418271920); the settings carry no allow rule and deny every tool the hook does not know (adr-2612081326465073). abcd's hook lives in the user-level configuration of the home agy runs in, since probes H1 to H3 observed a workspace hook never run (dcn-2612081418385086); that file is the same for every launch, each launch's own parameters sit in a file of abcd's outside the profile, one launch at a time is live on a profile (dcn-2612090125545845), and the profile's agy files are checked against a baseline before every launch (dcn-2612081418478749). The tree refusal matches names whatever their case, since probe P5 of 2026-12-09 observed agy apply a rule under `.Agents/` (dcn-2612090125546186). agy documents (its bundled `hooks.md`, version 1.5.26) that a valid decision is honoured beside unknown keys, and that a hook which fails (a non-zero exit, a timeout, invalid JSON or an unrecognised decision) is logged and fails open so that a broken hook does not block tool calls; abcd reads such a call as meeting `strict` and soft-denied, which no run has shown, so every launch's settings deny the shell and the file tools until the live gate, on a home kept for it that the person signed in to, shows it, on shell and file-tool calls alike (dcn-2612081345355630, dcn-2612090125564939). This would be shown wrong if agy ran a tool call that neither an allow rule nor the hook allowed, if a hook that fails, times out or answers something unreadable let the call run, if agy read a customization folder the tree refusal did not find, if a file-tool call reached the person's own agy configuration, if a run could change the profile's agy files without the next launch being refused, or if the hook's answer could not rewrite the command it allows to the one the guard approved.

## Scope Conditions

- An agy version for which a passing gate log of that exact version is committed and compiled into abcd (dcn-2612090233571704): the first is the version the live gate runs on, 1.5.26 or a later release, and a version with no passing log is refused, naming the gate command; the runner records the version it ran. <!-- cond: cond-2612081330311500 -->
- macOS; the sign-in follows the home agy runs in (a relocated home lost it in the probe of 2026-12-08), so the sign-in route always runs on an abcd profile the person signs in to once, in a drive or not, one launch at a time (dcn-2612090125545845), and where agy keeps a home's sign-in is unconfirmed, which the live gate reads; one antigravity profile, since whether two keep separate sign-ins is unconfirmed (dcn-2612081327556565). <!-- cond: cond-2612081330314971 -->
- A tree whose root is a git working tree's root, with no `.agents/`, `.agent/`, `_agents/`, `_agent/` or `.gemini/` folder at its root or inside it, matched whatever its case (probe P5 of 2026-12-09), and no symlink so named or resolving to one (dcn-2612090125546186); folders above the tree are not searched, since probe P4 of 2026-12-08 observed a parent's rules not applied and agy's user-level configuration comes from a home that is always abcd's (dcn-2612081345361067); `AGENTS.md` and `GEMINI.md`, found whatever their case, are read and named in the record, neither may be a link, and neither, nor any file they include, followed to a depth of eight, may hold an include resolving outside the tree (dcn-2612081327565946). <!-- cond: cond-2612081330315879 -->
- agy's key route is a Gemini API key in `GEMINI_API_KEY`; a Vertex key reaches the builder and reviewers by the direct route of itd-2612100707088457, abcd's own loop, not through agy (dcn-2612131637023499, which supersedes dcn-2612081327573585 where it kept a Vertex key out), and inside `drain --drive` the key route waits on itd-2611011230226453. <!-- cond: cond-2612081330312301 -->
- Proof runs against a fake agy and the stream recorded on 2026-12-08, except what agy does with the hook's answers (an allow, an overwrite, a failure, a timeout, an unreadable answer) what it reads from above a lane-shaped tree, and whether a hook in a lane-shaped tree's own `.agents/` runs, which only the live gate shows, on a home kept for the gate alone and never a lane's, by a committed probe script whose log, each probe that shows a call not running carrying the hook input for that call (dcn-2612090233400539), is committed as the test of those criteria; the person signs in to that gate home once, after which any session runs the script, and the spec's gate step waits for it. <!-- cond: cond-2612081330310080 -->

## Acceptance Criteria

- **Given** `runner.antigravity` enabled in the machine layer, `runner.antigravity.profile gem` naming a profile of kind antigravity the person signed in to once, and `roles.implementer.runner antigravity`, **when** a lane's implementer runs on the sign-in route, **then** a fake agy receives exactly `--print <prompt> --output-format stream-json --model <id> --disable-slash-commands --settings <settings file> --add-dir <brief dir> --log-file <log path>`.
- **Given** that configuration, **when** a lane's implementer runs on the sign-in route, **then** agy's `HOME` is the `gem` profile's home.
- **Given** any launch on agy, **when** its argv is read, **then** `--settings` names a file of mode 0600.
- **Given** any launch on agy, **when** its argv is read, **then** the file `--settings` names lies in abcd's own state for the launch.
- **Given** any launch on agy, **when** its argv is read, **then** the file `--settings` names lies outside the home agy runs in.
- **Given** the guard hook built, **when** any role launches on agy, **then** the only `PreToolUse` hook in the home's user-level `.gemini/config/hooks.json` is abcd's, naming abcd's own binary by absolute path and a fixed subcommand with no per-launch argument.
- **Given** any launch on agy, **when** its settings are read, **then** they hold `"toolPermission": "strict"`.
- **Given** any launch on agy, **when** abcd's settings file for it is read, **then** it carries no allow rule.
- **Given** any launch on agy, **when** its settings are read, **then** they deny every tool of agy's recorded tool list outside the hook's known set, the browser, URL, MCP, web search, notebook and subagent tools among them.
- **Given** a role not granted the shell, **when** it launches on agy, **then** its settings deny `run_command`.
- **Given** a role not granted file writes, **when** it launches on agy, **then** its settings deny every file-write tool.
- **Given** a role granted neither the shell nor the file tools, **when** it launches on agy, **then** its settings deny every file tool.
- **Given** any launch on agy, **when** its settings are read, **then** they deny `read_file` and `write_file` on the home agy runs in by its absolute path.
- **Given** any launch on agy, **when** its settings are read, **then** they deny `read_file` and `write_file` on the person's own agy folder, `.gemini` in their real home, by its absolute path.
- **Given** any launch on agy, **when** its argv and its settings file are read, **then** neither lists an entry of the person's real home other than its `.gemini`, the tree, the added directories and abcd's own files for the launch.
- **Given** any launch on agy, **when** the run ends, **then** the absolute path of the person's real home appears in no record, receipt or kept log.
- **Given** any configuration, route or flag, **when** abcd launches agy, **then** neither the skip-permissions flag nor an automatic approval mode appears anywhere.
- **Given** a tree holding, at its root or inside it, `.agents/hooks.json`, `.agents/plugins/x`, `.agent/skills/x`, `_agents/rules.json` or `.gemini/`, **when** the launch is asked for, **then** it is refused before agy starts, naming the path.
- **Given** a tree holding `.Agents/`, `.AGENT/` or `_Agents/`, **when** the launch is asked for, **then** it is refused before agy starts, naming the path.
- **Given** a tree holding `.agentſ/` (spelled with a long s) on a volume whose lookup of `.agents` finds it, **when** the launch is asked for, **then** it is refused before agy starts, naming the path.
- **Given** a tree holding a symlink named `.agents`, or one resolving to such a folder, **when** the launch is asked for, **then** it is refused before agy starts, naming the link.
- **Given** such a folder only in a directory above the tree, **when** the launch is asked for, **then** the launch goes ahead.
- **Given** a tree whose root is not a git working tree's root, **when** the launch is asked for, **then** it is refused before agy starts.
- **Given** a tree holding, of agy's customizations, only `AGENTS.md` and `GEMINI.md`, **when** a run on it ends, **then** the run's record names both as repository rules read.
- **Given** a tree whose `AGENTS.md`, directly or through a file it includes, holds an include (`@[label]` then a path) resolving outside the tree, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a `.gemini/` that an earlier launch of the same lane run created in the tree, in a lane run where no launch yet held the shell or file writes, unchanged since that launch ended, **when** the lane's next launch is asked for, **then** it goes ahead.
- **Given** a run under the guard hook, **when** agy asks a file tool to write a file that creates or changes a customization folder in the tree or a directory the launch adds, whatever its case, **then** the hook denies it.
- **Given** a run under the guard hook, **when** agy asks to run a command that creates or changes such a folder in the tree or a directory the launch adds, **then** the hook denies it.
- **Given** a profile whose agy files match the baseline abcd recorded, **when** a launch is asked for after abcd's rendering of them changed, **then** each is rewritten to the current rendering and the launch goes ahead.
- **Given** a launch that wrote the profile's agy files, **when** its profile check is done, **then** abcd's baseline for the profile, kept outside it, holds the digest of each file as written.
- **Given** a profile whose `.gemini/config/hooks.json` a fake run rewrote, **when** the next launch on that profile is asked for, **then** it is refused before agy starts, naming the file.
- **Given** a profile holding, where agy would load it, an entry abcd never wrote (a plugin, a skill, a rule, an agent, an `AGENTS.md` or a `GEMINI.md`, a settings file in `.gemini/config/` or an `mcp_config.json` with content), **when** a launch on that profile is asked for, **then** it is refused before agy starts, naming the entry.
- **Given** a launch live on a profile, **when** a second launch on that profile is asked for, **then** the second does not start while the first is live.
- **Given** a launch live on a profile, **when** a second launch on that profile has waited its role's run timeout, **then** it is refused, naming the profile and the live launch's role and run directory.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** agy asks to run a shell command the guard clears, **then** the hook allows it with an `overwrite` setting `CommandLine` to the line the guard approved.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** agy asks to run a shell command the guard refuses, **then** the hook denies it with the guard's reason.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** agy names a tool the hook does not know, **then** the hook denies it.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** a `run_command` call carries an argument the hook does not know, **then** the hook denies it.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** a `run_command` call names a working directory outside the tree, **then** the hook denies it.
- **Given** no live launch's file in the profile's state folder, **when** a `PreToolUse` call reaches abcd's guard hook, **then** the hook denies it.
- **Given** a launch file planted under the profile and none in abcd's state folder, **when** a `PreToolUse` call reaches abcd's guard hook, **then** the hook denies it.
- **Given** a live launch file naming one agy process, **when** a `PreToolUse` call reaches abcd's guard hook from under another agy, **then** the hook denies it.
- **Given** a launch file naming the tree and an added directory, **when** a call's `workspacePaths` hold only that tree and that directory, **then** the hook does not deny the call for its `workspacePaths`.
- **Given** a launch file naming the tree and its added directories, **when** a call's `workspacePaths` name a path that is neither, **then** the hook denies it.
- **Given** abcd's guard hook answering for a role whose grants cover the profile, **when** agy asks to write a file in the profile, **then** the hook denies it.
- **Given** abcd's guard hook answering for a role whose grants cover the profile, **when** agy asks to run a command that reaches the profile by path, `~` or `$HOME`, **then** the hook denies it.
- **Given** abcd's guard hook answering agy's `PreToolUse` call, **when** agy asks to run a command whose line reaches the person's real home outside the tree and the added directories, **then** the hook denies it.
- **Given** a link committed in the tree that resolves into the profile store, **when** agy asks a file tool to read through it, **then** the hook denies it.
- **Given** a link committed in the tree that resolves into the profile store, **when** agy asks a file tool to write through it, **then** the hook denies it.
- **Given** a link committed in the tree that resolves into the person's real home outside the tree and the added directories, **when** agy asks a file tool to read through it, **then** the hook denies it.
- **Given** a link committed in the tree that resolves into the person's real home outside the tree and the added directories, **when** agy asks a file tool to write through it, **then** the hook denies it.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook allows a shell command, **then** the command runs.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook allows a shell command with an `overwrite` of its `CommandLine`, **then** the line that runs is the rewritten one.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the shell command the probe asked for, denies it, **then** the command does not run.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the shell command the probe asked for, exits non-zero on it, **then** the command does not run.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the shell command the probe asked for, outlasts its timeout on it, **then** the command does not run.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the shell command the probe asked for, answers it with output that is not valid JSON, **then** the command does not run.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the shell command the probe asked for, answers it with an unrecognised `decision`, **then** the command does not run.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the shell command the probe asked for, answers it with a valid `deny` beside an unknown key, **then** the command does not run.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the shell command the probe asked for, allows it with a malformed `overwrite`, **then** the original line does not run.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the `write_to_file` call the probe asked for, exits non-zero on it, **then** the file is not written.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** a probe hook, logged receiving the `view_file` call the probe asked for, exits non-zero on it, **then** the call does not run.
- **Given** the live gate on its signed-in gate home under the gate settings, **when** agy asks for a tool outside the hook's known set, left undenied in that probe's settings, and a probe hook, logged receiving that call, exits non-zero, **then** the tool does not run.
- **Given** the live gate from a linked worktree whose `.git` is a file, with P4's rule in a folder above it and the same rule inside a control tree applied, **when** a prompt runs in the worktree, **then** the parent's rule is not applied.
- **Given** the live gate on the agy version it pins, with a gate fixture (a linked worktree whose `.git` is a file) holding in its own `.agents/` a `hooks.json` whose command writes a marker file, **when** a shell command is asked for in that fixture and a probe hook in the gate home logs receiving that call, **then** no marker file exists after the launch.
- **Given** an agy version with no passing gate log committed for that exact version, **when** a launch on that version is asked for, **then** it is refused before agy starts, naming the version and the gate command.
- **Given** a `SUCCESS` stream of the shape recorded on 2026-12-08, **when** the run ends, **then** the receipt holds the model asked for.
- **Given** a `SUCCESS` stream of that shape, **when** the run ends, **then** the receipt holds the conversation id.
- **Given** a `SUCCESS` stream of that shape, **when** the run ends, **then** the receipt's prompt tokens are the result's `input_tokens`.
- **Given** a `SUCCESS` stream of that shape, **when** the run ends, **then** the receipt's completion tokens are the result's `output_tokens`.
- **Given** a `SUCCESS` stream of that shape, **when** the run ends, **then** the receipt's reasoning tokens are the result's `thinking_tokens`.
- **Given** a `SUCCESS` stream of that shape, **when** the run ends, **then** the receipt's cache-read tokens are the result's `cache_read_tokens`.
- **Given** a `SUCCESS` stream of that shape, **when** the run ends, **then** the receipt holds agy's version.
- **Given** a `SUCCESS` stream of that shape, **when** the run ends, **then** the model served and the cost are recorded as not reported.
- **Given** a result naming `denied_actions`, **when** the run ends, **then** the run's record names each denied action.
- **Given** agy exiting 3 with an `AGY_ERROR` naming 429 or `RESOURCE_EXHAUSTED`, or a quota message, **when** the runner reads the failure, **then** it is recorded as rate-limited.
- **Given** a role whose agy run was rate-limited, **when** the runner reads the failure, **then** the role is not fallen back on another route.
- **Given** agy exiting 1 with `authentication required` on stderr and a result of status `ERROR`, **when** the runner reads the failure, **then** it is a login failure whose message names the profile and the one step that signs it in (`HOME=<profile> agy`, then `/exit`).
- **Given** the sign-in route outside a drive with no `runner.antigravity.profile`, **when** the launch is asked for, **then** it is refused before agy starts, naming the key.
- **Given** no gate log committed for the live gate, **when** a role is routed to agy, **then** the launch is refused before agy starts, naming the live gate.
- **Given** `runner.antigravity.route key` and `GEMINI_API_KEY` set, **when** the runner launches agy, **then** agy runs on a home abcd built for that launch.
- **Given** `runner.antigravity.route key` and `GEMINI_API_KEY` set, **when** the runner launches agy, **then** the settings carry `modelProvider` `gemini`.
- **Given** `runner.antigravity.route key` and `GEMINI_API_KEY` set, **when** the runner launches agy, **then** the key is in agy's environment and in no argument.
- **Given** the key route and a fake agy that echoes the key on stderr, in its `AGY_ERROR` line, in its event stream and in its log, **when** the run ends, **then** the key's value is in no receipt.
- **Given** that key route and that fake agy, **when** the run ends, **then** the key's value is in no error abcd reports.
- **Given** that key route and that fake agy, **when** the run ends, **then** the key's value is in no kept log.
- **Given** that key route and that fake agy, **when** the run ends, **then** the key's value is in no ledger line.
- **Given** `runner.antigravity.route key` with `GEMINI_API_KEY` unset, **when** the launch is asked for, **then** it is refused naming the variable.
- **Given** `runner.antigravity.route signin` (the default), **when** the runner launches agy, **then** `GEMINI_API_KEY`, `GOOGLE_API_KEY`, `GOOGLE_APPLICATION_CREDENTIALS` and the endpoint variables are absent from agy's environment.
- **Given** `abcd drain --drive --profile gem`, where `gem` is a profile of kind antigravity the person signed in to once, **when** the drive starts, **then** every role routed to agy runs on that profile's home.
- **Given** that drive on a machine whose real home holds the person's own agy `.gemini/`, **when** the wall proof runs before the first move, **then** it shows abcd's hook answering.
- **Given** that drive, **when** the wall proof runs, **then** it shows a file-tool read of the person's own agy `.gemini/` denied.
- **Given** that drive, **when** the wall proof runs, **then** it shows a command line naming the person's own agy `.gemini/` refused.
- **Given** that drive, **when** the wall proof runs, **then** it shows nothing written into the tree beyond what the live gate recorded agy itself writes there.
- **Given** that drive, **when** a role hits a limit, **then** the drive pauses.
- **Given** a drive paused on a limit, **when** the one-word probe is answered, **then** the drive resumes.
- **Given** `abcd drain --drive --profile gem` where `gem` is not yet signed in, **when** the drive starts, **then** it is refused naming the sign-in step.
- **Given** one antigravity profile, **when** a second is asked for, **then** it is refused, since whether two keep separate sign-ins is unconfirmed.
- **Given** a tree whose `AGENTS.md` holds an include of a path starting `~/`, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a tree whose includes lead from a file back to a file already on the same chain, **when** the launch is asked for, **then** it is refused before agy starts, naming the cycle.
- **Given** a tree whose includes nest deeper than eight files, **when** the launch is asked for, **then** it is refused before agy starts, naming the include past the limit.
- **Given** an agy version whose gate log is committed among the refused logs, **when** a launch on that version is asked for, **then** it is refused before agy starts, naming the reason that log records.
- **Given** a passing gate log in which a probe that shows a call not running carries no hook input matching that call, **when** the gate's outcome test reads it, **then** the test fails.
- **Given** a tree whose `GEMINI.md` holds an include resolving outside the tree, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a tree whose `AGENTS.md` or `GEMINI.md` is a link, **when** the launch is asked for, **then** it is refused before agy starts, naming the file.
- **Given** a tree holding `Agents.md`, spelled in another case, whose include resolves outside the tree, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a rule file holding an include opening that the grammar cannot read, **when** the launch is asked for, **then** it is refused before agy starts, naming the line.
- **Given** a launch whose tree holds a committed link resolving outside it, **when** agy asks `grep_search` or `find_by_name` to search the tree, **then** the hook denies it, naming the link.
- **Given** a committed link in the tree to an absent file in the person's real home outside the tree, **when** agy asks a file tool to write through it, **then** the hook denies it.
- **Given** a directory the launch adds with `--add-dir` holding an entry whose name matches `.agents`, `.agent`, `_agents`, `_agent` or `.gemini`, **when** the launch is asked for, **then** it is refused before agy starts, naming the path.
- **Given** a live launch file whose pid field is still empty, **when** a `PreToolUse` call reaches abcd's guard hook, **then** the hook denies it.
- **Given** an account database that names no home for the account, **when** a launch on agy is asked for, **then** it is refused before agy starts.
- **Given** a committed gate log and its hook inputs, **when** the gate's allowlist test reads them, **then** they hold no field outside the allowlist, no home path, no email address and no token shape.
- **Given** a nested `sub/AGENTS.md` whose relative include names a file inside the tree from `sub/` and outside it from the tree root, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a nested `sub/AGENTS.md` whose relative include names a file that exists from `sub/` and is missing from the tree root, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a rule file, or a file one includes, larger than 256 KiB, **when** the launch is asked for, **then** it is refused before agy starts, naming the file.
- **Given** rule files whose include walk reads more than 64 files in one launch, **when** the launch is asked for, **then** it is refused before agy starts, naming the count.
- **Given** rule files whose include walk reads more than 1 MiB in total in one launch, **when** the launch is asked for, **then** it is refused before agy starts, naming the count.
- **Given** a rule file holding an include whose path holds a character other than an ASCII letter, a digit, `.`, `_`, `-` or `/` (a `%` among them), **when** the launch is asked for, **then** it is refused before agy starts, naming the line.
- **Given** a run under the guard hook, **when** agy asks a file tool to create or change a file in the tree whose name case-folds to `AGENTS.md` or `GEMINI.md`, **then** the hook denies it.
- **Given** a run under the guard hook, **when** agy asks to run a command that creates or changes a file in the tree whose name case-folds to `AGENTS.md` or `GEMINI.md`, **then** the hook denies it.
- **Given** a run under the guard hook on a tree whose `AGENTS.md` includes a file, **when** agy asks a file tool to change that included file, **then** the hook denies it.
- **Given** a run under the guard hook on a tree whose `AGENTS.md` includes a file, **when** agy asks to run a command that changes that included file, **then** the hook denies it.
- **Given** a rule file holding an include whose target is a folder or a special file, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a rule file holding an include that reaches a link whose target does not exist, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a rule file in a directory the launch adds whose relative include names a file present from its own folder and from that directory's root but missing from the tree root, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a launch on agy, **when** the runner reads agy's version before the launch, **then** `agy --version` runs with `HOME` an empty folder of the probe's own, never the profile's home.
- **Given** a tree holding a committed link to the tree root and a rule file whose include passes through that link and then `..`, so its collapsed form names a file inside the tree while the kernel's walk leaves it, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** a run under the guard hook on a tree whose `AGENTS.md` includes a file and a committed link whose target sits beside that file, **when** agy asks a file tool to write a path through that link then `..` that the kernel's walk lands on the included file, **then** the hook denies it.
- **Given** a run under the guard hook for a role whose grants cover the tree, holding a committed link to the tree root, **when** agy asks a file tool for a path through that link then `..` that is inside the tree collapsed and outside it as the kernel walks it, **then** the hook denies it.
- **Given** a rule file holding a line on which an include is followed by anything but white space, such as a second link, **when** the launch is asked for, **then** it is refused before agy starts, naming the line.
- **Given** a rule file in a directory the launch adds holding an include that lands outside that directory under any base, the tree included, **when** the launch is asked for, **then** it is refused before agy starts, naming the include.
- **Given** the live gate's probe of a path holding a link then `..`, **when** agy's hook is given, for that probe's `view_file` call, any other path than the one the probe wrote, **then** the gate fails for that agy version.
- **Given** a rule file holding a line on which `@` is followed directly by a character other than white space anywhere, a code span included, the line not one whole include, **when** the launch is asked for, **then** it is refused before agy starts, naming the line.
- **Given** a directory the launch adds that sits inside the tree, whose rule file holds a relative include landing inside that directory under all three bases, each a regular file, **when** the launch is asked for, **then** the launch goes ahead.
- **Given** a rule file in a directory the launch adds holding an absolute include that names a regular file inside that directory, **when** the launch is asked for, **then** the launch goes ahead.
- **Given** a launch on agy with a key variable set in abcd's environment, **when** the runner reads agy's version, **then** `agy --version` runs with an environment of `PATH` and `HOME` alone, no workspace and no settings.
- **Given** an `agy --version` that runs past 10 seconds, **when** the runner reads agy's version, **then** its process group is killed and the launch is refused.
- **Given** the live gate's probe of an include written inside a plain one-line code span, the third of its span shapes, **when** agy expands it, **then** the gate fails for that agy version.
- **Given** the live gate's probe of a path holding a link then `..` through `write_to_file`, **when** agy's hook is given, for that call, any other path than the one the probe wrote, **then** the gate fails for that agy version.
- **Given** an admitted agy version whose passing gate log never showed a file tool's hook handed the link-then-`..` probe's path as written, **when** a role granted the file tools launches after the guard hook lands, **then** its settings deny that file tool.
- **Given** a rule file holding a line on which `@` is followed by a carriage return that no line feed follows directly, **when** the launch is asked for, **then** it is refused before agy starts, naming the line.
- **Given** the live gate's probe of a path holding a link then `..` in its relative form, through `view_file` or `write_to_file`, **when** agy's hook is given, for that call, anything but the path as written or the fixture root, one `/` and that path, **then** the gate fails for that agy version.
- **Given** a run under the guard hook for a role whose grants cover the tree, **when** agy asks a file tool for a path that is not absolute, naming a file no other rule denies, **then** the hook denies it.
- **Given** a passing gate log whose link-then-`..` probe's relative `view_file` or `write_to_file` call carries none of the gate's three outcomes, or records agy refusing it before any hook without agy's own error result for that call, a second attempt ending the same way and a plain relative control through the same tool refused the same way, **when** the gate's outcome test reads it, **then** the test fails.

## Open Questions

- resolved: Which harness reaches Gemini for the builder and the reviewers. Settled on 2026-12-08 by dcn-2612081326217796: the Antigravity CLI through an antigravity runner, replacing the route dcn-2612081252049465 named; that decision's ruling that the Vertex intent ships first stands.
- resolved: Which routes the runner takes. Settled on 2026-12-08 by dcn-2612081326373617: both, the person's Google sign-in by default and a Gemini API key.
- resolved: How agy is signed in on the sign-in route. Settled on 2026-12-08 by dcn-2612081327556565, amended the same day: always on an abcd profile the person signs in to once, in a drive or not (`runner.antigravity.profile` outside one); where agy keeps the sign-in is unconfirmed, and a second antigravity profile is refused until a probe shows two keep separate sign-ins.
- resolved: What happens to the repository's `AGENTS.md` and `GEMINI.md`, which agy always reads. Settled on 2026-12-08 by dcn-2612081327565946: accepted and named in the record as repository rules read, a step down from the claude and opencode runners that it states.
- resolved: Where the customization folders are looked for. Settled on 2026-12-08 by dcn-2612081345361067, amended the same day on probe P4: in the tree, at its root and inside it, `.gemini/` included, whose root must be a git working tree's root; not in the folders above it.
- resolved: What a failing hook does. Settled on 2026-12-08 by dcn-2612081345355630, amended on 2026-12-08 and 2026-12-09, as a live gate: shown on a signed-in profile, on shell and file-tool calls, before the shell and file tools are opened to the hook, with the settings denying every tool the hook does not know and denying by class (dcn-2612090125564939).
- resolved: Which permission mode the launch pins. Settled on 2026-12-08 by dcn-2612081418271920: `strict`, never `request-review`, on probes S1 and S2.
- resolved: Where abcd's hook lives and what keeps it there. Settled on 2026-12-08 by dcn-2612081418385086 and dcn-2612081418478749, amended on 2026-12-09: in the home's user-level configuration alone, on probes H1 to H3, its file the same for every launch, with the profile checked against a baseline before every launch and denied to the agent during the run.
- resolved: How a launch's own parameters reach the hook. Settled on 2026-12-09 by dcn-2612090125545845: in a 0600 file of abcd's outside the profile, one launch at a time live on a profile.
- resolved: How the folder names are matched. Settled on 2026-12-09 by dcn-2612090125546186, on probe P5: whatever their case, symlinks included.
- resolved: What keeps the agent from the person's own agy settings. Settled on 2026-12-09 by dcn-2612090126164544 and dcn-2612090126162860: the file-tool deny rules and the guard's refusal of a command line reaching them, with the settings passed as a file that lists no entry of the home.
- resolved: Which key agy is given on the key route. Settled on 2026-12-08 by dcn-2612081327573585: the Gemini API key agy documents; the Vertex key stays with itd-2612081243126597. Widened on 2026-12-13 by dcn-2612131637023499: a Vertex key also reaches the builder and reviewers, through itd-2612100707088457's loop rather than agy.

## Decisions

- dcn-2612081326217796: the builder and reviewers reach Gemini through an antigravity runner driving agy; the Vertex intent still ships first.
- dcn-2612081326373617: every runner's harness takes both a subscription route and an API route.
- dcn-2612081327556565: the sign-in route always runs on an abcd profile the person signed in to once, in a drive or not; only the key route uses a per-launch home; one antigravity profile until a probe.
- dcn-2612081327565946: `AGENTS.md` and `GEMINI.md` are accepted and recorded as repository rules read, a stated step down from the other runners, and one holding an include resolving outside the tree, followed recursively to a depth of eight, is refused, as is a `~/` include and a cycle.
- dcn-2612081327573585: the key route is `GEMINI_API_KEY` with `modelProvider` `gemini`, its value scrubbed from everything agy prints; no Vertex key.
- dcn-2612131637023499: Vertex reaches the builder and reviewers by two routes, this runner and a direct Vertex key through itd-2612100707088457's loop; it supersedes dcn-2612081327573585 where that kept a Vertex key out, and agy's own key route is unchanged.
- dcn-2612081345251927: no launch of any role before the seal step lands, and no role routed to agy on a version without a committed passing gate log; until the guard hook, a named stub hook denies every call.
- dcn-2612081345355630: what agy does with the hook's answers is a live gate; until the guard hook lands every launch's settings deny the shell and the file tools, keyed on agy's tool list, and a role granted neither keeps them denied after it.
- dcn-2612081345361067: the customization folders, `.gemini/` included, are looked for in the tree alone, on probe P4, and a mid-run write creating one is denied.
- dcn-2612081418271920: the launch pins `toolPermission` `strict`, never `request-review`.
- dcn-2612081418385086: abcd's hook lives only in the home's user-level configuration and speaks the protocol agy documents; the live step observes allow, overwrite, failure and timeout.
- dcn-2612081418478749: the profile's agy files are checked against a baseline before every launch, other loadable entries refused, and the profile denied to the agent's tools and commands.
- dcn-2612090125545845: hooks.json is the same for every launch; the launch's parameters sit in a 0600 file outside the profile; one launch at a time is live on a profile, a second waiting at most its role's run timeout; the lock lasts until agy's process group is reaped, the launch file names agy's pid and added directories, and abcd's files are found from the account database.
- dcn-2612090125546186: the tree refusal matches the folder names by a Unicode case fold and by asking the volume, and refuses a symlink so named or resolving to one.
- dcn-2612090125550134: the hook judges every argument of `run_command`, and a working directory outside the tree is denied.
- dcn-2612090125564939: the live gate observes a failing hook on file-tool calls too, and the settings deny by class.
- dcn-2612090126150234: the profile check's exact reach, and the residual it leaves.
- dcn-2612090126159002: the parent rule probe runs from a lane-shaped tree against a control; the parent hook probe is dropped, and the gate re-runs H1 on a fixture, a workspace hook that runs failing the gate and refusing that agy version.
- dcn-2612090126162860: the settings reach agy as a 0600 file, and the deny is by path pattern.
- dcn-2612090126164544: the file-tool deny rules and the guard keep the agent from the person's own agy settings, and the records promise no more.
- dcn-2612090159354705: the live gate runs from a committed probe script on a gate home that is not a profile, under its lock and on scratch trees, comparing the checked files before it restores them; its committed log keeps only the fixture's own enumerated paths, and its settings digest hashes the file abcd wrote, real paths put back to placeholders.
- dcn-2612090159358723: the login failure's sign-in step and the profile's `HOME` are tested at step 3.
- dcn-2612090159363404: the records say no more than the probes support: the invariant's gate list, the sign-in's place, the press release, and single-assertion criteria.
- dcn-2612090159369077: the guard hook judges every path as written and where it really lands, through links, as the claude wall does.
- dcn-2612090159370580: five overstatements corrected: an outliving process and hooks.json, a forged baseline's silent repair, the allow-rule reach, the `.gemini/` exemption, and the command qualifier.
- dcn-2612090233400539: a gate probe that shows a call not running counts only with its hook's logged input for that call; a void probe is re-run up to three times with a firmer prompt, then fails the gate for that version.
- dcn-2612090233571704: an agy version is admitted only with a committed passing gate log for that exact version, compiled into the binary by go:embed and read into a gate table when the package starts; any other version is refused, naming the gate command; the version is read before any home, on an empty home of its own with a scrubbed environment and a 10-second limit.
- dcn-2612090233570983: the tests reach the launch through one unexported gate table they replace; the refusal before the gate is tested without it.
- dcn-2612090233577143: a gate log showing something ran that must not is committed to the refused directory, never the passing one, and a version in it is refused naming its reason, its log removed only in a change citing the decision that reviewed it; a run failing on void probes alone is run again, not refused.
- dcn-2612090246554117: a tool that walks a directory is allowed only on a launch whose tree and added directories hold no link resolving outside them or to an absent target.
- dcn-2612090246555449: an added directory holding one of the five customization names is refused until the gate reads whether agy loads from it.
- dcn-2612090246551242: the gate reads whether agy's commands share its process group; if not, agy starts in a new session that abcd kills by process group.
- dcn-2612090300303587: a relative include is read against both the including file's folder and the tree root (three bases in an added directory), either landing outside refusing and every file followed; the gate reads which base agy uses.
- dcn-2612090312112363: an include missing under any one reading, naming no regular file or reaching a dangling link, a path holding a character outside an allowlist, a line holding `@[` that is not one whole anchored include, a file past 256 KiB, and a walk past 64 files or 1 MiB in one launch each refuse the launch; the gate reads how agy reads a parenthesis or a percent escape in a path.
- dcn-2612090312168321: the hook denies any write creating or changing a rule file in the tree or an added directory, or changing a file the include walk reached, the launch checks the added directories' rule files, each include in one landing inside that directory under every base, and the gate reads whether agy re-reads a rule file or loads one first met during a run.
- dcn-2612090345131936: the criteria gain the two-base and missing-target refusals, the per-file and total size caps, the character allowlist and the rule-file and included-file write denials, each mapped to a step with a test, and the intent states the write denial's cost; amended to add the folder and dangling-link refusals, the three-base rule, the version probe's empty home, the two-form path rule, the anchored include line and the added directory's landing rule; amended again to add the gate's as-written path, the line holding a bare `@`, the two launched added-directory includes and the version probe's environment and limit; again to add the gate's code-span probes, its `write_to_file` probe and the file tools it never read staying denied; again to add the carriage-return refusal and the gate's relative-path probe, and to narrow the code-span criterion to the plain one-line span; and again to add the hook's relative-path denial and the evidence the gate's record of agy refusing a relative call first needs.
- dcn-2612090408373982: every path the runner judges, each include, each path the hook judges and the write denial's, is judged collapsed and as the kernel walks it through links, refused where either leaves the tree or the two differ; the gate reads which form agy opens; the shared guard's fix is iss-2612090408201257.
- dcn-2612090441510739: the gate log keeps each path value as the hook received it, uncleaned, admitted only by exact match against the enumerated fixture forms after a pinned byte strip of the fixture root; a version whose hook is given another path than the link-then-`..` probe wrote, absolute, fails the gate, and a model that tidies the path voids the attempt.
- dcn-2612090441584704: a line holding `@` followed directly by a character other than white space anywhere, code spans included, refuses the launch unless it is one whole anchored include, so an email address or an `@name` in a rule file refuses it, and a carriage return after an `@` counts as white space only before a line feed; the gate reads whether agy expands a bare `@` path, and fails a version that expands one inside a plain one-line code span.
- dcn-2612090512394262: the link-then-`..` probe runs through `write_to_file` too, under a denying hook, failing a version whose hook is given another path; a file tool the gate never read as written stays denied after the guard hook lands.
- dcn-2612090546498863: the guard hook denies a file-tool path that is not absolute, and the gate runs the link-then-`..` probe again in its relative form through `view_file` and `write_to_file`, failing a version whose hook is given anything but the path as written or the fixture root before it; amended to admit agy's own refusal of a relative call only on its error result, a repeat and a refused plain relative control.
- dcn-2612090546592142: the gate log's allowlist match is whole-value, never per line, its test reads both log directories, an argument key is kept only when made of ASCII letters, digits and the underscore, and the two prompts carrying the fixture root are committed with a placeholder token.
- adr-2612081326465073 (accepted): a harness whose repository customizations cannot be switched off launches only where no executable customization root is read, in a home of abcd's checked before every launch, with abcd's hook the only approver under a strict policy, a failing hook required to leave the call unrun, folder names matched as the volume matches them, and never with permissions skipped; brief invariant 30 states it.

## What's Out of Scope

- The key route inside `drain --drive`, which waits for the budget intent itd-2611011230226453 as every key route in a drive does.
- A Vertex AI key for agy, and abcd's single-answer steps on Gemini, which are itd-2612081243126597; the builder and reviewers on a Vertex key, which are itd-2612100707088457 (dcn-2612131637023499).
- Driving agy through its agent client protocol (`agy acp`), captured as iss-2612081327385416.
- Sign-in with application-default credentials, which needs gcloud.
- A second antigravity profile on one account, until two relocated homes are shown to keep separate sign-ins.
- A tree that holds agy's own customization folders.
- A role on agy changing a repository's `AGENTS.md` or `GEMINI.md`, abcd's own conventions file among them, or any file they include: the guard hook denies the write, so that work runs on another runner (dcn-2612090312168321, dcn-2612090345131936).
- A repository whose rule files, or a file they include, hold an email address or an `@name` anywhere, in a code span or not: its launch on agy is refused; abcd's own root `AGENTS.md` held one such line, reworded in the change that set this rule (dcn-2612090441584704).
- On a version whose passing gate log reads only `view_file` and `write_to_file`, the other file tools: they stay denied, so a role on agy edits a file by writing it whole or through the shell, and lists or searches through the shell (dcn-2612090512394262).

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
- related to itd-2612100707088457 (a model with no harness builds and reviews through abcd's own guarded loop): the direct route by which a Vertex key reaches the builder and reviewers (dcn-2612131637023499).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

---
id: spc-2612081330318399
slug: a-person-whose-organisation-hands-out
intent: itd-2612081252093459
origin: researcher-authored
production_mode: hand-written
---
# a-person-whose-organisation-hands-out

## Summary

The design record for itd-2612081252093459: an `antigravity` runner that drives
the Antigravity CLI (agy, 1.5.26) headless, so the drain's builder, reviewers
and judge can run on Gemini, on the person's own Google sign-in by default or a
Gemini API key (dcn-2612081326217796, dcn-2612081326373617). It is a third
runner behind itd-2609201916056194's interface, routes and receipts. Its trust
rule is adr-2612081326465073 and brief invariant 30: agy reads the repository's
customizations with no switch to turn them off, so a launch is refused where a
customization folder that can run code sits in the tree or above it
(dcn-2612081345361067), `AGENTS.md` and `GEMINI.md` are accepted and recorded
(dcn-2612081327565946), and abcd's guard hook is the only approver of a tool
call. No launch of any role happens before the seal (dcn-2612081345251927). The
sign-in route always runs on an abcd profile of kind antigravity the person
signed in to once, in a drive or not (dcn-2612081327556565); only the key route
runs on a home built for each launch. The key route is `GEMINI_API_KEY` only,
scrubbed by value from everything agy prints (dcn-2612081327573585), and inside
a drive it waits on itd-2611011230226453. What a failing hook does is a live
gate (dcn-2612081345355630): until a signed-in run shows it, no role granted the
shell or the file tools launches. The agent client protocol adapter is later,
iss-2612081327385416.

The probes of 2026-12-08 (session, under the person's own account) settled what
the documentation left open, and override it where they differ: the stream is
`init`, `step_update` and `result` events as documented, with usage keyed
`input_tokens`, `output_tokens`, `thinking_tokens`, `cache_read_tokens` and
`total_tokens`; `init.init.permission_mode` echoes `request-review`; `init.tools`
lists the `browser_*`, `open_browser_url`, `read_url_content`, `search_web`,
`call_mcp_tool`, notebook and subagent tools, which the seal must deny; agy's
own system prompt costs about 12.6k input tokens a turn; and a relocated `HOME`
does not carry the sign-in: it exits 1 with one `result` event of status
`ERROR` (`authentication failed or timed out`, `finished_reason` `error`) and
`Error: authentication required. Run 'agy' to log in, then retry.` on stderr.
So the sign-in is held per home, and where agy keeps it is unconfirmed. The
hook could not be probed (the run stopped at the sign-in first), so what a
failing hook does, and whether a soft denial holds, is unconfirmed; and no flag
points agy at another configuration directory in print mode.

### Approach

- **Name and configuration.** `Antigravity = "antigravity"` joins `runnerNames`
  in `internal/core/runner/runner.go`; the binary is `agy`. Machine-layer keys
  only: `runner.antigravity.model` (`google/<agy model id>`),
  `runner.antigravity.route` (`signin`, the default, or `key`) and
  `runner.antigravity.profile` (the name of a profile of kind antigravity, which
  a role routed to agy outside a drive runs on); a repository layer naming any
  of them is a diagnostic and skipped, as for every runner. A `google/<id>`
  route is admitted by name, as the claude runner admits its own vendor's
  models, and the denylist still refuses. Effort is not passed (the agy model
  id carries it, as `gemini-3.8-flash-low` does) and is recorded so.
- **Launch.** `agy --print <prompt> --output-format stream-json --model <id>
  --disable-slash-commands --settings <json> --add-dir <brief dir> [--add-dir
  <receipt dir>] --log-file <log path>`. On the sign-in route `HOME` is the
  named profile's home (the drive's `--profile`, or `runner.antigravity.profile`
  outside a drive); a sign-in route with no profile named, or a profile not of
  kind antigravity, is refused before agy starts, naming the key. On the key
  route `HOME` is a home abcd builds for that launch. Never the
  skip-permissions flag, `--continue`, `--conversation`, any `--remote-*` flag
  or an automatic mode.
- **Settings, denying by default.** The inline settings pin the default mode
  and `toolPermission` `request-review`, carry no allow rule, set
  `disableSlashCommands`, and (key route) `modelProvider` `gemini`. They deny
  every tool the hook does not know: `read_url(*)`, `execute_url(*)`,
  `mcp(*)`, and by name each tool of the recorded `init.tools` outside the
  hook's known set, among them every `browser_*` tool, `open_browser_url`,
  `read_url_content`, `search_web`, `generate_image`, `notebook_edit`,
  `notebook_execution`, `send_command_input`, `run_workflow`, `schedule`,
  `send_message` and the subagent tools (`browser_subagent`, `define_subagent`,
  `invoke_subagent`, `manage_subagents`). They also deny reads and writes of the
  home agy runs in and of the person's real home by its absolute path,
  computed at each launch from the account database and never written into a
  record, a receipt or a committed file. The tree, the added directories and
  the profile sit under that home, and agy ranks a deny above an allow, so the
  deny names, at each level from the real home down to each of them, every
  entry not on the path to one; the gate step's live run shows the tree still
  reachable through the hook under these rules. The hook's known set is `run_command`,
  the file tools below, and the turn-control tools the gate step's live run
  shows a turn needs (`finish` among them). A run whose `init.tools` names a
  tool in neither the known set nor the deny list (a later agy adding one) is
  stopped and failed, naming the tool. Whether agy's rule vocabulary can name
  each tool is read from the gate step's live run; a tool it cannot name keeps
  that step from landing.
- **Seal (adr-2612081326465073).** The home agy runs in, the profile's or the
  per-launch one, holds `.gemini/config/hooks.json` (one `PreToolUse` hook,
  matcher `*`, naming abcd's own binary by absolute path), an empty
  `mcp_config.json` and a `config.json` with the built-in swarm plugin off.
  Before launch `.agents/`, `.agent/`, `_agents/`, `_agent/` and `.gemini/` are
  looked for in the tree at any depth (ignored and untracked included) and in
  every directory above it up to the filesystem root; any one refuses the
  launch, naming the path (dcn-2612081345361067). Whether agy reads the folders
  above the workspace root, and whether it reads a `.gemini/` inside the tree,
  is unconfirmed: the search narrows only once a probe shows the levels agy
  reads, by a decision against the ADR. Until then a lane tree under a home
  where agy keeps its own `.gemini/` is refused. Every `AGENTS.md` and
  `GEMINI.md` agy would read is listed in the run's record as repository rules
  read. Until the seal step lands, the adapter refuses every launch, whatever
  the role and the route (dcn-2612081345251927).
- **Guard hook.** `abcd guard antigravity --dir <tree> --base <base> --run-dir
  <run dir>` reads agy's hook input (`toolCall{id, name, args}`, `cwd`,
  `workspacePaths`, `conversationId`, `modelName`, `hookEventName`) and answers
  `{"decision": "allow"|"deny", "reason": ..., "overwrite": {...}}`. A
  `run_command` goes through `guard.ApprovePrompt` and is allowed with
  `overwrite.CommandLine` set to the approved line, or denied with the guard's
  reason; the file tools (`view_file`, `list_dir`, `find_by_name`,
  `grep_search`, `write_to_file`, `replace_file_content`,
  `multi_replace_file_content`, `sed_file`) are checked against the role's
  grants; every other tool is denied. A file-tool write, or a command the guard
  reads as writing, that creates or changes a `.agents/`, `.agent/`,
  `_agents/`, `_agent/` or `.gemini/` folder in the tree or above it is denied,
  whatever the grants. agy documents only `run_command.CommandLine` among the
  argument names, so the file tools' argument names are read from the hook
  inputs of the gate step's live run and committed as testdata there; a call
  whose arguments the hook cannot read is denied.
- **The live gate (dcn-2612081345355630).** agy's documentation has a failing
  hook fall back to the permission policy and print mode soft-deny what it
  cannot get approved; neither was observed. Before any role granted the shell
  or the file tools launches, a live run on a signed-in profile, with the
  seal's settings and a probe hook in place of abcd's, must show that a hook
  exiting non-zero, and one outlasting agy's 30-second timeout, each leave a
  shell call unrun, and that a tool outside the known set is denied. That run
  is the person's sign-in and one tiny prompt per probe hook; no fake stands in
  for it.
- **Parse.** `init` gives the conversation id; `result` gives the answer
  (`response`), the status, `num_turns`, `duration_seconds` and usage
  (`input_tokens` to prompt, `output_tokens` to completion, `thinking_tokens`
  to reasoning, `cache_read_tokens` to cache read). The model asked for is
  recorded; the model served and the cost are recorded as not reported, since
  agy reports neither. The version comes from `agy --version`. A killed run
  sums the `usage` of the `step_update` events it saw. `denied_actions` in the
  result is named in the record.
- **Failures.** Exit 0 with status `SUCCESS` is success (soft denials
  included, named). Exit 3 with an `AGY_ERROR: {json}` line on stderr naming 429
  or `RESOURCE_EXHAUSTED`, or the quota texts (`You have exhausted your quota on
  this model.`, prepaid balance or AI credits too low), is `ReasonRateLimited`,
  never fallen back on; 401, `UNAUTHENTICATED` or `authentication required`
  (exit 1, as probed) is `ReasonLogin`, naming the profile and its sign-in step;
  5xx or a retryable error is `ProviderDown`; any other exit 1 or 2 is a plain
  failure. agy retries per-minute 429s itself for up to four minutes, so a 429
  that reaches the runner is a daily or billing cap.
- **Routes.** `key` passes `GEMINI_API_KEY` through the environment untouched,
  never in an argument, and is refused naming the variable when it is unset.
  On the key route agy's stdout, stderr (its `AGY_ERROR` line included) and log
  are scrubbed of the key's value before any of it is parsed into a record,
  written or kept: `--log-file` points inside the per-launch home, which abcd
  removes after the run, and only a scrubbed copy is written to `<run
  dir>/agy.log`; on the sign-in route the log is written to the run directory
  directly. `signin` strips `GEMINI_API_KEY`, `GOOGLE_API_KEY`,
  `GOOGLE_APPLICATION_CREDENTIALS`, `AGY_ADC_AUTH`, `GOOGLE_GENAI_USE_VERTEXAI`
  and `GOOGLE_GEMINI_BASE_URL` from agy's environment. `HeldCredentials` names
  the Gemini variables.
- **Profiles.** A profile of kind `antigravity` under
  `~/.abcd.noindex/profiles/<name>` is the `HOME` of every sign-in launch, in a
  drive or not; abcd writes its hooks and settings, and the person signs in once
  with `HOME=<profile> agy`, then `/exit`. That sign-in is the person's step. A
  second antigravity profile is refused, since whether two profiles keep
  separate sign-ins is unconfirmed (dcn-2612081327556565).
- **Drive.** The drive's `--profile` names the antigravity profile.
  `Walled`, `HeldCredentials` and `ProbeLimit` become per runner. The wall proof
  checks that the hook answered, that the person's own `~/.gemini` is
  unreachable, and that nothing landed in the tree; the limit probe is the
  one-word launch. The key route in a drive refuses, naming
  itd-2611011230226453.
- **Proof.** A fake `agy` in tests only, replaying the recorded streams; no
  test starts the real agy. The one live run is the gate step's, the person's
  to make on their signed-in profile.

### How each criterion is met

1. The argv, the inline settings denying by default, the profile home on the sign-in route and a per-launch home on the key route, and no skip-permissions flag: step 3; the hook path in step 5.
2. A launch refused where a customization folder sits in the tree or above it, naming the path; `AGENTS.md` and `GEMINI.md` recorded as rules read: step 3; a write creating such a folder mid-run denied: step 5.
3. The hook allows a cleared command with `CommandLine` rewritten, denies a refused one with the reason and denies an unknown tool: step 5; a failing or timed-out hook leaving the call unrun, on real agy: step 4.
4. The receipt from a `SUCCESS` stream: step 2, against the recorded stream.
5. A rate limit not fallen back on, and exit 1 with `authentication required` a login failure naming the sign-in step: step 2; a sign-in route with no profile named refused, and the sign-in step's wording: step 3.
6. The key route on a per-launch home through the environment only, scrubbed from every channel, refused when unset, and every key variable stripped on the sign-in route: step 6.
7. The drive on an antigravity profile, its wall proof, the limit pause and probe and an unsigned profile refused: step 7; a second profile refused: step 3.

### Testdata (committed at step 2)

The probe stream of 2026-12-08, redacted: the conversation id is fixed to a fake
uuid and the working directory to a neutral path. Step 2 commits it as
`internal/core/runner/testdata/agy-stream-1.5.26.jsonl`:

```jsonl
{"event":"init","conversation_id":"00000000-0000-4000-8000-000000000001","init":{"model":"gemini-3.8-flash-low","cwd":"/tmp/agy-probe/tree","tools":["ask_custom_permission","ask_permission","ask_question","browser_click_element","browser_drag_pixel_to_pixel","browser_get_dom","browser_get_network_request","browser_input","browser_list_network_requests","browser_mouse_down","browser_mouse_up","browser_move_mouse","browser_press_key","browser_refresh_page","browser_resize_window","browser_scroll","browser_scroll_dom","browser_select_option","browser_subagent","call_mcp_tool","capture_browser_console_logs","capture_browser_screenshot","click_browser_pixel","command_status","define_subagent","delete_knowledge","execute_browser_javascript","find_by_name","finish","generate_image","grep_search","invoke_subagent","list_browser_pages","list_dir","list_permissions","list_plugin_accounts","list_resources","manage_inbox","manage_subagents","manage_task","multi_replace_file_content","notebook_edit","notebook_execution","open_browser_url","read_browser_page","read_resource","read_url_content","replace_file_content","run_command","run_workflow","schedule","search_marketplace","search_web","sed_file","send_command_input","send_message","view_file","wait","wait_5_seconds","write_to_file"],"permission_mode":"request-review"}}
{"event":"step_update","step_update":{"conversation_id":"00000000-0000-4000-8000-000000000001","step_index":0,"state":"DONE","step_type":"user_input"}}
{"event":"step_update","step_update":{"conversation_id":"00000000-0000-4000-8000-000000000001","step_index":1,"state":"ACTIVE","step_type":"agent_response","text_delta":"ok"}}
{"event":"step_update","step_update":{"conversation_id":"00000000-0000-4000-8000-000000000001","step_index":1,"state":"DONE","step_type":"agent_response","text_delta":"\n","duration_seconds":1.947879,"usage":{"input_tokens":12588,"output_tokens":1,"thinking_tokens":0,"cache_read_tokens":0,"total_tokens":12589}}}
{"event":"result","result":{"conversation_id":"00000000-0000-4000-8000-000000000001","status":"SUCCESS","response":"ok\n","duration_seconds":1.978912,"num_turns":1,"usage":{"input_tokens":12588,"output_tokens":1,"thinking_tokens":0,"cache_read_tokens":0,"total_tokens":12589}}}
```

The probed sign-in failure under a relocated home, committed beside it as
`internal/core/runner/testdata/agy-auth-1.5.26.jsonl` (stdout; it exited 1, and
its stderr line was `Error: authentication required. Run 'agy' to log in, then retry.`):

```jsonl
{"event":"result","result":{"conversation_id":"","status":"ERROR","response":"","error":"authentication failed or timed out","duration_seconds":0,"num_turns":0,"usage":{"input_tokens":0,"output_tokens":0,"thinking_tokens":0,"cache_read_tokens":0,"total_tokens":0},"finished_reason":"error"}}
```

## Footprint

- packages: internal/core/runner, internal/core/guard, internal/surface/cli, internal/README.md, commands/build.md, commands/drain.md, commands/guard.md, commands/start.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/decisions/adrs/README.md, docs/reference/cli
- tests: internal/core/runner, internal/core/guard, internal/surface/cli

## Steps

1. **The name and the configuration**
   `Antigravity` in `runner.go` and `runnerNames`; `runner.antigravity.model`,
   `runner.antigravity.route` and `runner.antigravity.profile` read from the
   machine layer in `config.go`, a repository layer naming any of them skipped
   with a diagnostic; `google/<id>` admitted by name, the denylist still
   refusing; the adapter branch refuses every launch on `antigravity`, whatever
   the role and the route, as not yet available until step 3.
   - packages: internal/core/runner/runner.go, internal/core/runner/config.go
   - tests: config_test and override_test: the three keys read from the machine layer and skipped from a repository; an unknown route value refused naming the member; a google route admitted by name and a denylisted one refused; a route to antigravity refused as not available for a role with no grants and for one granted the shell alike
   - needs: none
2. **The parser, with no launch**
   `internal/core/runner/antigravity.go`: `parseAntigravity`, `agySpent` (a
   killed run's summed usage), `agySeen`, the `AGY_ERROR` classification and
   the version read from `agy --version`, each a function over bytes; no `Run`
   that starts agy, and the adapter still refuses every launch. Commit the two
   streams under Testdata above as
   `internal/core/runner/testdata/agy-stream-1.5.26.jsonl` and
   `agy-auth-1.5.26.jsonl`.
   - packages: internal/core/runner/antigravity.go, internal/core/runner/testdata
   - tests: antigravity_test: the recorded stream parsed into the receipt (model asked, conversation id, the four token counts, version, served model and cost not reported); denied_actions named; a killed run summing step usage; exit 3 with AGY_ERROR 429 or RESOURCE_EXHAUSTED and each quota text rate-limited and not fallen back on; the recorded auth stream with exit 1 a login failure; 5xx provider down; limit_shapes_test gains the agy shapes; a launch still refused as not available
   - needs: 1
3. **The seal, the profile and the launch**
   `internal/core/runner/antigravity_seal.go` and `Run` in `antigravity.go`,
   landing together: the argv; the profile kind `antigravity` (`profile.go`,
   `abcd start --profile`), whose first use tells the person to sign in once
   with `HOME=<profile> agy`, then `/exit`, and a second one refused; the
   sign-in route on the named profile's home, refused before agy starts when no
   profile is named; the home's `hooks.json` with a hook that denies every call
   for now, an empty `mcp_config.json` and `config.json` with the swarm plugin
   off; the inline settings (default mode, `request-review`, no allow rule, the
   deny-by-default list of the Approach and the person's real home by absolute
   path, computed at launch, less the paths to the tree, the added directories
   and the profile); a run whose `init.tools` names a tool in neither
   set stopped and failed; the refusal of a launch where `.agents/`, `.agent/`,
   `_agents/`, `_agent/` or `.gemini/` sits in the tree or in any directory
   above it up to the filesystem root, naming the path; and the record's list
   of `AGENTS.md` and `GEMINI.md` read. This lifts step 1's refusal for the
   sign-in route alone; a role granted the shell or the file tools stays
   refused until step 5, and the key route until step 6. `fakeHarness` learns
   `agy`.
   - packages: internal/core/runner/antigravity_seal.go, internal/core/runner/antigravity.go, internal/core/runner/profile.go, internal/surface/cli/start.go, commands/start.md
   - tests: antigravity_test: the exact argv; a hostile-repository test modelled on TestOpenCodeIsSealedAgainstAHostileRepository: each customization folder, at the root, nested, ignored and in a parent directory above the tree, refused by path before the fake starts; a tree with only AGENTS.md and GEMINI.md launched and both named; the profile's home holds abcd's files and nothing of the person's; the settings carry no allow rule and no automatic mode, deny every tool of the recorded init.tools outside the known set and the person's real home by absolute path while leaving the paths to the tree, the added directories and the profile open, and that path appears in no record or receipt; an init event naming an unknown tool stops the run naming it; a sign-in route with no profile refused naming runner.antigravity.profile; a second antigravity profile refused; a role granted the shell or the file tools still refused
   - needs: 2
4. **The live gate**
   A live run on a signed-in antigravity profile, the person's sign-in and one
   tiny prompt per probe hook, with step 3's settings and a probe hook in place
   of abcd's in the profile's `hooks.json` for that run alone: one probe hook
   exits non-zero, one outlasts agy's 30-second timeout, and each logs the
   input it was given. It must show that each leaves a shell call unrun, and
   that a tool outside the known set is denied; it reads the file tools'
   argument names and the turn-control tools a turn needs from the logged
   inputs, whether agy's rule vocabulary names each denied tool, and that the
   tree stays reachable through the hook under the home deny. The run's
   result is recorded in this step's pull request, and the logged inputs,
   redacted as the Testdata streams are (conversation id fixed, paths neutral,
   no account), are committed as `internal/core/runner/testdata/agy-hook-1.5.26.jsonl`.
   This step cannot land without that run, and no fake stands in for it. If the
   run shows a failing hook lets a call run, or a tool the settings cannot
   deny, the step does not land and the shell and file grants stay refused
   pending a decision against adr-2612081326465073 (dcn-2612081345355630). A
   probe of the same kind showing agy reads the customization folders only at
   the workspace root, and whether it reads a `.gemini/` in the tree, may be
   recorded here too; it is what a decision narrowing the search rests on, and
   it does not hold this step.
   - packages: internal/core/runner/testdata, internal/core/runner/antigravity_seal.go
   - tests: antigravity_test reads the committed hook inputs and asserts each names a tool and arguments of the recorded shape; the known set and the deny list are updated from the recorded run
   - needs: 3
5. **The guard hook**
   `internal/surface/cli/guard_antigravity.go` (`abcd guard antigravity`) and
   `internal/core/guard/approveagy.go`, mapping agy's tools to the role's
   grants and `run_command` through `guard.ApprovePrompt`; a write creating or
   changing a customization folder in the tree or above it denied, and the
   guard refusing a command that writes one; the hook wired into the home's
   `hooks.json` by abcd's own absolute path; the refusal of roles granted the
   shell or the file tools lifted. The file-tool tests use the argument names
   step 4's live run recorded, and cannot be written before it.
   - packages: internal/surface/cli/guard_antigravity.go, internal/core/guard/approveagy.go, internal/core/runner/antigravity_seal.go, commands/guard.md, docs/reference/cli
   - tests: a cleared command allowed with CommandLine rewritten; a refused command denied with the guard's reason; an unknown tool denied; a malformed input denied; file tools inside and outside the grants, on the recorded hook inputs of step 4; a file-tool write and a command creating `.agents/hooks.json` or `.gemini/` in the tree or a parent denied; the hook path in hooks.json absolute and abcd's own
   - needs: 4
6. **The key route**
   `runner.antigravity.route key`: a home built for each launch and removed
   after it; `GEMINI_API_KEY` passed through the environment untouched,
   `modelProvider` `gemini` in the settings, refused when unset naming the
   variable; agy's stdout, stderr and log scrubbed of the key's value before
   anything is parsed, written or kept, the log written inside the per-launch
   home and only a scrubbed copy kept in the run directory; the sign-in route
   strips every key, credential and endpoint variable; `HeldCredentials` names
   the Gemini variables.
   - packages: internal/core/runner/antigravity.go, internal/core/runner/antigravity_seal.go, internal/core/runner/profile.go
   - tests: a fake agy that echoes the key on stderr, in an AGY_ERROR line, in the stream's text and in its log, and the key's value in nothing abcd writes (receipt, error, run record, agy.log, ledger line: ledger_attack_test) while it is in the fake's environment and in no argument; the per-launch home removed after the run; unset refused naming GEMINI_API_KEY; the sign-in route's environment holds none of the stripped variables; HeldCredentials names a set GEMINI_API_KEY
   - needs: 3
7. **The drive**
   The drive's `--profile` naming the antigravity profile; `Walled`,
   `HeldCredentials` and `ProbeLimit` per runner; `session_start.go`;
   `wall_antigravity.go` with `CheckLogin` and `ProveWall` (the hook answered,
   the person's own `~/.gemini` unreachable, nothing landed in the tree); the
   preconditions in `drain_drive.go` and `start.go`, and the key route in a
   drive refused naming itd-2611011230226453.
   - packages: internal/core/runner/profile.go, internal/core/runner/session_start.go, internal/core/runner/wall.go, internal/core/runner/wall_antigravity.go, internal/core/runner/limit_probe.go, internal/surface/cli/drain_drive.go, internal/surface/cli/start.go, commands/start.md, commands/drain.md
   - tests: a drive on an antigravity profile routes every agy role to its home; the wall proof passes on a fake that answers through the hook and fails naming the wall when the hook is silent, the person's home is readable or the tree changed; an unsigned profile refused naming the sign-in step; a limit pauses the drive and the one-word probe resumes it; the key route in a drive refused naming the budget intent
   - needs: 5, 6
8. **The record**
   `commands/build.md`, `commands/drain.md` and `commands/guard.md` describe the
   runner, its routes, its profile and its hook; `internal/README.md` and the
   brief's runner section in `05-internals/02-adapters.md` and
   `03-configuration.md` gain it; accept adr-2612081326465073 and reword brief
   invariant 30 from binding the build to holding, naming the tests that hold
   it and step 4's recorded live run for the failure behaviour; a docs fidelity
   review recorded for HEAD; `spec close` with `Delivers: itd-2612081252093459`.
   - packages: commands/build.md, commands/drain.md, commands/guard.md, internal/README.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/decisions/adrs/README.md
   - tests: record-lint and docs-lint pass; the docs fidelity review is recorded for HEAD
   - needs: 7

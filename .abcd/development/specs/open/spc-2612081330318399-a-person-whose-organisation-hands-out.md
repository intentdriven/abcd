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
customizations with no switch to turn them off, so a tree holding an executable
customization folder is refused, `AGENTS.md` and `GEMINI.md` are accepted and
recorded (dcn-2612081327565946), and abcd's guard hook is the only approver of a
tool call. A drive profile is signed in once by the person and keeps agy's own
keychain sign-in (dcn-2612081327556565); the key route is `GEMINI_API_KEY` only
(dcn-2612081327573585), and inside a drive it waits on itd-2611011230226453. The
agent client protocol adapter is later, iss-2612081327385416.

The probes of 2026-12-08 (session, under the person's own account) settled what
the documentation left open, and override it where they differ: the stream is
`init`, `step_update` and `result` events as documented, with usage keyed
`input_tokens`, `output_tokens`, `thinking_tokens`, `cache_read_tokens` and
`total_tokens`; `init.init.permission_mode` echoes `request-review`; `init.tools`
lists the `browser_*`, `open_browser_url`, `read_url_content`, `search_web`,
`call_mcp_tool` and subagent tools, which the seal must deny; agy's own system
prompt costs about 12.6k input tokens a turn; and a relocated `HOME` does not
carry the sign-in: it exits 1 with one `result` event of status `ERROR`
(`authentication failed or timed out`, `finished_reason` `error`) and
`Error: authentication required. Run 'agy' to log in, then retry.` on stderr.
The hook could not be probed (the run stopped at the sign-in first), and no
flag points agy at another configuration directory in print mode.

### Approach

- **Name and configuration.** `Antigravity = "antigravity"` joins `runnerNames`
  in `internal/core/runner/runner.go`; the binary is `agy`. Machine-layer keys
  only: `runner.antigravity.model` (`google/<agy model id>`) and
  `runner.antigravity.route` (`signin`, the default, or `key`); a repository
  layer naming either is a diagnostic and skipped, as for every runner. A
  `google/<id>` route is admitted by name, as the claude runner admits its own
  vendor's models, and the denylist still refuses. Effort is not passed (the agy
  model id carries it, as `gemini-3.8-flash-low` does) and is recorded so.
- **Launch.** `agy --print <prompt> --output-format stream-json --model <id>
  --disable-slash-commands --settings <json> --add-dir <brief dir> [--add-dir
  <receipt dir>] --log-file <run dir>/agy.log`, with `HOME` the sealed home of
  the launch or the drive profile. Never the skip-permissions flag,
  `--continue`, `--conversation`, any `--remote-*` flag or an automatic mode.
  The inline settings pin the default mode and `toolPermission`
  `request-review`, carry no allow rule, deny `read_url(*)`, `execute_url(*)`,
  `mcp(*)` and reads and writes of the home, set `disableSlashCommands`, and
  (key route) `modelProvider` `gemini`.
- **Seal (adr-2612081326465073).** A sealed home per launch holds
  `.gemini/config/hooks.json` (one `PreToolUse` hook, matcher `*`, naming abcd's
  own binary by absolute path), an empty `mcp_config.json` and a `config.json`
  with the built-in swarm plugin off. Before launch the tree is searched for
  `.agents/`, `.agent/`, `_agents/` and `_agent/` from the tree's root down
  (ignored and untracked included) and up to the repository root; any one
  refuses the launch, naming the path. Every `AGENTS.md` and `GEMINI.md` agy
  would read is listed in the run's record as repository rules read.
- **Guard hook.** `abcd guard antigravity --dir <tree> --base <base> --run-dir
  <run dir>` reads agy's hook input (`toolCall{id, name, args}`, `cwd`,
  `workspacePaths`, `conversationId`, `modelName`, `hookEventName`) and answers
  `{"decision": "allow"|"deny", "reason": ..., "overwrite": {...}}`. A
  `run_command` goes through `guard.ApprovePrompt` and is allowed with
  `overwrite.CommandLine` set to the approved line, or denied with the guard's
  reason; the file tools (`view_file`, `list_dir`, `find_by_name`,
  `grep_search`, `write_to_file`, `replace_file_content`,
  `multi_replace_file_content`, `sed_file`) are checked against the role's
  grants; every other tool is denied. Since agy documents only
  `run_command.CommandLine` among the argument names, the file-tool argument
  names are read from the first signed-in run of step 4's live check and
  recorded there; a call whose arguments the hook cannot read is denied.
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
  never in an argument, receipt, error or ledger line, and is refused naming
  the variable when it is unset. `signin` strips `GEMINI_API_KEY`,
  `GOOGLE_API_KEY`, `GOOGLE_APPLICATION_CREDENTIALS`, `AGY_ADC_AUTH`,
  `GOOGLE_GENAI_USE_VERTEXAI` and `GOOGLE_GEMINI_BASE_URL` from agy's
  environment. `HeldCredentials` names the Gemini variables.
- **Drive.** A profile of kind `antigravity` under
  `~/.abcd.noindex/profiles/<name>` is the stage `HOME`; abcd writes its hooks
  and settings, and the person signs in once with `HOME=<profile> agy`, then
  `/exit`. `Walled`, `HeldCredentials` and `ProbeLimit` become per runner. The
  wall proof checks that the hook answered, that the person's own `~/.gemini`
  is unreachable, and that nothing landed in the tree; the limit probe is the
  one-word launch. A second antigravity profile is refused, since agy keeps one
  keychain item per account. The key route in a drive refuses, naming
  itd-2611011230226453.
- **Proof.** A fake `agy` in tests only, replaying the recorded streams; no
  test starts the real agy, since a live run is the person's to make on their
  signed-in profile.

### How each criterion is met

1. The argv, the inline settings and the sealed home with the absolute hook path, and no skip-permissions flag: steps 2 and 3, the hook path in step 4.
2. A tree with an executable customization folder refused naming the path; `AGENTS.md` and `GEMINI.md` recorded as rules read: step 3.
3. The hook allows a cleared command with `CommandLine` rewritten, denies a refused one with the reason, denies an unknown tool, and a failing hook leaves the call soft-denied: step 4.
4. The receipt from a `SUCCESS` stream: step 2, against the recorded stream.
5. A rate limit not fallen back on, and exit 1 with `authentication required` a login failure naming the sign-in step: step 2, and the sign-in step's wording in step 6.
6. The key route through the environment only, refused when unset, and every key variable stripped on the sign-in route: step 5.
7. The drive on an antigravity profile, its wall proof, the limit pause and probe, an unsigned profile refused, and a second profile refused: step 6.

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
   `Antigravity` in `runner.go` and `runnerNames`; `runner.antigravity.model`
   and `runner.antigravity.route` read from the machine layer in `config.go`,
   a repository layer naming either skipped with a diagnostic; `google/<id>`
   admitted by name, the denylist still refusing; the adapter branch refuses
   `antigravity` as not yet available until step 2.
   - packages: internal/core/runner/runner.go, internal/core/runner/config.go
   - tests: config_test and override_test: both keys read from the machine layer and skipped from a repository; an unknown route value refused naming the member; a google route admitted by name and a denylisted one refused; a route to antigravity before step 2 refused as not available
   - needs: none
2. **The adapter and the parser, with no shell grants yet**
   `internal/core/runner/antigravity.go`: the argv, `Run`, `parseAntigravity`,
   `agySpent` (a killed run's summed usage), `agySeen` and the `AGY_ERROR`
   classification; the version from `agy --version`; `fakeHarness` learns
   `agy`. A role granted the shell is refused on this runner until step 4.
   Commit the two streams under Testdata above as
   `internal/core/runner/testdata/agy-stream-1.5.26.jsonl` and
   `agy-auth-1.5.26.jsonl`.
   - packages: internal/core/runner/antigravity.go, internal/core/runner/testdata
   - tests: antigravity_test: the exact argv; the recorded stream parsed into the receipt (model asked, conversation id, the four token counts, version, served model and cost not reported); denied_actions named; a killed run summing step usage; exit 3 with AGY_ERROR 429 or RESOURCE_EXHAUSTED and each quota text rate-limited and not fallen back on; the recorded auth stream with exit 1 a login failure; 5xx provider down; limit_shapes_test gains the agy shapes
   - needs: 1

3. **The seal**
   `internal/core/runner/antigravity_seal.go`: the sealed home per launch
   (`hooks.json` with a hook that denies every call for now, an empty
   `mcp_config.json`, `config.json` with the swarm plugin off), the inline
   settings (default mode, `request-review`, no allow rule, the deny rules for
   URLs, MCP, the browser tools and the home), the refusal of a tree holding
   `.agents/`, `.agent/`, `_agents/` or `_agent/` naming the path, and the
   record's list of `AGENTS.md` and `GEMINI.md` read.
   - packages: internal/core/runner/antigravity_seal.go, internal/core/runner/antigravity.go
   - tests: a hostile-repository test modelled on TestOpenCodeIsSealedAgainstAHostileRepository: each customization folder, at the root, nested and ignored, refused by path before the fake starts; a tree with only AGENTS.md and GEMINI.md launched and both named; the sealed home holds abcd's files and nothing of the person's; the settings carry no allow rule and no automatic mode
   - needs: 2
4. **The guard hook**
   `internal/surface/cli/guard_antigravity.go` (`abcd guard antigravity`) and
   `internal/core/guard/approveagy.go`, mapping agy's tools to the role's
   grants and `run_command` through `guard.ApprovePrompt`; the hook wired
   into the sealed `hooks.json` by abcd's own absolute path; step 2's shell
   refusal lifted. The file tools' argument names are taken from a signed-in
   run on the person's profile and recorded in this step's pull request; until
   then a file-tool call whose arguments the hook cannot read is denied.
   - packages: internal/surface/cli/guard_antigravity.go, internal/core/guard/approveagy.go, internal/core/runner/antigravity_seal.go, commands/guard.md, docs/reference/cli
   - tests: a cleared command allowed with CommandLine rewritten; a refused command denied with the guard's reason; an unknown tool denied; a malformed input denied; file tools inside and outside the grants; the hook path in hooks.json absolute and abcd's own; a fake agy whose hook exits non-zero records the call as denied
   - needs: 3
5. **The key route**
   `runner.antigravity.route key`: `GEMINI_API_KEY` passed through the
   environment untouched, `modelProvider` `gemini` in the settings, refused
   when unset naming the variable; the sign-in route strips every key,
   credential and endpoint variable; `HeldCredentials` names the Gemini
   variables.
   - packages: internal/core/runner/antigravity.go, internal/core/runner/profile.go
   - tests: the key in the fake's environment and in no argument, receipt, error or ledger line (ledger_attack_test); unset refused naming GEMINI_API_KEY; the sign-in route's environment holds none of the stripped variables; HeldCredentials names a set GEMINI_API_KEY
   - needs: 2
6. **The drive**
   A profile kind `antigravity` (`profile.go`, `session_start.go`, `abcd start
   --profile`), whose first use tells the person to sign in once with
   `HOME=<profile> agy`, then `/exit`; `Walled`, `HeldCredentials` and
   `ProbeLimit` per runner; `wall_antigravity.go` with `CheckLogin` and
   `ProveWall` (the hook answered, the person's own `~/.gemini` unreachable,
   nothing landed in the tree); the preconditions in `drain_drive.go` and
   `start.go`, a second antigravity profile refused and the key route in a
   drive refused naming itd-2611011230226453.
   - packages: internal/core/runner/profile.go, internal/core/runner/session_start.go, internal/core/runner/wall.go, internal/core/runner/wall_antigravity.go, internal/core/runner/limit_probe.go, internal/surface/cli/drain_drive.go, internal/surface/cli/start.go, commands/start.md, commands/drain.md
   - tests: a drive on an antigravity profile routes every agy role to its home; the wall proof passes on a fake that answers through the hook and fails naming the wall when the hook is silent, the person's home is readable or the tree changed; an unsigned profile refused naming the sign-in step; a limit pauses the drive and the one-word probe resumes it; a second antigravity profile refused; the key route in a drive refused naming the budget intent
   - needs: 4, 5
7. **The record**
   `commands/build.md`, `commands/drain.md` and `commands/guard.md` describe the
   runner, its routes and its hook; `internal/README.md` and the brief's runner
   section in `05-internals/02-adapters.md` and `03-configuration.md` gain it;
   accept adr-2612081326465073 and reword brief invariant 30 from binding the
   build to holding, naming the tests that hold it; a docs fidelity review
   recorded for HEAD; `spec close` with `Delivers: itd-2612081252093459`.
   - packages: commands/build.md, commands/drain.md, commands/guard.md, internal/README.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/decisions/adrs/README.md
   - tests: record-lint and docs-lint pass; the docs fidelity review is recorded for HEAD
   - needs: 6

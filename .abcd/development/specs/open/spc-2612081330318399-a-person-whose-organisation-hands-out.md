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
customization folder that can run code sits in the tree (dcn-2612081345361067),
`AGENTS.md` and `GEMINI.md` are accepted and recorded (dcn-2612081327565946),
and abcd's guard hook, in the user-level configuration of the home agy runs in
(dcn-2612081418385086), is the only approver of a tool call under a
`toolPermission` pinned `strict` (dcn-2612081418271920). No launch of any role
happens before the seal (dcn-2612081345251927). The sign-in route always runs
on an abcd profile of kind antigravity the person signed in to once, in a drive
or not (dcn-2612081327556565), checked before every launch and denied to the
agent during the run (dcn-2612081418478749); only the key route runs on a home
built for each launch. The key route is `GEMINI_API_KEY` only, scrubbed by value
from everything agy prints (dcn-2612081327573585), and inside a drive it waits
on itd-2611011230226453. What a failing hook does is a live gate
(dcn-2612081345355630): until the guard hook lands after it, every launch's
settings deny the shell and the file tools. The agent client protocol adapter
is later, iss-2612081327385416.

What follows is marked as observed (a probe of 2026-12-08, by name, run under
the person's own account) or as documented (agy's bundled customization guide
and `hooks.md`, version 1.5.26, unless another source is named); anything else
is unconfirmed and binds the build. Where a probe and the documentation differ,
the probe wins.

- **Observed.** P1: the stream is `init`, `step_update` and `result` events as
  documented, with usage keyed `input_tokens`, `output_tokens`,
  `thinking_tokens`, `cache_read_tokens` and `total_tokens`;
  `init.init.permission_mode` echoed agy's default, `request-review`;
  `init.tools` lists the `browser_*`, `open_browser_url`, `read_url_content`,
  `search_web`, `call_mcp_tool`, notebook and subagent tools, which the seal
  must deny; agy's own system prompt costs about 12.6k input tokens a turn. P2:
  a relocated `HOME` does not carry the sign-in: it exits 1 with one `result`
  event of status `ERROR` (`authentication failed or timed out`,
  `finished_reason` `error`) and `Error: authentication required. Run 'agy' to
  log in, then retry.` on stderr, so the sign-in is held per home, and where in
  the home agy keeps it is unconfirmed. P4: a `.agents/rules` file in a parent
  folder of a git workspace was not applied, and the same file inside the
  workspace was. H1 to H3: a workspace `.agents/hooks.json` trusted only through
  `--settings` `trustedWorkspaces` never ran, in any of three runs, while the
  command it was meant to gate ran. S1: under `toolPermission`
  `request-review`, a headless run created a file with no prompt and exited 0.
  S2: under `strict`, the same command was soft-denied: no file, the result's
  `denied_actions` naming it, exit 0, and a notice on stderr that headless mode
  could not prompt and had auto-denied it. No probe wrote anything into the
  workspace.
- **Documented.** The hook protocol: the input is camelCase JSON on stdin
  (`toolCall{id, name, args}`, `cwd`, `workspacePaths`, `conversationId`,
  `modelName`, `hookEventName`); the answer's `decision` is `allow`, `deny`,
  `ask` or `force_ask`; `overwrite` is a shallow top-level merge into the call's
  arguments, and the agent is told a hook rewrote them; `timeout` is per hook,
  in seconds, 30 by default; the hook runs in the folder holding `hooks.json`;
  the answer is parsed strictly with protojson, so an unknown key makes it
  invalid; and a user or workspace `PreToolUse` hook that fails (a non-zero
  exit, a missing binary, a timeout or an unreadable answer) is logged and fails
  open to the permission policy. Customizations are found by walking from the
  working directory up to the repository root, the folder holding `.git`, and
  the user-level configuration is `~/.gemini/config/`.
- **Unconfirmed.** A user-level hook allowing, rewriting, failing or timing out,
  which the gate step observes; whether agy reads a `.gemini/` folder inside the
  tree; whether agy lets a launch give the commands it runs a `HOME` other than
  its own; and no flag points agy at another configuration directory in print
  mode.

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
- **Settings, strict and denying by default (dcn-2612081418271920,
  dcn-2612081345355630).** The inline settings pin the default mode and
  `toolPermission` `strict`, never `request-review`: S1 showed `request-review`
  run a command headless unasked, and S2 showed `strict` soft-deny it. Under
  `strict` nothing runs unless an allow rule or abcd's hook allows it, and the
  settings carry no allow rule. They set `disableSlashCommands` and (key route)
  `modelProvider` `gemini`. They deny every tool the hook does not know:
  `read_url(*)`, `execute_url(*)`, `mcp(*)`, and by name each tool of the
  recorded `init.tools` outside the hook's known set, among them every
  `browser_*` tool, `open_browser_url`, `read_url_content`, `search_web`,
  `generate_image`, `notebook_edit`, `notebook_execution`, `send_command_input`,
  `run_workflow`, `schedule`, `send_message` and the subagent tools
  (`browser_subagent`, `define_subagent`, `invoke_subagent`,
  `manage_subagents`). For a role granted neither the shell nor the file tools
  they also deny `run_command` and every file tool, so nothing the hook does or
  fails to do can run them; until step 5 lands, every launch's settings deny
  them whatever the role, keyed on agy's own tool list: a launch whose settings
  would leave `run_command` or a file tool of `init.tools` open is refused. They
  deny reads and writes of the home agy runs in (the profile, or the per-launch
  home) and of the person's real home, each by its absolute path, computed at
  each launch from the account database and never written into a record, a
  receipt or a committed file. The tree and the added directories sit under the
  real home, and agy documents that a deny ranks above an allow (its
  documentation beyond the bundled guides, which do not state it), so the deny
  names, at each level from the real home down to each of them, every entry not
  on the path to one. The profile is not left open: it is denied by name though
  it sits under the same home (dcn-2612081418478749). The gate step's live run
  shows the tree still reachable through the hook under these rules, and agy
  still reading its own sign-in with its home denied to its tools. The hook's
  known set is `run_command`, the file tools below, and the turn-control tools
  the gate step's live run shows a turn needs (`finish` among them). A run whose
  `init.tools` names a tool in neither the known set nor the deny list (a later
  agy adding one) is stopped and failed, naming the tool. Whether agy's rule
  vocabulary can name each tool is read from the gate step's live run; a tool it
  cannot name keeps that step from landing.
- **Seal (adr-2612081326465073).** The home agy runs in, the profile's or the
  per-launch one, holds in its user-level `.gemini/config/` a `hooks.json` with
  one hook named `abcd-guard` (`PreToolUse`, matcher `*`, `timeout` 30
  seconds), an empty `mcp_config.json` and a `config.json` with the built-in
  plugins off. That user-level file is the only place abcd's hook lives
  (dcn-2612081418385086): H1 to H3 showed a workspace `hooks.json` trusted
  through the settings never run. Until step 5 the hook's command is a fixed
  `printf` of `{"decision":"deny","reason":"abcd: the antigravity guard is not
  built yet"}`, which runs no binary that could move or fail
  (dcn-2612081345251927); step 5 replaces it with abcd's guard. Before launch,
  `.agents/`, `.agent/`, `_agents/`, `_agent/` and `.gemini/` are looked for in
  the tree, at its root and at any depth inside it (ignored and untracked
  included); any one refuses the launch, naming the path, and so does a tree
  whose root is not a git working tree's root (dcn-2612081345361067). The
  directories above the tree are not searched: P4 showed a parent's rules not
  applied, agy documents that its walk stops at the repository root, which for
  a lane is the tree's root, and its user-level configuration comes from a
  `HOME` that is always abcd's. P4 probed rules alone, so the gate step also
  shows a `.agents/hooks.json` in a folder above the tree not run. Whether agy
  reads a `.gemini/` inside the tree is unconfirmed, so it is refused with the
  others. Every `AGENTS.md` and `GEMINI.md` agy would read is listed in the
  run's record as repository rules read. Until the seal step lands, the adapter
  refuses every launch, whatever the role and the route (dcn-2612081345251927).
- **Profile integrity (dcn-2612081418478749).** Before every launch on the
  sign-in route, abcd compares each agy file it owns in the profile's
  `.gemini/config/` (`hooks.json`, the empty `mcp_config.json` and
  `config.json`) byte for byte with its rendering, and refuses the launch,
  naming the file, if one differs, is missing or is not a regular file; it then
  rewrites each from that rendering and compares again before agy starts. It
  refuses, naming it, any other entry agy would load from the profile home:
  plugins, skills, rules, agents, a `skills.json` or `plugins.json`, a
  `GEMINI.md`, a settings file (abcd's settings go inline, never into the
  profile), or an `mcp_config.json` with content. This is the claude wall's
  shape (`WriteWallSettings`, `checkWallSettings` and `checkStageFiles` in
  `wall.go`). Whether agy lets a launch give its commands another `HOME` is
  unconfirmed; until the gate step shows it can, the commands agy runs inherit
  the profile as `HOME`, and the guard rule below covers a command line that
  names it. A program such a command starts (a test, a build) sees the profile
  as its home and is not read by the guard, a filter for mistakes (adr-42): the
  next launch's check catches what it writes into the profile's agy files, and
  what it can read there is a residual recorded, not closed; the gate step lists
  what the sign-in writes into the profile, which bounds it.
- **Guard hook (dcn-2612081418385086).** `abcd guard antigravity --dir <tree>
  --base <base> --run-dir <run dir> --profile <home>` reads agy's camelCase hook
  input from stdin and answers one JSON object on stdout carrying only
  `decision` (`allow` or `deny`, never `ask` or `force_ask`), `reason` and, on an
  allow, `overwrite` holding `CommandLine` alone, since agy parses the answer
  strictly and an unknown key would make it invalid, which fails open to the
  strict policy. The hook runs in the folder holding `hooks.json`, so it takes
  the tree from `--dir` and never from its own working directory. A
  `run_command` goes through `guard.ApprovePrompt` and is allowed with
  `overwrite.CommandLine` set to the approved line (a shallow merge, and the
  agent is told its call was rewritten), or denied with the guard's reason; the
  file tools (`view_file`, `list_dir`, `find_by_name`, `grep_search`,
  `write_to_file`, `replace_file_content`, `multi_replace_file_content`,
  `sed_file`) are checked against the role's grants; every other tool is
  denied. Whatever the grants, a file-tool write, or a command the guard reads
  as writing, that creates or changes a `.agents/`, `.agent/`, `_agents/`,
  `_agent/` or `.gemini/` folder in the tree is denied; and a file-tool call
  whose path reaches the profile, or a command line that reaches it (by its
  absolute path, `~`, `$HOME` or `${HOME}`), is denied, the guard's rule taking
  the shape of `stage-walled-login`, which refuses a line reaching the Claude
  wall's login folder. agy documents only `run_command.CommandLine` among the
  argument names, so the file tools' argument names are read from the hook
  inputs of the gate step's live run and committed as testdata there; a call
  whose arguments the hook cannot read is denied.
- **The live gate (dcn-2612081345355630).** The hook's allow, overwrite,
  failure and timeout are documented and unobserved. Before step 5 lifts the
  settings' denial of the shell and the file tools, a live run on a signed-in
  profile, with step 3's settings (`run_command` left open to the probe hook for
  that run alone) and probe hooks in place of abcd's in the profile's
  user-level `hooks.json`, must show: a hook that allows lets a shell call run;
  one that allows with an `overwrite` of `CommandLine` runs the rewritten line
  and not the original; one that denies leaves the call unrun; one that exits
  non-zero, one that outlasts a `timeout` of 3 seconds and one whose output
  carries an unknown key each leave the call soft-denied under `strict`, named
  in `denied_actions`; and a tool outside the known set is denied. Who runs it:
  the person signs in to the profile once (`HOME=<profile> agy`, then `/exit`),
  a step already queued for them; after that any session runs the probe
  prompts, one tiny prompt per probe hook. No fake stands in for it.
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
  drive or not; abcd writes its agy files and checks them before every launch,
  and the person signs in once with `HOME=<profile> agy`, then `/exit`. That
  sign-in is the person's step. A second antigravity profile is refused, since
  whether two profiles keep separate sign-ins is unconfirmed
  (dcn-2612081327556565).
- **Drive.** The drive's `--profile` names the antigravity profile.
  `Walled`, `HeldCredentials` and `ProbeLimit` become per runner. The wall proof
  checks that the hook answered, that the person's own `~/.gemini` is
  unreachable, and that nothing landed in the tree; it runs where the person's
  real home holds agy's own `.gemini/`, which no longer refuses a lane tree
  under it. The limit probe is the one-word launch. The key route in a drive
  refuses, naming itd-2611011230226453.
- **Proof.** A fake `agy` in tests only, replaying the recorded streams; no
  test starts the real agy. The one live run is the gate step's, on the
  person's signed-in profile.

### How each criterion is met

1. The exact argv: step 3.
2. `HOME` the profile's home on the sign-in route: step 3.
3. abcd's hook the only `PreToolUse` hook, in the home's user-level `hooks.json`, by absolute path: step 5 (step 3 lands the named deny-all stub in its place).
4. `toolPermission` `strict` and no allow rule: step 3.
5. Every tool outside the hook's known set denied: step 3.
6. `run_command` and every file tool denied for a role granted neither: step 3.
7. The profile and the person's real home denied by absolute path, only the paths to the tree and the added directories open: step 3.
8. That absolute path in no record or receipt: step 3.
9. No skip-permissions flag or automatic mode: step 3.
10. A launch refused where a customization folder sits in the tree, not where one sits only above it, and where the tree's root is not a git working tree's root; `AGENTS.md` and `GEMINI.md` recorded as rules read: step 3; a write creating such a folder mid-run denied: step 5.
11. A profile whose `hooks.json` a run rewrote refuses the next launch: step 3.
12. Any other entry agy would load from the profile refuses the launch: step 3.
13. A cleared command allowed with `CommandLine` rewritten: step 5.
14. A refused command denied with the guard's reason: step 5.
15. An unknown tool denied by the hook: step 5.
16. A file write or command line reaching the profile denied: step 5.
17. An allow with an `overwrite` runs the rewritten line on real agy: step 4.
18. A hook exiting non-zero leaves the call soft-denied on real agy: step 4.
19. A hook outlasting its timeout leaves the call soft-denied on real agy: step 4.
20. A hook answering an unknown key leaves the call soft-denied on real agy: step 4.
21. The receipt from a `SUCCESS` stream: step 2, against the recorded stream.
22. A rate limit not fallen back on, and exit 1 with `authentication required` a login failure naming the sign-in step: step 2; a sign-in route with no profile named refused, and the sign-in step's wording: step 3.
23. The key route on a per-launch home through the environment only, scrubbed from every channel, refused when unset, and every key variable stripped on the sign-in route: step 6.
24. The drive on an antigravity profile, its wall proof where the person's home holds agy's own `.gemini/`, the limit pause and probe and an unsigned profile refused: step 7; a second profile refused: step 3.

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
   profile is named; the home's user-level `.gemini/config/` holding
   `hooks.json` with the stub hook `abcd-guard` (a fixed `printf` of a deny
   answer, running no binary), an empty `mcp_config.json` and `config.json`
   with the built-in plugins off; the profile check before every launch (each of
   those files compared byte for byte with abcd's rendering and the launch
   refused naming one that differs, is missing or is not a regular file, then
   rewritten and compared again, and any other entry agy would load from the
   profile home refused by name); the inline settings (default mode,
   `toolPermission` `strict`, no allow rule, the deny-by-default list of the
   Approach, `run_command` and every file tool of `init.tools` denied, and the
   profile and the person's real home denied by absolute path, computed at
   launch, less the paths to the tree and the added directories); a launch whose
   settings would leave `run_command` or a file tool open refused, keyed on
   agy's tool list; a run whose `init.tools` names a tool in neither set stopped
   and failed; the refusal of a launch where `.agents/`, `.agent/`, `_agents/`,
   `_agent/` or `.gemini/` sits in the tree, at its root or inside it, or whose
   root is not a git working tree's root, naming the path; and the record's
   list of `AGENTS.md` and `GEMINI.md` read. This lifts step 1's refusal for the
   sign-in route alone, with the shell and the file tools denied in every
   launch's settings until step 5, and the key route refused until step 6.
   `fakeHarness` learns `agy`.
   - packages: internal/core/runner/antigravity_seal.go, internal/core/runner/antigravity.go, internal/core/runner/profile.go, internal/surface/cli/start.go, commands/start.md
   - tests: antigravity_test: the exact argv; a hostile-repository test modelled on TestOpenCodeIsSealedAgainstAHostileRepository: each customization folder, at the tree's root and nested, ignored included, refused by path before the fake starts, the same folder only in a directory above the tree not refusing, and a tree whose root is not a git working tree's root refused; a tree with only AGENTS.md and GEMINI.md launched and both named; the profile's home holds abcd's files and nothing of the person's; a fake run that writes the profile's .gemini/config/hooks.json, after which the next launch is refused naming the file; a plugin, a skill, a rule, a settings file and an mcp_config.json with content in the profile's .gemini/config/ each refusing the launch by name; the settings pin strict, carry no allow rule and no automatic mode, deny every tool of the recorded init.tools outside the known set, deny run_command and every file tool, and deny the profile and the person's real home by absolute path while leaving the paths to the tree and the added directories open, and that path appears in no record or receipt; settings that would leave run_command open refuse the launch; an init event naming an unknown tool stops the run naming it; a sign-in route with no profile refused naming runner.antigravity.profile; a second antigravity profile refused
   - needs: 2
4. **The live gate**
   Who runs it: the person signs in to an antigravity profile once
   (`HOME=<profile> agy`, then `/exit`), a step already queued for them; after
   that any session runs the probe prompts, one tiny prompt per probe hook. The
   run uses step 3's settings, with `run_command` left open to the probe hook
   for that run alone, and probe hooks in place of abcd's in the profile's
   user-level `hooks.json`, each logging the input it was given. It must show:
   a hook that allows lets a shell call run; a hook that allows with an
   `overwrite` of `CommandLine` runs the rewritten line and not the original,
   and the agent is told; a hook that denies leaves the call unrun; a hook that
   exits non-zero, one that outlasts a `timeout` of 3 seconds and one whose
   output carries an unknown key each leave the call soft-denied under `strict`,
   named in `denied_actions`; a tool outside the known set is denied; and a
   `.agents/hooks.json` in a folder above the tree does not run. It reads, from
   the logged inputs and the run: the file tools' argument names, the
   turn-control tools a turn needs, the tools agy lists in `init.tools`,
   whether agy's rule vocabulary names each denied tool, that the tree stays
   reachable through the hook under the home deny, that agy still reads its
   own sign-in with its home denied to its tools, the `HOME` a command sees,
   and what the sign-in wrote into the profile. When the run ends, abcd's
   rendering is restored in the profile, and the profile check of step 3
   passes again. The run's result is recorded in this step's pull request, and
   the logged inputs, redacted as the Testdata streams are (conversation id
   fixed, paths neutral, no account), are committed as
   `internal/core/runner/testdata/agy-hook-1.5.26.jsonl`. This step cannot land
   without that run, and no fake stands in for it. If the run shows a failing
   hook lets a call run, a tool the settings cannot deny, or a parent's hook
   running, the step does not land and the shell and file tools stay denied
   pending a decision against adr-2612081326465073 (dcn-2612081345355630,
   dcn-2612081345361067); if it shows `overwrite` not honoured, step 5's hook
   allows only a command whose approved line is the line agy asked to run
   (dcn-2612081418385086).
   - packages: internal/core/runner/testdata, internal/core/runner/antigravity_seal.go
   - tests: antigravity_test reads the committed hook inputs and asserts each names a tool and arguments of the recorded shape; the known set and the deny list are updated from the recorded run
   - needs: 3
5. **The guard hook**
   `internal/surface/cli/guard_antigravity.go` (`abcd guard antigravity`) and
   `internal/core/guard/approveagy.go`, answering in the documented shape
   (`decision` `allow` or `deny`, `reason`, and `overwrite` with `CommandLine`
   alone, no other key) and taking the tree from `--dir`, mapping agy's tools
   to the role's grants and `run_command` through `guard.ApprovePrompt`; a
   write creating or changing a customization folder in the tree denied, and
   the guard refusing a command that writes one; a file-tool call or a command
   line that reaches the profile (its absolute path, `~`, `$HOME`, `${HOME}`)
   denied whatever the grants, by a guard rule in the shape of
   `stage-walled-login`; the stub replaced by abcd's own binary, by absolute
   path, in the home's user-level `hooks.json`; the settings' denial of the
   shell and the file tools lifted for a role granted them, and kept for a role
   granted neither. The file-tool tests use the argument names step 4's live
   run recorded, and cannot be written before it.
   - packages: internal/surface/cli/guard_antigravity.go, internal/core/guard/approveagy.go, internal/core/guard/agyprofile.go, internal/core/runner/antigravity_seal.go, commands/guard.md, docs/reference/cli
   - tests: a cleared command allowed with CommandLine rewritten; a refused command denied with the guard's reason; an unknown tool denied; a malformed input denied; every answer holding no key beyond decision, reason and overwrite; file tools inside and outside the grants, on the recorded hook inputs of step 4; a file-tool write and a command creating `.agents/hooks.json` or `.gemini/` in the tree denied; a file-tool write to the profile's hooks.json and a command naming the profile by path, `~` or `$HOME` denied under a grant covering it; the hook path in hooks.json absolute and abcd's own; a role granted neither the shell nor the file tools still has both denied in its settings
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
   - tests: a drive on an antigravity profile routes every agy role to its home; the wall proof, run with a real home that holds a `.gemini/` of the person's, passes on a fake that answers through the hook and fails naming the wall when the hook is silent, the person's home is readable or the tree changed; an unsigned profile refused naming the sign-in step; a limit pauses the drive and the one-word probe resumes it; the key route in a drive refused naming the budget intent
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

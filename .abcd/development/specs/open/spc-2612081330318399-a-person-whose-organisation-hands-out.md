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
customization folder that can run code sits in the tree, its name matched
whatever its case (dcn-2612081345361067, dcn-2612090125546186), `AGENTS.md` and
`GEMINI.md` are accepted and recorded (dcn-2612081327565946), and abcd's guard
hook, in the user-level configuration of the home agy runs in
(dcn-2612081418385086), is the only approver of a tool call under a
`toolPermission` pinned `strict` (dcn-2612081418271920). No launch of any role
happens before the seal (dcn-2612081345251927). The sign-in route always runs
on an abcd profile of kind antigravity the person signed in to once, in a drive
or not (dcn-2612081327556565), one launch at a time (dcn-2612090125545845),
checked against a baseline before every launch and denied to the agent during
the run (dcn-2612081418478749); only the key route runs on a home built for
each launch. The settings reach agy as a file of abcd's own, never inline
(dcn-2612090126162860). The key route is `GEMINI_API_KEY` only, scrubbed by
value from everything agy prints (dcn-2612081327573585), and inside a drive it
waits on itd-2611011230226453. What a failing hook does is a live gate
(dcn-2612081345355630, dcn-2612090125564939), run by a committed probe script
on a home kept for it (dcn-2612090159354705), each probe that shows a call
not running counting only with its hook's logged input for that call
(dcn-2612090233400539). The runner admits only an agy version whose passing
gate log is committed, compiled into the binary (dcn-2612090233571704), so no
role is launched on agy before the gate and none on a version the gate has not
passed; a log showing something ran that must not is committed among the
refused ones, and a run failing on void probes alone is run again
(dcn-2612090233577143). Until the guard hook lands after the gate, every
launch's settings deny the shell and the file tools. The hook judges every
path where it really lands, through links (dcn-2612090159369077), and the hook
and the launch's include walk judge each path in two forms, collapsed and
walked through links as the kernel walks it, refusing where either leaves the
tree or the two differ (dcn-2612090408373982). The agent client
protocol adapter is later, iss-2612081327385416.

What follows is marked as observed (a probe of 2026-12-08 or 2026-12-09, by
name, run under the person's own account) or as documented (agy's bundled
customization guide and `hooks.md`, version 1.5.26, unless another source is
named); anything else is unconfirmed and binds the build. Where a probe and the
documentation differ, the probe wins.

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
  log in, then retry.` on stderr, so each home needs its own sign-in; where agy
  keeps a home's sign-in (in the home, or in a keychain item keyed to it) is
  unconfirmed, and the live gate reads it. P4: a `.agents/rules` file in a parent
  folder of a git workspace (its `.git` a directory) was not applied, and the
  same file inside the workspace was. P5 (2026-12-09): the same rule under
  `.Agents/rules`, spelled with a capital, inside a git workspace on the
  case-folding home volume was applied, so agy finds its customization folders
  by a case-folded name. H1 to H3: a workspace `.agents/hooks.json` trusted
  only through `--settings` `trustedWorkspaces` never ran, in any of three
  runs, while the command it was meant to gate ran. S1: under `toolPermission`
  `request-review`, a headless run created a file with no prompt and exited 0.
  S2: under `strict`, the same command was soft-denied: no file, the result's
  `denied_actions` naming it, exit 0, and a notice on stderr that headless mode
  could not prompt and had auto-denied it. No probe, none of them running a
  hook, wrote anything into the workspace.
- **Documented.** The hook protocol: the input is camelCase JSON on stdin
  (`toolCall{id, name, args}`, `cwd`, `workspacePaths`, `conversationId`,
  `modelName`, `hookEventName`, `transcriptPath`, whose example sits under a
  `.gemini/` in the workspace); the answer's `decision` is `allow`, `deny`,
  `ask` or `force_ask`; `overwrite` is a shallow top-level merge into the call's
  arguments, and the agent is told a hook rewrote them; `timeout` is per hook,
  in seconds, 30 by default; the hook is run through `sh -c` in the folder
  holding `hooks.json`; the answer is parsed strictly with protojson, and a
  user or workspace `PreToolUse` hook's explicit valid `decision` is still
  honoured while unknown keys are ignored; a user or workspace hook whose run
  fails (a non-zero exit, a missing binary, a timeout, invalid JSON or an
  unrecognised `decision`) is logged and fails open, so that a broken hook does
  not block tool calls. The guide does not say what the call then meets; abcd
  reads it as meeting the permission policy, which is unconfirmed.
  Customizations are found by walking from the working directory up to the
  repository root, the folder holding `.git`, and the user-level configuration
  is `~/.gemini/config/`. agy's own `--help` (read on 2026-12-09, release
  1.5.27) documents `--settings` as a JSON object of settings keys, inline or
  as a file path.
- **Unconfirmed.** A user-level hook allowing, rewriting, failing or timing out,
  which the gate step observes; whether `strict` soft-denies a file-tool call
  nothing allowed; `run_command`'s full argument set; whether agy reads a
  `.gemini/` folder inside the tree; whether a hook-running agy writes a
  `.gemini/` into the tree; whether a `hooks.json` in a lane-shaped tree's own
  `.agents/` runs on the agy version a launch uses (H1 to H3 saw a workspace
  hook not run, on 1.5.26 and with the workspace trusted only through the
  settings); whether agy reads a parent folder's hooks (unprobed, and refused
  by no search: see the Seal); whether agy's walk stops at a linked worktree's root,
  whose `.git` is a file; whether agy lets a launch give the commands it runs a
  `HOME` other than its own; whether agy applies its `read_file` and
  `write_file` deny rules to what a command itself reads and writes; whether
  its rule vocabulary has a path pattern that covers a folder while leaving one
  inside it open; whether agy logs its settings; where a home's sign-in lies and what the sign-in writes into
  the profile; whether agy expands an include (`@[label]` then a path) in `AGENTS.md`
  that leaves the tree, and against which folder it resolves a relative
  include in a nested file or in an added directory's rule file
  (dcn-2612090300303587); how agy reads an include whose path holds a
  parenthesis, and whether it percent-decodes an include path
  (dcn-2612090312112363); whether agy reads a
  rule file, or a file one includes, again during a run, to which its `rules.md` answers that a rule is
  applied once per conversation, pointing against a re-read, and the gate
  confirms it; whether agy loads a rule file it first meets during a run, and
  an `AGENTS.md` or `GEMINI.md` at an `--add-dir` directory's root
  (dcn-2612090312168321); whether agy honours an allow rule in its own
  `settings.json` beside `--settings`; whether agy loads a customization folder
  that appears in the tree during a run; which process a hook runs under;
  whether agy's file tools or deny rules resolve links; whether agy opens a
  path holding a link then `..` in its collapsed form or as the kernel walks
  it (dcn-2612090408373982); whether agy expands an include written as `@`
  directly followed by a path, with no brackets (dcn-2612090441584704);
  whether a print-mode conversation reads what an earlier one left
  in the same home; whether agy follows a rule file that is itself a link;
  whether `grep_search` and `find_by_name` follow links while they descend;
  whether agy loads rules or customization folders from an `--add-dir`
  directory; whether the commands agy runs share its process group; and no
  flag points agy at another configuration directory in print mode.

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
  --disable-slash-commands --settings <settings file> --add-dir <brief dir>
  [--add-dir <receipt dir>] --log-file <log path>`. On the sign-in route `HOME`
  is the named profile's home (the drive's `--profile`, or
  `runner.antigravity.profile` outside a drive); a sign-in route with no profile
  named, or a profile not of kind antigravity, is refused before agy starts,
  naming the key. On the key route `HOME` is a home abcd builds for that
  launch. Never the skip-permissions flag, `--continue`, `--conversation`, any
  `--remote-*` flag or any `--mode` flag, so no automatic mode.
- **Abcd's own state for a launch (dcn-2612090125545845,
  dcn-2612090126162860).** On the sign-in route abcd keeps, outside the profile,
  a state folder for it, `~/.abcd.noindex/stage-homes/<name>/`, beside the stage
  homes the claude wall keeps there; on the key route, a state folder for the
  launch beside the per-launch home. Before the profile check abcd takes an
  exclusive lock on a file in the profile's state folder, an operating-system
  lock the kernel releases when the holder exits, and keeps it until it has
  reaped agy's process group: one launch at a time is live on a profile. If
  the gate shows agy's commands leaving its process group, abcd instead starts
  agy as the leader of a new session and, before releasing the lock, kills
  that session by process group, signalling each process group of the session
  as a group and listing again until none is left, never pid by pid; a process that
  leaves the session too outlives the run, the residual under Profile
  integrity (dcn-2612090246551242). A second launch waits for the lock
  at most its own role's run timeout (`roles.<role>.timeout`, as `TimeoutFor`
  reads it), then is refused, naming the profile and the holder: the role and
  the run directory the live launch file names. For the live launch abcd
  writes, each of mode 0600 and removed after the run, the settings file
  `--settings` names and a launch file holding the role, the tree, the base
  commit, the run directory, the role's grants, every directory the launch
  adds with `--add-dir`, every link in the tree or an added directory that
  resolves outside them or whose target is absent, each judged by its target
  as written, existing or not (listed by the Seal's search, dcn-2612090246554117),
  every file the include walk reached, at each path a reading of the walk
  named (dcn-2612090312168321), and the pid of the agy
  it started, which the hook reads. The launch file is written before agy
  starts, its pid field empty, and the pid is filled in as soon as it is
  known; the hook denies every call while the field is empty
  (dcn-2612090125545845). If abcd is killed while agy lives on, the kernel frees the lock and
  the next launch writes its own file, naming its own agy, so the orphan's
  hook calls are denied. Nothing about the
  person's home is enumerated into the argv.
- **Settings, strict and denying by default (dcn-2612081418271920,
  dcn-2612081345355630, dcn-2612090125564939).** The settings pin the default
  mode as `"toolPermission": "strict"`, the setting probe S2 ran under (agy's
  bundled guide names no permission-mode key or value), never
  `request-review`; the argv passes no `--mode`: S1 showed
  `request-review` run a command headless unasked, and S2 showed `strict`
  soft-deny a command that no allow rule and no hook allowed; whether it does
  the same for a file-tool call is read in the gate step. The settings file carries no
  allow rule (agy's own `settings.json` is the residual's, under Profile
  integrity). They set `disableSlashCommands` and (key route) `modelProvider`
  `gemini`. They deny every tool the hook does not know: `read_url(*)`,
  `execute_url(*)`, `mcp(*)`, and by name each tool of the recorded
  `init.tools` outside the hook's known set, among them every `browser_*` tool,
  `open_browser_url`, `read_url_content`, `search_web`, `generate_image`,
  `notebook_edit`, `notebook_execution`, `send_command_input`, `run_workflow`,
  `schedule`, `send_message` and the subagent tools (`browser_subagent`,
  `define_subagent`, `invoke_subagent`, `manage_subagents`). They deny by class:
  `run_command` for a role not granted the shell, the file-write tools
  (`write_to_file`, `replace_file_content`, `multi_replace_file_content`,
  `sed_file`) for a role not granted writes, and every file tool for a role
  granted neither, so nothing the hook does or fails to do can run them. Until
  step 5 lands, every launch's settings deny `run_command` and every file tool
  whatever the role, keyed on agy's own tool list: a launch whose settings
  would leave `run_command` or a file tool of `init.tools` open is refused. They
  deny `read_file` and `write_file` on the home agy runs in (the profile, or
  the per-launch home) and on the person's own agy folder, `.gemini` in their
  real home, by path pattern, the real home computed at each launch from the
  account database and never written into a record, a receipt or a committed
  file, and they list no other entry of the real home (dcn-2612090126162860).
  Whether agy's rule vocabulary has a pattern that covers the rest of the real
  home while leaving the tree and the added directories open is read in the
  gate step; until it is shown, the hook's check of every file-tool path
  against the role's grants and the guard's rule on the real home carry the
  rest. The gate step's live run shows the tree still reachable through the
  hook under these rules, and agy still reading its own sign-in with its home
  denied to its tools. The hook's known set is `run_command`, the file tools
  below, and the turn-control tools the gate step's live run shows a turn needs
  (`finish` among them). A run whose `init.tools` names a tool in neither the
  known set nor the deny list (a later agy adding one) is stopped and failed,
  naming the tool. Whether agy's rule vocabulary can name each tool is read
  from the gate step's live run; a tool it cannot name keeps that step from
  landing.
- **Seal (adr-2612081326465073).** The home agy runs in, the profile's or the
  per-launch one, holds in its user-level `.gemini/config/` a `hooks.json` with
  one hook named `abcd-guard` (`PreToolUse`, matcher `*`, `timeout` 30
  seconds), an empty `mcp_config.json` and a `config.json` with the built-in
  plugins off. That user-level file is the only place abcd's hook lives
  (dcn-2612081418385086): H1 to H3 showed a workspace `hooks.json` trusted
  through the settings never run. Its command is the same for every launch:
  abcd's own binary by absolute path, shell-quoted since agy runs the command
  through `sh -c`, and the fixed subcommand `guard antigravity`, with no per-launch argument, so it stays byte-stable under the
  profile check (dcn-2612090125545845). Until step 5 the command is a fixed
  `printf` of `{"decision":"deny","reason":"abcd: the antigravity guard is not
  built yet"}`, which runs no binary that could move or fail
  (dcn-2612081345251927); step 5 replaces it with abcd's guard. Before launch,
  the tree is searched, at its root and at any depth inside it (ignored and
  untracked included), for an entry whose name matches `.agents`, `.agent`,
  `_agents`, `_agent` or `.gemini` case-insensitively (a Unicode case fold, not
  a lower-casing), since P5 showed agy apply a rule under `.Agents/`, and for
  any symlink so named or resolving to such a folder; besides that compare, the
  search looks each of the five names up in each directory it walks, so the
  volume's own folding decides (dcn-2612090125546186); any one refuses the launch, naming the path,
  and so does a tree whose root is not a git working tree's root
  (dcn-2612081345361067). The directories above the tree are not searched: P4
  showed a parent's rules not applied, agy documents that its walk stops at the
  repository root, which for a lane is the tree's root, and its user-level
  configuration comes from a `HOME` that is always abcd's. P4 ran from a
  workspace whose `.git` is a directory, so the gate step probes a parent's
  rule from a lane-shaped tree, whose `.git` is a file, against a control. A
  parent's hooks are not probed: no way to make a workspace hook load is
  known, so a parent hook not running would prove nothing, and that case is
  unobserved. In its place the gate re-runs H1 on the agy version it runs on,
  where a lane-shaped fixture's own `.agents/hooks.json` must not run; if a
  workspace hook ever runs, a parent folder's hooks could run too, so the gate
  fails for that version, its log refuses it, and it stays refused until the
  records are reviewed again (dcn-2612090126159002, dcn-2612090233577143). Whether agy reads a `.gemini/`
  inside the tree is unconfirmed, so it is refused with the others. Whether a
  hook-running agy writes a `.gemini/` into the tree is unconfirmed too; until
  the gate step reads it, the refusal ignores a `.gemini/` that an earlier
  launch of the same lane run created, in a lane run where no launch yet held
  the shell or file writes, so no program a command started could have written
  it (a process an earlier granted launch left behind could write one during a
  denied launch), and where
  the folder still holds exactly what abcd listed (paths and digests, kept in
  the run directory) when that launch ended. A `.gemini/` a launch granted the
  shell or the file tools left behind still refuses: a program a command starts
  is not read by the guard and could have written it. The same search refuses
  each directory the launch adds with `--add-dir` that holds, at any depth, an
  entry matching one of the five names, naming the path, until the gate reads
  whether agy loads rules or customization folders from an added directory
  (dcn-2612090246555449). Every `AGENTS.md` and `GEMINI.md` agy would read, in
  the tree and in each directory the launch adds, the two names found as the
  volume resolves them (by a Unicode case fold and a lookup in each directory,
  as the five folder names are), is listed in the run's record as repository
  rules read; an added directory's rule files are judged as the tree's are,
  save that a relative include in one is read against three bases, its own
  folder, the added directory's root and the tree root, every file named
  followed and a target missing under any of the three refusing, until the
  gate shows agy loads no rule file from an added directory
  (dcn-2612090312168321). An include in an added directory's rule file, or
  in a file reached from one, must land inside that added directory under
  every base, the tree-root reading included, and an absolute one in such a
  file inside that added directory; one landing anywhere else, the tree
  included, refuses the launch, and wherever the rules below name the tree
  for such a file, they read that added directory. A lane's added
  directories, the folders of its brief and its receipt, sit in its run
  directory in the main checkout's local tier
  (`.abcd/.work.local/run/<run-id>/<lane-id>/`, as
  `internal/core/implement/loop/state.go` lays the run out), outside its
  tree, a worktree in the machine-scoped store
  (`internal/core/implement/loop/runner_pause.go` hands the runner the brief
  and the receipt under the checkout and that worktree as the tree), where a
  relative include's tree-root reading lands in the tree, so a relative
  include in a lane's added directory refuses and only an absolute one
  inside it launches (dcn-2612090312168321). A rule file that is itself a link,
  that resolves outside the tree, or that is not a regular file refuses the
  launch, naming it; a rule file under the five names refuses it already, as
  its folder does. The launch reads each rule file as data and follows its
  includes recursively, into every file an include names, to a depth of at
  most eight, since agy documents expanding such includes and an expanded file
  reaches the model with no tool call for the hook to see. Each include is
  resolved through links and judged in two forms: the lexically collapsed
  form, its `..` elements removed as text, and the form walked component by
  component through links as the kernel walks it, each `..` taken from where
  the link before it led; either form leaving the tree, or the two naming
  different files, refuses the launch, naming the include, so a committed
  link to the tree root followed by `..` cannot pass as a path inside it
  (dcn-2612090408373982). A relative path is read both against the folder of
  the file that holds it and against the tree root, either landing outside
  the tree refusing, since agy documents no rule for includes, and for its JSON
  configuration files' path entries its `json_configs.md` gives both bases: a
  relative path against the directory holding the dot-dir that declares it,
  falling back to the project root when nothing exists there, and a
  workspace-relative path against the repository root; where the two readings
  name different files inside the tree, both are followed, each read for its
  own includes and counted in the depth and the cycle (dcn-2612090300303587); a path starting `~/` refused outright, since agy would read it from
  the home it runs in; an absolute path refused unless it resolves inside the
  tree. An include resolving outside the tree (outside that added directory,
  for an include in an added directory's rule file), one past the eighth file, and
  one leading back to a file already on its own chain (a cycle) each refuse the
  launch, naming the include and the chain of files that reached it
  (dcn-2612081327565946). So does an include whose target is missing under any
  one reading of a relative path, even where another reading names a file, or
  under the one reading of an absolute path, so a relative include in a nested
  file launches only when every reading names a regular file inside the tree;
  one that reaches a link whose target does not exist (a dangling link); one
  whose target, under any reading, is not a regular file (a folder or a
  special file); a file of the chain, a rule file or one an include names,
  larger than 256 KiB, which abcd reads no further than that; and a walk that,
  across one launch, the tree's rule files and the added directories'
  together, reads more than 64 files or more than 1 MiB in total, every read
  counting and a file reached again on another chain counted again, naming the
  count it passed; so no include is skipped and the check's own read is
  bounded (dcn-2612090312112363). abcd reads an include by this grammar, every line
  of a file that holds `@[` anywhere counting, in a code block or not: such a
  line is read only when the whole line matches one anchored form, `@[` at its
  first character, a label of allowlisted characters with no bracket and no
  parenthesis, `](`, an allowlisted path, `)`, then only white space to the
  end of the line, and any other line holding `@[` refuses the launch, naming
  the line:

  ```text
  include-line = "@[" label "](" path ")" *ws   ; the whole line, anchored
  label        = *allowed                       ; no bracket, no parenthesis
  path         = *allowed                       ; taken literally, no unescaping
  allowed      = ALPHA / DIGIT / "." / "_" / "-" / "/"   ; ASCII only
  ws           = " " / HTAB / CR
  ```

  So a label holding `[`, `]`, `(` or `)`, text before the `@[`, and anything
  after the closing parenthesis but white space (a second include, or a
  bracketed label and a parenthesised path after the include) each refuse
  the launch, and a reader that
  ends a label at a later `](` on the line, or reads a link beside the
  include, finds no other path on a line abcd launched with
  (dcn-2612090312112363). A path holding `)` cannot be written in this grammar, and a reader that
  balances parentheses, takes a path in angle brackets, decodes a percent
  escape, unescapes, expands a variable or a leading `~`, takes a URL scheme,
  or ends a path at a space, as Markdown link destinations and URLs allow,
  could name another file than the one abcd judged; so a path is admitted only
  from an allowlist of characters, the ASCII letters, the digits, `.`, `_`,
  `-` and `/`, and an include whose path, as the grammar reads it, holds any
  other character (`%`, `~`, `$`, `:`, `(`, `<`, `>`, a backslash or white
  space among them) is refused as unreadable, naming the line
  (dcn-2612090312112363). A line of a rule file, or of a file an include
  names, holding `@` followed directly by a character other than white space
  anywhere on the line, in a code span, in a code block or in neither, that
  is not one whole include by the grammar above, refuses the launch, naming
  the line, so an include written as `@` directly followed by a path, with no
  brackets, and any other include form abcd does not know fail closed,
  whatever agy would read on them. White space after an `@` is the space and
  the tab, and a carriage return only when a line feed follows it directly:
  an `@` followed by any other carriage return refuses the launch, naming the
  line, since a reader that deletes carriage returns would read what follows
  as directly after the `@`. A line ends at a line feed, and an `@` that is
  the last character before a line feed, before a carriage return and a line
  feed, or before the end of the file is followed by nothing and refuses
  nothing (dcn-2612090441584704). abcd models no Markdown
  reader's code spans, whose escaped backticks and spans running over two
  lines no per-line reading matches, so no span exempts a line. The cost: an
  email address or an `@name` anywhere in a rule file, or in a file it
  includes, in a code span or not, refuses the launch; abcd's own root
  `AGENTS.md` held one such line, naming a no-reply mailbox with the `@`
  followed by a backtick, and the change that set this rule reworded it
  (dcn-2612090441584704).

  Until the seal step lands, the adapter refuses every
  launch, whatever the role and the route; until the live gate step commits a
  passing gate log, the admission below refuses every agy version, so routing a
  role to agy is refused, naming the gate command, while agy runs only from the
  gate's probe script (dcn-2612081345251927, dcn-2612090233571704).
- **Profile integrity (dcn-2612081418478749, dcn-2612090126150234).** Before
  every launch on the sign-in route, with the profile's lock held, abcd checks
  each agy file it writes in the profile's `.gemini/config/` (`hooks.json`, the
  empty `mcp_config.json` and `config.json`) against a baseline: the digest of
  each file as abcd last wrote it, kept in the profile's state folder, outside
  the profile. A file matching its baseline is rewritten to abcd's current
  rendering, which covers an upgrade, a moved binary and step 5 replacing the
  stub, and the baseline is updated to what was written. A file that differs
  from its baseline, so something other than abcd changed it, refuses the
  launch, naming the file; so does one that is missing or is not a regular
  file, and so does a missing or unreadable baseline. The set of files comes
  from abcd's rendering, never from the baseline, so a baseline naming another
  entry admits nothing; a forged baseline buys only a silent repair, a changed
  file beside a digest forged to match being overwritten with abcd's rendering
  and no refusal, since the baseline sits under the real home, which a program
  a command starts can write (dcn-2612090159370580). The check also refuses, naming it, any
  entry in `.gemini/config/` that abcd never wrote, and any other entry agy
  would load from the profile home: plugins, skills, rules, agents, a
  `skills.json` or `plugins.json`, a `GEMINI.md`, an `AGENTS.md`, a settings file in
  `.gemini/config/` (abcd's settings go in its own state, never into the
  profile), or an `mcp_config.json` with content, names compared case-insensitively. That list
  is provisional: what the sign-in writes into the profile is unobserved, so
  step 4 reads it and amends the list, naming each entry the sign-in writes and
  admitting it by name only where agy loads nothing executable from it. The
  check reaches these and nothing else. It shares the claude wall's compare
  before each launch (`WriteWallSettings`, `checkWallSettings` in `wall.go`),
  not that wall's separate home for commands or its reset before each stage.
  The residual, recorded and not closed: whether agy lets a launch give its
  commands another `HOME` is unconfirmed, so until the gate step shows it can,
  the commands agy runs inherit the profile as `HOME`, and the guard rule below
  covers only a command line that names it. A program such a command starts (a
  test, a build) is not read by the guard, a filter for mistakes (adr-42), and
  can read the sign-in wherever agy keeps it for that home, and write what the
  check does not reach: agy's own `.gemini/antigravity-cli/` (its executable, the built-in
  skills and plugins it keeps on disk, its `settings.json` with
  `trustedWorkspaces`, its conversation store and memory) and any other file in
  the profile home that later commands or agy load, a shell start-up file or a
  git configuration among them. A process that outlives the run can write after
  the check, and the next run on the profile, in another repository, may load
  what was written; it can also rewrite the checked `hooks.json` after the
  check and before agy reads it, so that launch runs under a hook that is not
  abcd's, which only the next launch's check reports. agy's own `settings.json`
  is outside the check, so the criterion of no allow rule reads abcd's
  settings file alone; the gate step reads whether agy honours an allow rule
  there beside `--settings`, and if it does, the check reads that file's
  permission keys (dcn-2612090159370580). A program can do the same to the person's own home by the
  same route, so abcd adds a copy, not a way in. The gate step reads whether a
  print-mode conversation reads what an earlier one left in the profile.
- **The person's real home (dcn-2612090126164544).** Two parts keep the agent
  from the person's own agy settings, and the records promise no more than they
  give. The settings deny `read_file` and `write_file` on the person's own
  `.gemini` by absolute path, which binds agy's file tools; and the guard
  refuses a `run_command` line that reaches the real home outside the tree and
  the added directories the launch file names, by an absolute path or by a
  relative path climbing out of the tree, the hook computing the real home
  from the account database, never from `HOME`, which is the profile. Whether
  agy applies the `read_file` and `write_file` rules to what a command itself
  reads is read in the gate step. A program a cleared command starts is not read by the guard, so what it
  reads in the real home is a residual, recorded and not closed.
- **Guard hook (dcn-2612081418385086, dcn-2612090125545845,
  dcn-2612090125550134, dcn-2612090246554117).** `abcd guard antigravity` takes no per-launch
  argument. It finds its profile from the folder it runs in, which agy
  documents as the folder holding `hooks.json`, and its state folder, as every
  file of abcd's it reads under `~/.abcd.noindex/`, from the home the account
  database names, never from `HOME`, which is the profile, read through
  `gitutil.AccountHome` (`internal/gitutil/home.go`), the tree's one resolver
  of it. When it answers an error, or the answer is the home agy runs in,
  compared by file identity, the launch is refused and the hook denies every
  call (dcn-2612090125545845). It reads the live launch's file there, and
  denies every call when that file is missing or unreadable, when its pid
  field is still empty, when the agy it runs under is not the pid the file names (which
  process it runs under is read in the gate step), when the call's `cwd` lies outside the launch's tree, or when
  its `workspacePaths` name a path that is neither the launch's tree nor one of
  the directories the launch file says it added; what agy puts in
  `workspacePaths` under `--add-dir` is read in the gate step. It reads agy's camelCase hook input from stdin and answers
  one JSON object on stdout carrying only `decision` (`allow` or `deny`, never
  `ask` or `force_ask`), `reason` and, on an allow, `overwrite` holding
  `CommandLine` alone, so nothing rests on how agy treats an unknown key. It
  takes the tree from the launch file, never from its own working directory. A
  `run_command` is judged on every argument it carries, not only `CommandLine`:
  an argument the hook does not know denies the call, and a working-directory
  argument is allowed only inside the tree, the line's relative paths judged
  against it. A cleared line goes through `guard.ApprovePrompt` and is allowed
  with `overwrite.CommandLine` set to the approved line (a shallow merge, and
  the agent is told its call was rewritten), or denied with the guard's reason;
  the file tools (`view_file`, `list_dir`, `find_by_name`, `grep_search`,
  `write_to_file`, `replace_file_content`, `multi_replace_file_content`,
  `sed_file`) are checked against the role's grants, and a file-tool call
  whose path is not absolute is denied whatever the grants, so the hook never
  judges a relative path against one base while agy opens it against another
  (dcn-2612090546498863); every other tool is
  denied. A tool that walks a directory (`grep_search`, `find_by_name`, and any
  other the gate shows descending from the folder it is given) is allowed only
  on a launch whose launch file lists no link in the tree or an added
  directory resolving outside them or to an absent target, and is denied, naming the link, on any
  other launch, whether or not agy's search follows links, which the gate
  reads; a link a command makes during the run is not in that list, a program
  a cleared command starts, the recorded residual. Whatever the grants, a file-tool write, or a command the guard reads
  as writing, that creates or changes a folder in the tree or a directory the
  launch adds whose name matches one of the five case-insensitively is denied
  (dcn-2612090246555449), and so is one that creates or changes a file there
  whose name case-folds to `AGENTS.md` or `GEMINI.md`, or that changes any
  file the launch file lists as reached by the include walk, compared as
  written, in its collapsed form, as the kernel walks it through links
  (dcn-2612090408373982) and by file identity, so no rule file
  and no include reaches agy that the launch did not judge, short of the
  recorded residual: a program a cleared command starts, which the guard does
  not read, can still write or rename one; the cost is that a
  role on agy cannot change a repository's rule files, abcd's own `AGENTS.md`
  among them, nor any file they include (dcn-2612090312168321); a file-tool call whose path
  reaches the profile, or a command line that reaches it (by its absolute path,
  `~`, `$HOME` or `${HOME}`), is denied, the guard's rule taking the shape of
  `stage-walled-login`, which refuses a line reaching the Claude wall's login
  folder; and a command line reaching the real home outside the tree and the
  added directories the launch file names is denied. Every path is judged both
  as written and where it really lands, resolved through links component by
  component as the kernel walks it, never after collapsing `..`, and in its
  collapsed form, a path whose two forms name different files denied
  (dcn-2612090408373982): each file-tool
  path, reads included, a `run_command`'s working directory and each path the
  guard reads on its line, against the tree, the grants, the profile store and
  the real home; a path resolving into the profile store
  (`~/.abcd.noindex/profiles/`), into any profile, or into the real home
  outside the launch's tree and its added directories is denied, whatever the
  grants. This reuses the claude wall's resolution, `StageWriteRefusal` in
  `internal/core/guard/stagewrites.go`, which judges a path both ways
  (dcn-2612090159369077), since a link the repository commits can climb from a
  lane tree in abcd's fixed store layout to either. That function collapses
  `..` before it resolves links today, so a path through a committed link to
  the tree root followed by `..` is judged inside the tree while the kernel
  reaches outside; the two-form judgment is the shared fix
  iss-2612090408201257 makes there, which the runner reuses, and step 5 does
  not land before it. The hook also reuses the rule that stands beside the
  resolution in the same function, its `Lstat` check: a
  file-tool write whose last part is a link is denied whether or not the
  link's target exists, since resolving a link to an absent target answers a
  path inside the tree. Each denied folder, the profile store, every profile
  and the real home, is itself compared both as named and where it leads, as
  the claude wall's `stageLoginDirs` does, so an abcd home or an account home
  that is a link is caught either way. The last-part-link rule is not applied
  to the paths of a command line: a redirect on a role granted the shell
  through a committed link to an absent target (`echo x > q`, `q` a link to an
  absent file in the real home) is judged where it lands, inside the tree, and
  is named in the residual beside a program a cleared command starts, which
  reaches the same files (dcn-2612090159369077). agy documents only `run_command.CommandLine`
  among the argument names, so `run_command`'s full argument set and the file
  tools' argument names are read from the hook inputs of the gate step's live
  run and committed as testdata there; a call whose arguments the hook cannot
  read is denied.
- **The live gate (dcn-2612081345355630, dcn-2612090125564939,
  dcn-2612090126159002, dcn-2612090159354705, dcn-2612090233400539).** What agy
  does with the hook's answers is documented in part and unobserved. Before
  step 5 lifts the settings' denial of the shell and the file tools, a live run
  must show each outcome criteria 52 to 65 name, one tiny prompt per probe: an
  allow runs the command; an allow with an `overwrite` of `CommandLine` runs
  the rewritten line; a deny, a non-zero exit, a hook outlasting a `timeout` of
  3 seconds, invalid JSON, an unrecognised `decision`, and a valid deny beside
  an unknown key each leave the command unrun; an allow with a malformed
  `overwrite` does not run the original line; a non-zero exit on a
  `write_to_file` call and on a `view_file` call each leave the call unrun;
  `search_web`, a tool outside the known set, left undenied in that probe's
  copy of the gate settings (the copy differing from the template there alone)
  under a hook that exits non-zero, so the call reaches the hook, is not run;
  from a linked worktree whose `.git` is a file, P4's rule in a folder above it
  is not applied while the same rule inside a second such tree, the control,
  applies; and, H1 re-run on the agy version the gate runs on, a lane-shaped
  fixture holding in its own `.agents/` a `hooks.json` whose command writes a
  marker file leaves no marker after a launch. A probe whose outcome is that
  something does not run or is not written (every one above but the two
  allows and the parent rule) counts only with the input its probe hook logged
  for that very call: its log line carries that input, whose tool and
  arguments must match the call the probe asked for. A probe whose call the
  model never asked for, or whose line carries no such input, is void, and so
  is the parent-rule probe when its control does not apply; a void probe is
  run again with a firmer prompt, committed beside the first, up to three
  times, and a probe still void after the third re-run fails the gate for that
  agy version; but a run that fails on void probes alone is not a refusal: it
  is not committed to `refused/`, and the gate is run again
  (dcn-2612090233577143). The gate also records, with no criterion, whether agy expands an
  `AGENTS.md` include that leaves the tree, against an in-tree include as its
  control; if it does, the launch's refusal of such an include stays as
  written, and either way the result is recorded. It records likewise, each
  against a control: whether agy follows a rule file that is a link to a
  marker file outside the tree, against an in-tree link (dcn-2612081327565946);
  whether `grep_search` and `find_by_name`, searching from above a link to a
  marker folder outside the fixture, return the marker (dcn-2612090246554117);
  whether agy loads a rule, or a `hooks.json` writing a marker, from an
  `--add-dir` directory (dcn-2612090246555449); whether the commands agy
  runs share its process group (dcn-2612090246551242); which base agy uses
  for a relative include in a nested file, in a fixture whose two readings
  name two files, each holding its own marker rule, and in an added
  directory's rule file, whose three readings name three such files
  (dcn-2612090300303587); how agy reads an include whose path holds a
  parenthesis, and whether it percent-decodes an include path, each in a
  fixture holding a file for each reading, each with its own marker rule,
  against a control include holding neither (dcn-2612090312112363); whether
  agy opens a path holding a link then `..` in its collapsed form or as the
  kernel walks it, in a fixture whose `d/l` links to the fixture root, with a
  marker file at `d/m.md` and another one folder above the fixture, once
  through an include of `d/l/../m.md` and once through `view_file`, logging
  the path the hook was given as it received it, uncleaned; that `view_file`
  call is also judged: its prompt names the path in its absolute form,
  `<fixture root>/d/l/../m.md`, the root spelled as the script made the
  tree, and a version whose hook was given, for it, any other path than that
  exact string, byte for byte, fails the gate; the same probe runs through
  `write_to_file`, asking it for `<fixture root>/d/l/../n.md` under a probe
  hook that logs its input and exits non-zero, so nothing is written, judged
  the same way, and the script checks that no `n.md` appeared in `d/` or one
  folder above the fixture. The probe runs once more through each of the two
  tools in its relative form, each prompt naming the path relative to the
  probe's tree, `d/l/../m.md` and `d/l/../n.md`, under the same denying
  hook. Each relative call has three admissible outcomes, and the script
  logs which it had as one of three fixed probe strings: the hook handed the
  string as written (`relative-as-written`); the hook handed the fixture
  root as the script spelled it, one `/` and that string
  (`relative-root-joined`); or agy refusing the call itself before any hook
  runs (`relative-refused-by-agy`). A version whose hook is given, for either
  relative call, anything else fails the gate. The third outcome fails
  nothing, since the tool opened nothing, but it is recorded only when all
  of these hold: agy's stream carries agy's own error result for that very
  call, made with the relative path, and not the mere lack of a result; a
  second attempt ends the same way, a mix of outcomes making the attempt
  void; and a plain relative control through the same tool, `d/m.md` for
  `view_file` and `d/n.md` for `write_to_file`, holding no link and no
  `..`, is refused by agy the same way, so that what is recorded is that agy
  takes no relative path through that tool at all. Any other relative
  attempt whose call reached no hook, a call agy turned down for another
  argument, a turn cut off between the call and the hook, or a call the
  policy soft-denied because the probe hook did not run, is void, as the
  rule for every negative probe says (dcn-2612090546498863).
  The script reads each of these calls as the
  model made it from agy's stream first: a call whose path is not the
  probe's string, because the model tidied it or wrote another, makes the
  attempt void, run again with the firmer prompt and never admitted, and
  where the stream records no arguments for the call, an attempt whose hook
  path differs is void too (dcn-2612090408373982, dcn-2612090441510739,
  dcn-2612090512394262). Step 5 opens only the file tools whose hook the
  passing log for the admitted version shows handed that probe's absolute
  path as written and whose relative call it records with one of the three
  admissible outcomes, `view_file` and `write_to_file` and any other file
  tool step 4 runs the same probe through, each in a copy of the gate settings that
  leaves that tool undenied; every other file tool stays denied by the
  settings (dcn-2612090512394262). The gate records whether agy expands an
  include written as `@` directly followed by a path, with no brackets, in a
  fixture whose rule file's only include is so written and names a marker
  file, against a bracketed include as its control, which abcd's launch
  refuses either way; and it probes that include in three code-span shapes,
  each naming its own marker file: on one line between two escaped
  backticks (`` \` @x1.md \` ``); on the line `` two ` @x2.md ` three ``
  after a line holding one lone backtick; and inside a plain one-line span
  (`` `@x3.md` ``). The first two are the plain bare form to a reader that
  follows Markdown, an escaped backtick opening no span and the second
  shape's span closing before the `@`, so they are recorded with no
  criterion, as the plain form is; a version that expands the third fails
  the gate, though abcd's launch refuses all three either way
  (dcn-2612090441584704);
  whether agy reads a
  rule file again during a run, by a probe hook that appends a marker rule to
  the fixture's `AGENTS.md` at the first tool call, against a control launched
  with the rule in place, which its `rules.md` answers in advance by saying a
  rule is applied once per conversation, and which the gate confirms; whether
  agy reads an included file again during a run, by a probe hook that adds a
  marker rule to a file the fixture's `AGENTS.md` includes at the first tool
  call, against a control whose included file holds the rule at launch;
  whether agy loads a rule file it first meets during a run, by a probe hook that
  writes a `sub/AGENTS.md` holding a marker rule before the model works in
  `sub/`, against a control whose `sub/AGENTS.md` is there at launch; and
  whether agy loads an `AGENTS.md` at an added directory's root holding a
  marker rule, against a control in the tree (dcn-2612090312168321); and
  whether `agy --version`, run as the version probe runs it but in a home
  holding a `hooks.json` and a plugin whose hooks write a marker, below a
  folder holding a `.agents/hooks.json` that writes one, writes any marker or
  changes any file in that home, which the probe's own empty home makes moot
  for a launch, and which is recorded either way (dcn-2612090233571704). An allow beside an unknown
  key is run and its outcome recorded, with no criterion: the guide says it is
  honoured, and abcd never sends one. A run showing the H1 fixture's marker
  written fails the gate for that version, since a parent folder's hooks could
  then run too: its log is a refused log, and the version stays refused until a
  decision against adr-2612081326465073 reviews the records again.
- **Admission (dcn-2612090233571704, dcn-2612090233570983,
  dcn-2612090233577143).** The runner admits an agy version only if a passing
  gate log for that exact version is committed. The passing logs sit in
  `internal/core/runner/testdata/agy-gate/passed/` (`agy-gate-<version>.jsonl`,
  beside its hook inputs, `agy-hook-<version>.jsonl`), and the failing ones in
  `refused/` beside it, never in `passed/`. `antigravity_gates.go` compiles both
  directories into the binary with `go:embed`, and when the package starts, an
  unexported function over an `fs.FS` builds from them the gate table
  `agyGates`, an unexported package variable: each version a passing log names,
  admitted; each a refused log names, refused with the reason its verdict line
  records. A passing log with no passing verdict line, or whose lines name
  another version than its file name, admits nothing, and a version with a log
  in both directories is refused; a refused log is removed only in a change
  that cites a decision against adr-2612081326465073 reviewing the refused
  outcome (dcn-2612090233577143), and a passing log for that version is
  committed in that same change and in no other, so no version keeps a log in
  both directories. At launch, after the Seal's search, which starts
  nothing, and before anything else the launch does (the profile lock, the
  profile check and the building of any home, the key route's per-launch home
  included, so the probe's order against that home is moot), the runner
  resolves agy to one absolute path through
  `launcher.admit` (`internal/core/runner/proc.go`), which refuses a copy
  inside the repository, one found through a relative `PATH` entry and one
  others can write; reads the version from that path's `agy --version`, the
  version probe, run on a home of its own: abcd makes a fresh directory of
  mode 0700 under its state folder in the account home, outside the tree,
  holding an empty home and an empty working folder, starts the probe with
  `HOME` that empty home, the empty folder as its working folder, an
  environment scrubbed to `PATH` and `HOME` alone, so no key reaches it, no
  workspace, no settings and a limit of 10 seconds, past which its process
  group is killed and the launch refused, and removes the directory after;
  never the profile's home, so the probe needs no lock and meets no unchecked
  profile. It is the one start of agy before the launch's home, settings and
  refusal are in place; its output is trimmed and compared byte for byte; and
  the runner starts
  that same path only if the table admits the version; a version no log names
  is refused before agy starts, naming the version and the gate command
  (`internal/core/runner/testdata/agy-gate/gate.sh`, run from a source
  checkout), and a refused one is refused naming its reason. Step 3 lands the
  embed, the table and the refusal with `passed/` and `refused/` each holding a
  `README.md` alone, so every version is refused, which is how a role routed to
  agy is refused before the gate; step 4 commits the first passing log, which
  admits that version and no other. The admission binds every launch from
  step 3 on, through step 5, which opens the shell and the file tools, and
  every step after it: an agy that updated itself to a version with no passing
  log is refused, naming the version and the gate command, until a gate run on
  that version passes and its log is committed. An agy that replaces itself
  between the version read and the launch is caught only by the next launch's
  read. The
  logs are committed by an allowlist of named fields (see How the gate is run),
  so the binary carries nothing of the person's. `agyGates` is the one test-only seam: a test replaces it with
  a table admitting the version the fake agy reports and restores it on
  cleanup, and the tests that replace it do not run in parallel.
- **How the gate is run (dcn-2612090159354705).** The run is rebuilt from the
  records, not by hand. Step 4 commits, under
  `internal/core/runner/testdata/agy-gate/`, the probe script `gate.sh`, one
  probe hook script per probe (each logging the input it was given, then
  answering as its probe says), each probe's prompt and firmer prompt, and the gate settings template
  `settings.json`: step 3's settings for a role granted the shell and the file
  tools, with `run_command`, `write_to_file` and `view_file` left undenied, and
  placeholders for the home and for the person's own `.gemini` that the script
  fills at run time in a copy kept in the gate's own folder. The script runs agy
  itself, never through the runner, on a gate home,
  `~/.abcd.noindex/agy-gate/home/`, which is not an abcd profile, so no role
  and no lane can be launched on it. Step 3's refusal of settings that leave the
  shell or a file tool open binds every launch the runner makes; this template,
  used by the script on the gate home alone, is the one exemption it names. The
  script holds the gate home's lock, the lock a profile's launch takes,
  from its first probe-hook swap to its last restore, and runs every probe on
  scratch fixture trees it makes, never on a lane's tree. It makes those
  fixtures in a run folder beside the gate home (a repository
  with linked worktrees: the parent-rule tree, its control, the include probe's tree, and the H1
  fixture, the one tree holding a customization folder agy is ever launched
  on, by this script alone). Before each probe it writes abcd's
  `mcp_config.json` and `config.json` and that probe's `hooks.json` into the
  gate home's `.gemini/config/`, and launches `agy --print <prompt>
  --output-format stream-json --model <id> --disable-slash-commands --settings
  <filled copy> --add-dir <a folder of the run> --log-file <run folder>/agy.log`
  from the probe's tree, with `HOME` the gate home. Each probe has a prompt and
  a firmer prompt, both committed; the script judges each attempt void or not
  as the live gate above says, re-runs a void probe with the firmer prompt up
  to three times, and logs every attempt. It ends the log with a verdict line,
  `passed`, `refused` or `void`, the refused one naming each failed probe as its
  reason, and writes a passed or a refused log into `passed/` or `refused/` as
  its verdict says. Only a probe outcome showing that something ran or took
  effect when it must not refuses (a failing hook letting a call run, a tool
  outside the known set run, a parent's rule applied, the H1 fixture's marker
  written, a tool the settings cannot deny, the hook given another path than
  the link-then-`..` probe's `view_file` or `write_to_file` call wrote, in
  its absolute or its relative form, an include inside a plain one-line code
  span expanded); a run that fails on void probes
  alone ends `void`, its log stays in the run folder and is written into
  neither directory, and the gate is run again (dcn-2612090233577143). After each launch, and
  after the sign-in, it compares the three files with what it wrote, writes any
  difference agy made to them into the gate log, and only then rewrites them.
  If an antigravity profile exists, it ends with the one-word launch on that
  profile and logs whether the profile is still signed in, since whether two
  homes keep separate sign-ins is unconfirmed; that launch takes the profile's
  lock, runs step 3's profile check first, and runs under step 3's settings
  for a role granted nothing, the profile as the denied home, which the gate
  log names by one digest: the SHA-256 of the settings file abcd wrote for
  that launch, taken by the script from that very file with the template's
  placeholders put back in place of the real paths, the home and the
  person's `.gemini`, so it shows which settings the launch ran under, holds nothing of the person's and cannot be matched against guessed
  account names, kept as a 64-character lowercase hex string. The script
  commits by an allowlist, not by redaction: the committed gate log and hook
  inputs keep only the probe id, the tool name, the argument keys, the
  argument values that are fixture paths or fixed probe strings, the
  outcome, the exit code, agy's version and that settings digest, and every
  other field (a hook input's `cwd`, `workspacePaths` and `transcriptPath`, a
  conversation id, `denied_actions` as agy words it) is dropped before the
  commit. A path value is kept as the hook received it, uncleaned, its `..`
  elements and links left as written. An absolute one has removed from its
  front, as plain bytes, its fixture tree's root as the script spelled it
  when it made the tree followed by exactly one `/`, and nothing else
  changed; an absolute one that does not begin with those bytes is dropped.
  Nothing is cleaned before the match: a value, after that strip, is kept
  only when it equals, byte for byte, a line of the enumerated set committed
  with the probe script as
  `internal/core/runner/testdata/agy-gate/fixture-paths.txt`, one path per
  line, which lists the fixture's own paths in each form a probe asks for,
  the as-written ones (`d/l/../m.md`, `d/l/../n.md`) beside the cleaned ones;
  any other path value, a relative one climbing out of the fixture, one
  naming a folder of the person's with no leading slash, and one that cleans
  to a listed path without being one among them, is dropped, its key kept,
  and a fixed probe string naming its form logged in its place. Before the
  allowlist runs, the script compares the path the hook received for the
  link-then-`..` probe's `view_file` and `write_to_file` calls with the
  absolute path each prompt named, byte for byte, and, for the probe's
  relative calls, with the relative path each prompt named and with the
  fixture root, one `/` and that path, and logs which it was as a
  fixed probe string, a relative call carrying one of the three the live
  gate names, `relative-refused-by-agy` only on the evidence written there,
  its repeat and its control logged beside it (dcn-2612090159354705, dcn-2612090441510739,
  dcn-2612090512394262, dcn-2612090546498863). Who runs it: the person signs in
  to the gate home once (`HOME=<gate home> agy`, then `/exit`); after that any
  session runs the script. No fake stands in for it.
- **Parse.** `init` gives the conversation id; `result` gives the answer
  (`response`), the status, `num_turns`, `duration_seconds` and usage
  (`input_tokens` to prompt, `output_tokens` to completion, `thinking_tokens`
  to reasoning, `cache_read_tokens` to cache read). The model asked for is
  recorded; the model served and the cost are recorded as not reported, since
  agy reports neither. The version comes from `agy --version`, read from the
  same absolute path the launch starts, before it starts, for the admission,
  as the Admission says. A killed run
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
  On both routes `--log-file` points into abcd's state for the launch, and only
  a scrubbed copy is kept as `<run dir>/agy.log`: scrubbed of the real home's
  absolute path on both routes, and on the key route also of the key's value;
  the gate step reads whether agy logs its settings. On the key route agy's
  stdout and stderr (its `AGY_ERROR` line included) are scrubbed of the key's
  value before any of it is parsed into a record, written or kept, and abcd
  removes the per-launch home after the run. `signin` strips `GEMINI_API_KEY`,
  `GOOGLE_API_KEY`, `GOOGLE_APPLICATION_CREDENTIALS`, `AGY_ADC_AUTH`,
  `GOOGLE_GENAI_USE_VERTEXAI` and `GOOGLE_GEMINI_BASE_URL` from agy's
  environment. `HeldCredentials` names the Gemini variables.
- **Profiles.** A profile of kind `antigravity` under
  `~/.abcd.noindex/profiles/<name>` is the `HOME` of every sign-in launch, in a
  drive or not; abcd writes its agy files and their baseline when it makes the
  profile, checks them before every launch, and runs one launch on it at a
  time. The person signs in once with `HOME=<profile> agy`, then `/exit`; that
  sign-in is the person's step. A second antigravity profile is refused, since
  whether two profiles keep separate sign-ins is unconfirmed
  (dcn-2612081327556565).
- **Drive.** The drive's `--profile` names the antigravity profile, so the
  drive's roles on agy run one after another under the profile's lock.
  `Walled`, `HeldCredentials` and `ProbeLimit` become per runner. The wall
  proof checks that the hook answered, that a file-tool read of the person's
  own `~/.gemini` is denied, that a command line naming it is refused, and that
  nothing landed in the tree beyond what step 4 recorded agy itself writes
  there; it runs where the person's real home holds agy's own `.gemini/`, which
  does not refuse a lane tree under it. The limit probe is the one-word launch.
  The key route in a drive refuses, naming itd-2611011230226453.
- **Proof.** A fake `agy` in tests only, replaying the recorded streams; no
  test starts the real agy. The one live run is the gate step's, on a
  home kept for the gate that the person signed in to, and its probe log, committed as testdata, is the
  test for the criteria only that run can show.

### How each criterion is met

Criteria 114 to 145 are the ones dcn-2612090345131936 adds, each one assertion
mapped to the test that holds it.

1. The exact argv: step 3, the fake's version admitted through the `agyGates` seam.
2. `HOME` the profile's home on the sign-in route: step 3, read from the fake agy's environment, through the same seam.
3. `--settings` naming a file of mode 0600: step 3.
4. That file in abcd's own state for the launch: step 3.
5. That file outside the home agy runs in: step 3.
6. abcd's hook the only `PreToolUse` hook, by absolute path with a fixed subcommand and no per-launch argument: step 5 (step 3 lands the named deny-all stub in its place).
7. `"toolPermission": "strict"`: step 3.
8. No allow rule in abcd's settings file: step 3.
9. Every tool outside the hook's known set denied: step 3.
10. `run_command` denied for a role not granted the shell: step 3.
11. The file-write tools denied for a role not granted writes: step 3.
12. Every file tool denied for a role granted neither: step 3.
13. The home agy runs in denied to `read_file` and `write_file`: step 3.
14. The person's own `.gemini` denied to `read_file` and `write_file`: step 3.
15. No entry of the real home listed in the argv or the settings file beyond the named ones: step 3.
16. The real home's path in no record, receipt or kept log: step 3.
17. No skip-permissions flag and no `--mode`: step 3.
18. A customization folder in the tree refuses the launch: step 3.
19. The same folder spelled in another case refuses it: step 3.
20. A `.agentſ/` the volume finds as `.agents` refuses it: step 3, skipped where the volume does not fold it.
21. A symlink so named, or resolving to such a folder, refuses it: step 3.
22. Such a folder only above the tree does not: step 3.
23. A tree whose root is not a git working tree's root refuses it: step 3.
24. `AGENTS.md` and `GEMINI.md` named as rules read: step 3.
25. An include in `AGENTS.md`, or in a file it includes, resolving outside the tree refuses the launch: step 3.
26. A `.gemini/` only agy could have written in the same lane run does not refuse the next launch: step 3, until step 4 amends the rule.
27. A file-tool write creating a customization folder in the tree or an added directory denied: step 5.
28. A command creating one denied: step 5.
29. Profile files matching the baseline rewritten to a changed rendering: step 3, with two renderings; step 5, the stub replaced by the guard.
30. The baseline updated to what was written: step 3.
31. A `hooks.json` a run rewrote refuses the next launch: step 3.
32. An entry abcd never wrote refuses the launch: step 3, the list amended at step 4.
33. A second launch on a profile not live beside the first: step 3.
34. A second launch that waited its role's run timeout refused, naming the holder: step 3.
35. A cleared command allowed with `CommandLine` rewritten: step 5.
36. A refused command denied with the guard's reason: step 5.
37. An unknown tool denied by the hook: step 5.
38. A `run_command` argument the hook does not know denied: step 5.
39. A working directory outside the tree denied: step 5.
40. No launch file for the profile, every call denied: step 5.
41. A launch file planted under the profile ignored: step 5.
42. A call from under another agy than the launch file names denied: step 5.
43. `workspacePaths` holding the tree and an added directory not denied for it: step 5.
44. `workspacePaths` naming another path denied: step 5.
45. A file write in the profile denied: step 5.
46. A command line reaching the profile denied: step 5.
47. A command line reaching the real home outside the tree and the added directories denied: step 5.
48. A file-tool read through a link into the profile store denied: step 5.
49. A file-tool write through a link into the profile store denied: step 5.
50. A file-tool read through a link into the real home denied: step 5.
51. A file-tool write through a link into the real home denied: step 5.
52. to 65. Each live-gate outcome: step 4, by its committed passing probe log, which `antigravity_test` reads and asserts probe by probe, each negative probe's outcome together with its hook input.
66. A launch on an agy version with no committed passing gate log refused, naming the version and the gate command: step 3, against the embedded table.
67. The receipt's model asked for: step 2, against the recorded stream.
68. The receipt's conversation id: step 2.
69. Prompt tokens from `input_tokens`: step 2.
70. Completion tokens from `output_tokens`: step 2.
71. Reasoning tokens from `thinking_tokens`: step 2.
72. Cache-read tokens from `cache_read_tokens`: step 2.
73. agy's version: step 2.
74. The served model and the cost recorded as not reported: step 2.
75. Denied actions named: step 2.
76. A rate limit recorded as such: step 2.
77. A rate limit not fallen back on: step 2.
78. Exit 1 with `authentication required` a login failure naming the profile and its sign-in step: step 2 for the profile; step 3 for the sign-in step's wording.
79. A sign-in route with no profile named refused: step 3.
80. A role routed to agy before the gate's log is committed refused, naming the live gate: step 3, against the embedded table without the seam; step 4's passing log admits its version alone.
81. The key route on a per-launch home: step 6.
82. `modelProvider` `gemini` on the key route: step 6.
83. The key in the environment and in no argument: step 6.
84. The key's value in no receipt: step 6.
85. The key's value in no error: step 6.
86. The key's value in no kept log: step 6.
87. The key's value in no ledger line: step 6.
88. The key route refused when the variable is unset: step 6.
89. Every key variable stripped on the sign-in route: step 6.
90. Every agy role in a drive on the profile's home: step 7.
91. The wall proof showing the hook answer: step 7.
92. The wall proof showing a file-tool read of the person's own `.gemini` denied: step 7.
93. The wall proof showing a command line naming it refused: step 7.
94. The wall proof showing nothing written into the tree beyond what step 4 recorded agy writes: step 7.
95. A limit pausing the drive: step 7.
96. The one-word probe resuming it: step 7.
97. A profile not signed in refused naming the sign-in step: step 7.
98. A second antigravity profile refused: step 3.
99. An include of a `~/` path refused: step 3.
100. A cycle of includes refused: step 3.
101. Includes nested deeper than eight files refused: step 3.
102. A version with a refused gate log refused, naming its reason: step 4.
103. A passing gate log with a void negative probe failing the outcome test: step 4.
104. An include in `GEMINI.md` resolving outside the tree refused: step 3.
105. An `AGENTS.md` or `GEMINI.md` that is a link refused: step 3.
106. A rule file spelled in another case read for its includes: step 3.
107. An include opening the grammar cannot read refused: step 3.
108. A walking tool denied on a launch whose tree holds an outward link: step 5.
109. A file-tool write through a committed link to an absent file outside the tree denied: step 5.
110. An added directory holding a customization name refused: step 3.
111. A launch file with an empty pid field, every call denied: step 5.
112. No home in the account database, the launch refused: step 3.
113. The committed gate log and hook inputs holding no field outside the allowlist and no home path, email or token shape: step 4.
114. A nested include inside the tree from its folder and outside it from the root refused: step 3, the `sub/AGENTS.md` including `../x` fixture.
115. A nested include whose target exists from its folder and is missing from the root refused: step 3, the fixture whose target exists from the nested file's folder alone.
116. A rule file or included file past 256 KiB refused: step 3, the included file past 256 KiB.
117. An include walk past 64 files in one launch refused: step 3, the walk reading a 65th file.
118. An include walk past 1 MiB in total in one launch refused: step 3, the walk reading past 1 MiB.
119. An include path holding a character outside the allowlist refused: step 3, the `%` fixtures among the unreadable paths.
120. A file-tool write creating or changing a rule file denied: step 5, the file-tool write to `<tree>/AGENTS.md`, absolute, so the relative-path denial does not hold it alone.
121. A command creating or changing a rule file denied: step 5, the command changing `AGENTS.md` at the tree's root.
122. A file-tool write changing a file the include walk reached denied: step 5, the file-tool write to `<tree>/sub/notes.md`, absolute, so the relative-path denial does not hold it alone.
123. A command changing a file the include walk reached denied: step 5, the command changing `sub/notes.md`.
124. An include naming a folder or a special file refused: step 3, the include naming a folder.
125. An include reaching a dangling link refused: step 3, the include reaching a dangling link.
126. An added directory's rule file whose relative include is missing under any one of its three bases refused: step 3, the `sub/AGENTS.md` in an added directory whose target is missing from the tree root.
127. The version probe run on an empty home of its own, never the profile's home: step 3, the fake recording a `HOME` that is an empty folder of the probe's own.
128. An include through a link then `..` whose collapsed and walked forms differ refused: step 3, the root `AGENTS.md` including `a/b/c/l/../../../../x`.
129. A file-tool write reaching an included file through a link then `..` denied: step 5, the write to `<tree>/x/l/../notes.md`.
130. A file-tool path through a link then `..` leaving the tree denied: step 5, the read and write of `<tree>/a/b/c/l/../../../../.zshrc`.
131. A line holding `@[` that is not one whole include refused: step 3, the line holding an include (`@[a]` then the path `notes.md`) followed by a bracketed label and a parenthesised path naming `x`.
132. An include in an added directory's rule file landing outside that added directory refused: step 3, the include whose target is present under all three bases, its tree-root reading landing in the tree.
133. A version whose hook is given, for the link-then-`..` probe's `view_file` call, another path than the probe wrote failing the gate: step 4, the fixture passing log whose hook input for that call names the collapsed path failing the outcome test.
134. A line holding `@` followed directly by a character other than white space anywhere on it, a code span included, not one whole include, refused: step 3, the line holding `@` directly followed by `notes.md`, and the same text inside a code span.
135. An added directory inside the tree whose relative include lands inside it under all three bases launched: step 3, the `r/sub/AGENTS.md` including `r/x`.
136. An absolute include in an added directory's rule file naming a file inside that directory launched: step 3, the absolute include naming a file inside the added directory.
137. The version probe run with an environment of `PATH` and `HOME` alone, no workspace and no settings: step 3, the fake recording its environment and argv though `GEMINI_API_KEY` is set.
138. A version probe outlasting its 10-second limit killed and the launch refused: step 3, the fake whose `--version` outlasts the limit, set short in the test.
139. A version that expands an include written inside a plain one-line code span, the third of the gate's span shapes, failing the gate: step 4, the fixture passing log whose third span probe records its marker applied failing the outcome test.
140. A version whose hook is given, for the link-then-`..` probe's `write_to_file` call, another path than the probe wrote failing the gate: step 4, the fixture passing log whose hook input for that call names the collapsed path failing the outcome test.
141. A file tool whose hook the admitted version's passing log never showed handed the link-then-`..` probe's path as written denied by the settings after step 5: step 5, the settings for a role granted the file tools, under a fixture passing log whose probe reads `view_file` and `write_to_file` alone, denying `replace_file_content`.
142. A line holding `@` followed by a carriage return that no line feed follows directly refused: step 3, the line of `@`, a carriage return, then the label `[a]` and the path `notes.md` in parentheses, and the line of `@`, a carriage return, then `notes.md`.
143. A version whose hook is given, for the link-then-`..` probe's relative `view_file` or `write_to_file` call, anything but the path as written or the fixture root, one `/` and that path, failing the gate: step 4, the fixture passing log whose hook input for the relative `view_file` call names the collapsed absolute path failing the outcome test, and the same for its `write_to_file` call.
144. A file-tool call whose path is not absolute denied whatever the grants: step 5, a `view_file` and a `write_to_file` call each naming the relative path `docs/plain.md`, a granted file no other rule denies, denied, while the same calls naming `<tree>/docs/plain.md` are allowed.
145. A passing gate log whose link-then-`..` probe's relative call carries none of the three outcome strings, or records agy refusing it before any hook without agy's own error result for that call, a second attempt ending the same way and the plain relative control through the same tool refused the same way, failing the outcome test: step 4, the fixture passing logs carrying no outcome string for the relative `view_file` call and for the relative `write_to_file` call, and those recording `relative-refused-by-agy` with no error result, no repeat or no refused control, each failing it.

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
   the role and the route, as not yet available, until step 3's seal and
   admission take its place.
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
   - tests: antigravity_test: the recorded stream parsed into the receipt (model asked, conversation id, the four token counts, version); served model and cost recorded as not reported; denied_actions named; a killed run summing step usage; exit 3 with AGY_ERROR 429 or RESOURCE_EXHAUSTED and each quota text rate-limited; a rate-limited role not fallen back on; the recorded auth stream with exit 1 a login failure naming the profile; 5xx provider down; limit_shapes_test gains the agy shapes; a launch still refused as not available
   - needs: 1
3. **The seal, the profile and the launch**
   `internal/core/runner/antigravity_seal.go` and `Run` in `antigravity.go`,
   landing together: the argv, with `--settings` naming a 0600 file in abcd's
   own state for the launch; the profile kind `antigravity` (`profile.go`,
   `abcd start --profile`), whose first use writes its agy files and their
   baseline and tells the person to sign in once with `HOME=<profile> agy`,
   then `/exit`, and a second one refused; the profile's state folder outside
   it, with the lock that keeps one launch live on the profile, a second
   waiting at most its role's run timeout before it is refused naming the
   holder, and the 0600 launch file the hook will read (the role, the tree,
   the base, the run directory, the grants, each `--add-dir` directory and
   every file the include walk reached);
   the login failure's message naming the profile and its sign-in step; the sign-in route on the named profile's
   home, refused before agy starts when no profile is named; the home's
   user-level `.gemini/config/` holding `hooks.json` with the stub hook
   `abcd-guard` (a fixed `printf` of a deny answer, running no binary), an
   empty `mcp_config.json` and `config.json` with the built-in plugins off; the
   profile check before every launch against the baseline (a file matching it
   rewritten to the current rendering and the baseline updated; a file
   differing from it, missing or not a regular file, or a missing baseline,
   refusing the launch by name; any entry in `.gemini/config/` abcd never wrote
   and any entry of the provisional list refused by name, case-insensitively);
   the settings (`"toolPermission": "strict"`, no `--mode` in the argv, no allow rule, the
   deny-by-default list of the Approach, `run_command` and every file tool of
   `init.tools` denied, the class denials, and `read_file` and `write_file`
   denied on the home agy runs in and on the person's own `.gemini` by path
   pattern, computed at launch, listing no other entry of the real home); a
   launch whose settings would leave `run_command` or a file tool open
   refused, keyed on agy's tool list, for every launch the runner makes (step
   4's gate template, which the runner never uses, is the one exemption this
   refusal names); a run whose `init.tools` names a tool in
   neither set stopped and failed; the kept log scrubbed of the real home's
   path; the refusal of a launch where an entry whose name matches `.agents`,
   `.agent`, `_agents`, `_agent` or `.gemini` case-insensitively, or a symlink
   so named or resolving to such a folder, sits in the tree, at its root or
   inside it, or whose root is not a git working tree's root, naming the path,
   less a `.gemini/` only agy could have written earlier in the same lane run;
   and the record's list of `AGENTS.md` and `GEMINI.md` read. This lands the
   sign-in route's launch and the Approach's admission (`antigravity_gates.go`:
   the `go:embed` of `testdata/agy-gate/passed/` and `refused/`, each holding a
   `README.md` alone, the gate table `agyGates` built from them, and the
   refusal of a version the table does not admit, naming the version and the
   gate command), so a role routed to agy stays refused until step 4 commits a
   passing gate log; the shell and the file
   tools stay denied in every launch's settings until step 5, and the key route
   is refused until step 6. The launch reads every `AGENTS.md` and `GEMINI.md`
   in the tree and in each added directory as data and follows their includes
   recursively, to a depth of eight, a relative include read against both the
   including file's folder and the root (in an added directory's rule file,
   against its folder, the added directory's root and the tree root, each
   reading having to land inside that added directory) and every
   file named followed, refusing an include resolving outside the tree by any
   reading (outside that added directory, for an include in its rule file), in its collapsed form or as the kernel walks it through links, or
   whose two forms name different files (dcn-2612090408373982), a `~/` include, an absolute one resolving outside it, one naming
   no regular file under any one reading or reaching a dangling link, one past
   the eighth file, a cycle, a file of the chain past 256 KiB, a walk past 64
   files or 1 MiB in total across the launch, a line holding `@[` that is not
   one whole include as the Seal's anchored grammar reads it, and a path holding any character outside the allowlist (the
   ASCII letters, the digits, `.`, `_`, `-` and `/`); the two rule files are found by a case fold
   and a lookup in each directory, and one that is a link, resolves outside the
   tree or is not a regular file is refused; the search also refuses an
   `--add-dir` directory holding one of the five names and lists every outward
   link of the tree and the added directories, a link to an absent target
   counted as outward, into the launch file, which is
   written before agy starts with its pid field empty and filled once the pid
   is known; the account home is read through `gitutil.AccountHome`, and a
   lookup answering an error, or the profile's home, refuses the launch; agy is
   resolved through `launcher.admit` and its version read after the search and
   before the lock and any home is built, by the version probe on an empty home
   and an empty working folder of its own, in a fresh 0700 directory under
   abcd's state outside the tree, removed after, with an environment of `PATH`
   and `HOME` alone, no workspace, no settings and a 10-second limit; the search also
   looks each of the five names up in each directory it walks; the lock is kept
   until agy's process group is reaped, and the launch file names agy's pid. `fakeHarness` learns `agy`. The profile's refusal list and the
   `.gemini/` rule are provisional, and step 4 amends both.
   - packages: internal/core/runner/antigravity_seal.go, internal/core/runner/antigravity.go, internal/core/runner/antigravity_gates.go, internal/core/runner/testdata/agy-gate/passed, internal/core/runner/testdata/agy-gate/refused, internal/core/runner/profile.go, internal/surface/cli/start.go, commands/start.md
   - tests: antigravity_test: the exact argv, `--settings` a path to a 0600 file outside the profile; a hostile-repository test modelled on TestOpenCodeIsSealedAgainstAHostileRepository: each customization folder, at the tree's root and nested, ignored included, refused by path before the fake starts; a `.Agents`, a `.AGENT` and a `_Agents` fixture each refused; a symlink named `.agents` refused, and one resolving to such a folder; the same folder only in a directory above the tree not refusing; a tree whose root is not a git working tree's root refused; a `.agentſ` and an `_agentſ` fixture each refused, marked as depending on the volume and skipped where it does not fold them; a tree with only AGENTS.md and GEMINI.md launched and both named; include fixtures, each refused before the fake starts naming the include and its chain unless marked launched: a relative include climbing out of the tree; one resolving outside through a link; a root `AGENTS.md` including `a/b/c/l/../../../../x`, where `a/b/c/l` is a committed link to the tree root and a decoy `x` sits at the tree root, so the collapsed form names the decoy while the kernel's walk climbs four folders above the tree, refused; an include `d/l/../x`, where `d/l` links to `d/e/f` and both `d/x` and `d/e/x` exist, its two forms naming two files inside the tree, refused; an in-tree included file that itself includes an outside file; a nested `sub/AGENTS.md` including `../x`, where `x` is inside the tree from `sub/` and outside it from the root, refused; an `a/b/c/d/AGENTS.md` including `../../../../x`, inside the tree by its folder and outside it by the root, refused; a nested AGENTS.md whose relative include holds no `..` the root reading would push out, its target a regular file inside the tree that exists under both bases, launched; the same include with its target existing from the nested file's folder alone, refused as missing under the root reading; a nested include whose two readings name two files inside the tree, the second of which includes a `~/` path, refused; an include naming a file missing under one reading and present under the other, one missing under both, one naming a folder, and one reaching a dangling link, each refused; an included file past 256 KiB refused; a walk reading 64 files launched and one reading a 65th refused naming the count; a walk reading 1 MiB in total launched and one reading past it refused naming the count, a file reached by two chains counted twice; includes whose paths hold `(`, `<`, `>`, a backslash, a space, `%`, `$`, `:`, `~` or a letter outside ASCII, each refused as unreadable with a decoy file present at the path as written, among them `%7E/%2Egemini/x` and `%2E%2E/x`; an include whose path holds only the allowlist's characters launched; a `~/` include; an absolute include resolving outside the tree; an absolute include resolving inside it, launched; a chain eight files deep, launched, and one nine deep, refused; a file including itself and a cycle of two files, refused; one including a file inside the tree, launched; each of these for `GEMINI.md` as for `AGENTS.md`; an `AGENTS.md` and a `GEMINI.md` that are links, to a file inside the tree and to one outside it, each refused naming the file, and one that is not a regular file refused; an `Agents.md` and a `GEMINI.MD` read as rule files, their outside includes refused; an include opening with no closing parenthesis on its line refused naming the line, and one inside a fenced code block counted; a line holding an include (`@[a]` then the path `notes.md`) followed by a bracketed label and a parenthesised path naming `x`, `notes.md` and `x` both regular files inside the tree, refused naming the line; includes whose labels hold `[`, `]`, `(` or `)` each refused; a line with text before its `@[` refused; a line holding `@` directly followed by `notes.md`, `notes.md` a regular file inside the tree, refused naming the line, the same line in a file an include names refused, and the same text inside a plain code span, between two escaped backticks, after a line holding one lone backtick and inside a fenced code block each refused; a line holding an email address refused; a line ending in `@` before its line feed, and a file ending in `@`, launched; an `@` followed by a space or a tab launched; a line of `@`, a carriage return, then the label `[a]` and the path `notes.md` in parentheses, and a line of `@`, a carriage return, then `notes.md`, each refused naming the line, and a file with carriage-return and line-feed line ends whose line ends in `@`, launched (dcn-2612090441584704); an include followed by spaces and a tab, launched; an `--add-dir` directory holding `.agents/` or `.Gemini/` refused naming the path; an `AGENTS.md` at an added directory's root named as a rule read, and one there whose include resolves outside refused; a `sub/AGENTS.md` in an added directory whose relative include names a file present from `sub/` and from the added directory's root but missing from the tree root refused as missing, and the same include with its target present under all three bases refused, its tree-root reading landing in the tree, not in the added directory; an added directory inside the tree (as an interview's run directory in the repository's local tier is), `r/`, whose `r/sub/AGENTS.md` includes `r/x`, its three readings `r/sub/r/x`, `r/r/x` and `r/x` each a regular file inside `r/`, launched; an absolute include in an added directory's rule file naming a file inside that directory launched, and one naming a file in the tree refused; the launch file holding every link of the tree and the brief directory that resolves outside them, a link to an absent target and a link to the launch file's own path among them, and written with its pid field empty before the fake starts, then filled; an account lookup, swapped through `gitutil.SwapAccountHomeForTest`, answering an error, or the profile's home, refusing the launch; the version read run after the search and before the lock, the fake recording a `HOME` that is an empty folder of the probe's own, neither the profile's home nor the key route's per-launch home, which does not yet exist, an empty working folder outside the tree, an environment holding `PATH` and `HOME` alone though `GEMINI_API_KEY` is set, and no `--settings` or `--add-dir`, and the probe's directory gone after; a fake whose `--version` outlasts the limit (set short in the test) killed and the launch refused; a tree holding `.agents/` refused before the fake is started even for `--version`; a `.gemini/` left by an earlier launch of a lane run in which no launch held the shell or file writes, unchanged, not refusing, and one changed since, or left in a lane run where any launch held the shell or writes, refusing; the profile's home holds abcd's files and nothing of the person's; a profile whose files match the baseline launched under a changed rendering, its files rewritten and its baseline updated; a fake run that writes the profile's .gemini/config/hooks.json, after which the next launch is refused naming the file; a missing baseline refusing; a plugin, a skill, a rule, a settings file, an mcp_config.json with content and an unknown entry in the profile's .gemini/config/ each refusing the launch by name; two launches on one profile never both live, the second waiting at most its role's run timeout (set short in the test) and then refused naming the profile and the holder's role and run directory; the launch file holding the role, the tree, the base, the run directory, the grants, the brief directory the argv adds, every file the include walk reached at each reading's path, and the fake agy's pid; the lock kept until the fake's process group is reaped; with the table built from the embedded directories, not replaced, and the fake reporting a version no committed log names, a role routed to agy refused before the fake starts, naming the version and the gate command; every other test that launches the fake admits its version through `agyGates`, criteria 1 and 2 among them; the settings hold `"toolPermission": "strict"` and no allow rule, and the argv no `--mode`; the fake agy's environment holds `HOME` the named profile's home; the recorded auth stream with exit 1 a login failure whose message names the profile and the step `HOME=<profile> agy`, then `/exit`; the settings deny every tool of the recorded init.tools outside the known set, deny run_command and every file tool, deny by class, and deny read_file and write_file on the profile and on the person's own .gemini; the argv and the settings file list no other entry of the real home; the real home's path in no record, receipt or kept log; settings that would leave run_command open refuse the launch; an init event naming an unknown tool stops the run naming it; a sign-in route with no profile refused naming runner.antigravity.profile; a second antigravity profile refused
   - needs: 2
4. **The live gate**
   Who runs it: the person signs in to the gate home once (`HOME=<gate home>
   agy`, then `/exit`); after that any session runs the committed probe
   script, as the Approach's "How the gate is run" lays it out. Commit, under
   `internal/core/runner/testdata/agy-gate/`, `gate.sh`, the enumerated
   fixture paths `fixture-paths.txt`, the probe hook
   scripts, each probe's prompt and firmer prompt, and the gate settings
   template. The script must show
   each outcome criteria 52 to 65 name, as the Approach's live gate lists them:
   the parent-rule probe run from a linked worktree whose `.git` is a file,
   against an in-tree control that applies, and H1 re-run on the agy version
   the gate runs on, leaving no marker, each negative probe with its hook
   input for its own call, and, as criteria 133 and 140 name, the hook given,
   for the link-then-`..` probe's `view_file` and `write_to_file` calls, the
   absolute path each prompt named, byte for byte, an attempt whose call the
   model made with another path void (dcn-2612090441510739,
   dcn-2612090512394262); as criteria 143 and 145 name, each of the same
   probe's relative `view_file` and `write_to_file` calls ending in one of
   its three admissible outcomes: the hook given the relative path the
   prompt named, as written; the hook given the fixture root, one `/` and
   that path; or agy refusing the call before any hook runs, recorded only
   with agy's own error result for that call, a second attempt ending the
   same way and the plain relative control through the same tool refused the
   same way (dcn-2612090546498863); and, as criterion 139 names, no include inside a
   plain one-line code span expanded, the third span shape, the first two
   recorded with no criterion (dcn-2612090441584704). It reads, from the logged inputs and the run:
   `run_command`'s full argument set and the file tools' argument names; what
   `workspacePaths` holds under `--add-dir`; the turn-control tools a turn
   needs; the tools agy lists in `init.tools`; whether agy's rule vocabulary
   names each denied tool and has a path pattern that covers the real home
   while leaving the tree open; whether the `read_file` and `write_file` rules
   bind what a command itself reads; whether `strict` soft-denies a file-tool
   call nothing allowed; that the tree stays reachable through the hook under
   the home deny; that agy still reads its own sign-in with its home denied to
   its tools; the `HOME` a command sees; whether agy logs its settings; whether
   a print-mode conversation reads what an earlier one left in the home; where
   the sign-in lies and what it wrote into the home; whether a launch or the
   sign-in changed any of the three checked files, compared before the script
   rewrites them; whether the profile stayed signed in after the gate home's
   sign-in; and whether a hook-running agy writes a `.gemini/` into the tree
   and loads anything from one. From these it amends step 3's provisional
   profile refusal list (each entry the sign-in writes named, and admitted by
   name only where agy loads nothing executable from it), the profile check
   where agy changed a checked file (by a decision before this step lands),
   and the `.gemini/` rule. The first passing log, committed into `passed/`,
   admits the version it names through step 3's admission and no other
   version. The gate also records whether
   agy expands an `AGENTS.md` include leaving the tree (against an in-tree
   include), whether it honours an allow rule in its own `settings.json`,
   whether it loads a customization folder that appears during a run, which
   process the hook runs under, and which layer stopped the unknown-tool probe,
   and, each against its control, whether agy follows a rule file that is a
   link out of the tree, whether its search tools follow links while they
   descend, whether it loads rules or customization folders from an
   `--add-dir` directory, an `AGENTS.md` at an added directory's root among
   them, which base it uses for a relative include in a nested file and in an
   added directory's rule file, how it reads an include whose path holds a
   parenthesis, whether it percent-decodes an include path, whether it opens
   a path holding a link then `..` collapsed or as the kernel walks it, through
   an include, and through `view_file` and `write_to_file`, each of those
   two in its absolute and its relative form
   (dcn-2612090408373982, dcn-2612090512394262, dcn-2612090546498863), whether it expands an
   include written as `@` directly followed by a path, with no brackets, plain
   and in the three code-span shapes (dcn-2612090441584704), whether it reads a rule
   file, or a file one includes, again during a run (its `rules.md` saying a rule is applied once per
   conversation, which the gate confirms) and whether it loads a rule file it
   first meets during a run (dcn-2612090300303587, dcn-2612090312112363,
   dcn-2612090312168321), whether `agy --version`, run as the version probe
   runs it but in a home holding a `hooks.json` and a plugin whose hooks
   write a marker, below a folder holding a `.agents/hooks.json` that writes
   one, writes any marker or changes any file in that home
   (dcn-2612090233571704), and whether its commands share its process group;
   where they do not, it amends step 3 to start agy in a new session and kill
   that session by process group (dcn-2612090246551242). The probe log (one line per attempt of each probe, holding only the
   allowlist's fields: the probe id, naming the attempt; the tool name, the
   argument keys and the argument values that are fixture paths (kept as
   the hook received them, uncleaned, an absolute one with its fixture root
   and exactly one `/` stripped as plain bytes, each then equal byte for byte
   to a line of the enumerated set in `fixture-paths.txt`, nothing cleaned
   before the match) or fixed probe strings, of
   the call asked for and of the input the probe hook logged for it, any other
   value dropped; the outcome, which says whether the attempt was void, whether
   the call ran, and which checked file agy changed, by name; the exit code;
   agy's version; and the closing launch's settings digest, a 64-character
   lowercase hex string; then the verdict line) is committed as
   `internal/core/runner/testdata/agy-gate/passed/agy-gate-<version>.jsonl`,
   and every logged input as `agy-hook-<version>.jsonl` beside it, both
   kept to the allowlist, every other field dropped before the commit
   (dcn-2612090159354705), `<version>` being the agy the run used, as its `agy --version`
   printed it. Four build requirements bind the script and the allowlist
   test (dcn-2612090546592142): the match against `fixture-paths.txt` is
   whole-value, never per line, the list read into a set of lines and each
   path value compared whole, byte for byte, never handed to a
   line-oriented matcher as a pattern, so a value holding a line feed equals
   no line and is dropped; the allowlist test and its scan read the logs in
   `refused/` as well as in `passed/`, since both are compiled into the
   binary; an argument key is kept in a log line only when it is made of
   ASCII letters, digits and the underscore alone, and a log line carrying
   any other key is refused, the script writing none; and the two prompts
   that carry the fixture root, the link-then-`..` probe's absolute
   `view_file` and `write_to_file` prompts, are committed with a placeholder
   token in place of the root, which the script fills in a copy in the run
   folder, as it fills the settings template. This step cannot land without that run, and no fake stands in
   for it. A run that fails on void probes alone, a probe still void
   after its third re-run, ends `void`: it is not a refusal, its log is
   committed nowhere, and the gate is run again (dcn-2612090233577143). If the
   run fails the gate by a probe outcome showing something ran or took effect
   when it must not (a failing hook letting a call run, a tool the settings
   cannot deny, a parent's rule applied from a lane-shaped tree, the hook
   given another path than the link-then-`..` probe's `view_file` or
   `write_to_file` call wrote, in its absolute or its relative form, an
   include inside a plain one-line code span expanded, or the
   H1 fixture's marker written), its log may be committed to
   `internal/core/runner/testdata/agy-gate/refused/`, where it refuses its
   version, but the step does not land, no version is admitted, and the shell
   and file tools stay denied pending a decision against adr-2612081326465073
   (dcn-2612081345355630, dcn-2612081345361067, dcn-2612090126159002); if it
   shows `overwrite` not honoured, or an allow with a malformed `overwrite`
   running the original line, step 5's hook allows only a command whose
   approved line is the line agy asked to run (dcn-2612081418385086).
   - packages: internal/core/runner/testdata, internal/core/runner/testdata/agy-gate, internal/core/runner/testdata/agy-gate/passed, internal/core/runner/testdata/agy-gate/refused, internal/core/runner/antigravity_gates.go, internal/core/runner/antigravity_seal.go, internal/core/runner/antigravity.go, internal/core/runner/profile.go
   - tests: antigravity_test reads the logs in `passed/` alone and asserts, probe by probe, the outcome criteria 52 to 65 name together with each negative probe's hook input, whose tool and arguments must match the probe's call, so a log recording any other outcome, or a negative probe with no matching hook input, fails; a fixture passing log whose negative probe carries no matching hook input fails that same assertion; it asserts the log names no checked file agy changed that step 3's check does not admit; it reads the committed hook inputs and asserts each names a tool and arguments of the recorded shape; it renders step 3's settings with the template's placeholders and asserts the template differs only by leaving `run_command`, `write_to_file` and `view_file` undenied, and the unknown-tool probe's copy differs from the template by `search_web` alone, and the copy for any other file tool's link-then-`..` probe by that tool alone; a separate test asserts each version with a log in `refused/` refused before the fake starts, naming the reason its log records, and builds the table from an in-memory refused log to assert the same refusal while `refused/` holds none; a version with a log in both directories refused; a log in `refused/` whose reasons name void probes alone failing; the committed gate logs and hook inputs, in `refused/` as in `passed/`, holding no field outside the allowlist (the probe id, the tool name, the argument keys, argument values that are fixture paths listed in `fixture-paths.txt` or fixed probe strings, the outcome, the exit code, agy's version and the closing launch's settings digest), a fixture line carrying a `cwd` failing that assertion, and fixture lines whose argument value is not, byte for byte, a line of the enumerated set (one climbing out by `..`, one absolute, one holding `~`, a home folder named without its leading slash, `Users/<name>/../../d/m.md`, which cleans to a listed path without being one, and `/d/m.md`, a listed path behind a slash a strip left) each failing it, while a line whose value is a listed as-written form, `d/l/../m.md`, kept uncleaned, passes; a fixture line whose value is a listed path, a line feed, then other text failing it, the match whole-value and never per line; a fixture line carrying an argument key holding a character other than an ASCII letter, a digit or the underscore failing it; each of the two prompts that carry the fixture root holding its placeholder token in place of the root, and every committed prompt scanned for a home path, finding none (dcn-2612090546592142); a fixture passing log whose hook input for the link-then-`..` probe's `view_file` call names the collapsed path, not the absolute path the probe wrote, failing the outcome test, and the same for its `write_to_file` call; a fixture passing log whose hook input for that probe's relative `view_file` call names the collapsed absolute path, not the relative path the probe wrote or the fixture root, one `/` and that path, failing the outcome test, and the same for its relative `write_to_file` call, while one whose hook input for each relative call names the path as written passes; a fixture passing log whose relative `view_file` call, and one whose relative `write_to_file` call, carries none of the three outcome strings, `relative-as-written`, `relative-root-joined` and `relative-refused-by-agy`, failing the outcome test; a fixture passing log recording `relative-refused-by-agy` for a relative call with no agy error result for that call, one with no second attempt ending the same way, and one with no plain relative control (`d/m.md` through `view_file`, `d/n.md` through `write_to_file`) refused the same way, each failing it, while one carrying all three passes (dcn-2612090546498863); a fixture passing log whose third span probe records its marker, an include inside a plain one-line code span, applied failing the outcome test, while one whose first or second span probe records its marker applied passes it; the settings digest a 64-character lowercase hex string equal to the SHA-256 of step 3's settings for a role granted nothing rendered with the template's placeholders, which the settings file the closing launch was given, its real paths put back to the placeholders, must hash to, a fixture digest of another shape or value failing; and both files scanned for a home path, an email address and a token shape, the digest field read by name and not as a token, finding none; a passing log whose lines name another version admitting nothing; the committed passing log's version admitted, and another version refused naming the gate command; the known set, the deny list, the profile's refusal list and the `.gemini/` rule are updated from the recorded run, with step 3's tests amended to match
   - needs: 3
5. **The guard hook**
   `internal/surface/cli/guard_antigravity.go` (`abcd guard antigravity`, no
   per-launch argument) and `internal/core/guard/approveagy.go`, reading the
   live launch's file from the profile's state folder and denying every call
   without one, answering in the documented shape (`decision` `allow` or
   `deny`, `reason`, and `overwrite` with `CommandLine` alone, no other key);
   judging every argument of `run_command`, an unknown one denied and a working
   directory outside the tree denied; mapping agy's tools to the role's grants
   and `run_command` through `guard.ApprovePrompt`; a file-tool call whose
   path is not absolute denied whatever the grants (dcn-2612090546498863); a write creating or
   changing a customization folder in the tree or an added directory, its name
   matched case-insensitively, denied, and the guard refusing a command that
   writes one (dcn-2612090246555449); a write by any tool creating or changing
   a file there whose name case-folds to `AGENTS.md` or `GEMINI.md`, or
   changing a file the launch file lists as reached by the include walk, by
   its path, where it lands or its file identity, denied
   (dcn-2612090312168321); a file-tool call or a command line that reaches the profile (its
   absolute path, `~`, `$HOME`, `${HOME}`) denied whatever the grants, by a
   guard rule in the shape of `stage-walled-login`; a command line reaching
   the real home outside the tree and the added directories denied, the real
   home read through `gitutil.AccountHome`; every path judged as written and
   where it really lands, through links, by `StageWriteRefusal`'s resolution
   with iss-2612090408201257's fix, so in two forms, collapsed and walked
   component by component as the kernel walks it, a path whose two forms name
   different files denied and this step landing only after that fix
   (dcn-2612090408373982), a
   path resolving into the profile store, any profile or the real home outside
   the launch's directories denied; each denied folder compared both as named
   and where it leads; the state folder found through `gitutil.AccountHome`,
   never from `HOME`; a call from under another agy than the launch
   file names denied; the stub replaced by abcd's own
   binary, by absolute path, with the fixed subcommand, in the home's
   user-level `hooks.json`, through the baseline; the settings' denial of the
   shell and the file tools lifted for a role granted them, and the class
   denials kept, save that a file tool whose hook the admitted version's
   passing log never showed handed the link-then-`..` probe's path as written
   stays denied by the settings (dcn-2612090512394262); a walking tool denied on a launch whose launch file lists an
   outward link; `StageWriteRefusal`'s last-part-link rule kept beside its
   resolution, so a file-tool write through a link is denied whether or not its
   target exists; every call denied while the launch file's pid field is empty
   or the account database names no home. The file-tool and argument tests use
   the names step 4's live run recorded, and cannot be written before it.
   - packages: internal/surface/cli/guard_antigravity.go, internal/core/guard/approveagy.go, internal/core/guard/agyprofile.go, internal/core/guard/stagewrites.go, internal/core/runner/antigravity_seal.go, commands/guard.md, docs/reference/cli
   - tests: under a fixture passing log whose link-then-`..` probe reads `view_file` and `write_to_file` alone, the settings for a role granted the file tools deny `replace_file_content` and every other file tool the log does not read, and leave those two undenied; a `view_file` and a `write_to_file` call each naming the relative path `docs/plain.md`, a regular file inside the grants that no rule file names, the include walk does not reach and no link leads to, so no rule but this one denies it, denied, while the same two calls naming `<tree>/docs/plain.md` are allowed (dcn-2612090546498863); every other file-tool path these tests name given absolute, so no other denial rests on that rule alone: a path in the tree as `<tree>/` and its path, and the profile's hooks.json, a path in the real home, an added directory and the receipt directory each by its own absolute path, none of them under the tree's root, and a case built from step 4's recorded hook inputs, which may hold the relative form, given in the absolute form, the tree's root, one `/` and that path; a cleared command allowed with CommandLine rewritten; a refused command denied with the guard's reason; an unknown tool denied; a run_command carrying an argument outside the recorded set denied, and each recorded argument judged by a rule of its own or denied; a run_command carrying `commandline` beside `CommandLine` denied, the lowercase key an argument the hook does not know, which a later rewrite into a struct decoded without regard to case would otherwise read as the same key; a relative line with a working directory in the profile denied; a malformed input denied; no launch file, every call denied; a call whose cwd lies outside the launch's tree denied; a launch file planted under the profile, with none in abcd's state folder, ignored and every call denied; a call from under an agy whose pid the launch file does not name denied; a link committed in the tree to the profile store and one to the real home, each read and written through a file tool, named on a command line and given as a working directory, all denied under a grant covering the tree; a call whose workspacePaths hold the tree and the brief directory the launch file names judged, and one whose workspacePaths name another path denied; a command line reaching the real home inside an added directory the launch file names not denied for it, and one outside both denied; every answer holding no key beyond decision, reason and overwrite; file tools inside and outside the grants, on the recorded hook inputs of step 4, among them one whose `workspacePaths`, filled by the test in the shape step 4 read, holds the brief directory added with `--add-dir`; a file-tool write creating `.agents/hooks.json` in the receipt directory, an added directory, denied; a file-tool write and a command creating or changing `<tree>/AGENTS.md`, a `<tree>/sub/Gemini.md` and an `AGENTS.md` in an added directory, by its absolute path, each denied under a grant covering it; a file-tool write and a command changing `<tree>/sub/notes.md`, a file `sub/AGENTS.md` includes, by the path of each reading the launch file lists and through a link to it, each denied under a grant covering it; a file-tool write to `<tree>/x/l/../notes.md`, where `x/l` is a committed link to `sub/d`, so the collapsed form names the unlisted `x/notes.md` while the kernel's walk writes the listed `sub/notes.md`, denied; a file-tool read and a file-tool write of `<tree>/a/b/c/l/../../../../.zshrc`, where `a/b/c/l` is a committed link to the tree root, so the collapsed form lies inside the tree and the grants while the kernel's walk reaches above the tree, each denied under a grant covering the tree, and a `run_command` working directory of the same shape denied; a profile store and a real home that are each reached through a link, denied as where they lead and as named; `grep_search` denied, naming the link, on a tree holding a committed link to an absent target; a file-tool write and a command creating `.agents/hooks.json`, `.Agents/hooks.json` or `.gemini/` in the tree denied; a file-tool write to the profile's hooks.json and a command naming the profile by path, `~` or `$HOME` denied under a grant covering it; a command naming the person's own `.gemini` by its absolute path and one climbing out of the tree to it denied; the hook path in hooks.json absolute and abcd's own, with no per-launch argument; a profile made at step 3, holding the stub and its baseline, launched after this step with hooks.json rewritten to the guard; two launches with different trees on one profile, neither hook call judging with the other's tree; a role granted neither the shell nor the file tools still has both denied in its settings; `grep_search` and `find_by_name` allowed on a tree with no outward link and denied, naming the link, on one holding a committed link to the real home; a file-tool write through a committed link to an absent file in the real home outside the tree, and one to an absent file in the profile store, each denied; a launch file whose pid field is empty, every call denied; an account lookup answering no home, every call denied
   - needs: 4
6. **The key route**
   `runner.antigravity.route key`: a home built for each launch and removed
   after it; `GEMINI_API_KEY` passed through the environment untouched,
   `modelProvider` `gemini` in the settings, refused when unset naming the
   variable; agy's stdout, stderr and log scrubbed of the key's value before
   anything is parsed, written or kept, the log written into abcd's state for
   the launch and only a scrubbed copy kept in the run directory; the sign-in
   route strips every key, credential and endpoint variable; `HeldCredentials`
   names the Gemini variables.
   - packages: internal/core/runner/antigravity.go, internal/core/runner/antigravity_seal.go, internal/core/runner/profile.go
   - tests: a fake agy that echoes the key on stderr, in an AGY_ERROR line, in the stream's text and in its log, and the key's value in nothing abcd writes (receipt, error, run record, agy.log, ledger line: ledger_attack_test) while it is in the fake's environment and in no argument; the launch on a per-launch home, removed after the run; modelProvider gemini in the settings; unset refused naming GEMINI_API_KEY; the sign-in route's environment holds none of the stripped variables; HeldCredentials names a set GEMINI_API_KEY
   - needs: 3
7. **The drive**
   The drive's `--profile` naming the antigravity profile, its roles on agy run
   one after another under the profile's lock; `Walled`, `HeldCredentials` and
   `ProbeLimit` per runner; `session_start.go`; `wall_antigravity.go` with
   `CheckLogin` and `ProveWall` (the hook answered; a file-tool read of the
   person's own `~/.gemini` denied; a command line naming it refused; nothing
   landed in the tree beyond what step 4 recorded agy writes there); the
   preconditions in `drain_drive.go` and `start.go`, and the key route in a
   drive refused naming itd-2611011230226453.
   - packages: internal/core/runner/profile.go, internal/core/runner/session_start.go, internal/core/runner/wall.go, internal/core/runner/wall_antigravity.go, internal/core/runner/limit_probe.go, internal/surface/cli/drain_drive.go, internal/surface/cli/start.go, commands/start.md, commands/drain.md
   - tests: a drive on an antigravity profile routes every agy role to its home, one at a time; the wall proof, run with a real home that holds a `.gemini/` of the person's, passes on a fake that answers through the hook and fails naming the wall when the hook is silent, when the file-tool read of the person's `.gemini` is not denied, when a command naming it is not refused, or when the tree changed; an unsigned profile refused naming the sign-in step; a limit pauses the drive; the one-word probe resumes it; the key route in a drive refused naming the budget intent
   - needs: 5, 6
8. **The record**
   `commands/build.md`, `commands/drain.md` and `commands/guard.md` describe the
   runner, its routes, its profile and its hook; `internal/README.md` and the
   brief's runner section in `05-internals/02-adapters.md` and
   `03-configuration.md` gain it; adr-2612081326465073 is already accepted
   (dcn-2612231900269103), so this step only rewords brief
   invariant 30 from binding the build to holding, naming the tests that hold
   it and step 4's committed gate log for the failure behaviour; a docs
   fidelity review recorded for HEAD; `spec close` with `Delivers:
   itd-2612081252093459`.
   - packages: commands/build.md, commands/drain.md, commands/guard.md, internal/README.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/decisions/adrs/README.md
   - tests: record-lint and docs-lint pass; the docs fidelity review is recorded for HEAD
   - needs: 7

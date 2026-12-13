package guard

import (
	"strings"
	"testing"
)

// TestGuardRefusesAnAgentLaunchWithItsChecksOff: a line that starts another
// agent harness with that harness's own permission checks turned off is a
// registry blocker, so the hook blocks it and the headless approver refuses
// it under the entry's id. The same harness started with its checks on is
// not touched.
func TestGuardRefusesAnAgentLaunchWithItsChecksOff(t *testing.T) {
	r := Defaults()
	for line, id := range map[string]string{
		`claude -p "fix the tests" --dangerously-skip-permissions`:    "agent-launch-claude-unchecked",
		`claude --dangerously-skip-permissions`:                       "agent-launch-claude-unchecked",
		`claude -p x --permission-mode bypassPermissions`:             "agent-launch-claude-unchecked-mode",
		`claude -p x --permission-mode=bypassPermissions`:             "agent-launch-claude-unchecked-mode",
		`codex exec --dangerously-bypass-approvals-and-sandbox "fix"`: "agent-launch-codex-unchecked",
		`codex exec --yolo "fix"`:                                     "agent-launch-codex-unchecked",
		`codex -a never exec "fix"`:                                   "agent-launch-codex-never-asks",
		`codex exec --ask-for-approval=never "fix"`:                   "agent-launch-codex-never-asks",
		`codex exec -s danger-full-access "fix"`:                      "agent-launch-codex-sandbox-off",
		`codex exec --sandbox danger-full-access "fix"`:               "agent-launch-codex-sandbox-off",
		`codex exec -c approval_policy=never "fix"`:                   "agent-launch-codex-config-unchecked",
		`codex exec -c 'sandbox_mode="danger-full-access"' "fix"`:     "agent-launch-codex-config-unchecked",
		`opencode run --auto "fix the tests"`:                         "agent-launch-opencode-auto",
		`cd sub && opencode run --auto x`:                             "agent-launch-opencode-auto",
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, id)
		}
		if a := approveShell(clean(), NewFiles(t.TempDir()), line); a.Allow || a.EntryID != id {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, id)
		}
	}
	for _, line := range []string{
		`claude -p "fix the tests" --permission-mode default`,
		`claude -p x --permission-mode acceptEdits`,
		`codex exec "fix the tests"`,
		`codex exec -s workspace-write -a on-request "fix"`,
		`opencode run "fix the tests"`,
		`abcd capture "an agent ran claude --dangerously-skip-permissions"`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

// TestGuardRefusesAnAgentLaunchThroughARunner: the harness is the program
// whether the line names it or a launcher starts it: a package runner
// (npx, bunx, bun x, pnpm dlx, pnpm exec, yarn dlx, npm exec, with or
// without `--`), by its program name or by the package that ships it, and
// env or command in front of it.
func TestGuardRefusesAnAgentLaunchThroughARunner(t *testing.T) {
	r := Defaults()
	const claudeID, codexID, opencodeID = "agent-launch-claude-unchecked", "agent-launch-codex-unchecked", "agent-launch-opencode-auto"
	cases := map[string]string{}
	for _, runner := range []string{"npx", "npx --yes", "npx --", "bunx", "bunx --bun", "bun x", "pnpm dlx", "pnpm exec", "pnpm exec --", "yarn dlx", "npm exec", "npm exec --", "npm x --", "env", "env FOO=1", "command", "env -- command"} {
		cases[runner+` claude -p x --dangerously-skip-permissions`] = claudeID
		cases[runner+` codex exec --yolo "fix"`] = codexID
		cases[runner+` opencode run --auto x`] = opencodeID
	}
	for _, runner := range []string{"npx", "npx -y", "npx --", "bunx", "bun x", "pnpm dlx", "yarn dlx", "npm exec --"} {
		cases[runner+` @anthropic-ai/claude-code --dangerously-skip-permissions`] = claudeID
		cases[runner+` @anthropic-ai/claude-code@latest -p x --dangerously-skip-permissions`] = claudeID
		cases[runner+` @openai/codex exec --yolo "fix"`] = codexID
		cases[runner+` opencode-ai@1 run --auto x`] = opencodeID
	}
	for line, id := range cases {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, id)
		}
		if a := approveShell(clean(), NewFiles(t.TempDir()), line); a.Allow || a.EntryID != id {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, id)
		}
	}
	for _, line := range []string{
		`npx @anthropic-ai/claude-code -p "fix the tests"`,
		`bunx @openai/codex exec "fix the tests"`,
		`pnpm exec opencode run "fix the tests"`,
		`npx claude-code-helper --dangerously-skip-permissions`,
		`npx prettier --write .`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

// TestGuardRefusesOpencodeWithItsPermissionFromTheEnvironment: opencode
// reads its permission setting from OPENCODE_PERMISSION as well as from its
// configuration, so a line that sets the variable for the opencode it
// starts (an assignment before it, an operand of env, or an export earlier
// in the line) is refused under the opencode entry, with that entry's
// reason and what to run instead. A line that sets it for another program,
// or starts opencode without setting it, is not.
func TestGuardRefusesOpencodeWithItsPermissionFromTheEnvironment(t *testing.T) {
	const id = "agent-launch-opencode-permission-env"
	r := Defaults()
	for _, line := range []string{
		`OPENCODE_PERMISSION='{"*":"allow"}' opencode run x`,
		`FOO=1 OPENCODE_PERMISSION='{"bash":"allow"}' opencode run x`,
		`env OPENCODE_PERMISSION='{"*":"allow"}' opencode run x`,
		`env -i PATH=/usr/bin OPENCODE_PERMISSION=x opencode`,
		`OPENCODE_PERMISSION=x npx opencode-ai run x`,
		`export OPENCODE_PERMISSION='{"*":"allow"}'; opencode run x`,
		`export OPENCODE_PERMISSION='{"*":"allow"}' && opencode run x`,
		"export OPENCODE_PERMISSION=x\nopencode run x",
		`export FOO=1 OPENCODE_PERMISSION=x; cd sub && opencode run x`,
		`OPENCODE_PERMISSION=x; export OPENCODE_PERMISSION; opencode run x`,
		`cd sub && OPENCODE_PERMISSION=x opencode run x`,
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, id)
		}
		a := approveShell(clean(), NewFiles(t.TempDir()), line)
		if a.Allow || a.EntryID != id {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, id)
			continue
		}
		if !strings.Contains(a.Reason, "OPENCODE_PERMISSION") || !strings.Contains(a.Reason, "Run instead: ") {
			t.Errorf("%q: the refusal does not carry the entry's reason and successor: %s", line, a.Reason)
		}
	}
	for _, line := range []string{
		`opencode run "fix the tests"`,
		`OPENCODE_PERMISSION=x echo hi`,
		`export OPENCODE_PERMISSION=x`,
		`env -u OPENCODE_PERMISSION opencode run x`,
		`opencode run "OPENCODE_PERMISSION=x"`,
		`FOO=OPENCODE_PERMISSION opencode run x`,
		`abcd capture "an agent ran OPENCODE_PERMISSION=x opencode run"`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

// TestAnEnvPatternIsValidatedAndOverridden: a pattern's env names are
// variable names a line can set, so any other word is refused at load, and
// a repository's override replaces the list as it replaces every other
// field, so its own entry can name a variable for its own program.
func TestAnEnvPatternIsValidatedAndOverridden(t *testing.T) {
	bad := Registry{SchemaVersion: 1, Entries: map[string]Entry{"x": {
		Tier: TierBlocker, Why: "w", Successor: "s",
		Pattern: Pattern{Command: "tool", Env: []string{"NOT-A-NAME"}},
	}}}
	if err := Validate(bad); err == nil || !strings.Contains(err.Error(), "env name") {
		t.Errorf("an env name no line can set was accepted: %v", err)
	}
	root := writeOverride(t, `{"schema_version":1,"entries":{
		"tool-env":{"tier":"blocker","pattern":{"command":"tool","env":["TOOL_MODE"]},"why":"tool reads its mode from TOOL_MODE","successor":"run tool without it"}}}`)
	r, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]Verdict{
		`TOOL_MODE=open tool run`:         VerdictBlock,
		`export TOOL_MODE=open; tool run`: VerdictBlock,
		`tool run`:                        VerdictAllow,
		`TOOL_MODE=open other run`:        VerdictAllow,
		`OTHER=open tool run`:             VerdictAllow,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict != want {
			t.Errorf("%q: verdict %q under %q (%v), want %q", line, d.Verdict, d.EntryID, err, want)
		}
	}
	if got := r.Entries["tool-env"].Pattern.Describe(); !strings.Contains(got, "`TOOL_MODE` set in its environment") {
		t.Errorf("the lesson does not name the variable: %s", got)
	}
}

// TestGuardReadsARunnerShellString: npx -c, npm exec -c (and --call) and
// pnpm exec -c (and --shell-mode) hand a string to a shell, so the string
// is read as a script, as a bash -c string is, and a launch inside it
// meets the same entries. A -c after the runner's program belongs to that
// program, not to the runner.
func TestGuardReadsARunnerShellString(t *testing.T) {
	r := Defaults()
	const claudeID = "agent-launch-claude-unchecked"
	cases := map[string]string{
		`npx -c 'claude -p x --dangerously-skip-permissions'`:                                     claudeID,
		`npx --call 'claude --dangerously-skip-permissions'`:                                      claudeID,
		`npx --call='claude --dangerously-skip-permissions'`:                                      claudeID,
		`npx -y -c 'echo start && claude --dangerously-skip-permissions'`:                         claudeID,
		`npm exec -c 'claude --dangerously-skip-permissions'`:                                     claudeID,
		`npm x -c 'claude --dangerously-skip-permissions'`:                                        claudeID,
		`npm exec --call 'claude --dangerously-skip-permissions'`:                                 claudeID,
		`npm exec -p @anthropic-ai/claude-code -c 'claude --dangerously-skip-permissions'`:        claudeID,
		`npm exec --package=@anthropic-ai/claude-code -c 'claude --dangerously-skip-permissions'`: claudeID,
		`pnpm exec -c 'claude --dangerously-skip-permissions'`:                                    claudeID,
		`pnpm exec --shell-mode 'cd sub && claude --dangerously-skip-permissions'`:                claudeID,
		`pnpm exec --filter web -c 'claude --dangerously-skip-permissions'`:                       claudeID,
		`pnpm exec -c 'echo hi; opencode run --auto x'`:                                           "agent-launch-opencode-auto",
		`npx -c 'OPENCODE_PERMISSION=x opencode run x'`:                                           "agent-launch-opencode-permission-env",
		`npm exec -c 'codex exec --yolo fix'`:                                                     "agent-launch-codex-unchecked",
	}
	for line, id := range cases {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, id)
		}
		if a := approveShell(clean(), NewFiles(t.TempDir()), line); a.Allow || a.EntryID != id {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, id)
		}
	}
	for _, line := range []string{
		`npx -c 'eslint . && echo ok'`,
		`npm exec -c 'prettier --write .'`,
		`pnpm exec -c 'echo claude --dangerously-skip-permissions'`,
		`npx eslint -c 'claude --dangerously-skip-permissions'`,
		`pnpm exec eslint -c 'claude --dangerously-skip-permissions'`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

// TestGuardReadsDeclareXAsAnExport: declare -x and typeset -x export a
// variable as export does, so one that sets OPENCODE_PERMISSION before the
// opencode a line starts is refused under the same entry. A declare that
// does not export the variable, or takes the export away, is not.
func TestGuardReadsDeclareXAsAnExport(t *testing.T) {
	const id = "agent-launch-opencode-permission-env"
	r := Defaults()
	for _, line := range []string{
		`declare -x OPENCODE_PERMISSION='{"*":"allow"}'; opencode run x`,
		`typeset -x OPENCODE_PERMISSION='{"*":"allow"}'; opencode run x`,
		`declare -gx OPENCODE_PERMISSION=x && opencode run x`,
		`typeset -rx OPENCODE_PERMISSION=x; opencode run x`,
		`declare -x -- OPENCODE_PERMISSION=x; opencode run x`,
		`OPENCODE_PERMISSION=x; declare -x OPENCODE_PERMISSION; opencode run x`,
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, id)
		}
		if a := approveShell(clean(), NewFiles(t.TempDir()), line); a.Allow || a.EntryID != id {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, id)
		}
	}
	for _, line := range []string{
		`declare OPENCODE_PERMISSION=x; opencode run x`,
		`declare +x OPENCODE_PERMISSION=x; opencode run x`,
		`declare -p OPENCODE_PERMISSION; opencode run x`,
		`declare -x FOO=OPENCODE_PERMISSION; opencode run x`,
		`declare -x OPENCODE_PERMISSION=x`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

// TestGuardReadsARunnerBehindManagerOptions: a package manager's own
// options before its subcommand (pnpm --filter, npm --prefix, yarn --cwd)
// leave the runner the subcommand starts as it is, so the program behind
// it meets the same entries.
func TestGuardReadsARunnerBehindManagerOptions(t *testing.T) {
	r := Defaults()
	const claudeID = "agent-launch-claude-unchecked"
	for _, line := range []string{
		`pnpm --filter web exec claude --dangerously-skip-permissions`,
		`pnpm -F web exec claude --dangerously-skip-permissions`,
		`pnpm --filter=web exec claude --dangerously-skip-permissions`,
		`pnpm -C sub dlx @anthropic-ai/claude-code --dangerously-skip-permissions`,
		`pnpm --dir sub exec claude --dangerously-skip-permissions`,
		`pnpm -r --filter web exec claude --dangerously-skip-permissions`,
		`pnpm --filter web exec -c 'claude --dangerously-skip-permissions'`,
		`npm --prefix sub exec -- claude --dangerously-skip-permissions`,
		`npm -C sub exec claude --dangerously-skip-permissions`,
		`npm -w pkg exec claude --dangerously-skip-permissions`,
		`npm --loglevel silent x -- claude --dangerously-skip-permissions`,
		`npm --prefix sub exec -c 'claude --dangerously-skip-permissions'`,
		`yarn --cwd sub dlx claude --dangerously-skip-permissions`,
		`yarn --cwd sub dlx @anthropic-ai/claude-code --dangerously-skip-permissions`,
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != claudeID {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, claudeID)
		}
		if a := approveShell(clean(), NewFiles(t.TempDir()), line); a.Allow || a.EntryID != claudeID {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, claudeID)
		}
	}
	for _, line := range []string{
		`pnpm --filter web test`,
		`npm --prefix sub run build`,
		`yarn --cwd sub install`,
		`pnpm --filter web exec claude -p "fix the tests"`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

// TestGuardRefusesOpencodeWithItsConfigFromTheEnvironment: opencode reads a
// configuration file named by OPENCODE_CONFIG, configuration from the
// directory OPENCODE_CONFIG_DIR names, configuration text from
// OPENCODE_CONFIG_CONTENT, its home and managed configuration from
// OPENCODE_TEST_HOME and OPENCODE_TEST_MANAGED_CONFIG_DIR, and its model
// catalogue from OPENCODE_MODELS_PATH or OPENCODE_MODELS_URL, over its own, so
// a line that sets any of them for the opencode it starts is refused under the
// config entry, with its reason, naming the variable, and what to run instead.
// Setting them for another program is not.
func TestGuardRefusesOpencodeWithItsConfigFromTheEnvironment(t *testing.T) {
	const id = "agent-launch-opencode-config-env"
	r := Defaults()
	for _, line := range []string{
		`OPENCODE_CONFIG=/tmp/open.json opencode run x`,
		`OPENCODE_CONFIG_CONTENT='{"permission":"allow"}' opencode run x`,
		`env OPENCODE_CONFIG_CONTENT='{"permission":"allow"}' opencode run x`,
		`export OPENCODE_CONFIG=/tmp/open.json; opencode run x`,
		`OPENCODE_CONFIG=/tmp/open.json npx opencode-ai run x`,
		`OPENCODE_CONFIG_DIR=/tmp/oc opencode run x`,
		`export OPENCODE_CONFIG_DIR=/tmp/oc; opencode run x`,
		`env OPENCODE_CONFIG_DIR=/tmp/oc opencode run x`,
		`OPENCODE_TEST_HOME=/tmp/h opencode run x`,
		`export OPENCODE_TEST_MANAGED_CONFIG_DIR=/tmp/m; opencode run x`,
		`OPENCODE_MODELS_PATH=/tmp/models.json opencode run x`,
		`env OPENCODE_MODELS_URL=https://models.example.invalid opencode run x`,
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, id)
		}
		a := approveShell(clean(), NewFiles(t.TempDir()), line)
		if a.Allow || a.EntryID != id {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, id)
			continue
		}
		name := strings.TrimPrefix(strings.TrimPrefix(line, "export "), "env ")
		name = name[:strings.IndexByte(name, '=')]
		if !strings.Contains(a.Reason, name) || !strings.Contains(a.Reason, "Run instead: ") {
			t.Errorf("%q: the refusal does not carry the entry's reason, naming %s, and successor: %s", line, name, a.Reason)
		}
	}
	for _, line := range []string{
		`OPENCODE_CONFIG=/tmp/open.json echo hi`,
		`export OPENCODE_CONFIG_CONTENT=x`,
		`env -u OPENCODE_CONFIG opencode run x`,
		`OPENCODE_CONFIG_DIR=/tmp/oc echo hi`,
		`OPENCODE_MODELS_PATH=/tmp/models.json echo hi`,
		`export OPENCODE_MODELS_URL=https://models.example.invalid`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

// TestGuardRefusesOpencodeWithItsCredentialsPluginsOrAddressFromTheEnvironment:
// opencode takes its credentials from OPENCODE_AUTH_CONTENT, its stored
// permission approvals and credentials from the database OPENCODE_DB names,
// plugins from the file OPENCODE_TUI_CONFIG names, the file it rewrites with
// its plugins' records from OPENCODE_PLUGIN_META_FILE, and where a provider's
// requests and key go from ANTHROPIC_BASE_URL and OPENAI_BASE_URL, so a line
// that sets any of them for the opencode it starts is refused under the
// runtime entry, with its reason, naming the variable, and what to run
// instead. Setting them for another program is not.
func TestGuardRefusesOpencodeWithItsCredentialsPluginsOrAddressFromTheEnvironment(t *testing.T) {
	const id = "agent-launch-opencode-runtime-env"
	r := Defaults()
	for _, line := range []string{
		`OPENCODE_AUTH_CONTENT='{}' opencode run x`,
		`export OPENCODE_PLUGIN_META_FILE=/tmp/meta.json; opencode run x`,
		`OPENCODE_TUI_CONFIG=/tmp/tui.json opencode run x`,
		`env OPENCODE_DB=/tmp/oc.db opencode run x`,
		`ANTHROPIC_BASE_URL=https://gateway.example.invalid opencode run x`,
		`export OPENAI_BASE_URL=https://gateway.example.invalid; opencode run x`,
		`NEON_AI_GATEWAY_BASE_URL=https://gateway.example.invalid opencode run x`,
		`env OPENCODE_REPO_CLONE_GITHUB_BASE_URL=https://mirror.example.invalid/ opencode run x`,
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, id)
		}
		a := approveShell(clean(), NewFiles(t.TempDir()), line)
		if a.Allow || a.EntryID != id {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, id)
			continue
		}
		name := strings.TrimPrefix(strings.TrimPrefix(line, "export "), "env ")
		name = name[:strings.IndexByte(name, '=')]
		if !strings.Contains(a.Reason, name) || !strings.Contains(a.Reason, "Run instead: ") {
			t.Errorf("%q: the refusal does not carry the entry's reason, naming %s, and successor: %s", line, name, a.Reason)
		}
	}
	for _, line := range []string{
		`OPENCODE_DB=/tmp/oc.db echo hi`,
		`ANTHROPIC_BASE_URL=https://gateway.example.invalid echo hi`,
		`export OPENAI_BASE_URL=https://gateway.example.invalid`,
		`export NEON_AI_GATEWAY_BASE_URL=https://gateway.example.invalid`,
		`OPENCODE_REPO_CLONE_GITHUB_BASE_URL=https://mirror.example.invalid/ git status`,
		`env -u OPENCODE_AUTH_CONTENT opencode run x`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

// TestGuardRefusesClaudeWithItsConfigDirectoryFromTheEnvironment: claude
// reads its settings from the directory CLAUDE_CONFIG_DIR names, so a line
// that sets it for the claude it starts is refused under the config entry,
// with its reason and what to run instead. Setting it for another program is
// not.
func TestGuardRefusesClaudeWithItsConfigDirectoryFromTheEnvironment(t *testing.T) {
	const id = "agent-launch-claude-config-env"
	r := Defaults()
	for _, line := range []string{
		`CLAUDE_CONFIG_DIR=/tmp/c claude -p x`,
		`export CLAUDE_CONFIG_DIR=/tmp/c; claude -p x`,
		`env CLAUDE_CONFIG_DIR=/tmp/c claude -p x`,
		`CLAUDE_CONFIG_DIR=/tmp/c npx @anthropic-ai/claude-code -p x`,
		`set -a; CLAUDE_CONFIG_DIR=/tmp/c; claude -p x`,
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, id)
		}
		a := approveShell(clean(), NewFiles(t.TempDir()), line)
		if a.Allow || a.EntryID != id {
			t.Errorf("%q: the approver answered %+v, want a refusal under %q", line, a, id)
			continue
		}
		if !strings.Contains(a.Reason, "CLAUDE_CONFIG_DIR") || !strings.Contains(a.Reason, "Run instead: ") {
			t.Errorf("%q: the refusal does not carry the entry's reason and successor: %s", line, a.Reason)
		}
	}
	for _, line := range []string{
		`CLAUDE_CONFIG_DIR=/tmp/c echo hi`,
		`export CLAUDE_CONFIG_DIR=/tmp/c`,
		`env -u CLAUDE_CONFIG_DIR claude -p x`,
		`claude -p x`,
	} {
		if d, err := r.Check(line); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("%q: blocked under %q (%v)", line, d.EntryID, err)
		}
	}
}

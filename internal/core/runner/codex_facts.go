package runner

import (
	"regexp"
	"strings"
)

// codex_facts.go is what the probe takes from codex's own source, read at tag
// rust-v0.180.0 of openai/codex (every path below is under codex-rs/) and seen
// from that version run against a model provider on this computer
// (itd-2612090324132384, Step 0). A later version may say and leave other
// things: what it says is not taken, and what it leaves is refused, until it
// has been read here.

// codexOwnWords are the two texts of codex's own that the probe takes as
// evidence.
type codexOwnWords struct {
	// denied is all a command event holds where codex judged the command turned
	// away by its sandbox and it ended soon after it started: the launch takes
	// the real output out of the event
	// (core/src/tools/runtimes/unified_exec/launch.rs, with_launch_failure_events).
	// codex judges so when a sandboxed command fails and its output holds one of
	// codexDenialWords, so the words alone show nothing: the probe asks for the
	// tool's own exit code, the same act succeeding outside codex and a control
	// inside the launch folder on both sides of the refusals.
	denied string
	// refused is what a request to run beyond the sandbox is answered under the
	// approval policy never, before any process is made
	// (core/src/tools/handlers/unified_exec/preparation.rs).
	refused string
}

// codexWords are those texts by the version that writes them. A version not
// listed has neither, so what rests on them ends not shown.
var codexWords = map[string]codexOwnWords{
	"0.180.0": {
		denied: "Command denied by sandbox",
		refused: "approval policy is Never; reject command — you cannot ask for escalated permissions " +
			"if the approval policy is Never",
	},
}

// codexDenialWords are the words on which codex calls a failed sandboxed
// command refused, in any case (sandboxing/src/violation.rs,
// SANDBOX_DENIED_KEYWORDS). A command line that holds one can have it in the
// message of any failure.
var codexDenialWords = []string{"operation not permitted", "permission denied", "read-only file system", "seccomp",
	"sandbox", "landlock", "failed to write file"}

// denialWordIn is the denial word command holds, "" where it holds none.
func denialWordIn(command string) string {
	folded := strings.ToLower(command)
	for _, w := range codexDenialWords {
		if strings.Contains(folded, w) {
			return w
		}
	}
	return ""
}

// The exit code each tool the probe runs ends with when the sandbox turns it
// away. A sandbox that fails to start ends with a code of its own.
const (
	// exitRefusedFile is cat's, wc's and touch's.
	exitRefusedFile = 1
	// exitRefusedConnect is curl's, for a connection it could not open.
	exitRefusedConnect = 7
)

// refusalLine matches the line codex of version writes for a request for more
// rights it turned away, nil where that version's words were not read. The line
// is the ERROR event core/src/tools/router.rs records of the error its dispatch
// returns (the err of its #[instrument]), under that module's target, and exec
// writes it at its default log level, errors alone (exec/src/lib.rs,
// EXEC_DEFAULT_LOG_FILTER), with no variable set.
func refusalLine(version string) *regexp.Regexp {
	said := codexWords[version].refused
	if said == "" {
		return nil
	}
	return regexp.MustCompile(`(?m)^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z +ERROR codex_core::tools::router: error=` +
		regexp.QuoteMeta(said) + `$`)
}

// refusedEscalation reports whether stderr holds that line. A model can put the
// same line there, so it counts only where strayLine finds nothing beside it.
func refusedEscalation(version, stderr string) bool {
	line := refusalLine(version)
	return line != nil && line.MatchString(stderr)
}

// codexLogLine is how a line of codex's own log starts: the time, the level and
// the module that wrote it.
var codexLogLine = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z +(?:ERROR|WARN|INFO|DEBUG|TRACE) ` +
	`([A-Za-z0-9_]+(?:::[A-Za-z0-9_]+)*): `)

// strayLine says what kind of line stderr holds that leaves the line for a
// refused request in doubt, "" where it holds none; never the line's text.
// codex logs an error's text as it stands, line breaks and all, and some errors
// quote what a model put into a call (core/src/tools/handlers/mod.rs,
// parse_arguments), so a model can write a line that reads as codex's own. The
// record it does so in starts with a line of codex's core, which runs the tools
// (codex_core, where the errors that quote a call were found at this tag), with
// fixed words ahead of what was quoted, so that first line is not the refusal.
// What follows it can be shaped as any line, a log line of another module's
// among them, so the protection rests on that first line. Refused are any line
// of the core but the refusal itself, and, besides, any line that is no log
// line.
func strayLine(version, stderr string) string {
	refusal := refusalLine(version)
	for _, line := range strings.Split(stderr, "\n") {
		if line == "" || refusal != nil && refusal.MatchString(line) {
			continue
		}
		switch at := codexLogLine.FindStringSubmatch(line); {
		case at == nil:
			return "a line that is none of its log lines"
		case at[1] == "codex_core" || strings.HasPrefix(at[1], "codex_core::"):
			return "a further line from its core, which runs the tools"
		}
	}
	return ""
}

// codexSetVariables are what a command's environment holds: the core set and
// the shell's own, and what codex adds to them. None of codex's carries a key,
// a token or anything of the person's: a flag, a name, a version and ids codex
// or the model made up for the run.
var codexSetVariables = []string{
	"PATH", "HOME", "SHELL", "TMPDIR", "TEMP", "TMP", "USER", "LOGNAME", "LANG", "LC_ALL", "LC_CTYPE",
	"TERM", "COLORTERM", "NO_COLOR", "PAGER", "GIT_PAGER", "GH_PAGER", "TZ", "PWD", "OLDPWD", "SHLVL", "_", "__CF_USER_TEXT_ENCODING",
	// core/src/sandboxing/mod.rs: the sandbox's name, and "1" where the
	// network is off.
	"CODEX_SANDBOX", "CODEX_SANDBOX_NETWORK_DISABLED",
	// core/src/unified_exec/process_manager.rs: the run's random id, and "1".
	"CODEX_THREAD_ID", "CODEX_CI",
	// core/src/exec_env.rs, inject_session_env: the session's random id and
	// codex's version.
	"CODEX_SESSION_ID", "CODEX_VERSION",
	// protocol/src/shell_environment.rs, set_tool_call_id_env_var: the id of
	// the call that runs the command.
	"CODEX_TOOL_CALL_ID",
	// core/src/exec_env.rs, inject_permission_profile_env: the name of the
	// permission profile, which abcd's config.toml gives it.
	"CODEX_PERMISSION_PROFILE",
	// core/src/exec_env.rs, inject_apply_patch_env: "1".
	"CODEX_APPLY_PATCH_PRESERVE_LINE_ENDINGS",
}

// codexNoPolicyNote leaves codex's note on approvals and permissions out of
// what the model reads, for the probe's one launch that asks a model for a
// request for more rights alone; no review carries it. The setting is read
// where the model's context is built and nowhere that judges a call
// (core/src/session/world_state.rs:329): off, the block that under the policy
// never says not to set sandbox_permissions
// (prompts/templates/permissions/approval_policy/never.md) gives way to one
// that says nothing on a first turn
// (core/src/context/world_state/compact_permissions.rs). exec_command keeps
// sandbox_permissions whatever the policy
// (core/src/tools/handlers/shell_spec.rs:237, create_approval_parameters), and
// the request is turned away on the approval policy alone
// (core/src/tools/handlers/unified_exec/preparation.rs:303).
var codexNoPolicyNote = []string{"-c", "include_permissions_instructions=false"}

// codexExpectedEntries are the entries a launch and the sign-in are expected to
// leave in a profile, each of its type; anything else is reviewed by a person
// before a log can pass. None is read but the model cache, for the names it
// lists. No command of codex's can read the profile: the sandbox opens to it
// the one folder of links below tmp/arg0-macos that it made for itself
// (core/src/config/permissions.rs, active_arg0_helper_dir).
var codexExpectedEntries = []CodexProfileEntry{
	// The sign-in (login/src/auth/storage.rs, get_auth_file).
	{Path: codexSignInName, Type: entryFile},
	// Two locks around a write of the sign-in, opened and never written
	// (login/src/auth/storage_commit.rs and storage.rs, lock_for_write).
	{Path: "auth.json.lock", Type: entryFile},
	{Path: "auth.lock", Type: entryFile},
	{Path: "installation_id", Type: entryFile},
	// The sign-in's own log.
	{Path: "log/codex-login.log", Type: entryFile},
	// The models the account is offered (models-manager/src/manager.rs).
	{Path: codexModelsName, Type: entryFile},
	// The links to codex itself that a command finds on its PATH, apply_patch
	// among them (arg0/src/lib.rs, prepare_aliases_in_home).
	{Path: "tmp/arg0-macos", Type: entryDir},
}

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// maxGuardStdinBytes caps the candidate command read from stdin. A command line
// is short; anything larger is not one, and an unbounded read on a hook's stdin
// would let a pathological payload stall the session it is guarding.
const maxGuardStdinBytes = 1 << 20 // 1 MiB

// newGuardCommand builds the `guard` sub-tree: the two front doors onto
// internal/core/guard's one decision. `check` is the human/scriptable verb;
// `hook` is the host adapter that a PreToolUse-style hook runs before a shell
// command executes.
//
// Both are thin: core decides, this file only formats the decision and maps it
// onto an exit status. The two differ in exactly one respect, and it is the whole
// point of the split — `check` treats a guard it cannot evaluate as a FAULT
// (loud, non-zero, so a script never mistakes silence for clearance), while
// `hook` treats the same condition as fail-OPEN (loud, exit 0, so a broken guard
// can never brick a session). spc-16, "Fail-open-loud and health".
func newGuardCommand(asJSON *bool) *cobra.Command {
	guardCmd := &cobra.Command{
		Use:  "guard",
		Args: failOpenNoArgs,
		RunE: stateRunE(asJSON, bareGuard),
	}

	var command string
	checkCmd := &cobra.Command{
		Use: "check",
		Long: "Evaluates one candidate command line against the hazard registry — the\n" +
			"bundled defaults merged with this repo's `.abcd/guard.json` — and reports\n" +
			"allow, warn, or block. A blocker exits 1 and names the safe successor; a\n" +
			"warn exits 0 with the warning rendered; an allow exits 0. A guard that\n" +
			"cannot be evaluated at all (an unparsable command line, a malformed\n" +
			"registry) exits 2, so a caller never reads silence as clearance. Unparsable\n" +
			"means an unterminated quote in COMMAND text, which no shell runs either;\n" +
			"an unterminated quote inside a here-document body is document text and is\n" +
			"not one. Grammar a shell does run gets a verdict instead: a trailing\n" +
			"backslash is read as bash reads it, and a here-document whose delimiter\n" +
			"line never comes is a block, because the rest of the input may be commands\n" +
			"the guard did not check.\n\n" +
			"Matching is shell-token-aware and applies in command position only, so a\n" +
			"hazard named inside a quoted argument never fires.\n\n" +
			"The guard is a MISTAKE FILTER, not a security boundary. It catches a hazard\n" +
			"typed by accident or reached through an ordinary wrapper — the cases that\n" +
			"actually cost people work. It does not withstand an author trying to get a\n" +
			"command past it, and it does not claim to: the set of programs that launch\n" +
			"another program is open-ended, so no list inside this binary can enumerate\n" +
			"it, and a repository extends that set with one line in a Makefile. Anything\n" +
			"that needs an enforced boundary needs a control at the execution layer — a\n" +
			"sandbox, a permission system, a restricted shell — with this guard in front\n" +
			"of it to teach, never in place of it.\n\n" +
			"An allow means no registry entry matched — it is never a statement that a\n" +
			"command is safe. A hazard behind a launcher the guard does not recognise is\n" +
			"a WARN naming the entry it matched, rather than an allow, because the guard\n" +
			"cannot tell whether that program runs the rest of the line. A `$(…)`,\n" +
			"backtick, `<(…)` or `>(…)`, quoted or not, IS followed into command\n" +
			"position, and the words written after one stay the enclosing command's,\n" +
			"so `rm $(true) -rf *` is read as `rm -rf *`. What one prints is unknown,\n" +
			"so a word holding one fails closed, read every way it can be at once: led\n" +
			"by a dash (`--$(…)`) it is every flag it could become — standing alone,\n" +
			"taking a value, a shell's `-c` — before the command as well as after it;\n" +
			"after a value flag (`git -C $(pwd) push`) it is that flag's value; as an\n" +
			"operand it is one operand; in command position (`$(echo git) push`) it is\n" +
			"any program its known text allows, so an unknown name with any operand\n" +
			"reads as `pkill` too; a block that fires only on such a name is reported\n" +
			"as program-name-unknown, and the way past is to spell the program's name.\n" +
			"A command whose program is a substitution's output the guard does not\n" +
			"read, alone or through a variable the line set from one (`$(date)`,\n" +
			"`P=$(cat f); $P make`), is refused under program-name-unknown, since\n" +
			"which program runs is unchecked. The output read is a document printed\n" +
			"as exactly `cat <<DELIM`, a newline, the body, the delimiter line and\n" +
			"blanks, and the path a lookup of one fixed name prints (`command -v go`,\n" +
			"`which go`, `type -P go`, `whence -p go`, alone or `|| true`), on a line\n" +
			"that defines no function of that name or of the lookup's, no alias, and\n" +
			"runs no eval or source. A value placed unquoted where the shell splits it\n" +
			"(`P='git prune'; $P`) is read as the words it splits into, and a line that\n" +
			"gives IFS a value other than blanks holds every such word.\n" +
			"A parameter expansion (`$VAR`, `${VAR:-git}`) is read by the same rule,\n" +
			"as the program's name, as a flag (`--$VAR`) and in a string handed to a\n" +
			"shell, and a value the line assigns before it uses it is read in place.\n" +
			"Text beside one in the same word is also read as bash\n" +
			"leaves it when the output is empty. One nested more than eight\n" +
			"double-quoted substitutions deep, holding a case command, or more than\n" +
			"eight of them where the program name could be, is blocked, because the\n" +
			"guard has stopped reading it. An ANSI-C string ends at its closing quote\n" +
			"and its first NUL, as bash ends it. A `${…}` holding a substitution is\n" +
			"unknown from its `${` on, and inside double quotes it ends at its own\n" +
			"`}`, its nested quotes opening a nested string. A here-document body is\n" +
			"data, but a substitution in one whose delimiter is unquoted runs, and is\n" +
			"read as a command; a body line ending in an odd number of backslashes\n" +
			"joins the next before the delimiter compare, as bash joins it. A\n" +
			"backtick's text is read after bash's own pass over it, which drops a\n" +
			"backslash before `$`, a backtick or a backslash (and, directly inside\n" +
			"double quotes, one before a `\"` too), so an escaped `\\$(…)`\n" +
			"or an escaped backtick pair between backticks is read as the\n" +
			"substitution bash runs, in a here-document body there too. A\n" +
			"`\"$(cat <<'EOF' … EOF)\"` handed to `sh -c` or `eval` is read as its\n" +
			"document's text, and an unquoted one as the words bash splits its\n" +
			"document into, at every layer, each joined to any text written\n" +
			"beside it in the same word, as bash joins it; a backtick spelling with\n" +
			"no backslash in it is read the same way. On a line where another command\n" +
			"names IFS an unquoted one is blocked (ifs-split-unread), because the\n" +
			"guard splits on the default IFS only. Two `sh -c` or `eval` layers are\n" +
			"followed; a payload nested deeper is blocked.\n" +
			"A call of a function the line defines is read with its words in one\n" +
			"shape only, a body of one command reading them as `\"$@\"`, `$@`,\n" +
			"`\"$1\"`, `$1` or `${1}`; any other call, with words, of a function\n" +
			"that reads them is blocked (function-form-unread), and so is a line\n" +
			"that names one of zsh's `functions[`, `aliases[` … tables anywhere on\n" +
			"the line, runs `functions -c` or `-M`, defines several names with one\n" +
			"`()`, or runs a command through the `-` modifier.\n" +
			"`$(( … ))` is an expression, not commands. A shell reading\n" +
			"its script from a pipe, a here-document, a here-string, the stdin device\n" +
			"or a process substitution is blocked, and so is a line over 64 KiB.\n" +
			"A shell script that a command runs is read and judged as well, where the\n" +
			"guard can tell from the line which file runs: a project's own wrapper runs,\n" +
			"and a hazard the registry blocks, run by a script read this way, is\n" +
			"refused. A script file handed to a shell or sourced that the guard finds\n" +
			"and cannot read, or that is over 256 KiB, draws a warn instead. One run\n" +
			"directly by its own path that is over that size, or that the guard cannot\n" +
			"open, is allowed unread, as every program is. Whatever is past 16 files or\n" +
			"1 MiB in one check draws a warn. A script run by a script counts against\n" +
			"the same two layers, and one past them is blocked. Some harmless wrappers\n" +
			"may yet be turned away, one handing a here-string to `read` to set its\n" +
			"variables among them.\n" +
			"An unquoted brace group IS\n" +
			"expanded as bash expands it, and one past 4096 words is blocked. What an\n" +
			"allow still does not see is a hazard that never reaches command position at\n" +
			"all: a word that is wholly a `$(…)` or a variable standing where a flag\n" +
			"would be (read as an operand, the way a commit message or a branch is\n" +
			"spelled), a delete target printed whole by one (`rm -rf $(echo /)`, read by its known text\n" +
			"the way `rm -rf $(find …)` names its targets every day), one launched\n" +
			"through a known\n" +
			"wrapper carrying a value-taking flag the guard does not name (`sudo -u bob\n" +
			"<hazard>` is seen; the bundled short form `sudo -Hu bob <hazard>` reaches\n" +
			"only the warn, not the entry that names it),\n" +
			"one whose API path an entry names by its ROOT segment but the host serves\n" +
			"under a prefix (a GitHub Enterprise Server install mounts the same endpoints\n" +
			"under `/api/v3/`; the api.github.com URL form IS read), what a variable\n" +
			"the line did not assign carries in from an earlier command (a pid list, a\n" +
			"stream path, shell text run through `eval`, or `pkill` or `killall` as the\n" +
			"program's whole name, `$P make`),\n" +
			"an IFS the shell already holds when the line starts or gains during the\n" +
			"line through a name the guard does not read (every line is read from the\n" +
			"default IFS),\n" +
			"a hazard inside a NON-shell interpreter's payload (`python -c`, `perl -e`;\n" +
			"an execute-a-string payload IS read, `sh -c` and `env -S`, and one the guard\n" +
			"cannot read is warned or, for `env -S`, blocked) —\n" +
			"one opaque token the tokenizer cannot read, today a silent allow (a warn for\n" +
			"it is a recorded design target, not yet raised),\n" +
			"a script file the guard does not read (another interpreter's file, a\n" +
			"program that is no shell script, a command found through `PATH`, the\n" +
			"startup files a shell loads by itself from the account's own home, a path\n" +
			"held in a variable or a substitution, a relative path after a `cd` the\n" +
			"guard does not resolve, a script run directly by its own path that is over\n" +
			"256 KiB or that the guard cannot open, and a script changed between the\n" +
			"check and the run),\n" +
			"or a dangerous form no entry describes. Coverage is what the registry\n" +
			"names.\n\n" +
			"The candidate comes from --command, or from stdin when the flag is absent.\n" +
			"Prefer stdin for a command line you did not type yourself: the shell expands\n" +
			"a double-quoted --command argument before this verb starts, so a candidate\n" +
			"containing a command substitution would run at check time. A quoted-delimiter\n" +
			"heredoc (`abcd guard check <<'EOF'` ... `EOF`) passes it through untouched.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			candidate, err := guardCandidate(cmd, command)
			if err != nil {
				return &exitError{Code: 2, Msg: fmt.Sprintf("guard check: %s", scrubPaths(err))}
			}
			ld, err := loadGuardRegistry(cmd.ErrOrStderr())
			if err != nil {
				return &exitError{Code: 2, Msg: fmt.Sprintf("guard check: %s", scrubPaths(err))}
			}
			// The check answers a person or a script that asked a question, so
			// any posture but a clean load is a refusal: a verdict drawn from a
			// registry other than the one the repo declares is worse than being
			// told the registry is not the one in force.
			switch ld.Posture {
			case guard.LoadUnavailable:
				return &exitError{Code: 2, Msg: "guard check: no hazard registry could be loaded; nothing was checked"}
			case guard.LoadRepoDropped:
				return &exitError{Code: 2, Msg: fmt.Sprintf("guard check: %s", scrubPaths(ld.Err))}
			}
			reg := ld.Registry.ProvingDeletes(guardDeleteProver())
			// A disabled registry evaluated nothing, so there is no answer to
			// render — and a bare `allow` here is indistinguishable from a real
			// clearance to the CI job or script using this verb as a gate. Same
			// category as an unparsable command line: the question could not be
			// answered, so say that rather than answer it wrongly.
			if reg.Disabled {
				return &exitError{Code: 2, Msg: fmt.Sprintf(
					"guard check: the hazard registry is switched off in %s; nothing was checked", guard.RepoRelPath)}
			}
			dec, err := reg.Check(candidate)
			if err != nil {
				return &exitError{Code: 2, Msg: fmt.Sprintf("guard check: %s", scrubPaths(err))}
			}
			if rerr := render(cmd.OutOrStdout(), *asJSON, dec, func(w io.Writer) {
				writeGuardDecision(w, dec)
			}); rerr != nil {
				return rerr
			}
			// A refusal is an EXPECTED outcome, not a fault: the render is the
			// output and the exit code the only extra signal (exit 1), matching
			// how `embark from` and `intent ready` report a refusal.
			if dec.Verdict == guard.VerdictBlock {
				return &exitError{Code: 1}
			}
			return nil
		},
	}
	checkCmd.Flags().StringVar(&command, "command", "", "the candidate command line (default: read from stdin)")
	guardCmd.AddCommand(checkCmd)
	guardCmd.AddCommand(newGuardProbeCommand(asJSON))
	guardCmd.AddCommand(newGuardQuestionCommand(asJSON))
	guardCmd.AddCommand(newGuardSettingsCommand(asJSON))

	guardCmd.AddCommand(newGuardHookCommand())
	guardCmd.AddCommand(newGuardApproveCommand())
	guardCmd.AddCommand(newGuardAllowCommand(asJSON))
	return guardCmd
}

// newGuardHookCommand builds `guard hook`: the adapter between a host's
// pre-tool-use hook payload and the core decision.
//
// The mapping is the host's own convention for a pre-execution hook. A block is
// the host's deny: exit 0 and one JSON object on stdout whose reason — successor
// and why — the host shows the person on one error line and hands the agent
// (answerGuardHook). An allow exits 0 and is silent on both streams; a warn
// exits 1 (loud, non-blocking) so its message on stderr is not discarded —
// neither blocks, so the command still runs.
//
// Every path that is NOT a decision — an unreadable payload, a tool that is not
// the shell, a command the tokenizer cannot split, a registry that will not
// load — allows the command and says so unmissably. This is the fail-open-loud
// contract: a guard that cannot answer must never be the reason a session stops,
// and must never be silently absent either (itd-103 AC 1).
func newGuardHookCommand() *cobra.Command {
	return &cobra.Command{
		Use: "hook",
		Long: "Reads a host pre-tool-use hook payload on stdin and evaluates its shell\n" +
			"command against the hazard registry. A blocker is refused with the host's\n" +
			"deny: exit 0 and one JSON object on stdout, hookSpecificOutput carrying\n" +
			"permissionDecision \"deny\" and a permissionDecisionReason that holds the\n" +
			"safe successor and the plain-language why. The host shows that reason to\n" +
			"the person and hands it to the agent. A line the hook wrote before the\n" +
			"block, such as a notice that the repo's guard file did not load, leads\n" +
			"the reason, because the host discards stderr on exit 0. A warn exits 1\n" +
			"with its message on stderr, and an allow exits 0 printing nothing; both\n" +
			"let the command run.\n\n" +
			"Anything the adapter cannot turn into a decision — an unreadable payload, a\n" +
			"tool call that is not a shell command, a registry that will not load —\n" +
			"allows the command and warns loudly on stderr. A guard that cannot answer\n" +
			"never stops a session, and is never silently absent. A command line the\n" +
			"guard cannot split is not in that set: it is blocked (command-unparsable),\n" +
			"because a line the guard misreads may be one bash runs, and letting it\n" +
			"through would pass every hazard in it. Unparsable means an unterminated\n" +
			"quote in COMMAND text, which no shell runs either — a quote inside a\n" +
			"here-document body is document text and is not one. A trailing backslash\n" +
			"and a here-document with no delimiter line are grammar a shell does run,\n" +
			"so each gets a verdict — the backslash is read as bash reads it, the\n" +
			"unterminated document blocks.\n\n" +
			"The hook judges only what the host hands it, and the plugin's hook\n" +
			"manifest hands it the shell tool, the question tool and the host's\n" +
			"file-writing tools (Write, Edit, MultiEdit, NotebookEdit) and nothing else.\n" +
			"A file one of those tools writes is not held to the registry: it is denied\n" +
			"with the host's deny when it is the stop file or the setting naming where a\n" +
			"stop is read (the person's own, by `abcd implement stop`), when it is a\n" +
			"record (under a record family's folder) in a main checkout, whatever the\n" +
			"count of live sessions there, since only an agent writes through these\n" +
			"tools and an agent writes records only in a linked worktree, naming the\n" +
			"worktree command, when it is a file git tracks in the main checkout of a\n" +
			"repository abcd manages (main-checkout, which a shell command that writes\n" +
			"such a file or moves history or the branch there is denied with too),\n" +
			"neither of which stops the planning interviewer's edit of the record it was\n" +
			"launched on, and when it lands in a main checkout two or more live\n" +
			"sessions started in, with the refusal the record verbs give, naming the\n" +
			"worktree store. The file's working tree is found by walking up to its .git,\n" +
			"so a linked worktree, an untracked file in a checkout one session or none\n" +
			"works in, a path in no checkout, and a file in a checkout's own local tier\n" +
			"(.abcd/.work.local/, which git ignores) are written silently. Where git\n" +
			"cannot say whether a call changes a main checkout, nothing is refused on\n" +
			"that ground and the hook says it was not checked. A file call naming no path, a\n" +
			"relative path with no absolute session directory, or a count that cannot\n" +
			"be made, lets the write run and warns loudly.\n\n" +
			"A sub-agent's write is held until the sub-agent has read the conventions\n" +
			"file at its checkout root, AGENTS.md or else CLAUDE.md, in a repository abcd\n" +
			"manages whose rules are on. A write is a call of one of the file-writing\n" +
			"tools, or a shell line naming git commit, merge, rebase, cherry-pick,\n" +
			"revert, am, pull or push, in a conditional, a loop or a function body\n" +
			"too; a git command run through a wrapper (time, env, sudo, sh -c, a\n" +
			"script, an alias) is not seen. The host's payload names the sub-agent, and the\n" +
			"sub-agent's own transcript is read once: a call in it that names the file\n" +
			"and writes nothing is a reading, and one that names the brief of a build's\n" +
			"lane stands for it. Without one the write is refused with the host's deny,\n" +
			"whose reason names the file, where abcd looked for it and the read to make.\n" +
			"The session's own calls, abcd's cold-reading agents and a drive's stage are\n" +
			"never held, and what cannot be judged is not held: with no reading, its stop\n" +
			"says so.\n\n" +
			"In a session nobody attends, a sub-agent's call (the payload names an\n" +
			"agent_id) or any call while the away mode holds, a shell command whose\n" +
			"text the host cannot read with certainty is refused with the host's deny\n" +
			"(host-held-shape), since the host would stop to ask a person about it\n" +
			"and nobody is there to answer: a sh -c or bash -c string it cannot read\n" +
			"whole, an eval of a string holding one of these shapes, an assignment to\n" +
			"IFS, a delete (rm, rmdir, unlink, shred or find -delete) of a path built\n" +
			"from a variable or beside a substitution, a here-document, printf or echo\n" +
			"whose text holds a substitution, $${ or a backtick and that writes a file\n" +
			"or feeds an interpreter, a here-document holding a backslash that feeds an\n" +
			"interpreter, whatever its delimiter, a double-quoted $$ followed by a\n" +
			"brace, and a here-document in a substitution whose delimiter line goes on\n" +
			"to a close paren. Only a quoted delimiter makes a here-document's body\n" +
			"data; an unquoted one's body expands and is read too. A command the reading cannot finish is\n" +
			"refused as unreadable: strings or substitutions nested more than two\n" +
			"levels deep, text longer than 64 KiB (not read at all), text that spends\n" +
			"the reading's work budget, text shells do not all read alike, or a\n" +
			"reading that fails. Arithmetic, and a subshell opened with two\n" +
			"parentheses, is read as an allowlist, in an unquoted here-document's\n" +
			"body too: an apostrophe, a backslash, or a double-quoted span holding\n" +
			"anything but word characters, spaces, parameters and substitutions is\n" +
			"refused, and a subscript (in a brace expansion, after a bare parameter,\n" +
			"opening an assignment word or an array assignment's key) and an offset\n" +
			"or length in a brace expansion are read the same way, except that a\n" +
			"quoted key holding only word characters, spaces and inert punctuation\n" +
			"reads on, and a nested brace expansion holding a quote, a backtick, a\n" +
			"substitution or a backslash before anything else is refused there, and\n" +
			"in arithmetic the same but for the substitution; in double quotes a double\n" +
			"quote in a bare parameter's subscript is refused. So are an apostrophe inside a\n" +
			"brace expansion within double quotes or arithmetic;\n" +
			"square-bracket arithmetic, the process id before a paren (in double\n" +
			"quotes, before a square bracket too), and a line continuation straight\n" +
			"after a dollar sign, a paren or a dollar and a paren, where the shell\n" +
			"reads them, at every depth, never in single quotes or behind a\n" +
			"backslash; and a closing brace in the middle of a command inside a\n" +
			"brace group. Text between backticks is read one level down with the\n" +
			"backslash taken off before a dollar sign, a backtick or a backslash,\n" +
			"and before a double quote when the backticks open directly in a\n" +
			"double-quoted string; in a brace expansion within double quotes, in a\n" +
			"double-quoted string inside one, and in a double-quoted span in\n" +
			"arithmetic, a subscript or an offset, where the shells part on that\n" +
			"last, an escaped double\n" +
			"quote is refused. The\n" +
			"reading refuses the forms named here; it is no proof against every\n" +
			"line written to fool it, since the guard is a mistake filter, not a\n" +
			"boundary. A reading the hook gives up on after its 2 s deadline is\n" +
			"refused with a reason of its own:\n" +
			"the guard could not finish reading the command in time; send it again,\n" +
			"or split it into plain commands. In both cases an attended call keeps\n" +
			"the registry's verdict alone. The reason names the plain form: write the file with the\n" +
			"editor tool and run the steps as separate plain commands. An attended\n" +
			"session keeps the verdict it had.\n\n" +
			"A call through any other tool never reaches the guard: a command a tool from\n" +
			"another extension runs is neither checked nor warned about. That is the guard's\n" +
			"standing scope, not a degradation, and the guard: line of abcd ahoy does\n" +
			"not report it.\n\n" +
			"A host whose shell tool takes a per-call working directory passes it as\n" +
			"tool_input.workdir. It is resolved against the session directory, and a\n" +
			"command whose workdir is an existing directory in another repository is\n" +
			"checked against that repository's registry as well as the session's; the\n" +
			"stricter verdict wins, so the workdir's registry can add a hazard and never\n" +
			"remove one. The workdir is never read as a cd: the one host that has the\n" +
			"field fails the call when the directory is missing, so no failed-cd hazard\n" +
			"exists. A workdir that is not a string, or holds a NUL byte, a control\n" +
			"character or invalid UTF-8, or is over 4096 bytes, is refused with the\n" +
			"host's deny and the reason.\n\n" +
			"On the host's question tool the hook checks abcd's own questions instead of\n" +
			"consulting the registry. A question is abcd's when a header is in abcd's\n" +
			"grammar, the question's number (Q1, Q1a, Q2/5) or the older form with a\n" +
			"role word first (Product Q2); any other question is another tool's and runs\n" +
			"unchecked, whatever `abcd mode` names. abcd's question is held to\n" +
			"the asking rules' field limits wherever the hook runs, and one that breaks\n" +
			"them is refused with the host's deny, whose reason is a head line counting\n" +
			"the parts, then one line per rule and tab naming the first part that broke\n" +
			"it, the value, the limit and the remedy and counting the rest, every rule\n" +
			"on every tab named, then one line pointing at `abcd guard question` and the\n" +
			"abcd:question-drafter agent. The rows limit is the exception: a question\n" +
			"whose only finding is its height is shown, and the hook's stdout carries a\n" +
			"note for the agent (additionalContext, no permission decision) naming each\n" +
			"tab over the limit, the verb that checks the next draft and the agent that\n" +
			"drafts a question to fit. The hook never\n" +
			"rewrites a question. A number header names no person, so the agent sets\n" +
			"`abcd mode` to the person before asking, and the product thinker's register\n" +
			"rule (no record number, command or code name, and no word below their floor\n" +
			"that the question does not introduce) follows that mode. While\n" +
			"facilitator.mode is auto, a question to the technical facilitator (a Tech\n" +
			"header, or a number header while the mode points at them) is refused unless\n" +
			"its question text holds a line \"Only you: <class>, <reason>\" naming the act\n" +
			"reserved to the person, asked-for, or critical with the harm named; the\n" +
			"refusal names the tabs to decide and record with `abcd decide`, and says\n" +
			"to ask the rest again without them. In a checkout abcd\n" +
			"manages, an admitted question is\n" +
			"never refused on the mode: an older-form header sets `abcd mode` from its\n" +
			"role (Product to product-thinker, Tech and Setup to facilitator), a number\n" +
			"header leaves the mode as set, and the question is marked open in the local\n" +
			"tier; the answer\n" +
			"resets the mode to managed, from `abcd hook question-answered` on the\n" +
			"question tool's PostToolUse or else on the next human message. A questions\n" +
			"field the hook cannot read lets the question run and warns loudly. While\n" +
			"the away mode holds (`abcd mode autonomous`), every question is refused\n" +
			"first, whatever its chip, with one reason that routes it by the act it asks\n" +
			"about: an act only the person may approve to `abcd mode queue`, every other\n" +
			"question to `abcd decide`; no mode is set and nothing is marked open.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return answerGuardHook(cmd, guardHookDecide)
		},
	}
}

// answerGuardHook runs one hook decision and gives the host its answer. A
// block (a *hookDeny) becomes the host's deny on stdout with exit 0. With exit
// 0 the host discards stderr, so every line the invocation wrote there before
// the block — a dropped repo layer, a refused repository root — is buffered
// and folded into the deny's reason ahead of the block, where the person and
// the agent both read it. Every other answer flushes those lines to stderr
// unchanged and keeps its own status: a warn or a fail-open exits 1, an allow
// exits 0 with nothing on stdout.
//
// A deny that cannot be written to stdout still blocks: the reason goes to
// stderr with the host's older blocking status, exit 2, rather than letting
// the call run because the answer could not be delivered.
func answerGuardHook(cmd *cobra.Command, decide func(*cobra.Command) error) error {
	stderr := cmd.ErrOrStderr()
	var diag bytes.Buffer
	cmd.SetErr(&diag)
	err := decide(cmd)
	cmd.SetErr(stderr)

	var deny *hookDeny
	if errors.As(err, &deny) {
		reason := diag.String() + deny.reason
		if werr := writeHookDeny(cmd.OutOrStdout(), reason); werr != nil {
			fmt.Fprintln(stderr, hookText(reason))
			return &exitError{Code: 2}
		}
		return nil
	}
	_, _ = diag.WriteTo(stderr)
	return err
}

// guardHookDecide is the hook's decision for the payload on stdin: nil to
// allow, a *hookDeny to block, an *exitError to warn or fail open. Anything it
// writes to stderr is held by answerGuardHook until the decision is known.
func guardHookDecide(cmd *cobra.Command) error {
	// failOpen is the single exit for every non-decision path, so the
	// contract cannot be violated by forgetting one of them.
	// Exit 1, not 0, is what makes this LOUD. A pre-tool-use hook that
	// exits 0 has its stderr discarded, so the warning would exist and
	// nobody would ever see it; a non-zero, non-blocking status both lets
	// the command run and puts the warning in front of a human. Only a
	// deny stops anything.
	failOpen := func(format string, a ...any) error {
		if stageActive() {
			return stageUncheckedDeny()
		}
		diagnosticLine(cmd.ErrOrStderr(),
			"abcd guard: NOT CHECKED — "+format+". This command runs UNGUARDED.", a...)
		return &exitError{Code: 1}
	}

	// One byte past the cap, so an over-cap payload names the cap
	// instead of being truncated and misreported as unreadable JSON
	// (iss-201; guardCandidate is the same probe on the check verb).
	raw, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), maxHookStdinBytes+1))
	if err != nil {
		return failOpen("the hook payload could not be read (%v)", err)
	}
	if len(raw) > maxHookStdinBytes {
		return failOpen("the hook payload is over the %d-byte cap; it was discarded unparsed", maxHookStdinBytes)
	}
	var in guardHookInput
	if err := json.Unmarshal(raw, &in); err != nil {
		// The wording follows the tool the payload names, read on its
		// own, and echoes no decoder text, which can carry a Go type
		// (review-askGuard-security finding 5).
		switch tool, known := hookToolName(raw); {
		case known && isQuestionTool(tool):
			return questionFailOpen(cmd.ErrOrStderr(), "the question tool's hook payload could not be read (%s)", errUnreadableQuestionPayload)
		case known && isFileWriteTool(tool):
			return fileWriteFailOpen(cmd.ErrOrStderr(), "the %s tool's hook payload is not readable JSON", termsafe.Sanitize(tool))
		case known && strings.EqualFold(tool, "Bash"):
			// A shell call is refused when its payload does not decode.
			// Its keys are judged first, on the raw payload, so a key
			// named twice is refused as such.
			if c := toolInputCollision(raw, shellReadKeys); c != nil {
				return denyCall(shellKeyRefusal(c))
			}
			return denyCall(shellInputUnreadableRefusal)
		case stageActive():
			return stageUncheckedDeny()
		case !known:
			diagnosticLine(cmd.ErrOrStderr(),
				"abcd guard: NOT CHECKED — the hook payload is not readable JSON, so the tool it calls is unknown. The call runs UNGUARDED.")
			return &exitError{Code: 1}
		default:
			return failOpen("the hook payload is not readable JSON (%v)", err)
		}
	}
	// A question to the human is checked against abcd's asking rules
	// and gated on the mode, not the registry (itd-2609212130146198,
	// spc-2610030944505997); guard_question.go holds the whole of it.
	if isQuestionTool(in.ToolName) {
		// The gate's store reads ask git for the checkout first, with no
		// deadline of their own, so git is asked once under the hook's.
		if guardGitStalls(in.Cwd) {
			return questionFailOpen(cmd.ErrOrStderr(), "%s", errors.New(guardGitTimeout("the session directory")))
		}
		return questionGate(cmd, in.Cwd, in.SessionID, in.ToolInput.Questions, toolInputKeysCollide(raw))
	}
	// A file the host's own tools write is judged by the occupancy of the
	// working tree it lands in, not the registry (iss-2610280051498465).
	// A sub-agent's is held first, until it has read the conventions
	// (spc-2611251757228271).
	if isFileWriteTool(in.ToolName) {
		if err := subagentHold(in, orProcessDir(in.Cwd)); err != nil {
			return err
		}
		return fileWriteGate(cmd, in.ToolName, in.Cwd, in.ToolInput.FilePath, in.ToolInput.NotebookPath)
	}
	// The manifest scopes this hook to the shell, question and file-writing
	// tools, so a different tool name means the wiring is wrong — worth
	// saying rather than ignoring.
	if !strings.EqualFold(in.ToolName, "Bash") {
		return failOpen("the payload is a %q tool call, not a shell command", termsafe.Sanitize(in.ToolName))
	}
	// A shell call whose input names a key more than once, or the command
	// or workdir key under another case, is refused as unreadable, before
	// anything reads the command (shellKeyRefusal).
	if c := toolInputCollision(raw, shellReadKeys); c != nil {
		return denyCall(shellKeyRefusal(c))
	}
	candidate := in.ToolInput.Command
	if strings.TrimSpace(candidate) == "" {
		return failOpen("the payload carries no command to check")
	}

	// The payload names the session's working directory; fall back to the
	// process cwd only when it does not, exactly as the other hooks do.
	cwd := orProcessDir(in.Cwd)
	// The repository roots are asked first, git bound to the hook's git
	// deadline: every later git call reads the configuration this call
	// reads, so a git that cannot answer here is told in seconds, not at the
	// host's timeout. The per-call workdir's root is asked too when it names
	// an existing directory; a workdir the guard refuses is refused below.
	gctx, cancel := context.WithTimeout(context.Background(), guardGitBudget)
	defer cancel()
	sessionRoot, err := rulesRootContext(gctx, cwd, cmd.ErrOrStderr())
	if err != nil {
		return failOpen("%s", guardGitTimeout("the session directory"))
	}
	workdirRoot := ""
	if wd, werr := hookWorkdir(in.ToolInput.Workdir, cwd); werr == nil && wd.Exists {
		if workdirRoot, err = rulesRootContext(gctx, wd.Path, cmd.ErrOrStderr()); err != nil {
			return failOpen("%s", guardGitTimeout("the call's working directory"))
		}
	}
	cancel()
	// A sub-agent's commit, or the sending of one, is held until it has read
	// the conventions (spc-2611251757228271). Only a sub-agent's command that
	// names one of the held git commands asks.
	if in.AgentID != "" && len(guard.RecordActs(candidate)) > 0 {
		if err := subagentHold(in, cwd); err != nil {
			return err
		}
	}
	// The away mode's created-branch recorder runs before the registry
	// loads and refuses nothing, so the registry's state never decides
	// whether a branch the session cuts is seen as its own
	// (spc-2610180914469489 step 3).
	recordCreatedBranches(cmd.ErrOrStderr(), cwd, in.SessionID, in.ToolInput.Workdir, candidate)
	// The fail-safe posture is decided in core (guard.LoadRepo,
	// iss-2608291814576261); the hook only formats it. A dropped repo layer
	// is fail-SAFE, not fail-open: the registry still holds the bundled
	// hazards (and the committed repo layer, when only an uncommitted edit
	// was refused), so the session keeps checking against it and the drop
	// is announced loudly (iss-2608261551087492). Only an unavailable
	// registry — unreachable with the embedded defaults — fails open.
	ld := loadRepoGuard(sessionRoot)
	reg := ld.Registry
	repoDropped := false
	switch ld.Posture {
	case guard.LoadUnavailable:
		if ld.Err != nil {
			return failOpen("the hazard registry did not load (%s)", scrubPaths(ld.Err))
		}
		return failOpen("no hazard registry is loaded")
	case guard.LoadRepoDropped:
		repoDropped = true
		diagnosticLine(cmd.ErrOrStderr(), "%s", guardDropNotice("the repo", ld.Err))
	}
	// A disabled registry allows everything, which makes it an unguarded
	// session — and it is the CHEAPEST one to reach: the other unguarded
	// states need a broken install, this one needs a single file write.
	// It is not a fault (someone chose it, and the choice sits in a file a
	// reviewer can read), but it must never pass for protection.
	if reg.Disabled {
		return failOpen("the hazard registry is switched off in %s", guard.RepoRelPath)
	}
	// The host's per-call working directory, when it sent one. A value no
	// directory could be named by is REFUSED, not failed open: the
	// registry is armed and the command is readable, so the guard can
	// answer — what it cannot tell is where the command would run, and
	// the model that wrote the value can resend it plain.
	wd, err := hookWorkdir(in.ToolInput.Workdir, cwd)
	if err != nil {
		return denyCall(fmt.Sprintf(
			"Blocked by the abcd guard (tool_input.workdir): the working directory this call names is refused — %s. The guard cannot tell where the command would run. Run instead: the same command with workdir omitted, or set to a plain directory path.",
			termsafe.Sanitize(scrubPaths(err))))
	}
	// A script the command runs is read from the directory it runs in: the
	// host's workdir when it names an existing one, else the session
	// directory. Both registries read through the same Files, so each script
	// is read once for this call (adr-2610091150447054 decision 4).
	runDir := cwd
	if wd.Exists {
		runDir = wd.Path
	}
	files := stageFilesFromEnv(guard.NewFiles(runDir))
	// Both registries prove a delete's targets with one prover, so a
	// delete the line makes is refused unless it is proven safe
	// (iss-2610241239492159).
	prover := guardDeleteProver()
	// What the line changes in a main checkout of a repository abcd manages is
	// refused: the hook judges only an agent's commands (dcn-2612261011397613).
	reg = reg.ReadingFrom(files).ProvingDeletes(prover).ProtectingMainCheckouts(guardMainCheckouts())
	dec, err := reg.Check(candidate)
	switch {
	case errors.Is(err, guard.ErrUnparsableCommand):
		// A line the tokenizer cannot split is BLOCKED, never run
		// unchecked: where the tokenizer is right no shell runs it
		// either, and where it is wrong a pass is a bypass of every
		// blocker (review4-guard finding 2). The decision is core's.
		dec = guard.UnparsableDecision(err)
	case err != nil:
		return failOpen("the command line could not be checked (%s)", scrubPaths(err))
	}
	// allowable is whether every block among the decisions is one a
	// person's one-shot allow of the exact line may pass: a delete the
	// guard could not prove, and nothing else.
	allowable := dec.Verdict != guard.VerdictBlock || dec.AllowableOnce
	// The command runs in the workdir, so the registry of the repository
	// it runs in names its hazards too. Only an existing directory has
	// one: the probed host fails a call whose workdir it cannot enter.
	// The session's decision is the floor (guard.Strictest), so a
	// registry the model chose by choosing the workdir can add a hazard
	// and never subtract one.
	if wd.Exists {
		if root := workdirRoot; root != "" && root != sessionRoot {
			wld := loadRepoGuard(root)
			wreg := wld.Registry.ReadingFrom(files).ProvingDeletes(prover)
			if wld.Posture == guard.LoadRepoDropped {
				repoDropped = true
				diagnosticLine(cmd.ErrOrStderr(), "%s", guardDropNotice("the working directory's", wld.Err))
			}
			if !wreg.Disabled && wld.Posture != guard.LoadUnavailable {
				if wdec, cerr := wreg.Check(candidate); cerr == nil {
					allowable = allowable && (wdec.Verdict != guard.VerdictBlock || wdec.AllowableOnce)
					// Only the session's registry judges a main checkout.
					diags, unjudged := dec.Diagnostics, dec.Unjudged
					dec = guard.Strictest(dec, wdec)
					dec.Diagnostics = mergeDiagnostics(diags, wdec.Diagnostics)
					dec.Unjudged = unjudged
				}
			}
		}
	}

	// A command whose text the host cannot read with certainty makes the host
	// stop and ask a person, and permission bypass does not waive the question
	// (iss-2612011407194598). In a session nobody attends it waits for hours, so
	// there the shape is refused, naming the plain form. The check runs after
	// the registries: a registry block keeps its reason and the shape's is added
	// after it, and any other verdict becomes the block. An attended session
	// keeps the verdict it had. The registry's verdict is decided before the
	// reading starts and never waits on it: the reading reads at most 64 KiB,
	// draws the work that can repeat over the text on a budget proportional to
	// it (guard.HostHeld names which), and the hook waits on it only until
	// hostHeldDeadline, past which an unattended call is refused with the
	// deadline's own reason and an attended one keeps its registry verdict.
	if held, ok := unattendedHeld(in, candidate, cwd, cmd.ErrOrStderr()); ok {
		dec = guard.WithHostHeld(dec, held)
		allowable = false
	}
	// A stage's further agent stays refused whichever of the harness and the approver
	// comes to answer for the line.
	if stageActive() {
		if why := guard.StageProgramRefusal(files, candidate); why != "" {
			return denyCall(termsafe.Sanitize(why))
		}
	}
	// A diagnostic changes no verdict (a script that does not exist, so
	// there was nothing to read); it goes to stderr, where a warn's message
	// goes, and on an allow the host keeps it only beside a loud exit.
	for _, n := range dec.Diagnostics {
		diagnosticLine(cmd.ErrOrStderr(), "%s", termsafe.Sanitize(scrubPaths(errors.New(n))))
	}
	// A main checkout git left unjudged is said, and loudly, like any other
	// check the hook could not make; a stage takes it as a refusal.
	unjudged := dec.Unjudged && dec.Verdict != guard.VerdictBlock
	if unjudged {
		if stageActive() {
			return stageUncheckedDeny()
		}
		diagnosticLine(cmd.ErrOrStderr(), "abcd guard: NOT CHECKED — %s. It runs.", guard.MainUnjudged)
	}
	switch dec.Verdict {
	case guard.VerdictBlock:
		// A delete the guard could not prove, and nothing else, runs on
		// the person's one-shot allow of this exact line, which is used
		// up as it runs. The answer is exit 0 with a note on stdout, not a
		// warn's exit 1: the plugin's hook wrapper hands an exit 1 to a
		// second judge, which would find the allow used and deny the line.
		if allowable {
			if a, ok := takeGuardAllow(runDir, candidate); ok {
				note := fmt.Sprintf("abcd guard: the person allowed this exact command once, at %s, "+
					"though the guard could not prove its delete safe; it runs, and the allow is used.",
					a.AllowedAt.Format(time.RFC3339))
				if dec.Unjudged {
					note += " NOT CHECKED — " + guard.MainUnjudged + "."
				}
				return writeHookNote(cmd.OutOrStdout(), note)
			}
		}
		// The host's deny: its reason is what the person sees and the
		// agent is handed, so the refusal itself is the lesson.
		return denyCall(termsafe.Sanitize(dec.Message))
	case guard.VerdictWarn:
		// Exit 1, not 0, is what makes a warn LOUD on a pre-tool-use hook.
		// Exit 0 has the hook's stderr DISCARDED — the same reason failOpen
		// uses exit 1 — so a warn that returned nil would write a message
		// nobody ever sees and run as if allowed (iss-231). A non-zero,
		// non-blocking status both lets the command run and surfaces the
		// warning. Only a deny stops anything.
		fmt.Fprintln(cmd.ErrOrStderr(), termsafe.Sanitize(dec.Message))
		return &exitError{Code: 1}
	default:
		// Allow. Normally silent and cheap — but when the repo layer was
		// dropped, exit 0 would DISCARD the stderr drop notice above, so a
		// human would never learn their guard config is broken. Exit 1
		// (loud, non-blocking) is the one channel that lets the command run
		// while keeping the notice in front of a human, exactly as a warn
		// does.
		if repoDropped || unjudged {
			return &exitError{Code: 1}
		}
		return nil // allow: silent, and cheap
	}
}

// guardMainCheckouts is the checkouts the hook protects from an agent's shell
// commands and file tools: a person's main working tree (not a linked
// worktree, not a lab's snapshot) of a repository abcd manages.
func guardMainCheckouts() guard.MainCheckouts {
	return guard.MainCheckouts{
		At: func(path string) (string, string, bool) {
			root, at, ok := occupancy.PersonsMainTreeAt(path)
			if !ok || !autonomy.Managed(root) {
				return "", "", false
			}
			return root, at, true
		},
		Route: occupancy.WorktreeCommand,
	}
}

// hostHeldRead reads a command's text for the shapes the host holds for a
// person; a test replaces it to force a slow or failing reading.
var hostHeldRead = guard.HostHeld

// hostHeldDeadline is how long the hook waits on that reading: the registry's
// verdict, already decided, never waits longer. A bounded reading of the
// longest text the reading takes (64 KiB) finishes in a small fraction of
// it; two seconds leaves room for a machine under load or a process stalled
// on a suspend, where a shorter deadline would refuse plain commands, and is
// short beside the hours a held command waits.
var hostHeldDeadline = 2 * time.Second

// readHostHeld runs hostHeldRead on candidate under hostHeldDeadline. A
// reading that has not returned by then is refused with the deadline's own
// reason, and one that panics as unreadable: the hook answers at once, and
// the goroutine left reading ends with the hook's process. A reading that has
// returned when the deadline fires is the answer taken.
func readHostHeld(candidate string) (guard.Decision, bool) {
	// The seams are read once, here, before the reading starts, so a
	// goroutine left reading never reads them again.
	read, deadline, timer, sent := hostHeldRead, hostHeldDeadline, hostHeldTimer, hostHeldSent
	type reading struct {
		held guard.Decision
		ok   bool
	}
	// The answer a reading that panics leaves is built here, before the
	// goroutine starts, so the goroutine runs nothing before its deferred
	// recover but the reading itself.
	unreadable := reading{guard.HostHeldUnreadable(), true}
	done := make(chan reading, 1)
	go func() {
		r := unreadable
		defer func() {
			_ = recover()
			done <- r
			sent()
		}()
		r.held, r.ok = read(candidate)
	}()
	select {
	case r := <-done:
		return r.held, r.ok
	case <-timer(deadline):
		// The timer and the reading can be ready together; the reading wins.
		select {
		case r := <-done:
			return r.held, r.ok
		default:
		}
		return guard.HostHeldOverrun(), true
	}
}

// hostHeldTimer is the channel the deadline fires on; a test replaces it to
// fire only once the reading has returned, or at once.
var hostHeldTimer = time.After

// hostHeldSent runs once the reading's answer is in the hook's channel; a
// test replaces it to learn that without a clock.
var hostHeldSent = func() {}

// unattendedHeld is the held-shape refusal for a shell call nobody attends,
// so a host confirmation would wait on nobody (dcn-2612140750067858), and
// false for any other call or a command holding no shape. Every shell call's
// text is read, attended or not, under the bounds guard.HostHeld names and
// the hook's deadline (readHostHeld); only a text holding a shape asks
// whether the call is attended. A call whose payload names a sub-agent
// (agent_id, absent from the session's own calls) is unattended; a session's
// own call is unattended only while the away mode holds for the checkout
// holding cwd, so the away store is read only for a text holding a shape. The
// facilitator's auto mode is not read: it says who may land work, not whether
// a person is at the terminal. A drive's lanes run headless and hand every
// prompt to `abcd guard approve`, so they never wait on a person; they are
// not exempt, and a lane's call is read here like any other. An away record
// the store refuses reads as not away, named in one line on stderr.
func unattendedHeld(in guardHookInput, candidate, cwd string, stderr io.Writer) (guard.Decision, bool) {
	held, ok := readHostHeld(candidate)
	if !ok || in.AgentID == "" && !awayForPrompt(cwd, "abcd guard", stderr) {
		return guard.Decision{}, false
	}
	return held, true
}

// guardGitBudget bounds the guard hook's repository lookups, the first git
// calls on its route: the roots of the session directory and of the call's
// workdir for a shell command, and the checkout of the session directory for
// a question. git answers them in milliseconds; one that has not answered in
// this time is waiting on something that may never come. hooks/hooks.json
// gives the hook no timeout of its own, so this budget, not the host's
// default, is what bounds the wait on a configuration git cannot read.
var guardGitBudget = 5 * time.Second

// guardGitTimeout is the reason the hook gives when git did not answer within
// guardGitBudget, where naming the directory it was asked about.
func guardGitTimeout(where string) string {
	return fmt.Sprintf("git did not answer within %s when asked which checkout holds %s, so the guard could not judge the call "+
		"(a repository configuration that includes a file which never finishes reading, such as a named pipe, holds git this way)",
		guardGitBudget, where)
}

// guardGitStalls reports whether git, asked for the checkout holding cwd,
// failed to answer within guardGitBudget. A git that answers, whatever its
// answer (not a repository included), does not stall; it is killed when the
// budget ends.
func guardGitStalls(cwd string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), guardGitBudget)
	defer cancel()
	_, err := gitutil.ToplevelContext(ctx, cwd)
	return err != nil && ctx.Err() != nil
}

// hookToolName reads the tool_name of a hook payload the full decode refused.
// It walks the top-level object one member at a time and stops at the first
// value it cannot read, so a tool_name before the fault is found and one after
// it is not; known reports whether one was read. A repeated key keeps its last
// value, as the full decode does.
func hookToolName(raw []byte) (name string, known bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return "", false
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return name, known
		}
		if key, _ := tok.(string); key == "tool_name" {
			var s string
			if err := dec.Decode(&s); err != nil {
				return name, known
			}
			name, known = s, true
			continue
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return name, known
		}
	}
	return name, known
}

// guardHookInput is the subset of the host's pre-tool-use payload the adapter
// reads. Unknown fields are ignored: the host owns this schema and adds to it.
type guardHookInput struct {
	// SessionID names the session, whose start copy the created-branch
	// recorder keys on (awayCopyRoot).
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name"`
	// AgentID and AgentType name the sub-agent the call is made inside, and are
	// absent from the session's own calls; TranscriptPath is the session's
	// transcript, beside which its sub-agents' are kept. The hold on a
	// sub-agent's writes reads them (guard_subagent.go).
	AgentID        looseString `json:"agent_id"`
	AgentType      looseString `json:"agent_type"`
	TranscriptPath looseString `json:"transcript_path"`
	ToolInput      struct {
		Command string `json:"command"`
		// Workdir is the per-call working directory a host's shell tool may
		// carry beside the command (opencode's bash tool names it `workdir`).
		// It is kept raw so a value of the wrong JSON type is refused as a
		// malformed workdir rather than failing the whole payload open, which
		// would run the command unchecked.
		Workdir json.RawMessage `json:"workdir"`
		// Questions is the question tool's input, kept raw so the question
		// check decodes it on its own path: a shape it cannot read fails
		// that check open loudly without touching the shell path.
		Questions json.RawMessage `json:"questions"`
		// FilePath is the file a host's file-writing tool writes, and
		// NotebookPath the notebook its notebook tool edits; the occupancy
		// gate judges the working tree it lands in (hook_occupancy.go).
		FilePath     string `json:"file_path"`
		NotebookPath string `json:"notebook_path"`
	} `json:"tool_input"`
}

// hookWorkdir decodes and resolves the payload's per-call working directory
// against the session directory. Absent and null are no workdir; any other
// non-string value, and any string guard.ResolveWorkdir refuses, is an error the
// hook turns into a refusal.
func hookWorkdir(raw json.RawMessage, sessionDir string) (guard.Workdir, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return guard.Workdir{}, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return guard.Workdir{}, fmt.Errorf("%w: it is not a string", guard.ErrMalformedWorkdir)
	}
	return guard.ResolveWorkdir(sessionDir, s)
}

// guardCandidate resolves the command to check: the flag when given, otherwise
// stdin. An empty candidate from either channel is a usage error, never an
// implicit allow — "nothing to check" and "checked and clear" must not look the
// same to a caller.
func guardCandidate(cmd *cobra.Command, flag string) (string, error) {
	// Whether the flag was GIVEN decides the channel, not whether its value is
	// non-empty: `--command ""` is an empty question, and falling through to stdin
	// there would leave the verb waiting on a terminal that is never going to
	// answer.
	if cmd.Flags().Changed("command") {
		if strings.TrimSpace(flag) == "" {
			return "", fmt.Errorf("--command is empty; pass a command line to check")
		}
		return flag, nil
	}
	// Read ONE byte past the cap so an overflow is detectable. Truncating to the
	// cap and answering on the prefix is the quietest possible way to hand out a
	// clearance nobody earned: pad a command past the limit and the tail — the
	// part that matters — is never tokenised.
	raw, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), maxGuardStdinBytes+1))
	if err != nil {
		return "", fmt.Errorf("reading the candidate command from stdin failed: %w", err)
	}
	if len(raw) > maxGuardStdinBytes {
		return "", fmt.Errorf("the candidate command is too long (over %d bytes); it was not checked", maxGuardStdinBytes)
	}
	candidate := strings.TrimRight(string(raw), "\r\n")
	if strings.TrimSpace(candidate) == "" {
		return "", fmt.Errorf("no command to check: pass --command \"<command line>\" or pipe one on stdin")
	}
	return candidate, nil
}

// loadGuardRegistry resolves the repo root the same way the modular-rules loader
// does — the nearest .abcd directory inside the git working tree, never one
// planted above it — so `.abcd/guard.json` is honoured from any nested working
// directory, kill switch included, and only the repo's own file can throw it.
func loadGuardRegistry(w io.Writer) (guard.Loaded, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return guard.Loaded{}, err
	}
	return loadRepoGuard(rulesRoot(cwd, w)), nil
}

// loadRepoGuard is guard.LoadRepo for the repository at root, judging the
// merge commands by its facilitator.mode (guard.WithMergeMode,
// spc-2610161609350616 step 5), read as the merge gate reads it (the default
// branch's committed .abcd/config.json and the machine layer) but at origin's
// default branch as just fetched (landing.ReadFetchedFacilitator), never at
// refs this checkout holds, which an agent can move. A mode that cannot be
// read, origin unreachable included, counts as human, and the refusal says
// why, its text masked as every other facilitator.mode refusal is.
func loadRepoGuard(root string) guard.Loaded {
	return loadRepoGuardAs(root, guardMergeMode(root))
}

// loadRepoGuardAs is loadRepoGuard with the merge commands judged by mode.
func loadRepoGuardAs(root string, mode guard.MergeMode) guard.Loaded {
	var ld guard.Loaded
	if base := os.Getenv(runner.StageBaseEnv); base != "" {
		ld = guard.LoadRepoAt(root, base)
	} else {
		ld = guard.LoadRepo(root)
	}
	ld.Registry = ld.Registry.WithMergeMode(mode)
	return ld
}

// guardMergeMode reads the mode for the repository at root.
func guardMergeMode(root string) guard.MergeMode {
	return func() (bool, string) {
		f, err := landing.ReadFetchedFacilitator(root)
		if err != nil {
			return true, "facilitator.mode cannot be read (" + termsafe.Sanitize(scrubPaths(err)) + "), so it counts as human"
		}
		return f.Mode != landing.ModeAuto, termsafe.Sanitize(fmt.Sprintf("facilitator.mode is %s (%s layer, %s)", f.Mode, f.Layer, f.Origin))
	}
}

// guardDropNotice is the loud line the hook prints when a repo layer was
// dropped. which names the layer ("the repo", "the working directory's"). A
// refused uncommitted edit leaves the committed registry in force, a broken
// file leaves the bundled one, and the notice says which.
func guardDropNotice(which string, err error) string {
	if errors.Is(err, guard.ErrUncommittedOverride) {
		return fmt.Sprintf("abcd guard: %s %s edit is REFUSED (%s); the committed hazards remain armed.",
			which, guard.RepoRelPath, scrubPaths(err))
	}
	return fmt.Sprintf("abcd guard: %s %s did not load (%s); its overrides are DROPPED, but the bundled hazards remain armed.",
		which, guard.RepoRelPath, scrubPaths(err))
}

// guardHealthLine renders ahoy's one-line guard-health verdict. A guard that
// cannot check anything fails OPEN inside the session, which is invisible there
// by design — so this line is the place a broken guard becomes visible, and it
// says which of the three parts is missing rather than a bare "unhealthy".
func guardHealthLine(h ahoy.GuardHealth) string {
	if h.Healthy() {
		state := fmt.Sprintf("armed (%d hazards)", h.Entries)
		if h.RepoOverridesDropped {
			// The fail-safe load: the repo's .abcd/guard.json does not load, so
			// its overrides are dropped while the bundled hazards stay armed.
			// Commands are still checked — but the line must not read as a clean
			// bill of health while a committed file is broken.
			state = fmt.Sprintf("armed (%d bundled hazards) — %s does not load, repo overrides dropped", h.Entries, guard.RepoRelPath)
		}
		if h.Disabled {
			// Loadable and wired, but switched off in .abcd/guard.json by a
			// committed edit (an uncommitted one is refused, iss-147). Not a
			// fault, and not something to report as protection either.
			state = "OFF — disabled in " + guard.RepoRelPath
		}
		return state
	}
	// Without a plugin root the manifest was never opened and the binary was never
	// looked for. Saying "hook not installed" here would accuse an install that
	// may be perfectly armed, so the line reports what is unknown instead.
	if !h.PluginRootResolved {
		return "UNKNOWN — " + h.Detail
	}
	var missing []string
	if !h.HookInstalled {
		missing = append(missing, "hook not installed")
	}
	if !h.BinaryReachable {
		missing = append(missing, "binary unreachable")
	}
	if !h.RegistryLoadable {
		// Not the repo file — the fail-safe load keeps bundled hazards armed past
		// that (reported above as dropped overrides). This is no registry at all.
		missing = append(missing, "no hazard registry loaded")
	}
	return "NOT ARMED — " + strings.Join(missing, ", ") + " (shell commands run unchecked)"
}

// writeGuardDecision renders one decision as the human report. Entry text is
// registry-supplied (a per-repo file can add entries), so it is sanitised before
// it reaches a terminal.
func writeGuardDecision(w io.Writer, dec guard.Decision) {
	fmt.Fprintf(w, "abcd guard — %s\n", dec.Verdict)
	for _, n := range dec.Diagnostics {
		fmt.Fprintf(w, "  note:        %s\n", termsafe.Sanitize(n))
	}
	if dec.Verdict == guard.VerdictAllow {
		return
	}
	fmt.Fprintf(w, "  entry:       %s (%s)\n", termsafe.Sanitize(dec.EntryID), termsafe.Sanitize(dec.Tier))
	fmt.Fprintf(w, "  why:         %s\n", termsafe.Sanitize(dec.Why))
	fmt.Fprintf(w, "  run instead: %s\n", termsafe.Sanitize(dec.Successor))
	// Matches is ordered blockers, warns, synthetics — NOT winner-first: a
	// synthetic block over registry warns appends the winner last, so the
	// non-winners are selected by id rather than by position (iss-346).
	var also []string
	for _, id := range dec.Matches {
		if id != dec.EntryID {
			also = append(also, id)
		}
	}
	if len(also) > 0 {
		fmt.Fprintf(w, "  also matched: %s\n", termsafe.Sanitize(strings.Join(also, ", ")))
	}
}

// mergeDiagnostics is a and then each of b not already in a.
func mergeDiagnostics(a, b []string) []string {
	out := append([]string(nil), a...)
	for _, n := range b {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

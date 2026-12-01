package cli

// The PermissionRequest hook (iss-2610171110154902): the host is about to show
// the person an approval prompt for a shell command. While abcd's build or
// drain runs for the session's checkout, or the person is away
// (iss-2611290852012305), nobody is at the terminal to answer it, and the run would wait until someone came back; so abcd refuses the
// prompt and tells the agent how to rewrite the command. It never grants one:
// an approval granted to whatever the agent retries would let any command past
// every check by being sent twice. In every other session it says nothing and
// the host's prompt shows as it always has.
//
// Whatever it decides, every prompt for a shell command it sees is appended,
// redacted and cut, to the record in the checkout's local tier
// (autonomy.PermissionPromptsRelPath, iss-2612010917136757), so the shapes that
// still reach a person can be counted and the guard taught to refuse them
// first. The record is written after the decision and never changes it.
//
// Fail-open like every hook verb: an unreadable payload, a tool that is not
// the shell, a checkout that cannot be read and an error of any kind print
// nothing on stdout and exit 0, which is the host's "no decision", and its
// prompt shows. The one exception is a run state that cannot be read while the
// person is away: the away mode still refuses the prompt.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// unattendedRefusalNotice is the one line build and drain print as they
// start: the person is told once that the prompts are refused while it runs.
const unattendedRefusalNotice = "While this runs, the host's approval prompts for shell commands in this checkout and the lanes it runs " +
	"are refused, and the agent is told to rewrite the command into plain steps abcd can check."

// noticeUnattended tells the person, once, as a build or drain starts, that
// the host's approval prompts are refused while it runs. It goes to stderr
// whatever the output mode, as the drain's loosened-floor warning does, so a
// reader of --json sees it and the JSON on stdout stays whole.
func noticeUnattended(cmd *cobra.Command, prefix string) {
	fmt.Fprintln(cmd.ErrOrStderr(), prefix+": "+unattendedRefusalNotice)
}

// permissionRequestOutput is the host's PermissionRequest hook output. The
// decision carries no interrupt, so the agent carries on with the message.
type permissionRequestOutput struct {
	HookSpecificOutput permissionRequestDecision `json:"hookSpecificOutput"`
}

type permissionRequestDecision struct {
	HookEventName string                  `json:"hookEventName"`
	Decision      permissionRequestBehave `json:"decision"`
}

type permissionRequestBehave struct {
	Behavior string `json:"behavior"`
	Message  string `json:"message"`
}

// writePermissionDeny writes the host's refusal of an approval prompt to w:
// one JSON object on one line, the message sanitised as a guard deny's reason
// is. There is no allow writer: abcd never grants a prompt.
func writePermissionDeny(w io.Writer, message string) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(permissionRequestOutput{HookSpecificOutput: permissionRequestDecision{
		HookEventName: "PermissionRequest",
		Decision:      permissionRequestBehave{Behavior: "deny", Message: hookText(message)},
	}})
}

// unattendedRefusal is the message the agent is told when its prompt is
// refused for u.
func unattendedRefusal(u loop.Unattended) string {
	what := "a drain"
	switch {
	case u.Kind == loop.UnattendedBuild && u.Key != "":
		what = fmt.Sprintf("a build of %s (run %s)", u.Key, u.RunID)
	case u.Kind == loop.UnattendedBuild:
		// The core passes on only a key that is a record id.
		what = fmt.Sprintf("a build (run %s)", u.RunID)
	}
	return "abcd refused this approval prompt: " + what + " is running in this checkout, with nobody at the terminal to approve it. " +
		"Rewrite the command so it needs no approval: run each step as its own plain command, and put a script's steps on the " +
		"command line rather than in a file, a heredoc or a `bash -c` string. If the step cannot be done that way, skip it and " +
		"say why in your report. The same command sent again is refused again. If the person is at the terminal and no run is " +
		"going any more, tell them: the refusal ends two hours after the run last wrote its state."
}

// awayPromptRefusal is the message the agent is told when its prompt is refused
// because the person is away: nobody is at the terminal to answer it, and the
// person's word for an autonomous run is that it asks the facilitator nothing.
const awayPromptRefusal = "abcd refused this approval prompt: the person is away (abcd mode autonomous), with nobody at the terminal to approve it. " +
	"Rewrite the command so it needs no approval: run each step as its own plain command, and put a script's steps on the " +
	"command line rather than in a file, a heredoc or a `bash -c` string. If the step cannot be done that way, skip it and " +
	"say why in your report, or queue it for the person with `abcd mode queue`. The same command sent again is refused again."

// awayForPrompt reports whether the person is away for the repository holding
// cwd, so an approval prompt there has nobody to answer it. A session the
// person is talking to counts as away too: the away mode is their word that the
// run asks nothing, and a refusal grants nothing. It fails open: outside a
// checkout, or with a store that cannot be read, nobody is away, and a record
// or lock the store refuses is named in one line on stderr, opening with
// prefix.
func awayForPrompt(cwd, prefix string, stderr io.Writer) bool {
	root, err := mode.Root(cwd)
	if err != nil {
		return false
	}
	_, holds, err := autonomy.AwayAt(root, autonomy.Options{})
	if err != nil {
		if errors.Is(err, autonomy.ErrUnsafe) {
			fmt.Fprintf(stderr, "%s: the away mode could not be read (%s); read as not away\n", prefix, termsafe.Sanitize(err.Error()))
		}
		return false
	}
	return holds
}

// recordPrompt appends p to the list of prompts that met nobody at the
// terminal, in the away store of cwd's repository. It fails open: a checkout
// it cannot key, or a store or lock it cannot use, records nothing and is
// named in one line on stderr, opening with prefix.
func recordPrompt(cwd, prefix string, p autonomy.Prompt, stderr io.Writer) {
	root, st, err := autonomy.Resolve(cwd, autonomy.Options{})
	if err == nil {
		err = st.RecordPrompt(root, p, time.Now())
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: the prompt was not recorded (%s)\n", prefix, termsafe.Sanitize(scrubPaths(err)))
	}
}

// permissionRecordBudget bounds the redaction of a shell prompt's command, so
// the person's approval prompt never waits on it. The append and the cut run
// after it, outside it: one write, and a cut bounded by the bytes it reads
// and rewrites (autonomy.RecordPermissionPrompt). A variable so a test can
// shorten it.
var permissionRecordBudget = 2 * time.Second

// recordShellPrompt appends the shell prompt in, with the decision the hook
// gave it, to the record of every shell prompt in the checkout at root
// (autonomy.RecordPermissionPrompt), within permissionRecordBudget. It is
// called once the decision is written, and fails open: a checkout with no
// local tier records nothing and says nothing, a redactor that does not
// finish in time leaves the command recorded by its length and one line on
// stderr saying so, and any other failure is named in one line on stderr and
// changes nothing the hook answered.
func recordShellPrompt(root string, in hookInput, decision, reason string, stderr io.Writer) {
	ctx, cancel := context.WithTimeout(context.Background(), permissionRecordBudget)
	defer cancel()
	err := autonomy.RecordPermissionPrompt(ctx, root, autonomy.PermissionPrompt{
		Session: in.SessionID, AgentType: in.AgentType, Decision: decision, Reason: reason,
		Command: commandOf(in.ToolInput),
	}, time.Now())
	rel := autonomy.PermissionPromptsRelPath
	switch {
	case err == nil, errors.Is(err, autonomy.ErrNoLocalTier):
	case errors.Is(err, autonomy.ErrRedactionBudget):
		fmt.Fprintf(stderr, "abcd permission: the redactor did not finish within %s, so the command was recorded in %s by its length alone\n",
			permissionRecordBudget, rel)
	case errors.Is(err, autonomy.ErrPromptsNotCut):
		fmt.Fprintf(stderr, "abcd permission: the prompt was recorded in %s, but the record was not cut back to its newest lines (%s)\n",
			rel, termsafe.Sanitize(scrubPaths(err)))
	default:
		fmt.Fprintf(stderr, "abcd permission: the prompt was not recorded in %s (%s)\n", rel, termsafe.Sanitize(scrubPaths(err)))
	}
}

// commandOf is the shell command in a PermissionRequest's tool input, "" when
// it carries none.
func commandOf(toolInput json.RawMessage) string {
	var in struct {
		Command string `json:"command"`
	}
	if len(toolInput) == 0 || json.Unmarshal(toolInput, &in) != nil {
		return ""
	}
	return in.Command
}

func newPermissionRequestCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "permission-request",
		Short: "PermissionRequest on the shell tool: refuse the approval prompt while a build or drain runs or the person is away",
		Long: `Reads the host's PermissionRequest payload on stdin. While abcd's build or
drain is running for the session's checkout, or the session is one of a
running build's lanes, stdout is the host's refusal of the prompt, one line:

  {"hookSpecificOutput": {"hookEventName": "PermissionRequest",
   "decision": {"behavior": "deny", "message": ...}}}

and the message tells the agent to rewrite the command into plain steps
abcd can check, or skip the step and say why. A build counts while its run
is unfinished, no lane of it is handed back or held (the person's by then),
and its state was written within the reservation lease (two hours); a drain while it has not stopped and was written within the same
window. While the person is away (abcd mode autonomous), the prompt is
refused the same way whatever runs, and the message says so. The prompt is
refused every time it comes back, and abcd never grants one.

In any other session, for a tool that is not the shell, and on an
unreadable payload or any error, stdout is empty and the host's prompt
shows as usual, except that a run state that cannot be read does not lift
the away mode's refusal. Every outcome exits 0.

Whatever it decides, each prompt for a shell command is appended as one
JSON line to .abcd/.work.local/permission-prompts.jsonl in the checkout:
the time in UTC, the session id, the agent type when the host names one,
the decision (deny, or none when the host's prompt shows) with the reason
for a refusal, and the command, redacted and cut to 2,000 characters. The
file is created 0600, only in a local tier that is already there; a record
that cannot be written is named on stderr and changes no decision.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			in, err := readHookInput(cmd)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd permission: unreadable hook payload (%s); the host's prompt shows\n", termsafe.Sanitize(err.Error()))
				return nil
			}
			if !strings.EqualFold(in.ToolName, "Bash") {
				return nil
			}
			cwd := in.Cwd
			if cwd == "" {
				if wd, err := os.Getwd(); err == nil {
					cwd = wd
				}
			}
			root := rulesRoot(cwd, cmd.ErrOrStderr())
			u, on, err := loop.RunningUnattended(root, time.Now())
			away := !on && awayForPrompt(cwd, "abcd permission", cmd.ErrOrStderr())
			if err != nil {
				// An unread run state hides no away mode: the prompt is
				// refused all the same while the person is away.
				shows := "the host's prompt shows"
				if away {
					shows = "the person is away, so the prompt is refused"
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd permission: the run state could not be read (%s); %s\n", termsafe.Sanitize(err.Error()), shows)
			}
			message, reason := "", ""
			switch {
			case on:
				message, reason = unattendedRefusal(u), autonomy.PromptReasonUnattended
			case away:
				message, reason = awayPromptRefusal, autonomy.PromptReasonAway
			default:
				recordShellPrompt(root, in, autonomy.PermissionDecisionNone, "", cmd.ErrOrStderr())
				return nil
			}
			if err := writePermissionDeny(cmd.OutOrStdout(), message); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd permission: the refusal could not be written (%s)\n", termsafe.Sanitize(err.Error()))
				recordShellPrompt(root, in, autonomy.PermissionDecisionNone, "", cmd.ErrOrStderr())
				return nil
			}
			// The refusal is written first: a record that cannot be kept
			// never holds it back.
			recordPrompt(cwd, "abcd permission", autonomy.Prompt{
				Session: in.SessionID, Tool: in.ToolName, Summary: commandOf(in.ToolInput),
				Reason: reason, Outcome: autonomy.PromptRefused,
			}, cmd.ErrOrStderr())
			recordShellPrompt(root, in, autonomy.PermissionDecisionDeny, reason, cmd.ErrOrStderr())
			return nil
		},
	}
}

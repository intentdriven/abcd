package cli

// The Notification hook on the host's permission_prompt (iss-2611290852012305):
// the host is showing an approval prompt and waiting for the person. While the
// person is away (abcd mode autonomous) or a build or drain runs for the
// session's checkout, nobody is at the terminal to answer it, so abcd records
// it where bare `abcd mode` lists it: the session, the notification's message,
// and when. It answers nothing: the host's notification hooks cannot block or
// change a notification, and the prompt waits as before.
//
// Fail-open like every hook verb: every outcome prints nothing on stdout and
// exits 0; an unreadable payload, a store that cannot be used and an error of
// any kind are named in one line on stderr.

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// permissionPromptNotification is the host's notification_type for an
// approval prompt waiting for the person.
const permissionPromptNotification = "permission_prompt"

// notificationInput is the subset of the host's Notification payload the hook
// reads.
type notificationInput struct {
	SessionID        string `json:"session_id"`
	Cwd              string `json:"cwd"`
	Message          string `json:"message"`
	NotificationType string `json:"notification_type"`
}

func newNotificationCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "notification",
		Short: "Notification on permission_prompt: record an approval prompt waiting while the person is away or a build or drain runs",
		Long: `Reads the host's Notification payload on stdin. For a permission_prompt
notification while the person is away (abcd mode autonomous), or while
abcd's build or drain runs for the session's checkout, it records the
prompt as still waiting: when, the session, and the notification's message
when it has the host's known shape ("<name> needs your permission to use
<tool>", the tool one plain word, which is recorded as the tool). A message
of any other shape is recorded with an empty summary. Bare ` + "`abcd mode`" + `
lists it. Any
other notification, or a prompt with someone there to answer it, records
nothing.

It answers nothing: stdout is always empty, every outcome exits 0, and the
prompt waits as before. An unreadable payload or a store that cannot be
used is named in one line on stderr.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd notification"
			stderr := cmd.ErrOrStderr()
			raw, err := readCappedStdin(cmd, maxHookStdinBytes)
			var in notificationInput
			if err == nil {
				err = json.Unmarshal(raw, &in)
			}
			if err != nil {
				fmt.Fprintf(stderr, "%s: unreadable hook payload (%s); nothing recorded\n", prefix, termsafe.Sanitize(err.Error()))
				return nil
			}
			if in.NotificationType != permissionPromptNotification {
				return nil
			}
			cwd := in.Cwd
			if cwd == "" {
				if wd, err := os.Getwd(); err == nil {
					cwd = wd
				}
			}
			_, on, err := loop.RunningUnattended(rulesRoot(cwd, stderr), time.Now())
			if err != nil {
				fmt.Fprintf(stderr, "%s: the run state could not be read (%s)\n", prefix, termsafe.Sanitize(err.Error()))
			}
			reason := ""
			switch {
			case on:
				reason = autonomy.PromptReasonUnattended
			case awayForPrompt(cwd, prefix, stderr):
				reason = autonomy.PromptReasonAway
			default:
				return nil
			}
			recordPrompt(cwd, prefix, autonomy.Prompt{
				Session: in.SessionID, Summary: in.Message, Reason: reason, Outcome: autonomy.PromptWaiting,
			}, stderr)
			return nil
		},
	}
}

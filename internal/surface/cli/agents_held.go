package cli

// agents_held.go is `abcd agents held`, the detection half of
// iss-2612011407194598 (dcn-2612141233545122): it names each sub-agent shell
// call a host session's transcripts show waiting on a person, and with --watch
// it waits for the first one, so an orchestrating session running it in the
// background is woken when a sub-agent stalls. It reads only.

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/heldcall"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// heldClock is the clock a scan reads ages against; tests fix it.
var heldClock = time.Now

// heldSleep is the wait between two polls of --watch; tests replace it so
// nothing sleeps.
var heldSleep = func(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

const (
	// heldDefaultPoll is --watch's wait between two reads.
	heldDefaultPoll = 2 * time.Minute
	// heldMinPoll is the shortest --poll taken.
	heldMinPoll = time.Second
)

// heldOutput is the verb's --json: the session read, the threshold, and the
// scan's report, every command made terminal-safe.
type heldOutput struct {
	SessionDir   string `json:"session_dir"`
	AfterSeconds int64  `json:"after_seconds"`
	Watch        bool   `json:"watch,omitempty"`
	Polls        int    `json:"polls,omitempty"`
	heldcall.Report
}

func newAgentsHeldCommand(asJSON *bool) *cobra.Command {
	var sessionDir string
	var after, poll time.Duration
	var watch bool
	cmd := &cobra.Command{
		Use: "held",
		Long: "Name each sub-agent shell call that is waiting on a person. The host runs a foreground\n" +
			"shell call for at most " + heldDuration(heldcall.HostForegroundLimit) + " and then writes its result, so a call with no result\n" +
			"for longer than that never started: the host is holding it for a confirmation, and in a\n" +
			"session nobody is watching, the sub-agent stands still until someone answers.\n\n" +
			"It reads the transcripts in --session-dir's subagents folder, the host session's\n" +
			"transcript path without its .jsonl, and reports each foreground shell call with no result\n" +
			"for --after (default " + heldDuration(heldcall.DefaultAfter) + ", at least " + heldDuration(heldcall.Floor) + "): the agent's transcript, how long it has\n" +
			"waited, when it started and the command. A call run in the background is never held. A\n" +
			"transcript untouched for a day is skipped, each is read from its last 64 MiB, and no link\n" +
			"is followed. With --watch it reads again every --poll (default " + heldDuration(heldDefaultPoll) + ") and exits on the\n" +
			"first hold, so a session running it in the background is woken. It signals no agent:\n" +
			"stopping or answering the held one stays with the session that started it.\n\n" +
			"It reads only. Exit 0 when nothing is held, 1 when a call is held, 2 on a refusal:\n" +
			"no --session-dir, since abcd cannot know a session's transcripts from inside it, a\n" +
			"folder it cannot read, or an --after under " + heldDuration(heldcall.Floor) + ", a minute past the host's own limit.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd agents held: "
			if sessionDir == "" {
				return &exitError{Code: 2, Msg: prefix + "abcd cannot tell which host session this is from inside it, so it reads none rather than guess; " +
					"pass --session-dir <dir>, the session's transcript path without its .jsonl (the folder holding subagents/)"}
			}
			if err := heldcall.CheckAfter(after); err != nil {
				return &exitError{Code: 2, Msg: prefix + "--after " + heldDuration(after) + " is under " + heldDuration(heldcall.Floor) +
					": the host runs a foreground call for up to " + heldDuration(heldcall.HostForegroundLimit) +
					", so a shorter threshold could report a call that is still running"}
			}
			if watch && poll < heldMinPoll {
				return &exitError{Code: 2, Msg: prefix + "--poll " + heldDuration(poll) + " is under " + heldDuration(heldMinPoll) + "; name a longer wait"}
			}
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			shown := termsafe.Sanitize(fsutil.RedactHome(sessionDir))
			if watch {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd agents held: watching %s every %s for a call held past %s\n", shown, heldDuration(poll), heldDuration(after))
			}
			polls := 0
			for {
				rep, err := heldcall.Scan(heldcall.Options{SessionDir: sessionDir, Now: heldClock(), After: after})
				if err != nil {
					return &exitError{Code: 2, Msg: prefix + termsafe.Sanitize(fsutil.RedactHome(err.Error()))}
				}
				if len(rep.Holds) > 0 || !watch {
					out := heldOutput{SessionDir: shown, AfterSeconds: int64(after / time.Second), Watch: watch, Polls: polls, Report: rep}
					for i := range out.Holds {
						out.Holds[i].Command = termsafe.SanitizeLine(out.Holds[i].Command)
						out.Holds[i].Agent = termsafe.SanitizeLine(out.Holds[i].Agent)
					}
					if err := render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
						writeSummary(w, heldSummary(out, after), false)
					}); err != nil {
						return err
					}
					if len(rep.Holds) > 0 {
						return &exitError{Code: 1}
					}
					return nil
				}
				if err := heldSleep(ctx, poll); err != nil {
					return &exitError{Code: 2, Msg: prefix + "the watch stopped before any call was held: " + termsafe.Sanitize(err.Error())}
				}
				polls++
			}
		},
	}
	cmd.Flags().StringVar(&sessionDir, "session-dir", "", "the host session's transcript folder, holding subagents/")
	cmd.Flags().DurationVar(&after, "after", heldcall.DefaultAfter, "how long a call goes without a result before it counts as held; at least "+heldDuration(heldcall.Floor))
	cmd.Flags().BoolVar(&watch, "watch", false, "read again every --poll and exit on the first held call")
	cmd.Flags().DurationVar(&poll, "poll", heldDefaultPoll, "with --watch, the wait between two reads")
	return cmd
}

// heldSummary is the plain report: the held calls, each its age, agent, start
// and command, or the line that none is held; and a warning for what the read
// passed over.
func heldSummary(o heldOutput, after time.Duration) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd agents held", Mode: o.SessionDir}}
	if o.NoSubagents {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "No sub-agent has written a transcript yet"})
	}
	if n := len(o.Capped); n > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: countOf(n, "transcript") + " read from the last 64 MiB only",
			Notes: termsafe.SanitizeAll(o.Capped)})
	}
	for _, s := range o.Skipped {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Not read: " + termsafe.SanitizeLine(s.File), Notes: []string{termsafe.SanitizeLine(s.Why)}})
	}
	if o.MalformedLines > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: countOf(o.MalformedLines, "line") + " passed over as unreadable"})
	}
	if len(o.Holds) == 0 {
		m.Facts = []summary.Fact{{Count: o.Read, Noun: nounFor(o.Read, "transcript read", "transcripts read"), Sub: heldStale(o.Stale)}}
		m.Body = []summary.Line{{Text: "No call held past " + heldDuration(after)}}
		return m
	}
	m.Facts = []summary.Fact{{Mark: summary.MarkDanger, Count: len(o.Holds),
		Noun: nounFor(len(o.Holds), "call", "calls") + " held past " + heldDuration(after), Sub: "each waits on a person to confirm it"}}
	var body []summary.Line
	for _, h := range o.Holds {
		if len(body) > 0 {
			body = append(body, summary.Line{})
		}
		cmdText := h.Command
		if h.CommandClipped {
			cmdText += " …"
		}
		body = append(body,
			summary.Line{Lead: heldDuration(h.Age.Round(time.Minute)), Text: h.Agent, Sub: "since " + h.Started.UTC().Format("2006-01-02 15:04 UTC")},
			summary.Line{Text: cmdText, Whole: true, Indent: 2})
	}
	m.Body = body
	return m
}

// heldStale is the sub-line naming transcripts skipped as a day old.
func heldStale(n int) string {
	if n == 0 {
		return ""
	}
	return countOf(n, "transcript") + " older than a day skipped"
}

// heldDuration is d as a person writes it: 12m, 3h29m, 30s.
func heldDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}

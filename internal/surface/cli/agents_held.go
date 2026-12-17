package cli

// agents_held.go is `abcd agents held`, the detection half of
// iss-2612011407194598 (dcn-2612141233545122): it names each sub-agent tool
// call a host session's transcripts show waiting on a person, and with --watch
// it waits for the first one not skipped, so an orchestrating session running
// it in the background is woken when a sub-agent stalls. It reads only.

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/heldcall"
	"github.com/intentdriven/abcd/internal/core/refusal"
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
	// heldMinPoll is the shortest --poll taken: a hold is a call waiting past
	// eleven minutes, so a shorter wait finds it no sooner.
	heldMinPoll = 30 * time.Second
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
	var skip []string
	cmd := &cobra.Command{
		Use: "held",
		Long: "Name each sub-agent tool call that is waiting on a person. The host runs a foreground\n" +
			"shell call for at most " + heldDuration(heldcall.HostForegroundLimit) + " by default and then writes its result, and a file\n" +
			"edit takes seconds, so a call with no result for longer than that never started: the\n" +
			"host is holding it for a confirmation, and in a session nobody is watching, the\n" +
			"sub-agent stands still until someone answers.\n\n" +
			"It reads the transcripts in --session-dir's subagents folder, the host session's\n" +
			"transcript path without its .jsonl, and reports each foreground shell call, edit, write\n" +
			"or notebook edit with no result for --after (default " + heldDuration(heldcall.DefaultAfter) + ", at least " + heldDuration(heldcall.Floor) + "): the\n" +
			"agent's transcript, the call's id, how long it has waited, when it started and the\n" +
			"command or file; the id keeps letters, digits and _ . : - and shows every other\n" +
			"character as _. A call queued behind another of the same turn, of any tool, starts\n" +
			"when that one ends. A call run in the background, the agent tool and a server's tools\n" +
			"can run long and are never held, so a stall behind one of them is silent. The floor\n" +
			"follows the host's default shell limit: on a machine that raises that limit, raise\n" +
			"--after to match. Each transcript is read from its last 64 MiB; one untouched for a\n" +
			"day from its last 64 KiB, read further back until it holds the start of the turn of\n" +
			"its first unanswered call; at most " + fmt.Sprint(heldcall.MaxHolds) + " holds are listed, and no link is followed.\n" +
			"With --watch it reads again every --poll (default " + heldDuration(heldDefaultPoll) + ", at least " + heldDuration(heldMinPoll) + ") and\n" +
			"exits on the first hold not skipped, so a session running it in the background is\n" +
			"woken; --skip <id>, repeated, leaves out calls already reported, by the id as\n" +
			"printed, so a watch re-armed after one does not fire again on it. It signals no\n" +
			"agent: stopping or answering the held one stays with the session that started it.\n\n" +
			"It reads only. Exit 0 when nothing is held, 1 when a call is held, 2 on a refusal:\n" +
			"no --session-dir, since abcd cannot know a session's transcripts from inside it, a\n" +
			"folder it cannot read, an --after under " + heldDuration(heldcall.Floor) + ", a minute past the host's own limit,\n" +
			"a --poll under " + heldDuration(heldMinPoll) + " with --watch, or a watch stopped before any call was held.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd agents held: "
			if sessionDir == "" {
				return refused(2, refusal.AgentsHeldNoSession, prefix+"abcd cannot tell which host session this is from inside it, so it reads none rather than guess; "+
					"pass --session-dir <dir>, the session's transcript path without its .jsonl (the folder holding subagents/)")
			}
			if err := heldcall.CheckAfter(after); err != nil {
				return refused(2, refusal.AgentsHeldBelowFloor, prefix+"--after "+heldDuration(after)+" is under "+heldDuration(heldcall.Floor)+
					": the host runs a foreground call for up to "+heldDuration(heldcall.HostForegroundLimit)+
					" by default, so a shorter threshold could report a call that is still running")
			}
			if watch && poll < heldMinPoll {
				return refused(2, refusal.AgentsHeldPollTooShort, prefix+"--poll "+heldDuration(poll)+" is under "+heldDuration(heldMinPoll)+"; name a longer wait")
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
				rep, err := heldcall.Scan(heldcall.Options{SessionDir: sessionDir, Now: heldClock(), After: after, Skip: skip})
				if err != nil {
					return refused(2, refusal.AgentsHeldUnreadable, prefix+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
				}
				if len(rep.Holds) > 0 || !watch {
					out := heldOutput{SessionDir: shown, AfterSeconds: int64(after / time.Second), Watch: watch, Polls: polls, Report: heldSafe(rep)}
					if err := render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
						writeSummary(w, heldSummary(out, after), false)
					}); err != nil {
						return err
					}
					if len(rep.Holds) > 0 {
						return exitWith(1, refusal.None, "")
					}
					return nil
				}
				if err := heldSleep(ctx, poll); err != nil {
					return refused(2, refusal.AgentsHeldWatchStopped, prefix+"the watch stopped before any call was held: "+termsafe.Sanitize(err.Error()))
				}
				polls++
			}
		},
	}
	cmd.Flags().StringVar(&sessionDir, "session-dir", "", "the host session's transcript folder, holding subagents/")
	cmd.Flags().DurationVar(&after, "after", heldcall.DefaultAfter, "how long a call goes without a result before it counts as held; at least "+heldDuration(heldcall.Floor))
	cmd.Flags().BoolVar(&watch, "watch", false, "read again every --poll and exit on the first held call not skipped")
	cmd.Flags().DurationVar(&poll, "poll", heldDefaultPoll, "with --watch, the wait between two reads; at least "+heldDuration(heldMinPoll))
	cmd.Flags().StringArrayVar(&skip, "skip", nil, "leave out the call with this tool_use id as printed, one already reported; repeat for more")
	return cmd
}

// heldSafe is the report with every name and reason it took from the
// transcripts and their folder made terminal-safe, for the plain report and
// --json alike. Each id already comes in its printed form
// (clipped to heldcall.IDMax, every byte but letters, digits and _ . : -
// shown as an underscore), the form --skip matches, and is left as it is.
func heldSafe(r heldcall.Report) heldcall.Report {
	line := termsafe.SanitizeLine
	for i := range r.Holds {
		h := &r.Holds[i]
		h.Command, h.Agent, h.Tool = line(h.Command), line(h.Agent), line(h.Tool)
	}
	r.Capped = slices.Clone(r.Capped)
	for i := range r.Capped {
		r.Capped[i] = line(r.Capped[i])
	}
	r.Skipped = slices.Clone(r.Skipped)
	for i := range r.Skipped {
		r.Skipped[i].File, r.Skipped[i].Why = line(r.Skipped[i].File), line(fsutil.RedactHome(r.Skipped[i].Why))
	}
	return r
}

// heldSummary is the plain report: the held calls, each its age, agent, start
// and command, or the line that none is held; and a warning for what the read
// passed over.
func heldSummary(o heldOutput, after time.Duration) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd agents held", Mode: o.SessionDir}}
	if o.NoSubagents {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "No sub-agent has written a transcript yet"})
	}
	// o's names and reasons were made terminal-safe by heldSafe.
	if n := len(o.Capped); n > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: countOf(n, "transcript") + " read from the last 64 MiB only", Notes: o.Capped})
	}
	for _, s := range o.Skipped {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Not read: " + s.File, Notes: []string{s.Why}})
	}
	if o.MalformedLines > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: countOf(o.MalformedLines, "line") + " passed over as unreadable"})
	}
	if o.HoldsOmitted > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: fmt.Sprintf("%d more held calls not listed", o.HoldsOmitted),
			Notes: []string{fmt.Sprintf("at most %d are listed", heldcall.MaxHolds)}})
	}
	if len(o.Holds) == 0 {
		m.Facts = []summary.Fact{{Count: o.Read + o.Stale, Noun: nounFor(o.Read+o.Stale, "transcript read", "transcripts read"), Sub: heldStale(o.Stale, o.HoldsSkipped)}}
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
		if h.Tool != "Bash" {
			cmdText = h.Tool + " " + cmdText
		}
		if h.CommandClipped {
			cmdText += " …"
		}
		body = append(body,
			summary.Line{Lead: heldDuration(h.Age.Round(time.Minute)), Text: h.Agent, Sub: "since " + h.Started.UTC().Format("2006-01-02 15:04 UTC")},
			summary.Line{Text: "id " + h.ToolUseID, Whole: true, Indent: 2},
			summary.Line{Text: cmdText, Whole: true, Indent: 2})
	}
	m.Body = append(body, summary.Line{}, summary.Line{Text: "To watch past these, pass each id to --skip"})
	return m
}

// heldStale is the sub-line naming the calls skipped, first since a watch
// re-armed past them reads it, and the transcripts a day old, read from their
// tail. It stays short enough that the summary never cuts it.
func heldStale(stale, skipped int) string {
	var parts []string
	if skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d %s skipped", skipped, nounFor(skipped, "held call", "held calls")))
	}
	if stale > 0 {
		parts = append(parts, fmt.Sprintf("%d day-old %s", stale, nounFor(stale, "transcript", "transcripts")))
	}
	return strings.Join(parts, " · ")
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

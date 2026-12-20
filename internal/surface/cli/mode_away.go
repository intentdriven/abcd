package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// awayOutput is the --json envelope of `abcd mode autonomous`.
type awayOutput struct {
	Away       bool      `json:"away"`
	SetBy      string    `json:"set_by"`
	SetFrom    string    `json:"set_from"`
	Start      time.Time `json:"start"`
	Until      time.Time `json:"until"`
	OpenEnded  bool      `json:"open_ended"`
	HoldPushes bool      `json:"hold_pushes"`
	Queued     int       `json:"queued"`
	HandedBack int       `json:"handed_back"`
	Stops      int       `json:"stops"`
	Terms      []string  `json:"terms"`
}

// backOutput is the --json envelope of `abcd mode back`.
type backOutput struct {
	State     string   `json:"state"`
	Lines     []string `json:"lines"`
	EndedBy   string   `json:"ended_by,omitempty"`
	EndedFrom string   `json:"ended_from,omitempty"`
	// Notes say what could not be read or done as usual on the way to
	// ending the mode.
	Notes []string `json:"notes,omitempty"`
}

// queueOutput is the --json envelope of `abcd mode queue "<step>"`.
type queueOutput struct {
	Queued int `json:"queued"`
	// Handle and Settled name the step a --settle settled: its handle and
	// words.
	Handle  string `json:"handle,omitempty"`
	Settled string `json:"settled,omitempty"`
}

// queueListOutput is the --json envelope of bare `abcd mode queue`, which
// lists the queue and writes nothing.
type queueListOutput struct {
	Queued int      `json:"queued"`
	Steps  []string `json:"steps"`
	// Acts is the class of act each step was queued under, "" for none,
	// one per step.
	Acts []string `json:"acts"`
	// Handles is the handle each step is settled by, one per step.
	Handles []string `json:"handles"`
}

// queueSettledOutput is the --json envelope of `abcd mode queue --settled`.
type queueSettledOutput struct {
	Count   int                `json:"count"`
	Settled []queueSettledStep `json:"settled"`
	// ShedSettled counts settled steps let go to keep the queue within its
	// bound.
	ShedSettled int `json:"shed_settled,omitempty"`
}

// queueSettledStep is one settled step, with its settler and when.
type queueSettledStep struct {
	Handle string    `json:"handle"`
	Step   string    `json:"step"`
	Act    string    `json:"act,omitempty"`
	By     string    `json:"by"`
	From   string    `json:"from"`
	At     time.Time `json:"at"`
	// Session is the host's session id the settle ran under, where the
	// environment set one; Agent says an agent's marker was set.
	Session string `json:"session,omitempty"`
	Agent   bool   `json:"agent"`
}

// queueFacilitatorAuto reports whether facilitator.mode resolves to auto for
// the checkout holding cwd, as the prompt hooks and `abcd decide` read it
// (landing.AutoForSessions); a reading that fails is human, as every other
// reader takes it. A variable so a test can stand in for the default branch.
var queueFacilitatorAuto = func(cwd string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), decideReadTimeout)
	defer cancel()
	root, err := gitutil.ToplevelContext(ctx, cwd)
	if err != nil {
		return false
	}
	f, err := landing.AutoForSessions(ctx, root)
	return err == nil && f.Mode == landing.ModeAuto
}

// newModeAutonomousCommand builds `abcd mode autonomous`, the front door onto
// autonomy.SetAway (itd-2610180912189125, step 1).
func newModeAutonomousCommand(asJSON *bool) *cobra.Command {
	var until string
	var holdPushes bool
	cmd := &cobra.Command{
		Use: "autonomous",
		Long: "Record that the person is away, for every working copy of this repository on\n" +
			"this machine: who set it (the holder name reservations resolve without a\n" +
			"network read, else git's user.name), from which working copy, and when it ends.\n\n" +
			"--until takes a clock time (its next occurrence, local time, as 09:00) or a\n" +
			"timestamp (2026-10-19T09:00, or RFC 3339). Without it the mode is open-ended,\n" +
			"and every record ends seven days after it was set at most: an --until past that,\n" +
			"or one already past, is refused. --hold-pushes records the person's word that\n" +
			"pushes wait for their return; it narrows what sessions do and grants nothing.\n\n" +
			"The away mode grants no rights: the person's own standing instruction decides\n" +
			"what is committed, pushed, and opened or merged as a pull request. It ends at its\n" +
			"time or with `abcd mode back`; a prompt never ends it. Setting it again keeps\n" +
			"whatever is queued or recorded and not yet read.\n\n" +
			"Setting it from a session whose setting reads as off a profile prints one line on stderr opening\n" +
			"WARNING:, after the set, naming what abcd cannot check and addressed to the person. The mode is set and\n" +
			"the exit code is the same either way: it warns and never refuses. " + offProfileHelp + "\n\n" +
			"The record lives in " + abcdhome.Display(autonomy.StoreDir, "<root-sha>", autonomy.RecordFile) + ", keyed on the repository's\n" +
			"root commit, and is changed under its lock, which only `abcd mode back` goes\n" +
			"around. A record merely past its 64 KiB is carried, its oldest lines let go.\n" +
			"Exit 2 on a refusal (an unreadable or past --until, one past seven days, no local\n" +
			"tier, no checkout, or a record or lock that is not safely this account's) with\n" +
			"nothing written. No network request.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			rec, err := autonomy.SetAway(cwd, until, holdPushes, autonomy.Options{SentinelErr: func(err error) {
				diagnosticLine(cmd.ErrOrStderr(), "abcd mode autonomous: the away sentinel could not be laid (%s), so the stop check will not watch for a delete in the home folder while this mode holds",
					fsutil.RedactHome(err.Error()))
			}})
			if err != nil {
				return awayRefusal("autonomous", err)
			}
			warnOffProfile(cmd, "abcd mode autonomous")
			out := awayOutput{
				Away: true, SetBy: rec.SetBy, SetFrom: fsutil.DisplayPath(rec.SetFrom),
				Start: rec.Start, Until: rec.Ends(), OpenEnded: rec.OpenEnded, HoldPushes: rec.HoldPushes,
				Queued: rec.OpenCount(), HandedBack: len(rec.HandedBack), Stops: len(rec.Stops), Terms: rec.Terms(),
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				for _, l := range out.Terms {
					fmt.Fprintln(w, l)
				}
				if n := out.Queued + out.HandedBack + out.Stops; n > 0 {
					fmt.Fprintf(w, "Kept from before, not yet read: %d queued, %d handed back, %d stops recorded.\n",
						out.Queued, out.HandedBack, out.Stops)
				}
			})
		},
	}
	cmd.Flags().StringVar(&until, "until", "", "when the mode ends: a clock time (09:00) or a timestamp; open-ended (seven days at most) when omitted")
	cmd.Flags().BoolVar(&holdPushes, "hold-pushes", false, "the person's word that pushes wait for their return (grants nothing)")
	return cmd
}

// newModeBackCommand builds `abcd mode back`, the front door onto
// autonomy.Back.
func newModeBackCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "back",
		Long: "End the away mode: print one plain line per queued step, per item handed back\n" +
			"and per recorded stop (a stop at the host's cap is labelled \"possibly forced by\n" +
			"the cap\"), record who ended it and from which working copy, and close the record.\n" +
			"On a record whose time has already passed it prints the same and closes it. With\n" +
			"no record, or one already closed, it says there is nothing to end.\n\n" +
			"A session runs it only on the person's word in that session. It ends the mode\n" +
			"whatever state the record is in: one past its 64 KiB is printed whole and kept\n" +
			"with its oldest lines let go and counted; one that does not parse, or is not\n" +
			"safely this account's, is replaced by a closed record, printing nothing from\n" +
			"it; and a lock not had in time is gone around. Each is named on its own line.\n" +
			"Each queued step it hands back is one line of the answers log\n" +
			"(.abcd/.work.local/answers.jsonl in the main checkout), named by a key made from\n" +
			"the step's time and words, never by its words.\n" +
			"No network request.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			res, err := autonomy.Back(cwd, autonomy.Options{})
			if err != nil {
				return awayRefusal("back", err)
			}
			out := backOutput{State: res.State, Lines: res.Lines, Notes: res.Notes}
			if note := modeBackAnswersNote(cwd, res); note != "" {
				out.Notes = append(out.Notes, note)
			}
			if out.Lines == nil {
				out.Lines = []string{}
			}
			if res.State != "none" && res.Record != nil && res.Record.Closed != nil {
				out.EndedBy = res.Record.Closed.By
				out.EndedFrom = fsutil.DisplayPath(res.Record.Closed.From)
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				for _, l := range out.Lines {
					fmt.Fprintln(w, l)
				}
				for _, n := range out.Notes {
					fmt.Fprintln(w, "abcd: "+termsafe.CleanProseLine(n, 512))
				}
				switch res.State {
				case "none":
					fmt.Fprintln(w, "abcd: not in the away mode; nothing to end")
				case "lapsed":
					fmt.Fprintf(w, "abcd: the away window ended at %s; closed by %s from %s\n",
						res.Record.Ends().Local().Format("2006-01-02 15:04 MST"), whoWords(out.EndedBy), out.EndedFrom)
				default:
					fmt.Fprintf(w, "abcd: the away mode is over, ended by %s from %s\n", whoWords(out.EndedBy), out.EndedFrom)
				}
			})
		},
	}
}

// newModeQueueCommand builds `abcd mode queue "<step>"`, the front door onto
// autonomy.QueueStepAct, and bare `abcd mode queue`, which lists the queue.
func newModeQueueCommand(asJSON *bool) *cobra.Command {
	var (
		act, by     string
		settle      string
		listSettled bool
	)
	cmd := &cobra.Command{
		Use: "queue [<step>]",
		Long: "Queue one step for the person's return, while the away mode holds: an act only\n" +
			"the person may approve, which a session queues instead of asking, then carries on\n" +
			"with other work. `abcd mode back` prints each queued step on one line.\n\n" +
			"Bare `abcd mode queue` counts the steps queued in a record not yet ended and lists\n" +
			"them, one per line, oldest first, and writes nothing: the away mode holds as\n" +
			"before. With no record, or one already ended, it counts none. With --json it\n" +
			"carries the count and the steps.\n\n" +
			"Queuing a step exits 2 when no away record holds (ask the person instead), on an\n" +
			"empty step or one over 500 characters, and when the queue is full (no open or\n" +
			"classed step is ever cut); either form exits 2 when the record or its lock is not safely this account's.\n" +
			"While facilitator.mode is auto (as the default branch holds it), a step needs\n" +
			"--act <class>, one class of act reserved to the person: " + strings.Join(autonomy.Acts, ", ") + ".\n" +
			"Without one it exits 2: a technical or product question is settled with\n" +
			"`abcd decide`, not queued. An unknown class exits 2 in any mode; outside auto\n" +
			"--act is optional. The class is kept with the step and shown in the listing.\n" +
			"Nothing is written on any refusal. No network request beyond the mode's read.\n\n" +
			"An open step is never deleted, but one the session or the person has since settled stops\n" +
			"being owed: `abcd mode queue --settle <handle> --by <dcn-id|iss-id|short reason>`\n" +
			"marks the open step with that handle (the listing shows each step's handle,\n" +
			"which stays the same) settled, keeping what settled it, the session's working copy\n" +
			"and when. The listing, --json, the away line and the stop check count open steps\n" +
			"only; `--settled` lists the settled ones, and bare `abcd mode` and `abcd mode\n" +
			"back` list them under a heading of their own, with the session id where the\n" +
			"environment set one and whether an agent marker was set. A settled step under a\n" +
			"class is never let go; one with none may be, oldest first, only when the queue\n" +
			"reaches its budget, and every one is counted in a line those listings print. A new\n" +
			"step that would need more room is refused, naming the budget.\n" +
			"A step queued under an --act class is the person's to settle: from an agent's\n" +
			"session (a host's session marker or a run stage's variable set) --settle on it\n" +
			"exits 3, naming the act, and writes nothing; a process with no marker looks like a\n" +
			"person's terminal and passes, a known limit. --settle exits 2, writing nothing,\n" +
			"on a handle naming no open step (a settled step is not open, so it is refused\n" +
			"too) and on a blank --by.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			settling := cmd.Flags().Changed("settle")
			switch {
			case settling && (len(args) > 0 || listSettled || act != ""):
				return &exitError{Code: 2, Msg: "abcd mode queue: --settle takes no step, --act or --settled (nothing written)"}
			case !settling && by != "":
				return &exitError{Code: 2, Msg: "abcd mode queue: --by goes with --settle (nothing written)"}
			case listSettled && (len(args) > 0 || act != ""):
				return &exitError{Code: 2, Msg: "abcd mode queue: --settled lists the settled steps and takes no step or --act (nothing written)"}
			case settling:
				agent, _ := agentOrStageMarker()
				caller := autonomy.Caller{Agent: agent}
				if id := os.Getenv(runner.HostSessionEnv); autonomy.ValidSessionID(id) {
					caller.Session = id
				}
				rec, step, err := autonomy.SettleStep(cwd, settle, by, caller, autonomy.Options{})
				if errors.Is(err, autonomy.ErrSettleReserved) {
					return &exitError{Code: 3, Msg: "abcd mode queue: " + err.Error() + " (nothing written)"}
				}
				if err != nil {
					return awayRefusal("queue", err)
				}
				out := queueOutput{Queued: rec.OpenCount(), Handle: step.ID(), Settled: termsafe.CleanProseLine(step.Step, autonomy.MaxStepLen*4)}
				return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
					writeSummary(w, modeQueuedSummary(out), false)
				})
			case len(args) == 0:
				return listQueue(cmd.OutOrStdout(), *asJSON, cwd, listSettled)
			}
			act = strings.TrimSpace(act)
			// The mode is read only for a step with no class: an unknown
			// class is refused whatever the mode.
			required := act == "" && queueFacilitatorAuto(cwd)
			rec, err := autonomy.QueueStepAct(cwd, args[0], act, required, autonomy.Options{})
			if err != nil {
				return awayRefusal("queue", err)
			}
			out := queueOutput{Queued: rec.OpenCount()}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				writeSummary(w, modeQueuedSummary(out), false)
			})
		},
	}
	cmd.Flags().StringVar(&settle, "settle", "", "mark the open step with this handle (the listing shows each) settled, keeping it; needs --by")
	cmd.Flags().StringVar(&by, "by", "", "what settled the step: a decision or issue id, or a short reason")
	cmd.Flags().BoolVar(&listSettled, "settled", false, "list the settled steps with their settler instead of the open ones")
	cmd.Flags().StringVar(&act, "act", "", "the class of act reserved to the person this step is ("+strings.Join(autonomy.Acts, ", ")+"); required while facilitator.mode is auto")
	return cmd
}

// listQueue is bare `abcd mode queue`: the steps queued in a record not yet
// ended (one that holds, or one whose time passed before `abcd mode back`
// read it), one per line, with nothing written and no lock taken.
func listQueue(w io.Writer, asJSON bool, cwd string, settled bool) error {
	_, st, err := autonomy.Resolve(cwd, autonomy.Options{})
	if err != nil {
		return awayRefusal("queue", err)
	}
	rec, err := st.Read()
	if err != nil {
		return awayRefusal("queue", err)
	}
	if settled {
		out := queueSettledOutput{Settled: []queueSettledStep{}}
		if rec != nil && rec.Closed == nil {
			for _, q := range rec.Queue {
				if q.Open() {
					continue
				}
				out.Settled = append(out.Settled, queueSettledStep{
					Handle: q.ID(), Step: termsafe.CleanProseLine(q.Step, autonomy.MaxStepLen*4), Act: q.Act,
					By:   termsafe.CleanProseLine(q.Settled.By, autonomy.MaxSettledByLen*4),
					From: termsafe.CleanProseLine(fsutil.DisplayPath(q.Settled.From), 512), At: q.Settled.At,
					Session: termsafe.CleanProseLine(q.Settled.Session, 160), Agent: q.Settled.Agent,
				})
			}
		}
		out.Count = len(out.Settled)
		if rec != nil && rec.Closed == nil {
			out.ShedSettled = rec.ShedSettled
		}
		return render(w, asJSON, out, func(w io.Writer) {
			writeSummary(w, modeQueueSettledSummary(out), false)
		})
	}
	out := queueListOutput{Steps: []string{}, Acts: []string{}, Handles: []string{}}
	if rec != nil && rec.Closed == nil {
		for _, q := range rec.OpenSteps() {
			out.Steps = append(out.Steps, termsafe.CleanProseLine(q.Step, autonomy.MaxStepLen*4))
			out.Acts = append(out.Acts, q.Act)
			out.Handles = append(out.Handles, q.ID())
		}
	}
	out.Queued = len(out.Steps)
	return render(w, asJSON, out, func(w io.Writer) {
		writeSummary(w, modeQueueSummary(out), false)
	})
}

func whoWords(name string) string {
	if name == "" {
		return "someone git does not name"
	}
	return name
}

// awayRefusal maps the away verbs' refusals to exit 2 with nothing written:
// each is "this invocation cannot be honoured". Anything else is an I/O
// failure at the default exit 1.
func awayRefusal(verb string, err error) error {
	for _, sentinel := range []error{
		autonomy.ErrUntilUnreadable, autonomy.ErrUntilPast, autonomy.ErrUntilBeyondCap,
		autonomy.ErrActRequired, autonomy.ErrActUnknown, autonomy.ErrActOtherUnnamed, autonomy.ErrSettleNoStep, autonomy.ErrSettleBlank, autonomy.ErrSettleLong, autonomy.ErrStepEmpty, autonomy.ErrStepTooLong, autonomy.ErrQueueFull, autonomy.ErrNotAway,
		autonomy.ErrNoLocalTier, autonomy.ErrUnsafe, autonomy.ErrLockBusy, autonomy.ErrRecordFull,
		autonomy.ErrNoRootCommit, autonomy.ErrNoHome, gitutil.ErrNoCheckoutRoot,
	} {
		if errors.Is(err, sentinel) {
			return &exitError{Code: 2, Msg: "abcd mode " + verb + ": " + err.Error() + " (nothing written)"}
		}
	}
	return fmt.Errorf("abcd mode %s: %w", verb, err)
}

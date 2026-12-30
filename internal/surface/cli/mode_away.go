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
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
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
	// EndedByAgent says an agent's session ended the mode, and EndedSession
	// is the host's session id where the environment set one: the record
	// then waits for the person's `abcd mode back --ack`.
	EndedByAgent bool   `json:"ended_by_agent,omitempty"`
	EndedSession string `json:"ended_session,omitempty"`
	// Unacknowledged says a record an agent's session closed still waits
	// for the person's acknowledgement.
	Unacknowledged bool `json:"unacknowledged,omitempty"`
	// Notes say what could not be read or done as usual on the way to
	// ending the mode.
	Notes []string `json:"notes,omitempty"`
	// HomeDirsAlarm names the watched home-folder directories missing when
	// the mode ended, or, with nothing to end, those a close by an agent's
	// session not yet acknowledged found and those missing now
	// (iss-2612201912320408).
	HomeDirsAlarm string `json:"home_dirs_alarm,omitempty"`
}

// ackOutput is the --json envelope of `abcd mode back --ack`.
type ackOutput struct {
	// Acknowledged says this call acknowledged a record an agent's session
	// closed; false when there was none to acknowledge.
	Acknowledged bool      `json:"acknowledged"`
	ClosedBy     string    `json:"closed_by,omitempty"`
	ClosedFrom   string    `json:"closed_from,omitempty"`
	ClosedAt     time.Time `json:"closed_at,omitzero"`
	Session      string    `json:"session,omitempty"`
	// Lines are the record's lines, as `abcd mode back` printed them.
	Lines []string `json:"lines"`
	// HomeDirsAlarm names the watched home-folder directories missing at
	// the agent's close and now (iss-2612201912320408).
	HomeDirsAlarm string `json:"home_dirs_alarm,omitempty"`
	// CarriedHolds says nothing was acknowledged because the away mode
	// holds a record carried from an agent's close, which the person's own
	// `abcd mode back` ends.
	CarriedHolds bool `json:"carried_holds,omitempty"`
}

// modeAckNote is what a record an agent's session closed waits for, in the
// words every place that shows it uses.
const modeAckNote = "until the person runs `abcd mode back --ack` at their own terminal, bare `abcd mode` and `abcd mode queue` show what it held, the stop check goes on watching the home folder, and setting the mode again carries it; once the mode is set again, what empties a carried queue is the person's own `abcd mode back`, or their --ack once that mode no longer holds"

// modeCaller is who runs a mode verb: the variable that says an agent's
// session or a run's stage runs it ("" for a person's own terminal), and the
// host's session id where the environment sets a valid one.
func modeCaller() autonomy.Caller {
	agent, _ := agentOrStageMarker()
	c := autonomy.Caller{Agent: agent}
	if id := os.Getenv(runner.HostSessionEnv); autonomy.ValidSessionID(id) {
		c.Session = id
	}
	return c
}

// modeNoTerminal is the Caller.Agent of a mode verb run with no marker set
// but with standard input and standard output not both a terminal
// (modeCloser).
const modeNoTerminal = "no terminal"

// modeCloser is who runs `abcd mode back`: modeCaller, and, with no marker
// set, a process whose standard input and standard output are not both a
// terminal counts as an agent's session too (modeNoTerminal), as `abcd
// decide --reviewed` judges its caller: its close stays in front of the
// person, and its --ack is refused.
func modeCloser(cmd *cobra.Command) autonomy.Caller {
	c := modeCaller()
	if c.Agent == "" && (!connectIsTerminal(cmd.InOrStdin()) || !connectIsTerminal(cmd.OutOrStdout())) {
		c.Agent = modeNoTerminal
	}
	return c
}

// callerWhy says why c counts as an agent's session, in the words a line
// naming it uses.
func callerWhy(c autonomy.Caller) string {
	if c.Agent == modeNoTerminal {
		return "standard input and standard output are not both a terminal"
	}
	return c.Agent + " is set"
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
	// ClosedByAgent is present when the steps are a record's an agent's
	// session closed and the person has not acknowledged.
	ClosedByAgent *closedByAgent `json:"closed_by_agent,omitempty"`
	// HomeDirsAlarm and Notes are as in modeOutput.
	HomeDirsAlarm string   `json:"home_dirs_alarm,omitempty"`
	Notes         []string `json:"notes,omitempty"`
}

// closedByAgent is what bare `abcd mode` and `abcd mode queue` carry of a
// record an agent's session closed and the person has not yet acknowledged
// (iss-2612222328489228): who closed it, from which copy and when, the
// host's session id where there was one, and every line `abcd mode back`
// printed of it (steps, items handed back, stops, what was let go).
type closedByAgent struct {
	ClosedBy   string    `json:"closed_by"`
	ClosedFrom string    `json:"closed_from"`
	ClosedAt   time.Time `json:"closed_at"`
	Session    string    `json:"session,omitempty"`
	Lines      []string  `json:"lines"`
	// recorded are the lines past the steps (Record.RecordedLines), for a
	// plain listing that shows the steps its own way.
	recorded []string
	// provenance is the closing's provenance in plain words, and markLost
	// says who closed the record is not known (autonomy.Closing.MarkLost).
	provenance string
	markLost   bool
	// HomeDirsAlarm names the watched home-folder directories missing at
	// the agent's close and now (Store.ShownHomeDirsAlarm,
	// iss-2612201912320408).
	HomeDirsAlarm string `json:"home_dirs_alarm,omitempty"`
}

// closedByAgentOf is rec's closedByAgent at now, nil unless rec shows the
// person an agent's closing (Record.AgentClosing): a record an agent's
// session closed and the person has not acknowledged, or one carried from
// such a record that has lapsed unclosed.
func closedByAgentOf(rec *autonomy.Record, now time.Time) *closedByAgent {
	c := rec.AgentClosing(now)
	if c == nil {
		return nil
	}
	return &closedByAgent{
		ClosedBy: termsafe.CleanProseLine(c.By, 128), ClosedFrom: termsafe.CleanProseLine(fsutil.DisplayPath(c.From), 512), ClosedAt: c.At,
		Session: termsafe.CleanProseLine(c.Session, 160), Lines: append([]string{}, rec.Lines()...),
		recorded: rec.RecordedLines(), provenance: c.Provenance(), markLost: c.MarkLost,
	}
}

// closedByAgentIn is closedByAgentOf for rec, read from st, with what its
// close and a fresh read name of the watched home-folder directories.
func closedByAgentIn(st autonomy.Store, rec *autonomy.Record, now time.Time) *closedByAgent {
	c := closedByAgentOf(rec, now)
	if c != nil {
		c.HomeDirsAlarm = st.ShownHomeDirsAlarm(rec, now)
	}
	return c
}

// homeDirsWarnings is the alarm as a summary draws it: a warning, drawn
// whole after the title, ahead of everything a view lists; none for "".
func homeDirsWarnings(alarm string) []summary.Warning {
	if alarm == "" {
		return nil
	}
	return []summary.Warning{{Text: termsafe.SanitizeLine(alarm)}}
}

// lapsedHomeDirs is the watched directories' alarm a listing carries for rec
// where it has ended by its time unclosed and shows no agent's closing, which
// would carry it (closedByAgentIn); "" otherwise.
func lapsedHomeDirs(st autonomy.Store, rec *autonomy.Record, now time.Time) string {
	if !rec.Lapsed(now) || rec.AgentClosing(now) != nil {
		return ""
	}
	return st.ShownHomeDirsAlarm(rec, now)
}

// shownRecord reports whether a listing shows rec's steps: a record not yet
// ended, or one an agent's session closed that the person has not
// acknowledged.
func shownRecord(rec *autonomy.Record) bool {
	return rec != nil && (rec.Closed == nil || rec.Unacknowledged())
}

// summaryLines are a record an agent's session closed, as a plain summary
// draws it: a heading, who closed it and with which marker, the steps when
// the summary has not drawn them already, the lines past the steps, and what
// it waits for.
func (c *closedByAgent) summaryLines(steps ...summary.Line) []summary.Line {
	lead := "Closed by an agent, not acknowledged"
	if c.markLost {
		lead = "Closed, not acknowledged"
	}
	lines := []summary.Line{{Lead: lead},
		{Text: "closed by " + whoWords(c.ClosedBy) + " from " + c.ClosedFrom + " · " + modeWhen(c.ClosedAt), Sub: c.provenance, Whole: true}}
	lines = append(lines, steps...)
	for _, l := range c.recorded {
		lines = append(lines, summary.Line{Text: l, Whole: true})
	}
	return append(lines, summary.Line{Text: "Shown here, and carried by setting the mode again, until the person runs `abcd mode back --ack` (or, once the mode is set again, their own `abcd mode back`) at their own terminal.", Whole: true})
}

// queueSettledOutput is the --json envelope of `abcd mode queue --settled`.
type queueSettledOutput struct {
	Count   int                `json:"count"`
	Settled []queueSettledStep `json:"settled"`
	// ShedSettled counts settled steps let go to keep the queue within its
	// bound.
	ShedSettled int `json:"shed_settled,omitempty"`
	// ClosedByAgent, HomeDirsAlarm and Notes are as in queueListOutput.
	ClosedByAgent *closedByAgent `json:"closed_by_agent,omitempty"`
	HomeDirsAlarm string         `json:"home_dirs_alarm,omitempty"`
	Notes         []string       `json:"notes,omitempty"`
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
			"whatever is queued or recorded and not yet read, a record an agent's session\n" +
			"closed included until the person acknowledges it (`abcd mode back --ack`).\n\n" +
			"Setting it from a session whose setting reads as off a profile prints one line on stderr opening\n" +
			"WARNING:, after the set, naming what abcd cannot check and addressed to the person. The mode is set and\n" +
			"the exit code is the same either way: it warns and never refuses. " + offProfileHelp + "\n\n" +
			"The record lives in " + abcdhome.Display(autonomy.StoreDir, "<root-sha>", autonomy.RecordFile) + ", keyed on the repository's\n" +
			"root commit, and is changed under its lock, which only `abcd mode back` goes\n" +
			"around. A record merely past its 64 KiB is carried, its oldest lines let go.\n" +
			"Settled steps are kept beside it in settled.json, and the fields added since\n" +
			"v0.19.1 in extras.json, so an older build's write of the record erases neither.\n" +
			"A side file or record.json that is gone, or an agent's close an older build set\n" +
			"over, is named in a note that bare `abcd mode` shows. So is the away sentinel\n" +
			"of a record not yet ended or read that had gone when the mode is set again,\n" +
			"which is also said on stderr.\n" +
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
			}, HomeDirsErr: func(err error) {
				diagnosticLine(cmd.ErrOrStderr(), "abcd mode autonomous: the home folder's top-level directories could not be listed (%s), so the stop check will not watch them while this mode holds, beyond any a record already set found missing",
					fsutil.RedactHome(err.Error()))
			}, SentinelGone: func(line string) {
				diagnosticLine(cmd.ErrOrStderr(), "abcd mode autonomous: %s. The sentinel is laid anew, and the record keeps this for you.", line)
			}, HomeDirsMissing: func(alarm string) {
				diagnosticLine(cmd.ErrOrStderr(), "abcd mode autonomous: %s The record set before was not yet ended or read by the person, and the new record keeps watching them. To start the watch afresh, as after a change the person made themselves, takes the person's own `abcd mode back`, then setting the mode again.", alarm)
			}})
			if err != nil {
				return awayRefusal("autonomous", err)
			}
			if n := rec.HomeDirsUnwatched; n > 0 {
				diagnosticLine(cmd.ErrOrStderr(), "abcd mode autonomous: the stop check watches %d of the home folder's top-level directories; the other %d are not watched",
					len(rec.HomeDirs), n)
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
	var ack bool
	cmd := &cobra.Command{
		Use: "back",
		Long: "End the away mode: print one plain line per queued step, per item handed back\n" +
			"and per recorded stop (a stop at the host's cap is labelled \"possibly forced by\n" +
			"the cap\"), record who ended it and from which working copy, and close the record.\n" +
			"On a record whose time has already passed it prints the same and closes it. With\n" +
			"no record, or one already closed, it says there is nothing to end.\n\n" +
			"A session runs it only on the person's word in that session. It ends the mode\n" +
			"whatever state the record is in: one past its 64 KiB is printed whole and kept\n" +
			"with its oldest lines let go and counted; one that does not parse, or is not\n" +
			"safely this account's, is kept as record.json.unreadable-<UTC time>, extras.json\n" +
			"with it, and replaced by a closed record, printing nothing from it; and a lock\n" +
			"not had in time is gone around. Each is named on its own line. With nothing left\n" +
			"to end, your own back still prints the settled steps no back printed.\n" +
			"Each queued step it shows the person for the first time is one line of the\n" +
			"answers log (.abcd/.work.local/answers.jsonl in the main checkout), named by a\n" +
			"key made from the step's time and words, never by its words; a close from an\n" +
			"agent's session shows the person nothing, so it logs nothing.\n\n" +
			"From an agent's session it is not refused, and the closing records the session\n" +
			"id and that it was an agent's. A process is an agent's session when a host's\n" +
			"session marker or a run stage's variable is set, or when its standard input\n" +
			"and standard output are not both a terminal, as `abcd decide --reviewed`\n" +
			"judges its caller. Where that mark, or a copy of a file it would replace, cannot\n" +
			"be kept, or the closing cannot be read back, an agent's close is refused (exit 2)\n" +
			"and the mode is not ended. An unreadable extras.json is kept aside before the\n" +
			"record is closed, a later back that finds no record it can read names the\n" +
			"copies kept before. A record with steps still open that an older build closed,\n" +
			"where this build had written an away record before, waits for --ack, its\n" +
			"closer not known.\n" +
			"A record an agent's session closed stays in front of the person: bare `abcd\n" +
			"mode` and `abcd mode queue` show what it held (its open, classed and settled\n" +
			"steps, items handed back and stops) and who closed it, its steps may still be\n" +
			"settled, and setting the mode again carries it (should that record lapse unread,\n" +
			"the same view returns), until the person runs `abcd mode back --ack` at their\n" +
			"own terminal, or, once the mode is set again, their own `abcd mode back`: that is\n" +
			"what empties a carried queue. --ack marks the agent's closing acknowledged,\n" +
			"printing the record's lines and logging each open step not yet shown, and\n" +
			"closes a carried record that lapsed unread as the person's, so nothing of it\n" +
			"is shown or carried again; it writes nothing when none waits, and while a\n" +
			"carried record holds, the person's own `abcd mode back` ends it. From an\n" +
			"agent's session --ack exits 3 and writes nothing. A known limit remains: a\n" +
			"process at a terminal with no marker set passes as the person's. A record\n" +
			"the person closed needs no acknowledgement.\n" +
			"No network request.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			caller := modeCloser(cmd)
			if ack {
				return modeBackAck(cmd, *asJSON, cwd, caller)
			}
			res, err := autonomy.Back(cwd, caller, autonomy.Options{})
			if err != nil {
				return awayRefusal("back", err)
			}
			out := backOutput{State: res.State, Lines: res.Lines, Notes: res.Notes, HomeDirsAlarm: res.HomeDirsAlarm}
			if note := answersNote(res.AnswersErr); note != "" {
				out.Notes = append(out.Notes, note)
			}
			if out.Lines == nil {
				out.Lines = []string{}
			}
			if len(res.Unreadable) > 0 {
				out.Notes = append(out.Notes, "move "+strings.Join(res.Unreadable, " and ")+" out of "+res.Dir+", then run `abcd mode back --ack` at your own terminal")
			}
			if res.State != "none" && res.Record != nil && res.Record.Closed != nil {
				out.EndedBy = res.Record.Closed.By
				out.EndedFrom = fsutil.DisplayPath(res.Record.Closed.From)
				out.EndedByAgent = res.Record.Closed.Agent
				out.EndedSession = res.Record.Closed.Session
			}
			out.Unacknowledged = res.Record.Unacknowledged()
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				// The watched directories first: a delete while away is the
				// gravest thing the person can learn at their return.
				if out.HomeDirsAlarm != "" {
					fmt.Fprintln(w, "abcd: "+wholeField(summaryFrame(w, false), out.HomeDirsAlarm))
				}
				for _, l := range out.Lines {
					fmt.Fprintln(w, l)
				}
				for _, n := range out.Notes {
					fmt.Fprintln(w, "abcd: "+termsafe.CleanProseLine(n, 512))
				}
				switch res.State {
				case "none":
					fmt.Fprintln(w, "abcd: not in the away mode; nothing to end")
					if out.Unacknowledged {
						whose := "a record an agent's session closed"
						if res.Record.Closed.MarkLost {
							whose = "a record whose closer is not known, closed"
						}
						// With a side file unreadable nothing the note
						// promises holds until it is moved out, said above.
						waits := ": " + modeAckNote
						if len(res.Unreadable) > 0 {
							waits = ""
						}
						fmt.Fprintf(w, "abcd: %s at %s is not yet acknowledged%s\n",
							whose, res.Record.Closed.At.Local().Format("2006-01-02 15:04 MST"), waits)
					}
				case "lapsed":
					fmt.Fprintf(w, "abcd: the away window ended at %s; closed by %s from %s\n",
						res.Record.Ends().Local().Format("2006-01-02 15:04 MST"), whoWords(out.EndedBy), out.EndedFrom)
				default:
					fmt.Fprintf(w, "abcd: the away mode is over, ended by %s from %s\n", whoWords(out.EndedBy), out.EndedFrom)
				}
				if out.EndedByAgent {
					fmt.Fprintf(w, "abcd: closed from an agent's session (%s): %s\n", callerWhy(caller), modeAckNote)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&ack, "ack", false, "acknowledge, at your own terminal, a record an agent's session closed, so it is no longer shown or carried")
	return cmd
}

// modeBackAck is `abcd mode back --ack`: the person's acknowledgement of a
// record an agent's session closed. From an agent's session, a process with
// no terminal included (modeCloser), it exits 3, before anything is read,
// and writes nothing.
func modeBackAck(cmd *cobra.Command, asJSON bool, cwd string, caller autonomy.Caller) error {
	if caller.Agent != "" {
		why := "an agent's session runs this (" + caller.Agent + " is set); run it yourself in your own terminal, outside any session"
		if caller.Agent == modeNoTerminal {
			why = "standard input and standard output are not both a terminal; run it yourself in your own terminal, with neither piped"
		}
		return refused(3, refusal.ModePersonOnly, "abcd mode back --ack: acknowledging a record an agent's session closed is the person's act, typed at their own terminal, and "+why+" (nothing written)")
	}
	res, err := autonomy.Acknowledge(cwd, caller, autonomy.Options{})
	if err != nil {
		return awayRefusal("back", err)
	}
	out := ackOutput{Acknowledged: res.Acked, Lines: []string{}}
	var notes []string
	if res.Acked {
		c := res.Closing
		out.ClosedBy, out.ClosedFrom, out.ClosedAt = c.By, fsutil.DisplayPath(c.From), c.At
		out.Session = termsafe.CleanProseLine(c.Session, 160)
		out.Lines = append(out.Lines, res.Lines...)
		out.HomeDirsAlarm = res.HomeDirsAlarm
		// The acknowledgement is where the person first sees these steps.
		notes = append(notes, res.Notes...)
		if note := answersNote(res.AnswersErr); note != "" {
			notes = append(notes, note)
		}
	}
	var carried *autonomy.Closing
	if rec := res.Record; !res.Acked && rec.Holds(time.Now()) && rec.CarriedFromAgent != nil && rec.CarriedFromAgent.Acknowledged == nil {
		carried, out.CarriedHolds = rec.CarriedFromAgent, true
	}
	return render(cmd.OutOrStdout(), asJSON, out, func(w io.Writer) {
		if carried != nil {
			fmt.Fprintf(w, "abcd: the away mode holds, and carries a record an agent's session closed (by %s at %s); there is nothing to acknowledge while it holds: your own `abcd mode back` ends it and prints what it carried\n",
				whoWords(termsafe.CleanProseLine(carried.By, 128)), carried.At.Local().Format("2006-01-02 15:04 MST"))
			return
		}
		if !res.Acked {
			fmt.Fprintln(w, "abcd: no record an agent's session closed waits; nothing to acknowledge")
			return
		}
		// The watched directories first, as `abcd mode back` puts them.
		f := summaryFrame(w, false)
		if out.HomeDirsAlarm != "" {
			fmt.Fprintln(w, "abcd: "+wholeField(f, out.HomeDirsAlarm))
		}
		for _, l := range out.Lines {
			fmt.Fprintln(w, l)
		}
		for _, n := range notes {
			fmt.Fprintln(w, noteLine(wholeField(f, n)))
		}
		fmt.Fprintf(w, "abcd: acknowledged the record closed by %s from %s at %s (%s)\n", whoWords(wholeField(f, out.ClosedBy)),
			wholeField(f, out.ClosedFrom), out.ClosedAt.Local().Format("2006-01-02 15:04 MST"), res.Closing.Provenance())
	})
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
			"carries the count and the steps. A record an agent's session closed with `abcd\n" +
			"mode back` is listed the same, with who closed it, its items handed back and\n" +
			"its stops (`closed_by_agent` in --json), until the person runs `abcd mode back\n" +
			"--ack` at their own terminal; so is --settled, and its steps may be settled. A\n" +
			"record carried from it by setting the mode again shows the same once it lapses.\n\n" +
			"Queuing a step exits 2 when no away record holds (ask the person instead), on an\n" +
			"empty step or one over 500 characters, and when the queue is full (no step is\n" +
			"ever cut); either form exits 2 when the record or its lock is not safely this account's.\n" +
			"While facilitator.mode is auto (as the default branch or your own config sets\n" +
			"it), a step needs --act <class>, one class of act reserved to the person: " + strings.Join(autonomy.Acts, ", ") + ".\n" +
			"Two more queue a matter, and the step gives the reason: asked-for says what\n" +
			"the person wanted to be consulted on, and critical names the harm.\n" +
			"Without one it exits 2: a technical or product question is settled with\n" +
			"`abcd decide`, not queued. An unknown class exits 2 in any mode; outside auto\n" +
			"--act is optional. An other-reserved step that names neither a command page\n" +
			"nor a brief invariant exits 2 too. The class is kept with the step and shown\n" +
			"in the listing.\n" +
			"Nothing is written on any refusal. No network request beyond the mode's read.\n\n" +
			"An open step is never deleted, but one the session or the person has since settled stops\n" +
			"being owed: `abcd mode queue --settle <handle> --by <dcn-id|iss-id|short reason>`\n" +
			"marks the open step with that handle (the listing shows each step's handle,\n" +
			"which stays the same) settled, keeping what settled it, the session's working copy\n" +
			"and when. The listing, --json, the away line and the stop check count open steps\n" +
			"only; `--settled` lists the settled ones, and `abcd mode --list` and `abcd mode\n" +
			"back` list them under a heading of their own, with the session id where the\n" +
			"environment set one and whether an agent marker was set. While a record holds,\n" +
			"the plain form of bare `abcd mode` only counts them. A settled step moves\n" +
			"whole out of the queue into settled.json beside the record, freeing its room, and\n" +
			"is never let go; a settle that would take settled.json past 63 KiB exits 2, naming\n" +
			"the file, and the step stays open. A new step the queue has no room for is\n" +
			"refused, naming the budget. Settled steps an older build let go are counted in a\n" +
			"line those listings print.\n" +
			"A step queued under an --act class is the person's to settle: from an agent's\n" +
			"session (a host's session marker or a run stage's variable set, or standard\n" +
			"input and standard output not both a terminal, as `abcd mode back` judges)\n" +
			"--settle on it exits 3, naming the act, and writes nothing; a process at a\n" +
			"terminal with no marker set passes as the person's, a known limit. A step with\n" +
			"no class may be settled by anyone; one whose class cannot be known (an older\n" +
			"build queued it, or extras.json was lost) is the person's. --settle exits 2, writing nothing,\n" +
			"on a handle naming no open step (a settled step is not open, so it is refused\n" +
			"too) and on a --by that is blank or over 200 characters.",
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
				// A classed step is the person's, judged as `mode back`
				// judges its caller (modeCloser): with no terminal it is
				// refused as to an agent's session.
				caller := modeCaller()
				caller.NoTerminal = modeCloser(cmd).Agent == modeNoTerminal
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
	cmd.Flags().StringVar(&act, "act", "", "the class of act reserved to the person this step is, or the matter ("+strings.Join(autonomy.Classes(), ", ")+"); required while facilitator.mode is auto")
	return cmd
}

// listQueue is bare `abcd mode queue`: the steps queued in a record not yet
// ended (one that holds, or one whose time passed before `abcd mode back`
// read it), or in one an agent's session closed that the person has not
// acknowledged, with who closed it and the record's other lines, one per
// line, with nothing written and no lock taken.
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
		out := queueSettledOutput{Settled: []queueSettledStep{}, ClosedByAgent: closedByAgentIn(st, rec, time.Now()),
			HomeDirsAlarm: lapsedHomeDirs(st, rec, time.Now()), Notes: st.ShownNotes(rec)}
		if out.ClosedByAgent != nil {
			// The closing's lines carry them.
			out.Notes = nil
		}
		if shownRecord(rec) || rec.UnshownSettled() > 0 {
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
		if shownRecord(rec) {
			out.ShedSettled = rec.ShedSettled
		}
		return render(w, asJSON, out, func(w io.Writer) {
			writeSummary(w, modeQueueSettledSummary(out), false)
		})
	}
	out := queueListOutput{Steps: []string{}, Acts: []string{}, Handles: []string{}, ClosedByAgent: closedByAgentIn(st, rec, time.Now()),
		HomeDirsAlarm: lapsedHomeDirs(st, rec, time.Now()), Notes: st.ShownNotes(rec)}
	if out.ClosedByAgent != nil {
		out.Notes = nil
	}
	if shownRecord(rec) {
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
		autonomy.ErrActRequired, autonomy.ErrActUnknown, autonomy.ErrActOtherUnnamed, autonomy.ErrActMatterUnsaid, autonomy.ErrSettleNoStep, autonomy.ErrSettleBlank, autonomy.ErrSettleLong, autonomy.ErrStepEmpty, autonomy.ErrStepTooLong, autonomy.ErrQueueFull, autonomy.ErrSettledFull, autonomy.ErrNotAway,
		autonomy.ErrNoLocalTier, autonomy.ErrUnsafe, autonomy.ErrLockBusy, autonomy.ErrRecordFull,
		autonomy.ErrNoRootCommit, autonomy.ErrNoHome, autonomy.ErrMarkNotKept, gitutil.ErrNoCheckoutRoot,
	} {
		if errors.Is(err, sentinel) {
			return &exitError{Code: 2, Msg: "abcd mode " + verb + ": " + err.Error() + " (nothing written)"}
		}
	}
	return fmt.Errorf("abcd mode %s: %w", verb, err)
}

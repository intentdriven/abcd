package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/statusline"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// modeOutput is the --json envelope of the mode verb. Notice is present only
// on a set that owes somebody an answer where the host has no status surface;
// the print form never carries it.
type modeOutput struct {
	State  mode.State `json:"state"`
	Notice string     `json:"notice,omitempty"`
	// Away is present on the bare print only while an away record holds.
	Away *modeAway `json:"away,omitempty"`
	// ClosedByAgent is present on the bare print only while a record an
	// agent's session closed waits for the person's acknowledgement
	// (iss-2612222328489228).
	ClosedByAgent *modeClosed `json:"closed_by_agent,omitempty"`
	// Prompts is present on the bare print only when approval prompts that
	// met nobody at the terminal were recorded in the last 24 hours, newest
	// first.
	Prompts []autonomy.Prompt `json:"prompts,omitempty"`
	// HomeDirsAlarm names the watched home-folder directories now missing
	// under a record that ended by its time unclosed, which neither view
	// above shows (iss-2612201912320408).
	HomeDirsAlarm string `json:"home_dirs_alarm,omitempty"`
	// Notes say what was lost from the away record or kept aside beside it,
	// and count the settled steps no `mode back` has printed
	// (autonomy.Store.ShownNotes), absent when there is nothing to say.
	Notes []string `json:"notes,omitempty"`
}

// modeAway is what bare `abcd mode` says of an away record that holds: when
// it ends and how many steps wait for the person's return.
type modeAway struct {
	Until     time.Time `json:"until"`
	OpenEnded bool      `json:"open_ended"`
	Queued    int       `json:"queued"`
	// Steps are the queued steps themselves, oldest first, beside the count
	// (iss-2612080930513119).
	Steps []modeQueuedStep `json:"steps"`
	// Settled are the steps settled and kept, which no longer count as
	// queued, each with who settled it, from which copy, and when, so
	// nothing settled is hidden from the person.
	Settled []modeSettledStep `json:"settled"`
	// ShedSettled counts settled steps let go to keep the queue within its
	// bound, so a settled step missing from the list is accounted for.
	ShedSettled int `json:"shed_settled,omitempty"`
	// HomeDirsAlarm names the watched home-folder directories now missing
	// (iss-2612201912320408).
	HomeDirsAlarm string `json:"home_dirs_alarm,omitempty"`
	// Block is the away block as the hooks send it, carried by --list alone:
	// the command the prompt hook's one line names (iss-2612230853209315).
	Block string `json:"block,omitempty"`
	// rec is the record the fields above were read from.
	rec *autonomy.Record
}

// modeClosed is what bare `abcd mode` says of a record an agent's session
// closed and the person has not acknowledged: who closed it, from which copy
// and when, every line `abcd mode back` printed of it, and its open and
// settled steps as the away view carries them.
type modeClosed struct {
	closedByAgent
	Queued      int               `json:"queued"`
	Steps       []modeQueuedStep  `json:"steps"`
	Settled     []modeSettledStep `json:"settled"`
	ShedSettled int               `json:"shed_settled,omitempty"`
}

// modeQueuedStep is one step queued for the person's return: when it was
// queued and what it is.
type modeQueuedStep struct {
	At     time.Time `json:"at"`
	Step   string    `json:"step"`
	Handle string    `json:"handle"`
	Act    string    `json:"act,omitempty"`
}

// modeSettledStep is one settled step, with its settler, the copy it was
// settled from, and when.
type modeSettledStep struct {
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

// newModeCommand builds the `mode` verb — the front door onto
// internal/core/mode, the waiting-on state behind the status line's badge
// (spc-70, itd-200). Bare `abcd mode` prints the stored state; `abcd mode
// <state>` sets it. Two writers share the one verb: the agent, which calls it
// when it stops for a verdict and names whom it is addressing, and the human,
// who calls it to say which hat they wear. Both read the same file, so
// neither the render nor the agent can invent an answer of its own.
func newModeCommand(asJSON *bool) *cobra.Command {
	var list bool
	cmd := &cobra.Command{
		Use: "mode [<state>]",
		Long: "Print or set the waiting-on state behind the status line's badge.\n\n" +
			"Bare `abcd mode` shows the stored state: `managed` (abcd is here and nobody\n" +
			"is waiting), `facilitator` (the loop is parked on the facilitator, the person\n" +
			"at the terminal running the agents), or `product-thinker` (the loop is parked\n" +
			"on the product thinker, who answers on a surface of their own). An absent\n" +
			"store reads as `managed`. While an away record holds, it says when the away\n" +
			"mode ends, with how many steps are queued beneath; --json carries both under\n" +
			"`away`, absent otherwise. A record an agent's session closed with `abcd mode back`\n" +
			"is shown whole (its open, classed and settled steps, items handed back, stops and\n" +
			"who closed it; `closed_by_agent` in --json) until the person runs `abcd mode back\n" +
			"--ack` at their own terminal. Below that, it counts the host's approval prompts that\n" +
			"met nobody at the terminal in the last 24 hours, by whether abcd refused them\n" +
			"and the agent went on or they waited for an answer. --list shows the queued\n" +
			"steps under a heading of their own, oldest first, each with when it was queued,\n" +
			"then the prompts one line each, newest first: whether it was refused or waited,\n" +
			"what it wanted, since when and which session. --json carries the steps under\n" +
			"`away.steps` beside the count, and the prompts under `prompts`, absent when\n" +
			"there are none. While an away record holds, --list ends with the AWAY block the\n" +
			"hooks give a session, under `away.block` in --json: the prompt hook sends it\n" +
			"once and then names this command.\n\n" +
			"`abcd mode <state>` sets it. Two writers share the verb: the agent runs it\n" +
			"when it stops for a verdict or before it asks a question, naming whom it is\n" +
			"addressing, and the human runs it by hand to say which hat they wear. The state lives per checkout at\n" +
			"`.abcd/.work.local/mode`, so only a repository abcd manages — one that has\n" +
			"the local-ephemeral tier — can hold it; elsewhere the set refuses and creates\n" +
			"nothing. The next status-line refresh and the bare `abcd` board read the\n" +
			"same file.\n\n" +
			"A question headed by its number (Q1, Q2/5) names no person, so set the state\n" +
			"to the person it is for before asking it; when abcd's question comes through\n" +
			"the host's question tool, the guard admits it under that state and marks the\n" +
			"question open. A question in the older form, a role word first (Product Q2),\n" +
			"still sets the state from its role (Product to product-thinker, Tech and\n" +
			"Setup to facilitator). The answer resets the state to `managed` and says so once on\n" +
			"stderr: the question tool's PostToolUse hook resets it when the answer comes\n" +
			"back, and the prompt hook on the next human message where the host runs no\n" +
			"PostToolUse. A state set by hand with no question open is left as it is.\n\n" +
			"Where this machine has no status surface — no `" + abcdhome.Display("statusline.json") + "`, or\n" +
			"one with `disabled` set — the set form prints one line naming whose answer\n" +
			"is owed, once, because the verb call is the stop. Setting `managed` owes\n" +
			"nobody and prints nothing; with a surface installed nothing is printed at\n" +
			"all. With --json the notice is a field. Both forms make no network request.\n\n" +
			"Exit 2 on a refusal — an unknown state, no local tier, or no checkout —\n" +
			"and nothing is written on any of them.\n\n" +
			"The away mode sits beside the badge, not as a fourth word: `abcd mode\n" +
			"autonomous [--until <time>] [--hold-pushes]` records that the person is away,\n" +
			"`abcd mode queue \"<step>\" --act <class>` keeps a step for their return, bare `abcd mode\n" +
			"queue` lists what is queued and writes nothing, and `abcd mode back` ends it\n" +
			"and prints what was queued and recorded. While it holds, setting\n" +
			"`product-thinker` or `facilitator` is refused (exit 2), naming `abcd decide`:\n" +
			"a stop parked on a person who is away is a question nobody answers. The away\n" +
			"mode grants no rights; the person's standing instruction decides what is pushed.",
		Args:      cobra.MaximumNArgs(1),
		ValidArgs: stateWords(),
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			if len(args) == 0 {
				st, err := mode.Read(cwd)
				if err != nil {
					return modeRefusal(err)
				}
				away, closed, lapsed, notes := awayHeld(cmd.ErrOrStderr(), cwd)
				out := modeOutput{State: st, Away: away, ClosedByAgent: closed, HomeDirsAlarm: lapsed, Notes: notes,
					Prompts: recentPrompts(cmd.ErrOrStderr(), cwd, time.Now())}
				if list && out.Away != nil {
					out.Away.Block = listedAwayBlock(cmd.ErrOrStderr(), cwd, out.Away.rec)
				}
				return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
					if list {
						writeSummary(w, modePromptsSummary(out), false)
						if out.Away != nil && out.Away.Block != "" {
							fmt.Fprintf(w, "\n%s", wholeLines(summaryFrame(w, false), out.Away.Block))
						}
						return
					}
					writeSummary(w, modeSummary(out), false)
				})
			}
			if list {
				return refused(2, refusal.UsageFlagConflict, "abcd mode: --list lists the recorded prompts and a state sets the mode; give one of them (nothing written)")
			}
			st, err := mode.ParseState(args[0])
			if err != nil {
				return modeRefusal(err)
			}
			if err := refuseParkWhileAway(cmd.ErrOrStderr(), cwd, st); err != nil {
				return modeRefusal(err)
			}
			if err := mode.Set(cwd, st); err != nil {
				return modeRefusal(err)
			}
			// An explicit set supersedes a question still marked open under
			// another state, so the next message's reset never undoes it; a
			// marker naming the state just set is kept, so a retry that sets
			// the mode again beside the question still resets on the answer.
			// The state is already set; a marker that cannot be cleared is
			// said, never a refusal.
			if root, err := mode.Root(cwd); err == nil {
				if err := mode.ClearQuestionOpenOtherThan(root, st); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "abcd mode: the state is set, but %s\n", termsafe.Sanitize(scrubPaths(err)))
				}
			}
			out := modeOutput{State: st}
			if !statusSurfaceInstalled() {
				out.Notice = answerOwedNotice(st)
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				if out.Notice != "" {
					fmt.Fprintln(w, out.Notice)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&list, "list", false, "list the steps queued for the person's return, oldest first, and the approval prompts that met nobody in the last 24 hours, one each, newest first; --json carries both either way. While the away mode holds, it ends with the AWAY block the hooks send")
	cmd.AddCommand(newModeAutonomousCommand(asJSON), newModeBackCommand(asJSON), newModeQueueCommand(asJSON))
	return cmd
}

// refuseParkWhileAway refuses parking the badge on a person while the away
// mode holds for this checkout's repository. Reading the away record fails
// open: one that cannot be read safely reads as not away, and says so in one
// line on errw; a repository with no root commit has no away record at all.
func refuseParkWhileAway(errw io.Writer, cwd string, st mode.State) error {
	if st == mode.Managed {
		return nil
	}
	root, err := mode.Root(cwd)
	if err != nil {
		return nil // mode.Set reports the root refusal itself.
	}
	_, away, err := autonomy.AwayAt(root, autonomy.Options{})
	if err != nil && errors.Is(err, autonomy.ErrUnsafe) {
		fmt.Fprintf(errw, "abcd mode: %v; read as not away\n", err)
	}
	return mode.RefuseParkWhileAway(st, away)
}

// awayHeld reads the away record for cwd's repository for the bare print:
// the away view while one holds, and the closed view while a record an
// agent's session closed waits for the person's acknowledgement, each nil
// otherwise; and, for a record that ended by its time unclosed, the watched
// directories' alarm, "" when none is missing. Like refuseParkWhileAway it fails open, saying in one line on
// errw when the record is not safely this account's; a directory outside a
// checkout, or a repository with no root commit, has no record. The notes
// are what the views above do not carry (autonomy.ShownNotesAt).
func awayHeld(errw io.Writer, cwd string) (*modeAway, *modeClosed, string, []string) {
	root, err := mode.Root(cwd)
	if err != nil {
		return nil, nil, "", nil
	}
	rec, away, err := autonomy.AwayAt(root, autonomy.Options{})
	if err != nil {
		if errors.Is(err, autonomy.ErrUnsafe) {
			fmt.Fprintf(errw, "abcd mode: %v; read as not away\n", err)
		}
		return nil, nil, "", nil
	}
	notes := autonomy.ShownNotesAt(root, rec, autonomy.Options{})
	if c := closedByAgentOf(rec, time.Now()); c != nil {
		c.HomeDirsAlarm = autonomy.ShownHomeDirsAlarmAt(root, rec, autonomy.Options{})
		steps, settled := modeSteps(rec)
		return nil, &modeClosed{closedByAgent: *c, Queued: rec.OpenCount(), Steps: steps, Settled: settled, ShedSettled: rec.ShedSettled}, "", nil
	}
	if !away {
		return nil, nil, autonomy.ShownHomeDirsAlarmAt(root, rec, autonomy.Options{}), notes
	}
	a := &modeAway{rec: rec, Until: rec.Ends(), OpenEnded: rec.OpenEnded, Queued: rec.OpenCount(), ShedSettled: rec.ShedSettled,
		HomeDirsAlarm: autonomy.ShownHomeDirsAlarmAt(root, rec, autonomy.Options{})}
	a.Steps, a.Settled = modeSteps(rec)
	return a, nil, "", notes
}

// modeSteps are rec's open and settled steps as the bare print carries
// them, oldest first, each never nil.
func modeSteps(rec *autonomy.Record) ([]modeQueuedStep, []modeSettledStep) {
	steps, settled := []modeQueuedStep{}, []modeSettledStep{}
	for _, q := range rec.Queue {
		step := termsafe.CleanProseLine(q.Step, autonomy.MaxStepLen*4)
		if q.Open() {
			steps = append(steps, modeQueuedStep{At: q.At, Step: step, Handle: q.ID(), Act: q.Act})
			continue
		}
		settled = append(settled, modeSettledStep{
			Handle: q.ID(), Step: step, Act: q.Act,
			By:   termsafe.CleanProseLine(q.Settled.By, autonomy.MaxSettledByLen*4),
			From: termsafe.CleanProseLine(fsutil.DisplayPath(q.Settled.From), 512), At: q.Settled.At,
			Session: termsafe.CleanProseLine(q.Settled.Session, 160), Agent: q.Settled.Agent,
		})
	}
	return steps, settled
}

// listedAwayBlock is the away block for rec as the hooks word it for the
// checkout holding cwd, under the facilitator's mode there.
func listedAwayBlock(stderr io.Writer, cwd string, rec *autonomy.Record) string {
	root, err := mode.Root(cwd)
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), hookBudget)
	defer cancel()
	return awayBlock(rec, facilitatorAuto(ctx, stderr, root))
}

// stateWords is the closed vocabulary as strings, for shell completion.
func stateWords() []string {
	var words []string
	for _, s := range mode.States() {
		words = append(words, string(s))
	}
	return words
}

// modeRefusal maps the store's refusals to the operand-refusal exit code the
// other stores reserve (decide, intent, capture): an unknown word, an absent
// local tier and an absent checkout are each "this invocation cannot be
// honoured, and nothing was written". Anything else is an I/O failure at the
// default exit 1. The store's own wording is kept: it names the three words,
// or the tier, or the checkout, and it carries no local path.
func modeRefusal(err error) error {
	if errors.Is(err, mode.ErrUnknownState) || errors.Is(err, mode.ErrNoLocalTier) || errors.Is(err, mode.ErrAway) || errors.Is(err, gitutil.ErrNoCheckoutRoot) {
		return &exitError{Code: 2, Msg: "abcd mode: " + err.Error() + " (nothing written)"}
	}
	return fmt.Errorf("abcd mode: %w", err)
}

// statusSurfaceInstalled reports whether this machine renders abcd's status
// line: the user-level setting is present and its off switch is not thrown.
// It is the ac-7 gate — the one-line notice is the fallback for a host with
// no surface, and a load that cannot even resolve the home reads as no
// surface, because a line printed once too often costs a line and a stop that
// goes unnoticed costs the stop.
func statusSurfaceInstalled() bool {
	set, _, err := statusline.Load()
	return err == nil && set.Installed && !set.Disabled
}

// answerOwedNotice is the one line the set form prints where there is no
// status surface: "" for a state that owes nobody an answer.
func answerOwedNotice(st mode.State) string {
	waiting := st.WaitingOn()
	if waiting == "" {
		return ""
	}
	return "abcd: " + waiting + " — an answer is owed"
}

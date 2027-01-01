package cli

// experiment_resume.go is `abcd experiment resume` (spc-2612160118357936 step
// 25): coming back to a run that was stopped. It is the person's own act, as the
// start is: an agent's session, a call with no terminal and a call outside a
// checkout are refused as the start's are. It shows the plan again with what is
// left of the tries, the time and the cost, and waits for y; ESC, Ctrl-C and the
// end of input start nothing. It then goes on with the run as the start does, and
// ends on the same screen. It also holds what the start and the return share:
// the way a run is driven (drive), and the line a stop ends on, which names the
// command that comes back.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"os/user"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// drivenJob is a run ready to be driven to its end: an experiment just agreed to
// (experiment.Prepared) or one come back to (experiment.Resuming).
type drivenJob interface {
	Start(ctx context.Context, approve string, recorded func(matrix.RunRecord), reading func()) (matrix.RunRecord, matrix.LaunchResult, error)
	Findings(rec matrix.RunRecord, res matrix.LaunchResult) (matrix.Findings, error)
	Bundle(ctx context.Context, rec matrix.RunRecord) ([]matrix.BundledCopy, error)
}

// drivenRun is a run to drive and what its screens say of it.
type drivenRun struct {
	job drivenJob
	// digest is the plan the person said yes to.
	digest string
	// tries is every try the run planned, and kept how many have a result once
	// the launch res has ended.
	tries int
	kept  func(res matrix.LaunchResult) int
	// announce is the lines that say the run is under way.
	announce func(rec matrix.RunRecord) []string
	// refuse says how a run that could not start is refused; nil is the start's.
	refuse func(err error) error
	// unscored names the copies kept unscored once the launch res has ended, each
	// with the command that scores it; nil names none.
	unscored func(res matrix.LaunchResult) []string
	// noted is a run whose screens have said the configuration's notes already.
	noted bool
}

// drive starts d's run, or returns to it, and waits for its last try and the last
// review, with nothing more to type, then draws how it ended.
func (x *experimentScreens) drive(d drivenRun) error {
	out := x.cmd.OutOrStdout()
	var began time.Time
	var rec matrix.RunRecord
	var res matrix.LaunchResult
	var found matrix.Findings
	var unpacked []matrix.BundledCopy
	var ferr, berr error
	var took time.Duration
	var reading []string
	var skipped bool
	// Every try, and the reviewer of each, is an agent the runners start.
	if fenced, ok := fenceNotice(x.cmd, "abcd experiment", x.host.RepoRoot, d.noted); ok {
		x.ctx = matrix.Told(x.ctx, fenced)
	}
	// The suspend key is off while the run goes: a stop of abcd would leave the
	// harnesses, the hidden tests and the local server running with nothing
	// reading costs or ending a try at its limit, and Ctrl-C is the way to
	// stop. The terminal's stop signal (SIGTSTP) is not ignored, only its key is off:
	// the key session still ignores SIGTTIN, and what the run starts inherits that.
	err := ask.Quiet(x.in, out, func() (err error) {
		rec, res, err = d.job.Start(x.ctx, d.digest, func(rec matrix.RunRecord) {
			began = time.Now()
			x.holds(nil)
			_ = ask.WriteLines(out, append(x.tree(""), d.announce(rec)...)...)
		}, func() {
			reading = x.underEnding("the reviewer is reading the tries")
			_ = ask.WriteLines(out, reading...)
		})
		if len(reading) > 0 {
			_ = ask.EraseLines(out, len(reading))
		}
		if took = time.Since(began); rec.RunID != "" && x.ctx.Err() == nil {
			found, ferr = d.job.Findings(rec, res)
			packing := x.underEnding("packing the copies away")
			_ = ask.WriteLines(out, packing...)
			unpacked, berr = d.job.Bundle(x.ctx, rec)
			_ = ask.EraseLines(out, len(packing))
		} else if rec.RunID != "" {
			skipped = true // a stop after the run ended: no findings, no packing
		}
		return err
	}, term.NoSuspend)
	// A stop while the copies are packed is a stop as well, though the run
	// itself ended whole: what was packed stays packed, the rest stays whole.
	stopped := (err != nil || berr != nil || skipped) && x.ctx.Err() != nil
	if rec.RunID == "" {
		if stopped {
			return ask.ErrInterrupted
		}
		if d.refuse != nil {
			return d.refuse(err)
		}
		return experimentNotStarted(err)
	}
	x.holds(nil)
	kept := d.kept(res)
	if stopped {
		return x.stopped(rec, kept, d.tries)
	}
	if began.IsZero() {
		return experimentFault("abcd experiment", fmt.Errorf("the run %s is recorded and none of it was launched: %w", rec.RunID, err))
	}
	good := err == nil && kept == d.tries
	if ferr == nil {
		good = err == nil && found.AllRan
	}
	word := "Finished"
	if !good {
		word = "Failed"
	}
	lines := x.ending(word, good, rec.RunID, tookWords(took))
	if ferr == nil {
		cols, _ := term.Size(x.in, os.Getenv)
		lines = append(append(lines, ""), findingsLines(summaryFrame(out, false), cols, found)...)
	}
	lines = append(lines,
		summary.Render(summary.Model{Run: summary.Run{Command: "abcd experiment report " + rec.RunID}}, summaryFrame(out, false))[1:]...)
	if werr := ask.WriteLines(out, lines...); werr != nil {
		return werr
	}
	// What could not be packed is kept whole, so nothing is lost and the run
	// stands: a note, and no failure of it.
	for _, c := range unpacked {
		fmt.Fprintln(x.cmd.ErrOrStderr(), noteLine(fmt.Sprintf("a try's copy of the project is kept unpacked (%s): %s", c.Key, c.Reason)))
	}
	if d.unscored != nil {
		for _, n := range d.unscored(res) {
			fmt.Fprintln(x.cmd.ErrOrStderr(), noteLine(n))
		}
	}
	if berr != nil {
		fmt.Fprintln(x.cmd.ErrOrStderr(), noteLine("some tries' copies of the project are kept unpacked: "+scrubPaths(berr)))
	}
	if err == nil && ferr != nil {
		err = fmt.Errorf("the run ended, and what it found could not be read: %w", ferr)
	}
	if err != nil {
		return experimentFault("abcd experiment", err)
	}
	return nil
}

// stopped ends a run that was stopped: how many tries are kept, what the calls
// cut short are counted at, and the command that comes back to it, drawn as the
// end screen draws the one that reads it. Where a resume would be refused, it
// says why and names the report instead.
func (x *experimentScreens) stopped(rec matrix.RunRecord, kept, tries int) error {
	out := x.cmd.OutOrStdout()
	lines := []string{fmt.Sprintf("abcd experiment: stopped; %d of %d tries are kept", kept, tries)}
	next := matrix.ScoreCommand(rec.RunID)
	// A run that cannot be read back still names the resume, which reads it again
	// and says what is wrong.
	if at, err := matrix.SpendAtStop(x.host.RepoRoot, x.host.Home, rec.Lab, rec.RunID); err == nil {
		if at.HeldCalls > 0 {
			lines = append(lines, countedWords(at.HeldCalls, at.HeldUSD))
		}
		if at.Refusal != nil {
			why := strings.TrimSuffix(inertReason(at.Refusal.Error()), "; nothing was started")
			lines = append(lines, "it cannot be resumed: "+why)
			next = "abcd experiment report " + rec.RunID
		}
	}
	lines = append(lines, summary.Render(summary.Model{Run: summary.Run{Command: next}}, summaryFrame(out, false))[1:]...)
	if err := ask.WriteLines(out, lines...); err != nil {
		return exitWith(ask.ExitInterrupted, refusal.None, lines[0])
	}
	return exitWith(ask.ExitInterrupted, refusal.None, "")
}

// expResume is the one step of the way back.
const expResume = "Resume"

// newExperimentResumeCommand builds `experiment resume`.
func newExperimentResumeCommand() *cobra.Command {
	return &cobra.Command{
		Use: "resume [<run-id>]",
		Long: "Come back to a run that was stopped: with Ctrl-C, a closed window, or abcd\n" +
			"ended outright. Without a run id it is the one unfinished run, and where more\n" +
			"than one is unfinished it lists them by id and starts nothing. Coming back is\n" +
			"the person's own act, as the start is: it spends their money and their\n" +
			"machine's time.\n\n" +
			"It shows the plan again with what is left of the tries, the time, the cost and\n" +
			"the spending cap (counted from the spending records), and nothing is started\n" +
			"until you type y there; ESC, Ctrl-C and the end of input start nothing. The plan\n" +
			"is rebuilt from the run, and again at the y under the run's lock, and must be\n" +
			"the one you first said yes to: a check, a route, a price, a cap or the commit\n" +
			"that changed is named, and the run is not resumed. Where what is left under the\n" +
			"cap cannot cover one copy of any metered model that still has work left, it is\n" +
			"refused by name before the y. Every process group the run recorded is proved\n" +
			"gone, by its leader and the time that leader started (on the boot clock where\n" +
			"the platform records one), before a copy is made; one that lives, or a number\n" +
			"that cannot be told from the run's, is named, exit 2, and nothing is made,\n" +
			"read or packed. Where ages come from the boot clock (Linux), a number that\n" +
			"leads a group of its own and misses the wall-clock time is refused too; on\n" +
			"macOS such a miss means another program holds the number, and a group is\n" +
			"recorded with the boot session, so a reboot ends it. A try that finished is kept as it\n" +
			"is and never made again, and so is one whose model finished and whose check did\n" +
			"not reach an outcome: it is scored where that can run unattended, and otherwise\n" +
			"kept unscored with its copy, counted as present and unscored, never made\n" +
			"again, and named on the plan, the end screen and the refusal of a finished\n" +
			"run; it does not hold the run unfinished.\n" +
			"A try that was cut short is made again in a fresh copy, and marked as made\n" +
			"again, and what it already spent still counts against the cap. A run is resumed\n" +
			"by one command at a time: a second, or one beside a running launch, is refused,\n" +
			"exit 3.\n\n" +
			"It is refused, exit 2, wherever starting one is: where an agent host's session\n" +
			"marker or a run's ABCD_STAGE_ variable is set, where standard input or output is\n" +
			"not a terminal, and outside a git checkout; and for a run that is finished, one\n" +
			"this repository's labs do not hold, and no run at all. Ctrl-C stops the tries and\n" +
			"keeps the ones that finished, exit 130, and names this command again, or says\n" +
			"why it cannot be resumed.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			const verb = "abcd experiment resume"
			if err := refuseExperimentToAgent(verb, "returning to an experiment"); err != nil {
				return err
			}
			if !connectIsTerminal(cmd.InOrStdin()) || !connectIsTerminal(cmd.OutOrStdout()) {
				return refused(2, refusal.ExperimentOutsideATerminal, verb+": returning to an experiment is the person's own act, typed at a terminal, "+
					"and standard input and standard output are not both one; run it yourself in your own terminal, with neither piped"+experimentNothing)
			}
			root, err := experimentRoot(verb)
			if err != nil {
				return err
			}
			run := ""
			if len(args) == 1 {
				if run = args[0]; run == "" {
					return refused(2, refusal.ExperimentUnknownRun, verb+": the run id given is empty; leave it out for the one unfinished run")
				}
			}
			return resumeExperiment(cmd, root, run)
		},
	}
}

// resumeExperiment shows what is left of the run and goes on with it on a yes.
func resumeExperiment(cmd *cobra.Command, root, run string) error {
	home, err := matrixHome("abcd experiment resume")
	if err != nil {
		return err
	}
	parent := cmd.Context()
	if parent == nil {
		parent = context.Background()
	}
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return experimentNotStarted(errors.New("no keys can be read from standard input"))
	}
	x := &experimentScreens{cmd: cmd, in: in, ctx: ctx, answer: map[string]stepAnswer{}, said: map[string]bool{},
		host: experiment.Host{RepoRoot: root, Home: home, Version: core.Version, Cores: runtime.NumCPU()}}
	return x.resume(run)
}

// resume reads the run and asks for the yes.
func (x *experimentScreens) resume(run string) error {
	x.resuming = &resumeView{run: run}
	// The run is read before a screen is drawn: a refusal (no run, several, a
	// plan that changed) is said at once, with nothing on the screen to erase.
	r, err := x.host.PrepareResume(x.ctx, run)
	if x.ctx.Err() != nil || errors.Is(err, ask.ErrInterrupted) {
		return exitWith(ask.ExitInterrupted, refusal.None, "abcd experiment resume: interrupted; nothing was started")
	}
	if err != nil {
		return x.refusedResume(err)
	}
	x.resuming.run = r.Run
	t := x.terminal(expResume)
	switch err := t.PutPlan("Resume the experiment?", x.resumeRows(r), "resume"); {
	case errors.Is(err, ask.ErrBack):
		return ask.WriteLines(x.cmd.OutOrStdout(), "  nothing was started")
	case errors.Is(err, ask.ErrInterrupted):
		return exitWith(ask.ExitInterrupted, refusal.None, "abcd experiment resume: interrupted; nothing was started")
	case err != nil:
		return experimentNotStarted(err)
	}
	if x.ctx.Err() != nil {
		return exitWith(ask.ExitInterrupted, refusal.None, "abcd experiment resume: interrupted; nothing was started")
	}
	return x.drive(drivenRun{job: r, digest: r.Plan.Digest, tries: r.Total(), kept: r.KeptTries,
		announce: func(rec matrix.RunRecord) []string {
			return x.ending("Resumed", true, rec.RunID,
				fmt.Sprintf("%d of %d tries left (%s)", r.Estimate.Tries, r.Total(), hoursAtMost(r.Estimate)))
		},
		refuse: x.refusedResume,
		unscored: func(res matrix.LaunchResult) []string {
			var out []string
			for _, k := range res.Unscored {
				out = append(out, fmt.Sprintf("a try's copy is kept unscored (%s): its runner finished and its check did not reach an outcome, and it is not made again, so it is kept as it is, and a later resume tries it again where abcd can score it",
					k))
			}
			return out
		}})
}

// resumeView is what the tree draws of a return: the run it is to.
type resumeView struct{ run string }

// resumeTree is the header every screen of a return opens with: the one step, the
// run it is to, blue until the yes is given.
func (x *experimentScreens) resumeTree(current bool) []string {
	cols, _ := term.Size(x.in, os.Getenv)
	return stepTree(summaryFrame(x.cmd.OutOrStdout(), false), cols, "abcd experiment",
		[]stepRow{{label: expResume, value: x.resuming.run, current: current}})
}

// refusedResume is a return that cannot go on, as the person is told: nothing
// was started, and what stands in the way.
func (x *experimentScreens) refusedResume(err error) error {
	const verb = "abcd experiment resume"
	msg := verb + ": " + termsafe.Sanitize(fsutil.RedactHome(scrubPaths(err)))
	var several experiment.ErrSeveralUnfinished
	switch {
	case errors.As(err, &several):
		var b strings.Builder
		b.WriteString(msg)
		for _, r := range several.Runs {
			b.WriteString("\n  " + wholeField(summaryFrame(x.cmd.ErrOrStderr(), false), r.Run) + fmt.Sprintf("  %d of %d tries done", r.Done, r.Planned))
		}
		return refused(2, refusal.ExperimentNotStarted, b.String()+"\nrun abcd experiment resume with one of these ids"+experimentNothing)
	case errors.Is(err, experiment.ErrNoRun):
		return refused(2, refusal.ExperimentUnknownRun, msg+experimentNothing)
	case errors.Is(err, matrix.ErrLaunchHeld):
		return matrixHeld(verb, err)
	case errors.Is(err, experiment.ErrNothingToResume), errors.Is(err, matrix.ErrPlanChanged), errors.Is(err, matrix.ErrNotApproved),
		errors.Is(err, matrix.ErrGroupsLive), errors.Is(err, matrix.ErrCapSpent):
		return refused(2, refusal.ExperimentNotStarted, msg+experimentNothing)
	}
	return experimentFault(verb, err)
}

// resumeRows is the plan a return is to: what is left of the tries, the time and
// the cost, the tries made again, the check and what the run records.
func (x *experimentScreens) resumeRows(r experiment.Resuming) []ask.PlanRow {
	rows := []ask.PlanRow{{Label: "Tries", Value: fmt.Sprintf("%d left of %d", r.Estimate.Tries, r.Tries)}}
	if r.Again > 0 {
		rows = append(rows, ask.PlanRow{Label: "Again", Value: fmt.Sprintf("%d of them", r.Again), Note: "(cut short, made again from the start)"})
	}
	if n := len(r.Unscored); n > 0 {
		rows = append(rows, ask.PlanRow{Label: "Unscored", Value: fmt.Sprintf("%d of them", n),
			Note: "(their runner finished and their check did not end; never made again, scored first where abcd can, else kept and named at the end)"})
	}
	rows = append(rows,
		ask.PlanRow{Label: "Time", Value: hoursAtMost(r.Estimate), Note: "(at most)"},
		ask.PlanRow{Label: "Cost", Value: fmt.Sprintf("~$%.2f", r.Estimate.Cost.Amount), Note: "(estimated; what was spent already counts against the cap)"})
	rows = append(rows, tryLimitRows(r.Estimate.TryLimits)...)
	if r.Cap != nil && r.CapLeft != nil {
		rows = append(rows, ask.PlanRow{Label: "Cap left", Value: fmt.Sprintf("$%.2f of $%.2f", r.CapLeft.Amount, r.Cap.Amount),
			Note: "(counted from what each try spent, or held where it was cut off)"})
	}
	if c := r.Plan.DeclaredCheck; c != nil {
		rows = append(rows, ask.PlanRow{Label: "Check", Value: c.CommandLine(), Note: "(runs each try's code as you, not in a sandbox)"})
	}
	rec := ask.PlanRow{Label: "Records", Value: "load", Note: "(every 15 s)"}
	if r.Plan.LoadCap != nil {
		switch n := len(r.Metrics); n {
		case 0:
			rec.Value, rec.Note = "nothing", ""
		case 1:
			rec.Value = "1 metric"
		default:
			rec.Value = fmt.Sprintf("%d metrics", n)
		}
	}
	rows = append(rows, rec)
	account := os.Getenv("USER")
	if u, err := user.Current(); err == nil && u.Username != "" {
		account = u.Username
	}
	return append(rows, ask.PlanRow{Label: "Account", Value: account})
}

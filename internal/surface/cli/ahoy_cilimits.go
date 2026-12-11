package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/board"
	"github.com/intentdriven/abcd/internal/core/cilimits"
	"github.com/intentdriven/abcd/internal/core/github"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The CI time limits' front door (iss-2612060929398072): the remote audit takes
// a reading from the forge, prints it, and keeps it in the local tier, and the
// bare board shows one line from that kept reading while a warning holds. Both
// read the same figures, as the dashboard will (the person's ruling of 8
// December). A raise is only ever printed, never applied.

// ciLimitsBudget bounds one reading's forge questions: the runs, then the jobs
// of each counted run.
var ciLimitsBudget = 90 * time.Second

// ghLimitsForge is the forge the reading asks, through gh.
type ghLimitsForge struct{ root string }

func (f ghLimitsForge) Runs(ctx context.Context, workflow, branch string, since time.Time) ([]cilimits.Run, bool, error) {
	runs, truncated, err := github.PassedRuns(ctx, f.root, workflow, branch, since)
	if err != nil {
		return nil, false, err
	}
	out := make([]cilimits.Run, 0, len(runs))
	for _, r := range runs {
		out = append(out, cilimits.Run{ID: r.ID, Event: r.Event, HeadBranch: r.HeadBranch, Conclusion: r.Conclusion, CreatedAt: r.CreatedAt, URL: r.URL})
	}
	return out, truncated, nil
}

func (f ghLimitsForge) Jobs(ctx context.Context, id int64) ([]cilimits.Job, error) {
	jobs, err := github.RunJobs(ctx, f.root, id)
	if err != nil {
		return nil, err
	}
	out := make([]cilimits.Job, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, cilimits.Job{Name: j.Name, Conclusion: j.Conclusion, Started: j.Started, Completed: j.Completed})
	}
	return out, nil
}

// ciLimitsRead takes the reading for the checkout at cwd; a test replaces it.
// It answers nil outside a checkout.
var ciLimitsRead = func(ctx context.Context, cwd string) *cilimits.Report {
	root, err := gitutil.CheckoutRoot(cwd, statuslineStore)
	if err != nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, ciLimitsBudget)
	defer cancel()
	rep := cilimits.Read(ctx, root, gitutil.TrackedDefaultBranchContext(ctx, root, "origin"), ghLimitsForge{root: root}, time.Now())
	return &rep
}

// remoteReadOutput is `ahoy --remote`'s result with the CI limits' reading
// beside the settings audit; its --json carries the result's own fields
// unchanged and the reading under ci_limits.
type remoteReadOutput struct {
	ahoy.RemoteResult
	CILimits *cilimits.Report `json:"ci_limits,omitempty"`
}

// keepCILimits keeps the reading in the local tier for the board, saying on
// stderr when it could not.
func keepCILimits(cwd string, rep *cilimits.Report, stderr io.Writer) {
	if rep == nil {
		return
	}
	root, err := gitutil.CheckoutRoot(cwd, statuslineStore)
	if err == nil {
		err = cilimits.WriteCache(root, *rep)
	}
	if err != nil {
		fmt.Fprintf(stderr, "abcd: the CI limits' reading is not kept for the board — %s\n", wholeField(summaryFrame(stderr, false), fsutil.RedactHome(err.Error())))
	}
}

// renderCILimits prints the reading: one line for what was read, one per
// test job's limit, and each warning's next move. Every value the forge or the
// tree supplied is sanitised.
func renderCILimits(w io.Writer, rep *cilimits.Report) {
	if rep == nil {
		return
	}
	wf := summaryFrame(w, false)
	if rep.Unread != "" {
		fmt.Fprintf(w, "  ci limits: %s\n", wholeField(wf, rep.Unread))
		return
	}
	envelope := "no envelope set, so no raise is proposed"
	if rep.Envelope {
		envelope = "envelope set"
	}
	if rep.EnvelopeError != "" {
		envelope = "envelope not read: " + rep.EnvelopeError
	}
	queue := "the mirror records no merge queue timeout"
	if rep.QueueMinutes > 0 {
		queue = fmt.Sprintf("merge queue timeout %dm", rep.QueueMinutes)
	}
	fmt.Fprintf(w, "  ci limits: %s\n", wholeField(wf, fmt.Sprintf("%s on %s, read %s; %s; %s", rep.Workflow, rep.Branch, rep.ReadAt.Format("2006-01-02"), queue, envelope)))
	// The rule in force is printed whole, so an envelope that restates the
	// horizon or the fraction, which can quiet a warning, is seen.
	ceiling := "no queue ceiling"
	if rep.QueueCeilingMinutes > 0 {
		ceiling = fmt.Sprintf("queue ceiling %dm", rep.QueueCeilingMinutes)
	}
	fmt.Fprintf(w, "  ci rule:   %s\n", wholeField(wf, fmt.Sprintf("window %d days, horizon %d days, fraction %g, %s, from the %s",
		rep.Rule.WindowDays, rep.Rule.HorizonDays, rep.Rule.Fraction, ceiling, rep.Rule.Source)))
	if rep.Truncated {
		fmt.Fprintln(w, "  ci limits: the forge held more passed runs than one reading reads, so the oldest of the window went unread")
	}
	for _, f := range rep.Figures {
		fmt.Fprintf(w, "  ci limit:  %s\n", wholeField(wf, figureText(f)))
		if next := rep.Next[f.Job]; f.Warning && next != "" {
			fmt.Fprintf(w, "    next: %s\n", wholeField(wf, next))
		}
	}
}

// figureText words one figure: the job and its first limit's setting, the
// runs, the slowest and the margin, the trend and the date it reaches the
// setting, and the warning with its reason.
func figureText(f cilimits.Figure) string {
	s := fmt.Sprintf("%s %s at %s: %d passed runs, slowest %s, margin %s", f.Job, f.Limit, minutes(f.SettingSeconds), f.Runs,
		minutes(f.SlowestSeconds), minutes(f.MarginSeconds))
	if f.Trend {
		s += fmt.Sprintf(", trend %+.0fs a week", f.SecondsPerWeek)
	}
	if f.Predicted != nil {
		s += ", reaches it " + f.Predicted.Format("2006-01-02")
	}
	if f.Warning {
		s += " [warning] " + f.Why
	}
	return s
}

// minutes words a count of seconds as minutes and seconds.
func minutes(secs int64) string {
	sign := ""
	if secs < 0 {
		sign, secs = "-", -secs
	}
	if secs%60 == 0 {
		return fmt.Sprintf("%s%dm", sign, secs/60)
	}
	return fmt.Sprintf("%s%dm %ds", sign, secs/60, secs%60)
}

// boardCILimits is the kept reading's warnings for the board, nil when none
// holds or none is kept. A kept reading that cannot be read is said on stderr.
func boardCILimits(cwd string, stderr io.Writer) *cilimits.Report {
	root, err := gitutil.CheckoutRoot(cwd, statuslineStore)
	if err != nil {
		return nil
	}
	rep, err := cilimits.ReadCache(root)
	if err != nil {
		fmt.Fprintf(stderr, "abcd: the CI limits' kept reading is not read — %s; `abcd ahoy --remote` reads it again\n",
			wholeField(summaryFrame(stderr, false), fsutil.RedactHome(err.Error())))
		return nil
	}
	if rep == nil || len(rep.Warnings()) == 0 {
		return nil
	}
	return rep
}

// ciLimitsRow is the board's one line while a warning holds: the first
// warning's job, setting, margin and date, how many more hold, and the reading's
// date.
func ciLimitsRow(rep *cilimits.Report) *board.Row {
	if rep == nil {
		return nil
	}
	w := rep.Warnings()
	if len(w) == 0 {
		return nil
	}
	f := w[0]
	text := fmt.Sprintf("%s's %s at %s has %s of margin", f.Job, f.Limit, minutes(f.SettingSeconds), minutes(f.MarginSeconds))
	if f.Predicted != nil {
		text += ", the trend reaches it " + f.Predicted.Format("2006-01-02")
	}
	if len(w) > 1 {
		text += fmt.Sprintf(", and %d more", len(w)-1)
	}
	text += " (read " + rep.ReadAt.Format("2006-01-02") + ") — `abcd ahoy --remote`"
	return &board.Row{Label: "ci limits", Text: text}
}

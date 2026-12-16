package cli

// experiment_screens.go is the screens `abcd experiment` asks its questions on
// and the run they end in (itd-2612141509467149, "What It Looks Like"). A step
// of that design that is not built is absent from the tree, and its row from
// the plan. What an experiment is, what each step may offer and what starts are
// the core's (core/experiment); this file holds the words and the terminal.

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"os/user"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// The steps, by their label in the tree.
const (
	expBuild    = "Build"
	expPick     = "Pick"
	expWork     = "Work"
	expBuilders = "Builders"
	expTries    = "Tries"
	expTime     = "Time"
	expStart    = "Start"
)

// experimentSteps is the steps in the order they are asked.
var experimentSteps = []string{expBuild, expPick, expWork, expBuilders, expTries, expTime, expStart}

// tryCounts and tryLimits are the answers of the Tries and Time steps.
var (
	tryCounts = []struct {
		label, note string
		tries       int
	}{
		{"1 try", "quickest; one result per builder", 1},
		{"3 tries", "shows whether a builder's result holds up", 3},
		{"5 tries", "the firmest comparison, and the longest", 5},
	}
	tryLimits = []struct {
		label, note string
		minutes     int
	}{
		{"30 min", "small fixes", 30},
		{"60 min", "the usual limit", 60},
		{"90 min", "for medium work on local models", 90},
		{"2 h", "for large work on slow local models", 120},
	}
)

// The answers the Tries and Time steps start on.
const usualTries, usualLimit = "3 tries", "60 min"

// experimentScreens is one person's way through the questions, on the terminal
// the command was typed at.
type experimentScreens struct {
	cmd  *cobra.Command
	in   *os.File
	ctx  context.Context
	host experiment.Host
	// commit is the one checked out when the command was typed: the work is
	// read at it and every try starts from it, whatever is checked out since.
	commit string
	// scored reports whether the repository's own check can score a try.
	scored bool
	work   []experiment.WorkRow
	models []matrix.ModelOffer
	// answer is each step's answer so far.
	answer map[string]stepAnswer
	// said is every note already printed.
	said map[string]bool

	// mu guards unstarted, the lab made for the Start screen until its run is
	// recorded: a signal while that screen is up clears it on the terminal
	// session's own goroutine.
	mu        sync.Mutex
	unstarted *experiment.Prepared
}

// stepAnswer is one step as the person last left it: the values chosen and the
// row the cursor was on, kept when ESC goes back, and whether the step was
// answered, since ticks made before ESC are no answer yet.
type stepAnswer struct {
	chosen []string
	at     string
	given  bool
}

// startExperiment asks the questions and runs what they come to.
func startExperiment(cmd *cobra.Command, root string) error {
	home, err := matrixHome("abcd experiment")
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return experimentNotStarted(err)
	}
	parent := cmd.Context()
	if parent == nil {
		parent = context.Background()
	}
	// The runners lead process groups of their own, outside the terminal's, so
	// a hangup must stop them as an interrupt does. While a question is up the
	// terminal's session takes these signals itself (ask.Terminal).
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return experimentNotStarted(errors.New("no keys can be read from standard input"))
	}
	x := &experimentScreens{cmd: cmd, in: in, ctx: ctx, answer: map[string]stepAnswer{}, said: map[string]bool{},
		host: experiment.Host{RepoRoot: root, Home: home, Executable: exe, Version: core.Version, Cores: runtime.NumCPU()}}
	return x.conduct()
}

// experimentNotStarted is an experiment that could not be started, and why.
func experimentNotStarted(err error) error {
	return refused(2, refusal.ExperimentNotStarted, "abcd experiment: "+termsafe.Sanitize(fsutil.RedactHome(scrubPaths(err)))+"; nothing was started")
}

// conduct asks each step in turn, then starts. Every way out before a run is
// recorded clears away the lab the Start screen was drawn from.
func (x *experimentScreens) conduct() error {
	err := x.questions()
	if cerr := x.clear(); cerr != nil {
		fmt.Fprintln(x.cmd.ErrOrStderr(), noteLine("the lab made for the experiment is not cleared away: "+scrubPaths(cerr)))
	}
	switch {
	case errors.Is(err, errExperimentLeft):
		return ask.WriteLines(x.cmd.OutOrStdout(), "  nothing was started")
	case errors.Is(err, ask.ErrInterrupted):
		return exitWith(ask.ExitInterrupted, refusal.None, "abcd experiment: interrupted; nothing was started")
	}
	return err
}

// errExperimentLeft is ESC at the first question.
var errExperimentLeft = errors.New("left before anything was started")

// questions asks the steps and starts on the last one's yes.
func (x *experimentScreens) questions() error {
	commit, err := gitutil.ResolveCommit(x.host.RepoRoot, "HEAD")
	if err != nil {
		return experimentNotStarted(err)
	}
	x.commit = commit
	check, err := matrix.ExperimentCheck(x.host.RepoRoot, commit)
	if err != nil {
		return experimentNotStarted(err)
	}
	x.scored = check != nil
	for i := 0; i < len(experimentSteps); {
		err := x.ask(experimentSteps[i])
		switch {
		case errors.Is(err, ask.ErrInterrupted):
			return err
		case errors.Is(err, ask.ErrBack):
			// The plan shown is of the answers as they were.
			if cerr := x.clear(); cerr != nil {
				return experimentNotStarted(cerr)
			}
			if i--; i < 0 {
				return errExperimentLeft
			}
		case err != nil:
			return experimentNotStarted(err)
		default:
			i++
		}
	}
	return x.start()
}

// clear discards the lab of an experiment that was not started, once.
func (x *experimentScreens) clear() error {
	x.mu.Lock()
	defer x.mu.Unlock()
	p := x.unstarted
	x.unstarted = nil
	if p == nil {
		return nil
	}
	return p.Discard()
}

// holds says which lab is to be cleared away, nil once its run is recorded.
func (x *experimentScreens) holds(p *experiment.Prepared) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.unstarted = p
}

// held is the experiment ready to start, nil where its lab is cleared away.
func (x *experimentScreens) held() *experiment.Prepared {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.unstarted
}

// shown is step's answer as the tree draws it, "" until it is answered.
func (x *experimentScreens) shown(step string) string {
	a := x.answer[step].chosen
	if !x.answer[step].given || len(a) == 0 {
		return ""
	}
	switch step {
	case expBuild:
		return buildWords[experiment.Build(a[0])].label
	case expPick:
		return "Manual"
	case expWork:
		return fmt.Sprintf("%d picked", len(a))
	case expBuilders:
		return fmt.Sprintf("%d builders", len(a))
	case expTries:
		n, _, _ := strings.Cut(a[0], " ")
		return n + " each"
	case expTime:
		return a[0] + " each"
	}
	return a[0]
}

// tree is the header every screen opens with, step being asked; "" is none. The
// step that names the work follows from how it is picked, so it is not drawn
// before that is answered.
func (x *experimentScreens) tree(step string) []string {
	cols, _ := term.Size(x.in, os.Getenv)
	var rows []stepRow
	for _, s := range experimentSteps {
		if s == expWork && x.shown(expPick) == "" {
			continue
		}
		rows = append(rows, stepRow{label: s, value: x.shown(s), current: s == step})
	}
	return stepTree(summaryFrame(x.cmd.OutOrStdout(), false), cols, "abcd experiment", rows)
}

// terminal is where step's question is drawn, under the tree.
func (x *experimentScreens) terminal(step string) ask.Terminal {
	out := x.cmd.OutOrStdout()
	f := summaryFrame(out, false)
	return ask.Terminal{In: x.in, Out: out, Getenv: os.Getenv, Mode: f.Mode, ASCII: f.ASCII, Above: x.tree(step)}
}

// list asks step on l, as the person last left it, and keeps how they leave it
// now: answered, or with ESC.
func (x *experimentScreens) list(step string, l ask.List) error {
	was := x.answer[step]
	l.Chosen = was.chosen
	if was.at != "" {
		l.At = was.at
	}
	chosen, at, err := x.terminal(step).PutList(l)
	if err == nil || errors.Is(err, ask.ErrBack) {
		x.keep(step, stepAnswer{chosen: chosen, at: at, given: was.given || err == nil})
	}
	return err
}

// keep records step's answer and drops what rested on the one before: the work
// chosen that is no longer built. Every other answer stands.
func (x *experimentScreens) keep(step string, a stepAnswer) {
	x.answer[step] = a
	if step != expBuild || !a.given {
		return
	}
	covered := x.offered(experiment.Build(a.chosen[0]))
	w := x.answer[expWork]
	w.chosen = slices.DeleteFunc(slices.Clone(w.chosen), func(id string) bool {
		return !slices.ContainsFunc(covered, func(r experiment.WorkRow) bool { return r.ID == id })
	})
	x.answer[expWork] = w
}

// first is the one value chosen at step, a pick-one that was answered.
func (x *experimentScreens) first(step string) string { return x.answer[step].chosen[0] }

// wait shows the tree, step still to be answered, while do finds out what its
// question needs; the question is drawn where it stood.
func (x *experimentScreens) wait(step string, do func() ([]string, error)) error {
	out := x.cmd.OutOrStdout()
	lines := x.tree(step)
	var notes []string
	err := ask.Quiet(x.in, out, func() error {
		if err := ask.WriteLines(out, lines...); err != nil {
			return err
		}
		var err error
		notes, err = do()
		return cmp.Or(err, ask.EraseLines(out, len(lines)))
	})
	if x.ctx.Err() != nil {
		return ask.ErrInterrupted
	}
	for _, n := range notes {
		if n = noteLine(n); !x.said[n] {
			x.said[n] = true
			fmt.Fprintln(x.cmd.ErrOrStderr(), n)
		}
	}
	return err
}

// buildWords is each answer of the Build step: its label, its note, the kinds
// it builds and what the Pick step calls them.
var buildWords = map[experiment.Build]struct {
	label, note, noun string
	kinds             []experiment.Kind
}{
	experiment.BuildIssues:  {"Issues", "open issues ready to build", "issues", []experiment.Kind{experiment.KindIssue}},
	experiment.BuildIntents: {"Intents", "planned intents with a ready spec", "intents", []experiment.Kind{experiment.KindIntent}},
	experiment.BuildBoth:    {"Both", "issues and intents together", "issues and intents", []experiment.Kind{experiment.KindIssue, experiment.KindIntent}},
}

// covers reports whether the Build step's answer b builds w.
func covers(b experiment.Build, w experiment.WorkRow) bool {
	return slices.Contains(buildWords[b].kinds, w.Kind)
}

// offered is the rows the Work step lists where b is built.
func (x *experimentScreens) offered(b experiment.Build) []experiment.WorkRow {
	return slices.DeleteFunc(slices.Clone(x.work), func(w experiment.WorkRow) bool { return !covers(b, w) })
}

// buildRow is one row of the Build step. It can be chosen where, for every kind
// it builds, the lab takes a ready item; else its note is the first reason it
// cannot.
func (x *experimentScreens) buildRow(b experiment.Build) ask.MultiOption {
	words := buildWords[b]
	row := ask.MultiOption{Value: string(b), Label: words.label, Note: words.note}
	for _, k := range words.kinds {
		id, none := "itd-0", "no planned intent is ready to build"
		if k == experiment.KindIssue {
			id, none = "iss-0", "no open issue is ready to build"
		}
		why := ""
		if err := matrix.TakesWork(id); err != nil {
			why = err.Error()
		} else if !slices.ContainsFunc(x.work, func(w experiment.WorkRow) bool { return w.Kind == k && w.Reason == "" }) {
			why = none
		}
		if why != "" {
			row.Note, row.Blocked = why, true
			return row
		}
	}
	return row
}

// shortTitle is a title as a Work row holds it: cut so that the row, its size
// included, takes one line of a window of 80 columns or more.
func (x *experimentScreens) shortTitle(title string) string {
	beside := 46 // the pointer, the mark, an id, the widest size and the gaps
	cols, _ := term.Size(x.in, os.Getenv)
	more := "…"
	if summaryFrame(x.cmd.OutOrStdout(), false).ASCII {
		more = "..."
		beside += 2 // the mark in plain text
	}
	return textwidth.Fit(termsafe.Sanitize(title), max(cols, 80)-beside, more)
}

// ask asks one step and keeps its answer.
func (x *experimentScreens) ask(step string) error {
	build := experiment.BuildIntents
	if x.answer[expBuild].given {
		build = experiment.Build(x.first(expBuild))
	}
	switch step {
	case expBuild:
		if x.work == nil {
			if err := x.wait(step, func() (notes []string, err error) {
				// Its notes say why no issue is listed, as the Issues row does.
				x.work, _, err = x.host.Work(x.ctx, x.commit)
				return nil, err
			}); err != nil {
				return err
			}
		}
		return x.list(step, ask.List{Kind: ask.PickOne, Title: "What should it build?", Opts: []ask.MultiOption{
			x.buildRow(experiment.BuildIssues), x.buildRow(experiment.BuildIntents), x.buildRow(experiment.BuildBoth)}})
	case expPick:
		row := ask.MultiOption{Value: string(experiment.PickManual), Label: "Manual", Note: "select the ones to build"}
		if !x.scored {
			row.Note, row.Blocked = "no "+matrix.ExperimentCheckKey+" is committed to score a try by", true
		}
		return x.list(step, ask.List{Kind: ask.PickOne, Title: "Which " + buildWords[build].noun + " to build?", Opts: []ask.MultiOption{row}})
	case expWork:
		var rows []ask.MultiOption
		for _, w := range x.offered(build) {
			note := cmp.Or(string(w.Size), "size not known")
			if w.Reason != "" {
				note = w.Reason
			}
			rows = append(rows, ask.MultiOption{Value: w.ID, Label: w.ID + "  " + x.shortTitle(w.Title), Note: note, Blocked: w.Reason != ""})
		}
		return x.list(step, ask.List{Title: "Which should it build?", Opts: rows, Refuse: atLeast(1, "tick at least one issue or intent")})
	case expBuilders:
		if x.models == nil {
			if err := x.wait(step, func() (notes []string, err error) {
				x.models, notes, err = x.host.Models(x.ctx)
				return notes, err
			}); err != nil {
				return err
			}
		}
		if len(x.models) == 0 {
			return errors.New("no model is set up on this machine; abcd ahoy connect sets one up")
		}
		var rows []ask.MultiOption
		for _, m := range x.models {
			note := m.Route
			if m.Detail != "" {
				note += " (" + m.Detail + ")"
			}
			if m.Builder.Runner == "" {
				note = m.Builder.Reason
			}
			rows = append(rows, ask.MultiOption{Value: m.Model, Label: m.Name, Note: note, Blocked: m.Builder.Runner == ""})
		}
		return x.list(step, ask.List{Title: "Which model(s) build every try?", Strong: "build", Opts: rows, Refuse: atLeast(2, "select at least two models")})
	case expTries:
		var rows []ask.MultiOption
		for _, c := range tryCounts {
			rows = append(rows, ask.MultiOption{Value: c.label, Label: c.label, Note: c.note})
		}
		return x.list(step, ask.List{Kind: ask.PickOne, Title: "How many times should each builder try each task?", Opts: rows, At: usualTries})
	case expTime:
		var rows []ask.MultiOption
		for _, l := range tryLimits {
			rows = append(rows, ask.MultiOption{Value: l.label, Label: l.label, Note: l.note})
		}
		return x.list(step, ask.List{Kind: ask.PickOne, Title: "How long may each try run before it is stopped?", Opts: rows, At: usualLimit})
	}
	return x.askStart(step)
}

// atLeast refuses fewer than n chosen, by rule.
func atLeast(n int, rule string) func([]string) string {
	return func(chosen []string) string {
		if len(chosen) < n {
			return rule
		}
		return ""
	}
}

// answers is what the steps come to.
func (x *experimentScreens) answers() (experiment.Answers, error) {
	a := experiment.Answers{Build: experiment.Build(x.first(expBuild)), Pick: experiment.PickManual, Commit: x.commit}
	for _, w := range x.work {
		if slices.Contains(x.answer[expWork].chosen, w.ID) {
			a.Work = append(a.Work, w.Item)
		}
	}
	for _, m := range x.models {
		if slices.Contains(x.answer[expBuilders].chosen, m.Model) {
			b, err := experiment.ChosenModel(m, matrix.RoleBuilder)
			if err != nil {
				return a, err
			}
			a.Builders = append(a.Builders, b)
		}
	}
	for _, c := range tryCounts {
		if c.label == x.first(expTries) {
			a.Tries = c.tries
		}
	}
	for _, l := range tryLimits {
		if l.label == x.first(expTime) {
			a.LimitMinutes = l.minutes
		}
	}
	return a, nil
}

// askStart makes the experiment ready and shows the plan its y is to.
func (x *experimentScreens) askStart(step string) error {
	a, err := x.answers()
	if err != nil {
		return err
	}
	err = x.wait(step, func() ([]string, error) {
		p, err := experiment.Prepare(x.ctx, x.host, a)
		if err == nil {
			x.holds(&p)
		}
		return p.Notes, err
	})
	if err != nil {
		return err
	}
	t := x.terminal(step)
	t.Leaving = func() { _ = x.clear() }
	if err := t.PutPlan("Start the experiment?", planRows(x.held()), "start"); err != nil {
		return err
	}
	x.answer[step] = stepAnswer{chosen: []string{"y"}, given: true}
	return nil
}

// planRows is the plan under the Start question. The check is the one the
// plan's digest covers, with the line that says how it runs.
func planRows(p *experiment.Prepared) []ask.PlanRow {
	rows := []ask.PlanRow{
		{Label: "Tries", Value: fmt.Sprint(p.Estimate.Tries)},
		{Label: "Time", Value: hoursAtMost(p.Estimate), Note: "(at most)"},
		{Label: "Cost", Value: fmt.Sprintf("~$%.2f", p.Estimate.Cost.Amount), Note: "(estimated)"},
	}
	if c := p.Plan.DeclaredCheck; c != nil {
		rows = append(rows, ask.PlanRow{Label: "Check", Value: c.CommandLine(), Note: "(runs each try's code as you, not in a sandbox)"})
	}
	account := os.Getenv("USER")
	if u, err := user.Current(); err == nil && u.Username != "" {
		account = u.Username
	}
	return append(rows, ask.PlanRow{Label: "Account", Value: account})
}

// hoursAtMost is the tries' ceiling in whole hours, rounded up.
func hoursAtMost(e experiment.Estimate) string {
	return fmt.Sprintf("~%d h", max((e.CeilingMinutes+59)/60, 1))
}

// tookWords is how long the run took, to the minute.
func tookWords(d time.Duration) string {
	m := max(int(d.Round(time.Minute)/time.Minute), 1)
	if m < 60 {
		return fmt.Sprintf("took %d min", m)
	}
	return fmt.Sprintf("took %d h %d min", m/60, m%60)
}

// start records the run and waits for its last try, with nothing more to type.
func (x *experimentScreens) start() error {
	p := x.held()
	if x.ctx.Err() != nil || p == nil {
		return ask.ErrInterrupted
	}
	out := x.cmd.OutOrStdout()
	// Ctrl-Z does nothing from here until the last line is drawn: stopping
	// abcd would leave the harnesses, the hidden tests and the local server
	// running with nothing reading costs or ending a try at its limit, and
	// Ctrl-C is the way to stop. The earlier disposition returns on every way
	// out.
	defer term.IgnoreStops()()
	var began time.Time
	var rec matrix.RunRecord
	var res matrix.LaunchResult
	err := ask.Quiet(x.in, out, func() (err error) {
		rec, res, err = p.Start(x.ctx, p.Plan.Digest, func(rec matrix.RunRecord) {
			began = time.Now()
			x.holds(nil)
			_ = ask.WriteLines(out, append(x.tree(""), x.ending("Started", true, rec.RunID,
				fmt.Sprintf("%d tries (%s)", p.Estimate.Tries, hoursAtMost(p.Estimate)))...)...)
		})
		return err
	})
	stopped := err != nil && x.ctx.Err() != nil
	if rec.RunID == "" {
		if stopped {
			return ask.ErrInterrupted
		}
		return experimentNotStarted(err)
	}
	x.holds(nil)
	kept := experiment.Kept(res)
	if stopped {
		return exitWith(ask.ExitInterrupted, refusal.None, fmt.Sprintf("abcd experiment: stopped; %d of %d tries are kept", kept, p.Estimate.Tries))
	}
	if began.IsZero() {
		return experimentFault("abcd experiment", fmt.Errorf("the run %s is recorded and none of it was launched: %w", rec.RunID, err))
	}
	word, good := "Finished", true
	if err != nil || kept < p.Estimate.Tries {
		word, good = "Failed", false
	}
	lines := append(x.ending(word, good, rec.RunID, tookWords(time.Since(began))),
		summary.Render(summary.Model{Run: summary.Run{Command: "abcd experiment report " + rec.RunID}}, summaryFrame(out, false))[1:]...)
	if werr := ask.WriteLines(out, lines...); werr != nil {
		return werr
	}
	if err != nil {
		return experimentFault("abcd experiment", err)
	}
	return nil
}

// ending is one result of the run: its mark and word, the run's id, and a grey
// line under the id.
func (x *experimentScreens) ending(word string, good bool, id, under string) []string {
	f := summaryFrame(x.cmd.OutOrStdout(), false)
	const column = len("Finished") + 2
	mark, role := "✓", term.RolePositive
	if f.ASCII {
		mark = "+"
	}
	if !good {
		mark, role = "✗", term.RoleDanger
		if f.ASCII {
			mark = "x"
		}
	}
	return []string{
		"  " + f.Mode.Paint(role, mark) + " " + f.Mode.Paint(term.RoleCount, word) + strings.Repeat(" ", column-len(word)) + termsafe.Sanitize(id),
		strings.Repeat(" ", 4+column) + f.Mode.Paint(term.RoleHint, under),
	}
}

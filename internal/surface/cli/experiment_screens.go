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
	"io"
	"math"
	"os"
	"os/signal"
	"os/user"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// The steps, by their label in the tree.
const (
	expBuild    = "Build"
	expPick     = "Pick"
	expSizes    = "Sizes"
	expCount    = "How many"
	expEarlier  = "Earlier"
	expWork     = "Work"
	expReviewer = "Reviewer"
	expBuilders = "Builders"
	expLocal    = "Local"
	expMetrics  = "Metrics"
	expThinking = "Thinking"
	expTries    = "Tries"
	expTime     = "Time"
	expStart    = "Start"
)

// experimentSteps is the steps in the order they are asked, those a path may
// leave out included.
var experimentSteps = []string{expBuild, expPick, expSizes, expCount, expEarlier, expWork, expReviewer, expBuilders, expLocal, expMetrics, expThinking, expTries, expTime, expStart}

// tryCounts and tryLimits are the answers of the Tries and Time steps.
var (
	tryCounts = []triesRow{
		{"1 try", "quickest; one result per builder", 1},
		{"3 tries", "shows whether a builder's result holds up", 3},
		{"5 tries", "the firmest comparison, and the longest", 5},
	}
	tryLimits = []limitRow{
		{"30 min", "small fixes", 30},
		{"60 min", "the usual limit", 60},
		{"90 min", "for medium work on local models", 90},
		{"2 h", "for large work on slow local models", 120},
	}
)

// triesRow and limitRow are a row of the Tries and Time steps.
type (
	triesRow struct {
		label, note string
		tries       int
	}
	limitRow struct {
		label, note string
		minutes     int
	}
)

// metricWords is each metric the Metrics step lists: its name and its note.
var metricWords = map[matrix.Metric]struct{ label, note string }{
	matrix.MetricGPUUse:          {"GPU use", "how busy the graphics chip is"},
	matrix.MetricGPUMemory:       {"GPU memory", "how much of its memory the models fill"},
	matrix.MetricServerMemory:    {"model server memory", "what the server holding the models takes"},
	matrix.MetricFreeMemory:      {"free memory", "what is left for everything else"},
	matrix.MetricSwap:            {"swap", "memory pushed out to disk, which slows every try"},
	matrix.MetricCPULoad:         {"CPU load", "how busy the processor is"},
	matrix.MetricTokensPerSecond: {"tokens per second", "how fast each model writes"},
	matrix.MetricPowerDraw:       {"power draw", "the watts the machine pulls"},
}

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
	// metrics is what this machine lets abcd record for the builders metricsFor.
	metrics    []matrix.MetricOffer
	metricsFor []string
	// answer is each step's answer so far.
	answer map[string]stepAnswer
	// said is every note already printed.
	said map[string]bool
	// drawn is the Random pick's draw, kept while what it was made from stands.
	drawn drawing
	// earlier is the runs the repository's labs hold, once they are read, and
	// repeat the one being repeated, if any.
	earlier     []experiment.EarlierRun
	earlierRead bool
	repeat      *repeating
	// levels is the thinking level set for each model in each role, and
	// levelsFor the levels each route takes, read once.
	levels    map[string]string
	levelsFor map[string][]string

	// resuming is set where the command comes back to a run (experiment_resume.go)
	// and not to the questions: its tree is the one step.
	resuming *resumeView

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
	// No answer changes which steps stand before its own, so a place in the
	// path holds when the path is read again.
	for i := 0; i < len(x.asking()); {
		err := x.ask(x.asking()[i])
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

// steps is the steps on the path taken: how the work is named follows from how
// it is picked, and none of it stands before that is answered; how the local
// models run is asked only with two or more of them, and what to record only
// with any.
func (x *experimentScreens) steps() []string {
	local, pick := x.localBuilders(), x.pick()
	return slices.DeleteFunc(slices.Clone(experimentSteps), func(step string) bool {
		switch step {
		case expSizes, expCount:
			return pick != experiment.PickRandom
		case expEarlier:
			return pick != experiment.PickRepeat
		case expWork:
			return pick != experiment.PickManual
		}
		return step == expLocal && local < 2 || step == expMetrics && local < 1
	})
}

// pick is how the work is picked, "" until the Pick step is answered.
func (x *experimentScreens) pick() experiment.Pick {
	if a := x.answer[expPick]; a.given && len(a.chosen) > 0 {
		return experiment.Pick(a.chosen[0])
	}
	return ""
}

// localBuilders is how many of the builders chosen run on this machine.
func (x *experimentScreens) localBuilders() int {
	b, n := x.answer[expBuilders], 0
	for _, m := range x.models {
		if b.given && m.Local && slices.Contains(b.chosen, m.Model) {
			n++
		}
	}
	return n
}

// unreviewed reports whether no model this machine offers can review, so the
// experiment runs without reviews.
func (x *experimentScreens) unreviewed() bool {
	return !slices.ContainsFunc(x.models, func(m matrix.ModelOffer) bool { return m.Reviewer.Runner != "" })
}

// shown is step's answer as the tree draws it, "" until it is answered.
func (x *experimentScreens) shown(step string) string {
	a := x.answer[step].chosen
	if !x.answer[step].given {
		return ""
	}
	switch {
	case step == expReviewer && x.unreviewed():
		return "no reviews"
	case step == expThinking:
		return "set per model"
	case step == expMetrics && len(a) == 0:
		return "none"
	case step == expMetrics && len(a) == len(x.metrics):
		return fmt.Sprintf("all %d", len(a))
	case step == expMetrics:
		return fmt.Sprintf("%d of %d", len(a), len(x.metrics))
	}
	if len(a) == 0 {
		return ""
	}
	switch step {
	case expReviewer:
		return x.models[slices.IndexFunc(x.models, func(m matrix.ModelOffer) bool { return m.Model == a[0] })].Name
	case expBuild:
		return buildWords[experiment.Build(a[0])].label
	case expPick:
		return pickWords[experiment.Pick(a[0])].label
	case expSizes:
		var names []string
		for _, w := range sizeWords {
			if slices.Contains(a, string(w.size)) {
				names = append(names, w.label)
			}
		}
		return strings.Join(names, ", ")
	case expCount:
		return a[0]
	case expEarlier:
		if e := x.earlierRun(); e != nil {
			return dayWords(e.Started)
		}
		return ""
	case expWork:
		return fmt.Sprintf("%d picked", len(a))
	case expBuilders:
		return fmt.Sprintf("%d builders", len(a))
	case expLocal:
		return "one at a time"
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
	if x.resuming != nil {
		return x.resumeTree(step == expResume)
	}
	cols, _ := term.Size(x.in, os.Getenv)
	var rows []stepRow
	for _, s := range x.steps() {
		row := stepRow{label: s, value: x.shown(s), current: s == step}
		if s == expReviewer && x.keepsReviewer() {
			row.source = "(as before)"
		}
		rows = append(rows, row)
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
// now: answered, or with ESC. What l has chosen is where a step never asked
// starts.
func (x *experimentScreens) list(step string, l ask.List) error {
	was, asked := x.answer[step]
	if asked {
		l.Chosen = was.chosen
	}
	if was.at != "" {
		l.At = was.at
	} else if asked && l.Kind == ask.PickOne && len(was.chosen) == 1 {
		// An answer given beforehand (a repeat's) has no row it was left on:
		// the cursor starts on the row it names.
		l.At = was.chosen[0]
	}
	chosen, at, err := x.terminal(step).PutList(l)
	if err == nil || errors.Is(err, ask.ErrBack) || errors.Is(err, ask.ErrDetails) {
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
		if !x.said[n] {
			x.said[n] = true
			fmt.Fprintln(x.cmd.ErrOrStderr(), noteLine(n))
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
	return textwidth.Fit(termsafe.SanitizeLine(title), max(cols, 80)-beside, more)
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
		if err := x.readEarlier(step); err != nil {
			return err
		}
		return x.list(step, ask.List{Kind: ask.PickOne, Title: "Which " + buildWords[build].noun + " to build?", Opts: x.pickRows(build)})
	case expSizes:
		ready := experiment.ReadyBySize(x.offered(build))
		var rows []ask.MultiOption
		for _, w := range sizeWords {
			rows = append(rows, ask.MultiOption{Value: string(w.size), Label: w.label,
				Note: fmt.Sprintf("%s%s%d ready", w.means, x.dot(), ready[w.size]), Blocked: ready[w.size] == 0})
		}
		return x.list(step, ask.List{Title: "Which sizes may it pick from?", Opts: rows, Refuse: atLeast(1, "tick at least one size")})
	case expCount:
		return x.askCount(step, build)
	case expEarlier:
		if err := x.readEarlier(step); err != nil {
			return err
		}
		for {
			err := x.list(step, ask.List{Kind: ask.PickOne, Title: "Which experiment should it repeat?", Opts: x.earlierRows(build), Details: true})
			if errors.Is(err, ask.ErrDetails) {
				// d: the details of the row under the cursor, and back to it.
				if i := slices.IndexFunc(x.earlier, func(e experiment.EarlierRun) bool { return e.Run == x.answer[step].at }); i >= 0 {
					if err := x.showDetails(step, x.earlier[i]); err != nil {
						return err
					}
				}
				continue
			}
			if err != nil {
				return err
			}
			return x.settle(step)
		}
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
	case expReviewer:
		if err := x.loadModels(step); err != nil {
			return err
		}
		if len(x.models) == 0 {
			return errors.New("no model is set up on this machine; abcd ahoy connect sets one up")
		}
		l := ask.List{Kind: ask.ExactlyOne, Title: "Which model reviews every try?", Strong: "reviews",
			Opts: x.modelRows(func(m matrix.ModelOffer) matrix.Seat { return m.Reviewer }), Refuse: atLeast(1, "choose one reviewer")}
		for i, m := range x.models {
			if m.Reviewer.Runner == "" {
				l.Opts[i].Note = reviewerWhyNot(m.Reviewer.Reason)
				l.Below = []string{reviewerSetUp}
			}
		}
		// A repeat asks only where its reviewer is gone or it had none, and then
		// starts on none: the earlier one is not what the person is to take.
		if usual := experiment.UsualReviewer(x.models); usual != "" && x.rep() == nil {
			l.Chosen = []string{usual}
		}
		if x.rep() != nil {
			l.Red = x.gone(x.rep().from.GoneReviewer)
		}
		if x.unreviewed() {
			l.Under, l.Below, l.Refuse = noReviewerLines, []string{noReviewerSetUp}, nil
		}
		err := x.list(step, l)
		if err == nil && x.rep() != nil {
			x.rep().from.GoneReviewer = ""
		}
		return err
	case expBuilders:
		l := ask.List{Title: "Which model(s) build every try?", Strong: "build",
			Opts: x.modelRows(func(m matrix.ModelOffer) matrix.Seat { return m.Builder }), Refuse: atLeast(2, "select at least two models")}
		// One model may be both reviewer and builder: it is allowed, and said
		// where the person decides it.
		for i, m := range x.models {
			if m.Builder.Runner != "" && x.reviewsItself(m.Model) {
				l.Opts[i].Note = alsoTheReviewer(l.Opts[i].Note)
			}
		}
		if x.rep() != nil {
			l.Red = x.gone(x.rep().from.GoneBuilders...)
		}
		err := x.list(step, l)
		if err == nil && x.rep() != nil {
			x.rep().from.GoneBuilders = nil
		}
		return err
	case expLocal:
		return x.list(step, ask.List{Kind: ask.PickOne, Title: "How should the local models run?", Opts: []ask.MultiOption{
			{Value: string(experiment.LocalOneAtATime), Label: "One model at a time", Note: "steadiest timings; the slowest"},
			{Value: "combine", Label: fmt.Sprintf("Combine %d models", x.localBuilders()), Note: "not available yet; the lab runs one local model at a time", Blocked: true},
		}})
	case expMetrics:
		if err := x.readMetrics(step); err != nil {
			return err
		}
		var rows []ask.MultiOption
		for _, o := range x.metrics {
			words := metricWords[o.Metric]
			rows = append(rows, ask.MultiOption{Value: string(o.Metric), Label: words.label, Note: cmp.Or(o.Reason, words.note), Blocked: o.Reason != ""})
		}
		return x.list(step, ask.List{Title: "What should it record while the local models run?", Opts: rows})
	case expThinking:
		return x.askThinking(step)
	case expTries:
		var rows []ask.MultiOption
		for _, c := range x.triesRows() {
			rows = append(rows, ask.MultiOption{Value: c.label, Label: c.label, Note: c.note})
		}
		return x.list(step, ask.List{Kind: ask.PickOne, Title: "How many times should each builder try each task?", Opts: rows, At: usualTries})
	case expTime:
		var rows []ask.MultiOption
		for _, l := range x.limitRows() {
			rows = append(rows, ask.MultiOption{Value: l.label, Label: l.label, Note: l.note})
		}
		return x.list(step, ask.List{Kind: ask.PickOne, Title: "How long may each try run before it is stopped?", Opts: rows, At: usualLimit})
	}
	return x.askStart(step)
}

// readMetrics finds out what this machine lets abcd record for the builders
// chosen, once for each choice of them. Everything it gives is ticked, until the
// person unticked some; then what they left ticked stays, as far as it is given.
func (x *experimentScreens) readMetrics(step string) error {
	builders := x.answer[expBuilders].chosen
	if x.metrics != nil && slices.Equal(builders, x.metricsFor) {
		return nil
	}
	given := func() (out []string) {
		for _, o := range x.metrics {
			if o.Reason == "" {
				out = append(out, string(o.Metric))
			}
		}
		return out
	}
	was := given()
	if err := x.wait(step, func() (_ []string, err error) {
		x.metrics, err = x.host.Metrics(x.ctx, builders)
		return nil, err
	}); err != nil {
		return err
	}
	x.metricsFor = slices.Clone(builders)
	a, now := x.answer[step], given()
	// A first reading of a repeat's prefilled answer keeps what the earlier run ticked.
	if len(a.chosen) == len(was) && !(a.given && len(was) == 0) {
		a.chosen = now
	} else {
		a.chosen = slices.DeleteFunc(slices.Clone(a.chosen), func(m string) bool { return !slices.Contains(now, m) })
	}
	x.answer[step] = a
	return nil
}

// noReviewerLines is what stands under the Reviewer question where no model can
// review here: what that means.
var noReviewerLines = []string{"no reviewer can run here: the experiment runs without reviews"}

// noReviewerSetUp is what to set up, said once under the rows.
var noReviewerSetUp = "To have reviews, connect an Anthropic model with a key of its own (abcd ahoy connect), then set runner.claude, " +
	matrix.CostPerCopyKey + " and " + matrix.CapKey + " in " + abcdhome.Display("config.json") + "."

// reviewerSetUp is what to do about every model the Reviewer step greys.
const reviewerSetUp = "To have a model review, connect an Anthropic model with a key of its own (abcd ahoy connect)."

// reviewerWhyNot is a short plain reason a model cannot review, for a row. The
// core's own wording, which is for a developer, stays in the refusal an
// answer to it gets (experiment.ChosenModel).
func reviewerWhyNot(reason string) string {
	switch low := strings.ToLower(reason); {
	case strings.Contains(low, "subscription"):
		return "your subscription cannot be used yet"
	case strings.Contains(low, "has no pin"):
		return "a local model with no pin set"
	case strings.Contains(low, "key"):
		return "no key is set for it"
	case strings.Contains(low, "cost_per_copy") || strings.Contains(low, "price"):
		return "no price is set for a try"
	case strings.Contains(low, "spend_cap") || strings.Contains(low, "cap"):
		return "no spending cap is set"
	case strings.Contains(low, "claude runner"), strings.Contains(low, "confined"):
		return "only an Anthropic model can review"
	}
	return "it cannot review here"
}

// modelRows is every model as a step that gives it the seat role lists it: where
// it runs, or why it cannot have that seat.
func (x *experimentScreens) modelRows(role func(matrix.ModelOffer) matrix.Seat) []ask.MultiOption {
	var rows []ask.MultiOption
	for _, m := range x.models {
		seat, note := role(m), m.Route
		if m.Detail != "" {
			note += " (" + m.Detail + ")"
		}
		if seat.Runner == "" {
			note = seat.Reason
		}
		rows = append(rows, ask.MultiOption{Value: m.Model, Label: m.Name, Note: note, Blocked: seat.Runner == ""})
	}
	return rows
}

// reviewsItself says model is the chosen reviewer, read as matrix.SameModel
// reads two names: the same name, or the same family and the same non-empty
// version, so one model reached by two routes is the same. It is not
// matrix.OtherModel's reading, under which a pair it cannot tell is one model.
func (x *experimentScreens) reviewsItself(model string) bool {
	chosen := x.answer[expReviewer].chosen
	return len(chosen) == 1 && !x.unreviewed() && matrix.SameModel(model, chosen[0])
}

// alsoTheReviewer adds to a model's note, written `<route> (<detail>)`, that it
// is the reviewer as well.
func alsoTheReviewer(note string) string {
	if body, ok := strings.CutSuffix(note, ")"); ok {
		return body + ", also the reviewer)"
	}
	return note + " (also the reviewer)"
}

// selfReviewer is the name of the reviewer's model where a builder ticked is
// that model too, "" where none is.
func (x *experimentScreens) selfReviewer() string {
	for _, b := range x.answer[expBuilders].chosen {
		if x.reviewsItself(b) {
			for _, m := range x.models {
				if m.Model == x.answer[expReviewer].chosen[0] {
					return m.Name
				}
			}
		}
	}
	return ""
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
	a := experiment.Answers{Build: experiment.Build(x.first(expBuild)), Pick: x.pick(), Commit: x.commit, NoReviews: x.unreviewed()}
	switch a.Pick {
	case experiment.PickRandom:
		for _, s := range x.answer[expSizes].chosen {
			a.Sizes = append(a.Sizes, experiment.Size(s))
		}
		a.Count, _ = strconv.Atoi(x.first(expCount))
		var err error
		if a.Work, err = x.draw(a.Build); err != nil {
			return a, err
		}
	case experiment.PickRepeat:
		// The work, the commit and the hidden tests are the earlier run's.
	default:
		for _, w := range x.work {
			if slices.Contains(x.answer[expWork].chosen, w.ID) {
				a.Work = append(a.Work, w.Item)
			}
		}
	}
	for _, m := range x.models {
		if slices.Contains(x.answer[expReviewer].chosen, m.Model) {
			r, err := experiment.ChosenModel(m, matrix.RoleReviewer)
			if err != nil {
				return a, err
			}
			a.Reviewer = r
		}
		if slices.Contains(x.answer[expBuilders].chosen, m.Model) {
			b, err := experiment.ChosenModel(m, matrix.RoleBuilder)
			if err != nil {
				return a, err
			}
			a.Builders = append(a.Builders, b)
		}
	}
	for _, t := range x.thinkers() {
		if t.role == matrix.RoleReviewer {
			a.Reviewer.Level = x.levelFor(t)
			continue
		}
		if i := slices.IndexFunc(a.Builders, func(b experiment.ModelAnswer) bool { return b.Model == t.answer.Model }); i >= 0 {
			a.Builders[i].Level = x.levelFor(t)
		}
	}
	if x.localBuilders() > 1 {
		a.Local = experiment.LocalOneAtATime
	}
	if x.localBuilders() > 0 {
		for _, m := range x.answer[expMetrics].chosen {
			a.Metrics = append(a.Metrics, matrix.Metric(m))
		}
	}
	for _, c := range x.triesRows() {
		if c.label == x.first(expTries) {
			a.Tries = c.tries
		}
	}
	for _, l := range x.limitRows() {
		if l.label == x.first(expTime) {
			a.LimitMinutes = l.minutes
		}
	}
	if a.Pick == experiment.PickRepeat {
		x.repeated(&a)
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
	if err := t.PutPlan("Start the experiment?", x.planRows(x.held()), "start"); err != nil {
		return err
	}
	x.answer[step] = stepAnswer{chosen: []string{"y"}, given: true}
	return nil
}

// planRows is the plan under the Start question. The check is the one the
// plan's digest covers, with the line that says how it runs.
func (x *experimentScreens) planRows(p *experiment.Prepared) []ask.PlanRow {
	rows := []ask.PlanRow{{Label: "Tries", Value: fmt.Sprint(p.Estimate.Tries)}, {Label: "Thinking", Value: x.thinkingWords()}}
	switch r := x.rep(); {
	case x.pick() == experiment.PickRandom:
		// The draw is shown as the work it makes, since nothing else names it.
		rows = append(rows, ask.PlanRow{Label: "Work", Value: itemIDs(x.drawn.items), Note: "(drawn at random)"})
	case r != nil:
		rows = append(rows, ask.PlanRow{Label: "Work", Value: itemIDs(r.run.Work), Note: "(as before)"})
	}
	within := "(at most, before the reviews)"
	if x.unreviewed() {
		rows, within = append(rows, ask.PlanRow{Label: "Reviews", Value: "no reviews", Note: "(no reviewer can run here)"}), "(at most)"
	}
	if own := x.selfReviewer(); own != "" {
		rows = append(rows, ask.PlanRow{Label: "Reviewer", Value: own, Note: "(also a builder: reviews its own tries too)"})
	}
	rows = append(rows,
		ask.PlanRow{Label: "Time", Value: hoursAtMost(p.Estimate), Note: within},
		ask.PlanRow{Label: "Cost", Value: fmt.Sprintf("~$%.2f", p.Estimate.Cost.Amount), Note: "(estimated)"})
	rows = append(rows, tryLimitRows(p.Estimate.TryLimits)...)
	if c := p.Plan.DeclaredCheck; c != nil {
		rows = append(rows, ask.PlanRow{Label: "Check", Value: c.CommandLine(),
			Note: "(first on the frozen commit, up to 30 min, then on each try's code; as you, not in a sandbox)"})
	}
	rows = append(rows, x.recordsRow())
	account := os.Getenv("USER")
	if u, err := user.Current(); err == nil && u.Username != "" {
		account = u.Username
	}
	return append(rows, ask.PlanRow{Label: "Account", Value: account})
}

// tryLimitRows says the money each paid try stops at, where its harness reports
// its cost only when the try ends: one amount where every such builder's is the
// same, else each builder's beside its model. No row where no builder is one.
func tryLimitRows(limits []experiment.TryLimit) []ask.PlanRow {
	if len(limits) == 0 {
		return nil
	}
	same := !slices.ContainsFunc(limits, func(l experiment.TryLimit) bool { return l.USD != limits[0].USD })
	words := make([]string, len(limits))
	for i, l := range limits {
		words[i] = l.Model
		if !same {
			words[i] += " " + limitUSD(l.USD)
		}
	}
	row := ask.PlanRow{Label: "Try limit", Value: limitUSD(limits[0].USD),
		Note: fmt.Sprintf("(each paid try on %s stops there, five times its price, or at what is left of the cap)", strings.Join(words, ", "))}
	if !same {
		row.Value, row.Note = strings.Join(words, ", "), "(each such paid try stops there, five times its price, or at what is left of the cap)"
	}
	return []ask.PlanRow{row}
}

// limitUSD is a limit in USD, in cents unless it is finer than one.
func limitUSD(v float64) string {
	if math.Abs(v*100-math.Round(v*100)) > 1e-9 {
		return fmt.Sprintf("$%.4f", v)
	}
	return fmt.Sprintf("$%.2f", v)
}

// recordsRow is what the run records of the machine: what was ticked, or with
// no local builder, when nobody is asked, the load every run records.
func (x *experimentScreens) recordsRow() ask.PlanRow {
	row := ask.PlanRow{Label: "Records", Value: "load", Note: "(every 15 s)"}
	if x.localBuilders() == 0 {
		return row
	}
	switch n := len(x.answer[expMetrics].chosen); n {
	case 0:
		row.Value, row.Note = "nothing", ""
	case len(x.metrics):
		row.Value = "all metrics"
	case 1:
		row.Value = "1 metric"
	default:
		row.Value = fmt.Sprintf("%d metrics", n)
	}
	return row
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

// start runs the check once on the frozen commit, records the run, and waits for
// its last try and the last review, with nothing more to type.
func (x *experimentScreens) start() error {
	p := x.held()
	if x.ctx.Err() != nil || p == nil {
		return ask.ErrInterrupted
	}
	if err := x.checkFirst(p); err != nil {
		return err
	}
	// The plan the person said yes to was shown with the configuration's notes.
	return x.drive(drivenRun{job: p, digest: p.Plan.Digest, tries: p.Estimate.Tries, kept: experiment.Kept, noted: true,
		announce: func(rec matrix.RunRecord) []string {
			return x.ending("Started", true, rec.RunID, fmt.Sprintf("%d tries (%s)", p.Estimate.Tries, hoursAtMost(p.Estimate)))
		}})
}

// firstCheckShown is how many of the failed check's last lines are shown.
const firstCheckShown = 20

// checkFirst runs the check once on the frozen commit, before anything is paid.
// Where it fails, its output is shown and the person is asked whether to go on;
// anything but y starts nothing.
func (x *experimentScreens) checkFirst(p *experiment.Prepared) error {
	c := p.Plan.DeclaredCheck
	if c == nil {
		return nil
	}
	out := x.cmd.OutOrStdout()
	// Each line one row at 40 columns, since they are erased by the row.
	running := []string{"  running the check once on the",
		"  frozen commit, before anything is",
		"  paid (it can take up to 30 min)"}
	if err := ask.WriteLines(out, running...); err != nil {
		return experimentNotStarted(err)
	}
	var first *matrix.FirstCheck
	err := ask.Quiet(x.in, out, func() (err error) {
		first, err = p.CheckFirst(x.ctx)
		return err
	}, term.NoSuspend)
	if x.ctx.Err() != nil {
		return ask.ErrInterrupted
	}
	_ = ask.EraseLines(out, len(running))
	switch {
	case err != nil:
		return experimentNotStarted(err)
	case first == nil || first.Passed:
		return nil
	}
	if err := ask.WriteLines(out, firstCheckFailedLines(first, c.CommandLine())...); err != nil {
		return experimentNotStarted(err)
	}
	yes, err := goOnAnyway(x.in, out)
	switch {
	case errors.Is(err, ask.ErrInterrupted):
		return ask.ErrInterrupted
	case err != nil:
		return experimentNotStarted(err)
	case !yes:
		return errExperimentLeft
	}
	first.Accept()
	return nil
}

// firstCheckFailedLines says how the check's run on the frozen commit did not
// pass, before the question whether to pay all the same. command is the check
// as the plan shows it.
func firstCheckFailedLines(first *matrix.FirstCheck, command string) []string {
	if first.Unexported {
		return []string{fmt.Sprintf("  The check could not run on the frozen commit %.12s: %s", first.Commit, command),
			"  " + inertReason(first.Reason),
			"  A try whose copy still holds that will not be scored."}
	}
	lines := []string{fmt.Sprintf("  The check failed on the frozen commit %.12s: %s", first.Commit, command),
		"  " + inertReason(first.Reason)}
	printed := strings.Split(strings.TrimRight(first.Output, "\n"), "\n")
	if n := len(printed) - firstCheckShown; n > 0 {
		printed = printed[n:]
	}
	for _, ln := range printed {
		if ln != "" {
			lines = append(lines, "    "+termsafe.SanitizeLine(ln))
		}
	}
	if first.Withheld {
		lines = append(lines, "  All it printed is withheld from this screen.")
	}
	return append(lines,
		"  It ran in a fresh copy of the commit: no installed packages, no .git,",
		"  and only a short list of variables. Every try's copy is made the same",
		"  way, so a try may fail for the same reason.")
}

// goOnAnyway asks, after a failed first run of the check, whether to pay for
// tries all the same; Enter means no.
func goOnAnyway(in *os.File, out io.Writer) (bool, error) {
	return ask.ConfirmKey(in, out, "  Go on anyway? (y/N) ")
}

// ending is one result of the run: its mark and word, the run's id, and a grey
// line under the id.
func (x *experimentScreens) ending(word string, good bool, id, under string) []string {
	f := summaryFrame(x.cmd.OutOrStdout(), false)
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
	return append([]string{
		"  " + f.Mode.Paint(role, mark) + " " + f.Mode.Paint(term.RoleCount, word) + strings.Repeat(" ", endingColumn-len(word)) + termsafe.Sanitize(id),
	}, x.underEnding(under)...)
}

// endingColumn is how far a result's word goes before the run's id.
const endingColumn = len("Finished") + 2

// underEnding is grey text under a result's run id, on as many lines as the
// window needs.
func (x *experimentScreens) underEnding(text string) []string {
	const at = 4 + endingColumn
	cols, _ := term.Size(x.in, os.Getenv)
	lines := textwidth.Wrap(text, max(cols-1-at, 10))
	for i, ln := range lines {
		lines[i] = strings.Repeat(" ", at) + summaryFrame(x.cmd.OutOrStdout(), false).Mode.Paint(term.RoleHint, ln)
	}
	return lines
}

// itemIDs are the ids of items, comma-separated.
func itemIDs(items []experiment.Item) string {
	var ids []string
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	return strings.Join(ids, ", ")
}

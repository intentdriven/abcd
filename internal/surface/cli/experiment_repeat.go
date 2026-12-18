package cli

// experiment_repeat.go is the Repeat path's screens (itd-2612141509467149,
// spc-2612160118357936 step 20): the list of earlier runs, and what repeating
// one starts from. What a run was is the core's (core/experiment); the text it
// holds came from records, and is masked where it is drawn.

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// kindNouns is what each kind of work is called, many of it.
var kindNouns = map[experiment.Kind]string{experiment.KindIssue: "issues", experiment.KindIntent: "intents"}

// repeating is the earlier run being repeated, and how it stands against what
// this machine offers now.
type repeating struct {
	run experiment.EarlierRun
	// from is what repeating it starts from, as the models on offer take it.
	from experiment.Repeat
}

// readEarlier reads the earlier runs once, with the tree showing step.
func (x *experimentScreens) readEarlier(step string) error {
	if x.earlierRead {
		return nil
	}
	err := x.wait(step, func() (notes []string, err error) {
		x.earlier, notes, err = x.host.Earlier(x.ctx)
		return notes, err
	})
	if err == nil {
		x.earlierRead = true
	}
	return err
}

// earlierRun is the run the Earlier step chose, nil where none is.
func (x *experimentScreens) earlierRun() *experiment.EarlierRun {
	a := x.answer[expEarlier]
	if x.pick() != experiment.PickRepeat || !a.given || len(a.chosen) == 0 {
		return nil
	}
	if i := slices.IndexFunc(x.earlier, func(e experiment.EarlierRun) bool { return e.Run == a.chosen[0] }); i >= 0 {
		return &x.earlier[i]
	}
	return nil
}

// keepsReviewer reports whether the Reviewer step is not asked: a repeat keeps
// the earlier reviewer while it is on offer, so that results stay comparable.
func (x *experimentScreens) keepsReviewer() bool {
	r := x.rep()
	return r != nil && r.from.Reviewer == experiment.ReviewerKept
}

// rep is the repeat in force: the run chosen, where the work is picked by
// repeating one.
func (x *experimentScreens) rep() *repeating {
	if x.pick() != experiment.PickRepeat {
		return nil
	}
	return x.repeat
}

// asking is the steps the person is asked: those on the path but for the ones a
// repeat keeps.
func (x *experimentScreens) asking() []string {
	return slices.DeleteFunc(x.steps(), func(step string) bool { return step == expReviewer && x.keepsReviewer() })
}

// dayWords is a day as a screen says it: 14 Dec.
func dayWords(t time.Time) string {
	return fmt.Sprintf("%d %s", t.Local().Day(), t.Local().Format("Jan"))
}

// minutesWords is a limit in minutes as the lists and the tree say it.
func minutesWords(m int) string {
	if m%60 == 0 && m >= 120 {
		return fmt.Sprintf("%d h", m/60)
	}
	return fmt.Sprintf("%d min", m)
}

// earlierLabel is an earlier run's row: its date, and the limit it ran with.
func earlierLabel(e experiment.EarlierRun) string {
	if e.LimitMinutes == 0 {
		return dayWords(e.Started)
	}
	return dayWords(e.Started) + ", " + minutesWords(e.LimitMinutes)
}

// earlierNote is what an earlier run was: its work, its models and its tries.
func earlierNote(e experiment.EarlierRun) string {
	kinds := map[experiment.Kind]int{}
	for _, w := range e.Work {
		kinds[w.Kind]++
	}
	noun := func(n int, one, many string) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %s", n, many)
	}
	work := noun(len(e.Work), "item", "items")
	switch {
	case kinds[experiment.KindIntent] == len(e.Work):
		work = noun(len(e.Work), "intent", "intents")
	case kinds[experiment.KindIssue] == len(e.Work):
		work = noun(len(e.Work), "issue", "issues")
	}
	return fmt.Sprintf("%s, %d models, %s", work, len(e.Builders), noun(e.Tries, "try", "tries"))
}

// earlierRows are the rows of the Earlier step, newest first. A run that cannot
// be repeated here is grey with the reason, as is one whose work this build does
// not make.
func (x *experimentScreens) earlierRows(build experiment.Build) []ask.MultiOption {
	var rows []ask.MultiOption
	for _, e := range x.earlier {
		row := ask.MultiOption{Value: e.Run, Label: earlierLabel(e), Note: earlierNote(e)}
		reason := e.Reason
		if reason == "" {
			for _, w := range e.Work {
				if !covers(build, experiment.WorkRow{Item: w}) {
					reason = "its work is " + kindNouns[w.Kind] + ", and this builds " + buildWords[build].noun
					break
				}
			}
		}
		if reason != "" {
			row.Note, row.Blocked = reason, true
		}
		rows = append(rows, row)
	}
	return rows
}

// settle makes what the Earlier step chose the starting answers of the steps
// after it, once for each run chosen: going back and forward with the same run
// keeps what the person changed since. It reads the models on offer, which the
// Reviewer step needs to be kept or asked.
func (x *experimentScreens) settle(step string) error {
	e := x.earlierRun()
	if e == nil {
		x.repeat = nil
		return nil
	}
	if err := x.loadModels(step); err != nil {
		return err
	}
	from := e.Repeat(x.models)
	if x.repeat != nil && x.repeat.run.Run == e.Run {
		x.repeat.run, x.repeat.from.Reviewer = *e, from.Reviewer
		return nil
	}
	x.repeat = &repeating{run: *e, from: from}
	give := func(step string, chosen ...string) {
		x.answer[step] = stepAnswer{chosen: chosen, given: true}
	}
	// The levels the earlier run set start the Thinking step, and any a person
	// set for another run are dropped.
	x.levels = map[string]string{}
	if from.Reviewer == experiment.ReviewerKept && from.Answers.Reviewer.Level != "" {
		x.levels[string(matrix.RoleReviewer)+"|"+from.Answers.Reviewer.Model] = from.Answers.Reviewer.Level
	}
	for _, b := range from.Answers.Builders {
		if b.Level != "" {
			x.levels[string(matrix.RoleBuilder)+"|"+b.Model] = b.Level
		}
	}
	delete(x.answer, expThinking)
	delete(x.answer, expReviewer)
	if from.Reviewer == experiment.ReviewerKept {
		give(expReviewer, from.Answers.Reviewer.Model)
	}
	var builders []string
	for _, b := range from.Answers.Builders {
		builders = append(builders, b.Model)
	}
	give(expBuilders, builders...)
	delete(x.answer, expLocal)
	if from.Answers.Local != "" {
		give(expLocal, string(from.Answers.Local))
	}
	delete(x.answer, expMetrics)
	if len(from.Answers.Metrics) > 0 {
		var metrics []string
		for _, m := range from.Answers.Metrics {
			metrics = append(metrics, string(m))
		}
		give(expMetrics, metrics...)
	}
	delete(x.answer, expTries)
	delete(x.answer, expTime)
	if from.Answers.Tries > 0 {
		give(expTries, triesLabel(from.Answers.Tries))
	}
	if from.Answers.LimitMinutes > 0 {
		give(expTime, minutesWords(from.Answers.LimitMinutes))
	}
	return nil
}

// triesLabel is a number of tries as the Tries step words it.
func triesLabel(n int) string {
	if n == 1 {
		return "1 try"
	}
	return fmt.Sprintf("%d tries", n)
}

// loadModels finds out the models on offer once, with the tree showing step.
func (x *experimentScreens) loadModels(step string) error {
	if x.models != nil {
		return nil
	}
	return x.wait(step, func() (notes []string, err error) {
		x.models, notes, err = x.host.Models(x.ctx)
		return notes, err
	})
}

// gone is the line a step opens with in red where a model of the earlier run
// is not on offer for it now, "" where none is.
func (x *experimentScreens) gone(models ...string) string {
	models = slices.DeleteFunc(slices.Clone(models), func(m string) bool { return m == "" })
	if len(models) == 0 {
		return ""
	}
	name := func(model string) string { return termsafe.SanitizeLine(model) }
	if len(models) == 1 {
		return name(models[0]) + " is no longer available"
	}
	var names []string
	for _, m := range models {
		names = append(names, name(m))
	}
	return strings.Join(names, ", ") + " are no longer available"
}

// repeated is what a repeat of the chosen run adds to the answers the steps
// came to: its work, its commit and its hidden tests, none of which are asked.
func (x *experimentScreens) repeated(a *experiment.Answers) {
	r := x.rep()
	a.Build, a.Earlier, a.Commit = r.from.Answers.Build, r.run.Run, r.run.Commit
	a.Work, a.Hidden = slices.Clone(r.from.Answers.Work), r.from.Answers.Hidden
}

// triesRows and limitRows are the rows of the Tries and Time steps, with the one
// an earlier run had where the list does not hold it.
func (x *experimentScreens) triesRows() []triesRow {
	rows := slices.Clone(tryCounts)
	if r := x.rep(); r != nil && r.from.Answers.Tries > 0 && !slices.ContainsFunc(rows, func(c triesRow) bool { return c.tries == r.from.Answers.Tries }) {
		rows = append(rows, triesRow{triesLabel(r.from.Answers.Tries), "as before", r.from.Answers.Tries})
		slices.SortFunc(rows, func(a, b triesRow) int { return a.tries - b.tries })
	}
	return rows
}

func (x *experimentScreens) limitRows() []limitRow {
	rows := slices.Clone(tryLimits)
	if r := x.rep(); r != nil && r.from.Answers.LimitMinutes > 0 && !slices.ContainsFunc(rows, func(c limitRow) bool { return c.minutes == r.from.Answers.LimitMinutes }) {
		rows = append(rows, limitRow{minutesWords(r.from.Answers.LimitMinutes), "as before", r.from.Answers.LimitMinutes})
		slices.SortFunc(rows, func(a, b limitRow) int { return a.minutes - b.minutes })
	}
	return rows
}

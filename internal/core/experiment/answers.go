// Package experiment is the model comparison a person starts from one command
// (itd-2612141509467149): the answers its screens ask for, held in one plain
// value, and the one act that turns them into a recorded and launched model
// matrix (core/matrix) in a lab of its own (core/lab). It draws nothing and
// asks nothing: a front door fills an answers in, shows what prepare returns
// and, on the person's yes, calls start. No name is exported until a front
// door calls it.
package experiment

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/matrix"
)

// build is what the experiment is to build.
type build string

const (
	buildIssues  build = "issues"
	buildIntents build = "intents"
	buildBoth    build = "both"
)

// pick is how the work is chosen: at random among the sizes ticked, as an
// earlier experiment had it, or by the person.
type pick string

const (
	pickRandom pick = "random"
	pickRepeat pick = "repeat"
	pickManual pick = "manual"
)

// size is how large an item of work is.
type size string

const (
	sizeSmall  size = "small"
	sizeMedium size = "medium"
	sizeLarge  size = "large"
)

// kind is which record an item of work is.
type kind string

const (
	kindIssue  kind = "issue"
	kindIntent kind = "intent"
)

// localMode is how two or more local builders run.
type localMode string

const (
	localOneAtATime localMode = "one_at_a_time"
	localCombined   localMode = "combined"
)

// item is one piece of work every builder tries.
type item struct {
	Kind kind
	ID   string
}

// modelAnswer is one model chosen for a role. Level belongs to the role, so a
// model that builds and reviews has one for each; it is empty where none was
// chosen, and the model then runs as its route does by itself. CostPerCopy is
// the person's own price for one copy, nil where they set none.
type modelAnswer struct {
	// Runner is the harness that runs the model, and Model its route through
	// it, <provider>/<model>.
	Runner, Model string
	Level         string
	CostPerCopy   *matrix.Money
}

// quoted is an answer as an error repeats it: quoted, so it never reads as the
// error's own words, and clipped.
func quoted[T ~string](answer T) string {
	const most = 80
	s := string(answer)
	if len(s) > most {
		cut := most
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		s = s[:cut] + "…"
	}
	return strconv.Quote(s)
}

// answers is everything the screens ask. Going back keeps what was answered,
// so a value given on a path no longer taken (the sizes of a random pick, once
// the work is picked by hand) may still be here: check holds it to plain text
// and nothing else reads it.
type answers struct {
	Build build
	Pick  pick
	// Sizes and Count are a random pick's: the sizes it may take from, and
	// how many items it was to take.
	Sizes []size
	Count int
	// Earlier is the run a repeat repeats.
	Earlier string
	// Commit is the commit to build from: empty for the one checked out, the
	// earlier run's on a repeat.
	Commit string
	// Work is the items chosen, whichever way they were.
	Work     []item
	Reviewer modelAnswer
	// NoReviews says no model can review on this machine, so the experiment
	// runs without one and Reviewer is empty. It is never a person's choice:
	// prepare refuses it where a model can.
	NoReviews bool
	Builders  []modelAnswer
	// Local is asked where two or more builders are local, and Metrics where
	// any is.
	Local   localMode
	Metrics []matrix.Metric
	// Tries is how many times each builder tries each item, and LimitMinutes
	// how long one try may run.
	Tries        int
	LimitMinutes int
}

// text is one answer that holds text, by the name its refusal gives it.
type text struct {
	name, value string
	optional    bool
}

func (a answers) texts() []text {
	out := []text{{name: "what to build", value: string(a.Build)}, {name: "how to pick", value: string(a.Pick)},
		{"the earlier experiment", a.Earlier, true}, {"the commit", a.Commit, true}, {"how local models run", string(a.Local), true}}
	for _, s := range a.Sizes {
		out = append(out, text{name: "the sizes", value: string(s)})
	}
	for _, w := range a.Work {
		out = append(out, text{name: "the work", value: string(w.Kind)}, text{name: "the work", value: w.ID})
	}
	for _, m := range a.Metrics {
		out = append(out, text{name: "the metrics", value: string(m)})
	}
	models := a.Builders
	if !a.NoReviews {
		models = append([]modelAnswer{a.Reviewer}, models...)
	}
	for _, m := range models {
		out = append(out, text{name: "a model's runner", value: m.Runner}, text{name: "a model", value: m.Model},
			text{"a model's thinking level", m.Level, true})
	}
	return out
}

// check refuses answers that make no experiment, on the answers alone: what
// the models' routes, the lab and the machine refuse is prepare's to find.
func (a answers) check() error {
	for _, t := range a.texts() {
		if t.optional && t.value == "" {
			continue
		}
		if !matrix.PlainWord(t.value) {
			return fmt.Errorf("the answer for %s is empty, too long or carries a control, bidirectional or zero-width character", t.name)
		}
	}
	if !slices.Contains([]build{buildIssues, buildIntents, buildBoth}, a.Build) {
		return fmt.Errorf("an experiment builds issues, intents or both, not %s", quoted(a.Build))
	}
	if err := a.checkPick(); err != nil {
		return err
	}
	if err := a.checkWork(); err != nil {
		return err
	}
	if len(a.Builders) < 2 {
		return errors.New("an experiment compares builders, so it takes at least two")
	}
	if a.NoReviews {
		if a.Reviewer != (modelAnswer{}) {
			return errors.New("an experiment without reviews names no reviewer")
		}
	} else if _, err := matrix.RunnerRoute(matrix.RoleReviewer, a.Reviewer.Runner, a.Reviewer.Model); err != nil {
		return fmt.Errorf("the reviewer: %w", err)
	}
	for i, m := range a.Builders {
		if _, err := matrix.RunnerRoute(matrix.RoleBuilder, m.Runner, m.Model); err != nil {
			return fmt.Errorf("a builder: %w", err)
		}
		if slices.ContainsFunc(a.Builders[:i], func(b modelAnswer) bool { return b.Runner == m.Runner && b.Model == m.Model }) {
			return fmt.Errorf("the builder %s is chosen twice", quoted(m.Model))
		}
	}
	switch a.Local {
	case "", localOneAtATime:
	case localCombined:
		return errors.New("local models run one at a time: several at once is not built")
	default:
		return fmt.Errorf("local models do not run %s", quoted(a.Local))
	}
	if a.Tries < 1 || a.Tries > matrix.MaxPilot {
		return fmt.Errorf("each builder tries each item 1 to %d times, not %d", matrix.MaxPilot, a.Tries)
	}
	return nil
}

// checkPick holds the answers only the chosen way of picking asks for.
func (a answers) checkPick() error {
	switch a.Pick {
	case pickManual:
	case pickRepeat:
		if a.Earlier == "" {
			return errors.New("a repeat names the earlier experiment it repeats")
		}
	case pickRandom:
		if len(a.Sizes) == 0 {
			return errors.New("a random pick takes from at least one size")
		}
		for _, s := range a.Sizes {
			if !slices.Contains([]size{sizeSmall, sizeMedium, sizeLarge}, s) {
				return fmt.Errorf("an item is small, medium or large, not %s", quoted(s))
			}
		}
		if len(a.Work) > a.Count {
			return fmt.Errorf("the answer to How many is %d, and the work is %d items", a.Count, len(a.Work))
		}
	default:
		return fmt.Errorf("work is picked at random, by repeating an experiment or by hand, not by %s", quoted(a.Pick))
	}
	return nil
}

// intentID and issueID are the shapes of an item's id. One that has its shape
// is safe to repeat as it stands.
var (
	intentID = regexp.MustCompile(`^itd-[0-9]{1,20}$`)
	issueID  = regexp.MustCompile(`^iss-[0-9]{1,20}$`)
)

// checkWork holds the items to what was to be built, each to its id's shape
// before anything repeats it.
func (a answers) checkWork() error {
	if len(a.Work) == 0 {
		return errors.New("an experiment builds at least one item")
	}
	for i, w := range a.Work {
		switch {
		case w.Kind != kindIssue && w.Kind != kindIntent:
			return fmt.Errorf("an item of work is an issue or an intent, not %s", quoted(w.Kind))
		case w.Kind == kindIntent && !intentID.MatchString(w.ID):
			return fmt.Errorf("an intent is named by its id, itd-<N>, not %s", quoted(w.ID))
		case w.Kind == kindIssue && !issueID.MatchString(w.ID):
			return fmt.Errorf("an issue is named by its id, iss-<N>, not %s", quoted(w.ID))
		}
		if slices.ContainsFunc(a.Work[:i], func(o item) bool { return o.ID == w.ID }) {
			return fmt.Errorf("the work names %s twice", w.ID)
		}
		switch {
		case w.Kind == kindIntent && a.Build == buildIssues:
			return fmt.Errorf("the experiment builds Issues, and %s is an intent", w.ID)
		case w.Kind == kindIssue && a.Build == buildIntents:
			return fmt.Errorf("the experiment builds Intents, and %s is an issue", w.ID)
		}
		if err := matrix.TakesWork(w.ID); err != nil {
			return fmt.Errorf("%s is an %s, and %w", w.ID, w.Kind, err)
		}
	}
	return nil
}

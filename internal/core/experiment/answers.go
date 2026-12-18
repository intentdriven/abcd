// Package experiment is the model comparison a person starts from one command
// (itd-2612141509467149): the answers its screens ask for, held in one plain
// value, and the one act that turns them into a recorded and launched model
// matrix (core/matrix) in a lab of its own (core/lab). It draws nothing and
// asks nothing: a front door fills an Answers in, shows what Prepare returns
// and, on the person's yes, calls Start. What no front door asks for yet, the
// Random and Repeat picks and local models at once, stays unexported.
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

// Build is what the experiment is to build.
type Build string

const (
	BuildIssues  Build = "issues"
	BuildIntents Build = "intents"
	BuildBoth    Build = "both"
)

// Pick is how the work is chosen: at random among the sizes ticked, as an
// earlier experiment had it, or by the person.
type Pick string

const (
	PickRandom Pick = "random"
	PickRepeat Pick = "repeat"
	PickManual Pick = "manual"
)

// Size is how large an item of work is.
type Size string

const (
	SizeSmall  Size = "small"
	SizeMedium Size = "medium"
	SizeLarge  Size = "large"
)

// Kind is which record an item of work is.
type Kind string

const (
	KindIssue  Kind = "issue"
	KindIntent Kind = "intent"
)

// LocalMode is how two or more local builders run.
type LocalMode string

const (
	LocalOneAtATime LocalMode = "one_at_a_time"
	localCombined   LocalMode = "combined"
)

// Item is one piece of work every builder tries.
type Item struct {
	Kind Kind
	ID   string
}

// ModelAnswer is one model chosen for a role. Level belongs to the role, so a
// model that builds and reviews has one for each; it is empty where none was
// chosen, and the model then runs as its route does by itself. CostPerCopy is
// the person's own price for one copy, nil where they set none.
type ModelAnswer struct {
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

// Answers is everything the screens ask. Going back keeps what was answered,
// so a value given on a path no longer taken (the sizes of a random pick, once
// the work is picked by hand) may still be here: check holds it to plain text
// and nothing else reads it.
type Answers struct {
	Build Build
	Pick  Pick
	// Sizes and Count are a random pick's: the sizes it may take from, and
	// how many items it was to take.
	Sizes []Size
	Count int
	// Earlier is the run a repeat repeats.
	Earlier string
	// Commit is the commit to build from: empty for the one checked out, the
	// earlier run's on a repeat.
	Commit string
	// Work is the items chosen, whichever way they were.
	Work []Item
	// Hidden is the hidden tests of the items that had some in the earlier run
	// a repeat repeats, by the item's id.
	Hidden map[string]HiddenTests
	// Reviewer reads every try.
	Reviewer ModelAnswer
	// NoReviews says no model can review on this machine, so the experiment
	// runs without one and Reviewer is empty. It is never a person's choice:
	// Prepare refuses it where a model can.
	NoReviews bool
	Builders  []ModelAnswer
	// Local is asked where two or more builders are local, and Metrics where
	// any is.
	Local   LocalMode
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

func (a Answers) texts() []text {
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
	for _, m := range append(a.reviewers(), a.Builders...) {
		out = append(out, text{name: "a model's runner", value: m.Runner}, text{name: "a model", value: m.Model},
			text{"a model's thinking level", m.Level, true})
	}
	return out
}

// reviewers is the reviewer chosen, none where the experiment has no reviews.
func (a Answers) reviewers() []ModelAnswer {
	if a.NoReviews {
		return nil
	}
	return []ModelAnswer{a.Reviewer}
}

// check refuses answers that make no experiment, on the answers alone: what
// the models' routes, the lab and the machine refuse is Prepare's to find.
func (a Answers) check() error {
	for _, t := range a.texts() {
		if t.optional && t.value == "" {
			continue
		}
		if !matrix.PlainWord(t.value) {
			return fmt.Errorf("the answer for %s is empty, too long or carries a control, bidirectional or zero-width character", t.name)
		}
	}
	if !slices.Contains([]Build{BuildIssues, BuildIntents, BuildBoth}, a.Build) {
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
	if a.NoReviews && a.Reviewer != (ModelAnswer{}) {
		return errors.New("an experiment without reviews names no reviewer")
	}
	for _, m := range a.reviewers() {
		if _, err := matrix.RunnerRoute(matrix.RoleReviewer, m.Runner, m.Model); err != nil {
			return fmt.Errorf("the reviewer: %w", err)
		}
	}
	for i, m := range a.Builders {
		if _, err := matrix.RunnerRoute(matrix.RoleBuilder, m.Runner, m.Model); err != nil {
			return fmt.Errorf("a builder: %w", err)
		}
		if slices.ContainsFunc(a.Builders[:i], func(b ModelAnswer) bool { return b.Runner == m.Runner && b.Model == m.Model }) {
			return fmt.Errorf("the builder %s is chosen twice", quoted(m.Model))
		}
	}
	switch a.Local {
	case "", LocalOneAtATime:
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
func (a Answers) checkPick() error {
	switch a.Pick {
	case PickManual:
	case PickRepeat:
		if a.Earlier == "" {
			return errors.New("a repeat names the earlier experiment it repeats")
		}
	case PickRandom:
		if len(a.Sizes) == 0 {
			return errors.New("a random pick takes from at least one size")
		}
		for _, s := range a.Sizes {
			if !slices.Contains([]Size{SizeSmall, SizeMedium, SizeLarge}, s) {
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
func (a Answers) checkWork() error {
	if len(a.Work) == 0 {
		return errors.New("an experiment builds at least one item")
	}
	for id := range a.Hidden {
		if !slices.ContainsFunc(a.Work, func(w Item) bool { return w.ID == id }) {
			return fmt.Errorf("hidden tests are named for %s, which is no item of the work", quoted(id))
		}
	}
	for i, w := range a.Work {
		switch {
		case w.Kind != KindIssue && w.Kind != KindIntent:
			return fmt.Errorf("an item of work is an issue or an intent, not %s", quoted(w.Kind))
		case w.Kind == KindIntent && !intentID.MatchString(w.ID):
			return fmt.Errorf("an intent is named by its id, itd-<N>, not %s", quoted(w.ID))
		case w.Kind == KindIssue && !issueID.MatchString(w.ID):
			return fmt.Errorf("an issue is named by its id, iss-<N>, not %s", quoted(w.ID))
		}
		if slices.ContainsFunc(a.Work[:i], func(o Item) bool { return o.ID == w.ID }) {
			return fmt.Errorf("the work names %s twice", w.ID)
		}
		switch {
		case w.Kind == KindIntent && a.Build == BuildIssues:
			return fmt.Errorf("the experiment builds Issues, and %s is an intent", w.ID)
		case w.Kind == KindIssue && a.Build == BuildIntents:
			return fmt.Errorf("the experiment builds Intents, and %s is an issue", w.ID)
		}
		if err := matrix.TakesWork(w.ID); err != nil {
			return fmt.Errorf("%s is an %s, and %w", w.ID, w.Kind, err)
		}
	}
	return nil
}

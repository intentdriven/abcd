package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/experiment"
)

// The Random path's questions' titles.
const (
	asksSizes = "Which sizes may it pick from?"
	asksCount = "How many should it pick?"
)

// The ids of the world's intents by size: one of each, and one with no size.
const (
	smallItem  = "itd-2612130913387452"
	mediumItem = "itd-2612141519352628"
	largeItem  = "itd-2612141519367751"
	sizeless   = "itd-2612141519373071"
)

// toSizes answers Build and chooses Random, and waits for the Sizes step.
func (s *experimentSession) toSizes() {
	s.t.Helper()
	s.asks(asksBuild)
	s.presses(typeEnter)
	s.asks(asksPick)
	s.presses(typeEnter)
	s.asks(asksSizes)
}

// fromReviewerOn answers the Reviewer and Builders steps and those after, one
// try each, and waits for the Start screen.
func (s *experimentSession) fromReviewerOn() {
	s.t.Helper()
	s.asks(asksReviewer)
	s.presses(typeEnter)
	s.asks(asksBuilders)
	s.presses(append(slices.Clone(twoPriced), typeEnter)...)
	s.fromTries()
}

// The Random path asks the sizes with the number ready of each, then how many,
// offering no number above what is ready, and its plan names the items drawn:
// ready ones of the sizes ticked and never one with no size. The run is
// recorded with those items, and its report names them.
func TestTheRandomPathDrawsOnlyReadyItemsOfTheTickedSizes(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toSizes()
	s.pictured("sizes-80")
	s.presses(typeEnter)
	s.pictured("sizes-refused-80")
	s.presses(" ", typeDown, " ", typeEnter)
	s.asks(asksCount)
	s.pictured("count-80")
	if got := s.sees(); strings.Contains(got, "3  ") || strings.Contains(got, "5  ") {
		t.Errorf("a number above the two items ready is offered:\n%s", got)
	}
	s.presses(typeDown, typeEnter)
	s.fromReviewerOn()
	plan := s.sees()
	s.pictured("start-random-80")
	for _, id := range []string{smallItem, mediumItem} {
		if !strings.Contains(plan, id) {
			t.Errorf("the plan does not name %s, which is drawn:\n%s", id, plan)
		}
	}
	for _, id := range []string{largeItem, sizeless} {
		if strings.Contains(plan, id) {
			t.Errorf("the plan names %s, which is not drawn:\n%s", id, plan)
		}
	}
	s.presses("y")
	s.exitsWith(0)
	t.Setenv("HOME", w.home)
	rep, err := experiment.ReadReport(w.repo, "")
	if err != nil {
		t.Fatal(err)
	}
	var tasks []string
	for _, c := range rep.Checks {
		tasks = append(tasks, c.Task)
	}
	slices.Sort(tasks)
	if !slices.Equal(tasks, []string{smallItem, mediumItem}) {
		t.Errorf("the report names %v; want the two items drawn", tasks)
	}
}

// An item with no size is never drawn: with every size ticked and three asked
// for, the three that have one are the draw.
func TestAnItemOfNoSizeIsNeverDrawnOnTheScreens(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toSizes()
	s.presses(" ", typeDown, " ", typeDown, " ", typeEnter)
	s.asks(asksCount)
	s.presses(typeDown, typeDown, typeEnter) // 3, the last number on offer
	s.fromReviewerOn()
	plan := s.sees()
	for _, id := range []string{smallItem, mediumItem, largeItem} {
		if !strings.Contains(plan, id) {
			t.Errorf("the plan does not name %s:\n%s", id, plan)
		}
	}
	if strings.Contains(plan, sizeless) {
		t.Errorf("the plan names the item of no size:\n%s", plan)
	}
}

// Going back and changing the sizes draws again; going forward with them as
// they were does not. The draw is made from what is ready of the sizes ticked.
func TestTheDrawIsMadeOnceForWhatItIsMadeFrom(t *testing.T) {
	var rows []experiment.WorkRow
	for i, size := range []experiment.Size{experiment.SizeSmall, experiment.SizeMedium} {
		for j := range 12 {
			id := "itd-" + string(rune('1'+i)) + strings.Repeat("0", j)
			rows = append(rows, experiment.WorkRow{Item: experiment.Item{Kind: experiment.KindIntent, ID: id}, Size: size})
		}
	}
	x := &experimentScreens{answer: map[string]stepAnswer{}, work: rows, commit: "c"}
	given := func(values ...string) stepAnswer { return stepAnswer{chosen: values, given: true} }
	x.answer[expSizes], x.answer[expCount] = given("small", "medium"), given("5")
	first, err := x.draw(experiment.BuildIntents)
	if err != nil || len(first) != 5 {
		t.Fatalf("the draw = %v (%v)", first, err)
	}
	for range 50 {
		again, err := x.draw(experiment.BuildIntents)
		if err != nil || !slices.Equal(first, again) {
			t.Fatalf("going forward unchanged draws %v, then %v (%v)", first, again, err)
		}
	}
	x.answer[expSizes] = given("medium")
	second, err := x.draw(experiment.BuildIntents)
	if err != nil || len(second) != 5 {
		t.Fatalf("the draw of the medium items = %v (%v)", second, err)
	}
	for _, it := range second {
		if !strings.HasPrefix(it.ID, "itd-2") {
			t.Errorf("a draw from the medium items holds %s", it.ID)
		}
	}
	x.answer[expCount] = given("3")
	if third, err := x.draw(experiment.BuildIntents); err != nil || len(third) != 3 {
		t.Errorf("a draw of three after the number changed = %v (%v)", third, err)
	}
}

// The two steps of the Random path at 40 columns, with no colour and in plain
// text, against their stored pictures.
func TestTheRandomStepsAreDrawnNarrowAndPlain(t *testing.T) {
	for _, look := range []struct {
		name string
		cols int
		env  []string
	}{
		{"40", 40, nil},
		{"plain", 80, []string{"NO_COLOR=1"}},
		{"ascii", 80, []string{"NO_COLOR=1", "LANG=C"}},
	} {
		t.Run(look.name, func(t *testing.T) {
			w := newExperimentWorld(t)
			s := w.start(t, look.cols, 70, look.env...)
			s.toSizes()
			s.presses(typeEnter)
			s.pictured("sizes-refused-" + look.name)
			s.presses(" ", typeDown, " ")
			s.pictured("sizes-" + look.name)
			if n := s.screen().Wrapped(); n != 0 {
				t.Errorf("%d rows of the Sizes step run into the window's edge", n)
			}
			s.presses(typeEnter)
			s.asks(asksCount)
			s.pictured("count-" + look.name)
			if n := s.screen().Wrapped(); n != 0 {
				t.Errorf("%d rows of the How many step run into the window's edge", n)
			}
			if look.name == "ascii" {
				for _, r := range strings.Join(s.screen().Rows(), "") {
					if r > 0x7e {
						t.Errorf("the plain-text screen holds %q", r)
					}
				}
			}
		})
	}
}

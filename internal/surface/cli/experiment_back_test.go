package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/experiment"
)

// drawn waits for the next question, whatever the window's width breaks its
// title into.
func (s *experimentSession) drawn() {
	s.t.Helper()
	s.at = s.pty.WaitFor(s.t, s.at, enterReadyMarker, experimentWait)
}

// sees is the window as a picture.
func (s *experimentSession) sees() string {
	s.t.Helper()
	return picture(s.t, s.screen())
}

// ESC from the Start screen back to the first question and ENTER at each
// forward again change no answer, no cursor row and no tick: every screen is
// the one left. Going back clears away the lab the plan was made in, and the
// plan shown again has one of its own.
func TestGoingBackAndForwardChangesNoAnswer(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	var left []string
	answer := func(keys ...string) {
		s.drawn()
		s.presses(keys...)
		left = append(left, s.sees())
		s.presses(typeEnter)
	}
	answer()                                                   // Build
	answer(typeDown, typeDown)                                 // Pick: Manual
	answer(" ", typeDown, typeDown, " ", typeDown)             // Work: the cursor on a row with no tick
	answer(typeUp, " ", typeDown)                              // Reviewer: and here
	answer(append(slices.Clone(twoPriced), typeUp, typeUp)...) // Builders: and here
	answer(typeRight)                                          // Thinking: the reviewer's level
	answer(typeUp)                                             // Tries
	answer(typeDown, typeDown)                                 // Time
	s.drawn()
	plan := s.sees()
	if labs, _ := w.labs(t); len(labs) != 1 {
		t.Fatalf("the Start screen stands on the labs %v", labs)
	}
	// Later steps keep their answers in the tree, so a question gone back to is
	// held to its own part of the screen.
	question := func(p string) string {
		_, q, ok := strings.Cut(p, "\n\n  «bold»")
		if !ok {
			t.Fatalf("no question is on the screen:\n%s", p)
		}
		return q
	}
	for i := len(left) - 1; i >= 0; i-- {
		s.presses(typeEsc)
		s.drawn()
		if got := s.sees(); question(got) != question(left[i]) {
			t.Errorf("going back, the question is\n%s\nwant as it was left\n%s", got, left[i])
		}
		if i == len(left)-1 {
			w.nothingLeft(t, 1)
		}
	}
	for i := range left {
		if got := s.sees(); question(got) != question(left[i]) {
			t.Errorf("going forward, the question is\n%s\nwant as it was left\n%s", got, left[i])
		}
		s.presses(typeEnter)
		s.drawn()
	}
	if got := s.sees(); got != plan {
		t.Errorf("the plan is now\n%s\nwant\n%s", got, plan)
	}
	for range left {
		s.presses(typeEsc)
		s.drawn()
	}
	s.presses(typeEsc)
	s.exitsWith(0)
	if rows := s.screen().Rows(); !slices.Equal(rows, []string{"  nothing was started"}) {
		t.Errorf("ESC at the first question leaves %q", rows)
	}
	w.nothingLeft(t, 2)
}

// A tick made and a cursor moved before ESC are there when the step is asked
// again, though it was never answered.
func TestAStepLeftUnansweredKeepsItsTicks(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.drawn()
	s.presses(typeEnter)
	s.drawn()
	s.presses(pickManual...)
	s.drawn()
	s.presses(typeDown, " ", typeDown)
	was := s.sees()
	s.presses(typeEsc)
	s.drawn()
	if got := s.sees(); !strings.Contains(got, "├─ Work       ·") {
		t.Errorf("a step that was never answered has a value:\n%s", got)
	}
	s.presses(typeEnter)
	s.drawn()
	if got := s.sees(); got != was {
		t.Errorf("the question is\n%s\nwant as it was left\n%s", got, was)
	}
}

// Each wrong submit draws its one red line above the question and loses no
// tick, however often it is made, and a right one goes on.
func TestAWrongSubmitDrawsOneRedLineAndLosesNoTick(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.asks(asksBuild)
	s.presses(typeEnter)
	s.asks(asksPick)
	s.presses(pickManual...)
	s.asks(asksWork)
	s.presses(typeEnter, typeEnter)
	s.pictured("work-refused-80")
	s.presses(" ", typeEnter)
	s.asks(asksReviewer)
	s.presses(typeEnter)
	s.asks(asksBuilders)
	s.presses(typeDown, " ", typeEnter, typeEnter)
	s.pictured("builders-refused-80")
	s.presses(typeDown, typeDown, " ", typeEnter)
	s.asks(asksThinking)
	s.presses(typeEnter)
	s.asks(asksTries)
	if got := s.sees(); strings.Contains(got, "«red»") {
		t.Errorf("the red line outlives its question:\n%s", got)
	}
}

// Building another kind of work drops what it no longer covers from the Work
// step, ticks and cursor, and nothing else; building all of them drops nothing.
func TestAnotherBuildDropsOnlyTheWorkItNoLongerCovers(t *testing.T) {
	for _, tc := range []struct {
		build experiment.Build
		want  []string
		shown string
	}{
		{experiment.BuildIntents, []string{"itd-2", "itd-3"}, "2 picked"},
		{experiment.BuildIssues, []string{"iss-1"}, "1 picked"},
		{experiment.BuildBoth, []string{"iss-1", "itd-2", "itd-3"}, "3 picked"},
	} {
		row := func(k experiment.Kind, id string) experiment.WorkRow {
			return experiment.WorkRow{Item: experiment.Item{Kind: k, ID: id}}
		}
		x := &experimentScreens{answer: map[string]stepAnswer{}, work: []experiment.WorkRow{
			row(experiment.KindIssue, "iss-1"), row(experiment.KindIntent, "itd-2"), row(experiment.KindIntent, "itd-3")}}
		given := func(values ...string) stepAnswer { return stepAnswer{chosen: values, at: values[0], given: true} }
		x.answer[expBuild] = given(string(experiment.BuildBoth))
		x.answer[expWork] = given("iss-1", "itd-2", "itd-3")
		for _, step := range []string{expPick, expBuilders, expTries, expTime} {
			x.answer[step] = given("kept")
		}
		x.keep(expBuild, stepAnswer{chosen: []string{string(tc.build)}, at: string(tc.build), given: true})
		if got := x.answer[expWork].chosen; !slices.Equal(got, tc.want) || x.shown(expWork) != tc.shown {
			t.Errorf("building %s leaves the work %v (%q); want %v (%q)", tc.build, got, x.shown(expWork), tc.want, tc.shown)
		}
		for _, step := range []string{expPick, expBuilders, expTries, expTime} {
			if got := x.answer[step]; !got.given || !slices.Equal(got.chosen, []string{"kept"}) {
				t.Errorf("building %s changes the %s step to %+v", tc.build, step, got)
			}
		}
	}
}

// Every screen of the path, in a window of 40 columns, with no colour, and in
// a locale with no Unicode, against its stored picture. No row of a narrow
// window is cut or wrapped by the terminal.
func TestEveryExperimentScreenIsDrawnNarrowAndPlain(t *testing.T) {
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
			screen := func(name string, keys ...string) {
				s.drawn()
				s.presses(keys...)
				s.pictured(name + "-" + look.name)
				if n := s.screen().Wrapped(); n != 0 {
					t.Errorf("%d rows of the %s screen run into the window's edge", n, name)
				}
			}
			screen("build")
			s.presses(typeEnter)
			screen("pick")
			s.presses(pickManual...)
			screen("work-refused", typeEnter)
			s.presses(" ", typeDown, " ")
			s.pictured("work-" + look.name)
			s.presses(typeEnter)
			screen("reviewer")
			s.presses(typeEnter)
			screen("builders", twoPriced...)
			s.presses(typeEnter)
			screen("thinking")
			s.presses(typeEnter)
			screen("tries")
			s.presses(typeUp, typeEnter)
			screen("time")
			s.presses(typeEnter)
			screen("start")
			s.presses("y")
			s.exitsWith(0)
			// The Run line is whole, whatever the window, so it can be copied.
			s.pictured("end-" + look.name)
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

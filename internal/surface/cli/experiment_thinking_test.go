package cli

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// toThinking answers the questions up to the Thinking step on the Manual path
// with the two priced builders ticked.
func (s *experimentSession) toThinking() {
	s.t.Helper()
	s.toBuilders()
	s.presses(append(slices.Clone(twoPriced), typeEnter)...)
	s.asks(asksThinking)
}

// levelsOf is the levels each cell of the run recorded was set to, by its model.
func levelsOf(t *testing.T, w experimentWorld) map[string]string {
	t.Helper()
	decl := w.declarations(t)
	d := decl[len(decl)-1]
	out := map[string]string{}
	for _, c := range append(slices.Clone(d.Builders), d.Reviewers...) {
		_, model, _ := strings.Cut(c.Route, "@")
		out[model] = d.Experiment.Levels[c.ID]
	}
	return out
}

// Each model starts on the level its role asks, the reviewer high and a builder
// medium; the tree says they are set per model and the plan says what they come to,
// and the run records each cell at the level asked.
func TestTheThinkingStepStartsEachModelOnItsRolesLevel(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toThinking()
	got := s.sees()
	for _, want := range []string{"claude-opus-5-5 (reviewer)   ‹ high ›", "vendor/model (builder)", "medium", "«bold»←→ «grey»level   «bold»ENTER «grey»done"} {
		if !strings.Contains(got, want) {
			t.Errorf("the Thinking step lacks %q:\n%s", want, got)
		}
	}
	s.presses(typeEnter)
	s.asks(asksTries)
	if got := s.sees(); !strings.Contains(got, "Thinking   set per model") {
		t.Errorf("the tree says\n%s\nwant Thinking set per model", got)
	}
	s.presses(typeUp, typeEnter)
	s.asks(asksTime)
	s.presses(typeEnter)
	s.asks(asksStart)
	if got := s.sees(); !strings.Contains(got, "Thinking") || !strings.Contains(got, "reviewer high, builders medium") {
		t.Errorf("the plan says\n%s\nwant reviewer high, builders medium", got)
	}
	s.pictured("start-thinking-80")
	s.presses("y")
	s.exitsWith(0)
	got2 := levelsOf(t, w)
	if got2["anthropic/claude-opus-5-5"] != "high" || got2["openrouter/vendor/model"] != "medium" || got2["openrouter/vendor/other"] != "medium" {
		t.Errorf("the cells were set to %v; want the reviewer high and each builder medium", got2)
	}
}

// LEFT and RIGHT reach only the levels the model's route takes, and wrap: an
// OpenRouter or Claude model the five efforts, and a local model on an Ollama
// that cannot turn thinking on only off, which no arrow changes.
func TestTheArrowsReachOnlyTheLevelsTheRouteTakes(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toBuilders()
	s.presses(append(slices.Clone(localAndPriced), typeEnter)...)
	s.asks(asksMetrics)
	s.presses(typeEnter)
	s.asks(asksThinking)
	var seen []string
	for range 6 {
		s.presses(typeRight)
		for _, l := range []string{"low", "medium", "high", "xhigh", "max"} {
			if strings.Contains(s.sees(), "‹ "+l+" ›") {
				seen = append(seen, l)
			}
		}
	}
	if want := []string{"xhigh", "max", "low", "medium", "high", "xhigh"}; !slices.Equal(seen, want) {
		t.Errorf("RIGHT six times from high reaches %v, want %v", seen, want)
	}
	s.presses(typeLeft)
	if got := s.sees(); !strings.Contains(got, "‹ high ›") {
		t.Errorf("LEFT goes back one:\n%s", got)
	}
	// The local builder's route takes off alone: the arrows leave it there.
	s.presses(typeDown, typeRight, typeLeft)
	got := s.sees()
	if !strings.Contains(got, "Ornith-1.0-35B (builder)     ‹ off ›") {
		t.Errorf("a local model whose server cannot turn thinking on is\n%s\nwant it at off, whatever is pressed", got)
	}
}

// tickRows ticks the rows of the list on screen whose label holds each name, in
// the order they stand, by walking the cursor down from the top.
func (s *experimentSession) tickRows(names ...string) {
	s.t.Helper()
	cursor := func() string {
		for _, ln := range strings.Split(s.sees(), "\n") {
			if strings.Contains(ln, "›") && !strings.Contains(ln, "├") {
				return ln
			}
		}
		return ""
	}
	for step := 0; step < 14 && len(names) > 0; step++ {
		if strings.Contains(cursor(), names[0]) {
			s.presses(" ")
			names = names[1:]
		}
		s.presses(typeDown)
	}
	if len(names) > 0 {
		s.t.Fatalf("no row holds %v; the screen is\n%s", names, s.sees())
	}
}

// A model with no thinking control says so and the arrows pass it over; a list of
// models with none at all still takes ENTER, and the run sets no level for them.
func TestAModelWithNoThinkingControlIsSkippedAndAListOfNoneTakesEnter(t *testing.T) {
	w := newExperimentWorld(t)
	other := strings.Replace(noReviewerConfig, `"local":`, `"xai":{"base_url":"https://api.x.ai/v1","key":"xai","models":["grok-2","grok-1"]},
"local":`, 1)
	other = strings.Replace(other, `"openrouter/vendor/model"`, `"xai/grok-2":{"amount":0.02,"unit":"usd"},"xai/grok-1":{"amount":0.01,"unit":"usd"},"openrouter/vendor/model"`, 1)
	w.configure(t, other)
	if _, err := credential.Set(w.home, "xai", credential.Choice{Home: credential.HomeABCD, Value: testsecret.Synthetic(973, 40)}); err != nil {
		t.Fatal(err)
	}
	s := w.start(t, 80, 40)
	s.asks(asksBuild)
	s.presses(typeEnter)
	s.asks(asksPick)
	s.presses(pickManual...)
	s.asks(asksWork)
	s.presses(" ", typeEnter)
	s.asks(asksReviewer)
	s.presses(" ", typeDown, typeEnter)
	s.asks(asksBuilders)
	s.tickRows("grok-2", "grok-1")
	s.presses(typeEnter)
	s.asks(asksThinking)
	s.pictured("thinking-none-80")
	got := s.sees()
	if strings.Count(got, "not available") != 2 || strings.Contains(got, "‹") {
		t.Errorf("two models with no control are\n%s\nwant both not available and no arrows", got)
	}
	s.presses(typeDown, typeRight, typeLeft, typeUp)
	s.presses(typeEnter)
	s.fromTriesAfterThinking()
	if got := s.sees(); !strings.Contains(got, "none to set") {
		t.Errorf("the plan says\n%s\nwant none to set", got)
	}
	s.presses("y")
	s.exitsWith(0)
	for model, level := range levelsOf(t, w) {
		if level != "" {
			t.Errorf("%s was set to %q; want no level", model, level)
		}
	}
}

// Levels set, and the row the cursor was on, are there when the step is asked
// again after ESC to the step before and ENTER forward.
func TestTheLevelsSurviveEscapeAndGoingBack(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toThinking()
	s.presses(typeRight, typeDown, typeRight)
	was := s.sees()
	if !strings.Contains(was, "(reviewer)   «yellow»") && !strings.Contains(was, "xhigh") {
		t.Fatalf("the levels were not set:\n%s", was)
	}
	s.presses(typeEsc)
	s.asks(asksBuilders)
	s.presses(typeEnter)
	s.asks(asksThinking)
	if got := s.sees(); got != was {
		t.Errorf("after going back and forward the step is\n%s\nwant as it was left\n%s", got, was)
	}
	s.presses(typeEnter)
	s.fromTriesAfterThinking()
	s.presses("y")
	s.exitsWith(0)
	got := levelsOf(t, w)
	if got["anthropic/claude-opus-5-5"] != "xhigh" || got["openrouter/vendor/model"] != "high" || got["openrouter/vendor/other"] != "medium" {
		t.Errorf("the cells were set to %v; want xhigh, high and medium", got)
	}
}

// A repeat starts the Thinking step from the earlier run's levels, and ENTER
// through it records them again.
func TestARepeatStartsFromTheEarlierRunsLevels(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toThinking()
	s.presses(typeRight, typeRight, typeDown, typeRight)
	s.presses(typeEnter)
	s.fromTriesAfterThinking()
	s.presses("y")
	s.exitsWith(0)
	was := levelsOf(t, w)
	if was["anthropic/claude-opus-5-5"] != "max" || was["openrouter/vendor/model"] != "high" {
		t.Fatalf("the earlier run was set to %v; want max and high", was)
	}

	s = w.start(t, 80, 40)
	s.toEarlier()
	s.presses(typeEnter)
	s.asks(asksBuilders)
	s.presses(typeEnter)
	s.asks(asksThinking)
	s.pictured("thinking-repeat-80")
	got := s.sees()
	if !strings.Contains(got, "‹ max ›") || !strings.Contains(got, "vendor/model (builder)       high") || !strings.Contains(got, "vendor/other (builder)       medium") {
		t.Errorf("the repeat's Thinking step is\n%s\nwant the earlier levels", got)
	}
	s.presses(typeEnter)
	s.fromTriesAfterThinking()
	s.presses("y")
	s.exitsWith(0)
	if now := levelsOf(t, w); !maps.Equal(now, was) {
		t.Errorf("the repeat was set to %v; want %v", now, was)
	}
}

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/matrix"
)

// The Repeat path's question's title.
const asksEarlier = "Which experiment should it repeat?"

// earlierRun makes and finishes one experiment: the first item, the two priced
// builders, and the Tries and Time steps answered by the keys given.
func (w experimentWorld) earlierRun(t *testing.T, tries, limit []string) {
	t.Helper()
	s := w.start(t, 80, 40)
	s.toBuilders()
	s.presses(append(slices.Clone(twoPriced), typeEnter)...)
	s.asks(asksThinking)
	s.presses(typeEnter)
	s.asks(asksTries)
	s.presses(append(slices.Clone(tries), typeEnter)...)
	s.asks(asksTime)
	s.presses(append(slices.Clone(limit), typeEnter)...)
	s.asks(asksStart)
	s.presses("y")
	s.exitsWith(0)
}

// toEarlier answers Build and chooses Repeat, and waits for the Earlier step.
func (s *experimentSession) toEarlier() {
	s.t.Helper()
	s.asks(asksBuild)
	s.presses(typeEnter)
	s.asks(asksPick)
	s.presses(typeDown, typeEnter)
	s.asks(asksEarlier)
}

// declarations is the declaration of each run recorded in the world's labs.
func (w experimentWorld) declarations(t *testing.T) []matrix.Declaration {
	t.Helper()
	var out []matrix.Declaration
	_, runs := w.labs(t)
	slices.Sort(runs)
	for _, r := range runs {
		raw, err := os.ReadFile(filepath.Join(r, "declaration.json"))
		if err != nil {
			t.Fatal(err)
		}
		var d matrix.Declaration
		if err := json.Unmarshal(raw, &d); err != nil {
			t.Fatal(err)
		}
		out = append(out, d)
	}
	return out
}

// Repeating lists the earlier runs newest first, each by its date and limit with
// what it was in grey, skips the Reviewer step and says so in the tree, shows
// every other step filled in from the run, and records the same declaration with
// ENTER at each: a second run at one commit starts.
func TestRepeatingAnEarlierRunEnterThroughRecordsTheSameDeclaration(t *testing.T) {
	w := newExperimentWorld(t)
	w.earlierRun(t, []string{typeUp}, nil)
	w.earlierRun(t, nil, []string{typeDown})
	s := w.start(t, 80, 40)
	s.toEarlier()
	s.pictured("earlier-80")
	s.presses(typeEnter)
	s.asks(asksBuilders)
	s.pictured("builders-repeat-80")
	s.presses(typeEnter)
	s.asks(asksThinking)
	s.presses(typeEnter)
	s.asks(asksTries)
	s.pictured("tries-repeat-80")
	s.presses(typeEnter)
	s.asks(asksTime)
	s.pictured("time-repeat-80")
	s.presses(typeEnter)
	s.asks(asksStart)
	s.pictured("start-repeat-80")
	s.presses("y")
	s.exitsWith(0)
	decl := w.declarations(t)
	if len(decl) != 3 {
		t.Fatalf("%d runs are recorded; want the two earlier ones and the repeat", len(decl))
	}
	for i := range decl {
		decl[i].Name = ""
	}
	// The repeat is of the newest run, which had 3 tries and 90 min: two of the
	// three declarations are those, and they are the same.
	var same []matrix.Declaration
	for _, d := range decl {
		if d.Repeats.Pilot == 3 && d.Experiment.LimitMinutes == 90 {
			same = append(same, d)
		}
	}
	if len(same) != 2 {
		t.Fatalf("%d declarations have 3 tries and 90 min; want the run's and its repeat", len(same))
	}
	if string(mustMarshal(t, same[0])) != string(mustMarshal(t, same[1])) {
		t.Errorf("the repeat declares\n%s\nwant the run's\n%s", mustMarshal(t, same[1]), mustMarshal(t, same[0]))
	}
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Another builder changes only the builders: the work, reviewer, tries and
// limit stay those of the earlier run.
func TestRepeatingWithAnotherBuilderChangesOnlyTheBuilders(t *testing.T) {
	w := newExperimentWorld(t)
	w.earlierRun(t, []string{typeUp}, nil)
	s := w.start(t, 80, 40)
	s.toEarlier()
	s.presses(typeEnter)
	s.asks(asksBuilders)
	// The cursor is on vendor/model: up to Sonnet to tick it, down to vendor/other to untick it.
	s.presses(typeUp, typeUp, typeUp, " ", typeDown, typeDown, typeDown, typeDown, " ", typeEnter)
	s.asks(asksThinking)
	s.presses(typeEnter)
	s.asks(asksTries)
	s.presses(typeEnter)
	s.asks(asksTime)
	s.presses(typeEnter)
	s.asks(asksStart)
	s.presses("y")
	s.exitsWith(0)
	decl := w.declarations(t)
	if len(decl) != 2 {
		t.Fatalf("%d runs are recorded; want two", len(decl))
	}
	was, now := decl[0], decl[1]
	if slices.ContainsFunc(now.Builders, func(c matrix.Cell) bool { return strings.Contains(c.Route, "vendor/other") }) ||
		!slices.ContainsFunc(now.Builders, func(c matrix.Cell) bool { return strings.Contains(c.Route, "claude-sonnet-5-5") }) {
		t.Fatalf("the builders are %+v; want Sonnet in place of vendor/other", now.Builders)
	}
	for _, d := range []*matrix.Declaration{&was, &now} {
		d.Name, d.Builders, d.Concurrency, d.LoadCap = "", nil, 0, nil
		// A level belongs to its cell: the new builder's is its own, the
		// others' and the reviewer's are the earlier run's.
		d.Experiment.Levels = map[string]string{"reviewer-claude-opus-5-5": d.Experiment.Levels["reviewer-claude-opus-5-5"], "vendor-model": d.Experiment.Levels["vendor-model"]}
	}
	if string(mustMarshal(t, was)) != string(mustMarshal(t, now)) {
		t.Errorf("another builder changed more than the builders:\n%s\nagainst\n%s", mustMarshal(t, now), mustMarshal(t, was))
	}
}

// A reviewer that is gone is asked for again with its red line and nothing
// preselected; a builder that is gone is named above the Builders step and left
// unticked; a commit the checkout has not greys its row with the reason. The
// name of a model is the earlier run's text: an escape in it is drawn masked.
func TestAMissingReviewerBuilderOrCommitIsSaidOnTheScreens(t *testing.T) {
	w := newExperimentWorld(t)
	w.earlierRun(t, []string{typeUp}, nil)
	gone := regexp.MustCompile(`,\n "vendor/other":\{[^}]*\}|,"openrouter/vendor/other":\{[^}]*\}`).ReplaceAllString(experimentConfig, "")
	w.configure(t, strings.ReplaceAll(strings.ReplaceAll(gone, "claude-opus-5-5", "claude-fable-5"), `"vendor/model","vendor/other"`, `"vendor/model"`))
	s := w.start(t, 80, 40)
	s.toEarlier()
	s.presses(typeEnter)
	s.asks(asksReviewer)
	s.pictured("reviewer-gone-80")
	s.presses(typeEnter)
	s.pictured("reviewer-gone-refused-80")
	s.presses(" ", typeEnter)
	s.asks(asksBuilders)
	s.pictured("builders-gone-80")
	s.presses(typeEsc)
	s.drawn()
	s.presses(typeEsc)
	s.asks(asksEarlier)
	s.presses(typeEsc)
	s.drawn()
	s.presses(typeEsc)
	s.drawn()
	s.presses(typeEsc)
	s.exitsWith(0)

	// A commit this checkout does not have.
	_, runs := w.labs(t)
	rec := filepath.Join(runs[0], "run.json")
	raw, err := os.ReadFile(rec)
	if err != nil {
		t.Fatal(err)
	}
	var run matrix.RunRecord
	if err := json.Unmarshal(raw, &run); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, []byte(strings.Replace(string(raw), run.FrozenCommit, strings.Repeat("b", 40), 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	s = w.start(t, 80, 40)
	s.toEarlier()
	s.pictured("earlier-gone-80")
}

// A reviewer's name that holds an escape sequence is the earlier run's text,
// and is drawn masked where the step says it is gone.
func TestAnEarlierRunsModelNameIsDrawnMasked(t *testing.T) {
	w := newExperimentWorld(t)
	w.earlierRun(t, []string{typeUp}, nil)
	_, runs := w.labs(t)
	rec := filepath.Join(runs[0], "run.json")
	raw, err := os.ReadFile(rec)
	if err != nil {
		t.Fatal(err)
	}
	spoiled := strings.Replace(string(raw), `"model": "anthropic/claude-opus-5-5"`, `"model": "anthropic/claude-\u001b[31mopus -5-5"`, 1)
	if spoiled == string(raw) {
		spoiled = strings.Replace(string(raw), `"model":"anthropic/claude-opus-5-5"`, `"model":"anthropic/claude-\u001b[31mopus -5-5"`, 1)
	}
	if spoiled == string(raw) {
		t.Fatal("the run's record names no reviewer to spoil")
	}
	if err := os.WriteFile(rec, []byte(spoiled), 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.start(t, 80, 40)
	s.toEarlier()
	s.presses(typeEnter)
	s.asks(asksReviewer)
	got := s.sees()
	if !strings.Contains(got, "is no longer available") || strings.Contains(got, "\x1b") || strings.Contains(got, " ") {
		t.Errorf("the red line is not drawn masked:\n%q", got)
	}
}

// An earlier run made without reviews has no reviewer to keep: where a reviewer
// can run now the step is asked with nothing preselected and no red line, and
// where none can, it says so as it does for a new run and ENTER goes on.
func TestAnEarlierRunWithoutReviewsAsksForAReviewerWhereOneCanRun(t *testing.T) {
	w := newExperimentWorld(t)
	w.configure(t, noReviewerConfig)
	s := w.start(t, 80, 60)
	s.toBuilders2()
	s.presses(typeDown, " ", typeDown, " ", typeEnter)
	s.fromTries()
	s.presses("y")
	s.exitsWith(0)

	// None can review now either.
	s = w.start(t, 80, 60)
	s.toEarlier()
	s.presses(typeEnter)
	s.asks(asksReviewer)
	got := s.sees()
	if !strings.Contains(got, "no reviewer can run here") || strings.Contains(got, "no longer available") {
		t.Errorf("where none can review, the Reviewer step is\n%s", got)
	}
	s.presses(typeEnter)
	s.asks(asksBuilders)

	// One can.
	w.configure(t, experimentConfig)
	s = w.start(t, 80, 40)
	s.toEarlier()
	s.presses(typeEnter)
	s.asks(asksReviewer)
	s.pictured("reviewer-none-before-80")
	if got := s.sees(); strings.Contains(got, "«red»") {
		t.Errorf("a run made without reviews shows a red line:\n%s", got)
	}
	s.presses(typeEnter)
	if got := s.sees(); !strings.Contains(got, "«red»✗ choose one reviewer") {
		t.Errorf("a reviewer is not asked for:\n%s", got)
	}
}

// toBuilders2 answers the questions before the Builders step where no reviewer
// can run: the Reviewer step is passed on its own ENTER.
func (s *experimentSession) toBuilders2() {
	s.t.Helper()
	s.asks(asksBuild)
	s.presses(typeEnter)
	s.asks(asksPick)
	s.presses(pickManual...)
	s.asks(asksWork)
	s.presses(" ", typeEnter)
	s.asks(asksReviewer)
	s.presses(" ", typeDown, typeEnter)
	s.asks(asksBuilders)
}

// A run recorded before experiments recorded a limit has a row with its date
// alone, and the Time step starts on the usual limit.
func TestARunRecordedBeforeThisSpecIsListedAndRepeatable(t *testing.T) {
	w := newExperimentWorld(t)
	w.earlierRun(t, []string{typeUp}, nil)
	_, runs := w.labs(t)
	path := filepath.Join(runs[0], "declaration.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	delete(d, "experiment")
	if raw, err = json.Marshal(d); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.start(t, 80, 40)
	s.toEarlier()
	s.pictured("earlier-old-80")
	s.presses(typeEnter)
	s.asks(asksBuilders)
	s.presses(typeEnter)
	s.asks(asksThinking)
	s.presses(typeEnter)
	s.asks(asksTries)
	s.presses(typeEnter)
	s.asks(asksTime)
	if got := s.sees(); !strings.Contains(got, "› 60 min") && !strings.Contains(got, "«yellow»› 60 min") {
		t.Errorf("the Time step does not start on the usual limit:\n%s", got)
	}
}

// The Earlier list and the first steps of a repeat at 40 columns, with no colour
// and in plain text, against their stored pictures.
func TestTheRepeatStepsAreDrawnNarrowAndPlain(t *testing.T) {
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
			w.earlierRun(t, []string{typeUp}, nil)
			s := w.start(t, look.cols, 70, look.env...)
			s.toEarlier()
			s.pictured("earlier-" + look.name)
			if n := s.screen().Wrapped(); n != 0 {
				t.Errorf("%d rows of the Earlier step run into the window's edge", n)
			}
			s.presses(typeEnter)
			s.asks(asksBuilders)
			s.pictured("builders-repeat-" + look.name)
			if n := s.screen().Wrapped(); n != 0 {
				t.Errorf("%d rows of the repeat's Builders step run into the window's edge", n)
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

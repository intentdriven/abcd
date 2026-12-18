package experiment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/gittest"
)

// pricedMachine is machine with the person's own price set for each model, so
// that the reviewer and the builders can be chosen, and a check committed.
func pricedMachine(t *testing.T) (*gittest.Repo, Host) {
	t.Helper()
	r, h := machine(t)
	priced := `"matrix":{"spend_cap":{"amount":25,"unit":"usd"},"cost_per_copy":{"paid/claude-opus-5-5":{"amount":0.15,"unit":"usd"},` +
		`"openrouter/vendor/model":{"amount":0.05,"unit":"usd"},"openrouter/vendor/other":{"amount":0.10,"unit":"usd"}}}`
	h.configure(t, strings.Replace(strings.ReplaceAll(machineConfig, "PIN", localPin), `"matrix":{"spend_cap":{"amount":25,"unit":"usd"}}`, priced, 1))
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","true"]}}`)
	r.Commit("a check")
	return r, h
}

// configure replaces the account's configuration.
func (h Host) configure(t *testing.T, config string) {
	t.Helper()
	if err := os.WriteFile(abcdhome.Path(h.Home, "config.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
}

// ran records and launches one experiment of a and returns its run's folder.
func ran(t *testing.T, h Host, a Answers) string {
	t.Helper()
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := p.Start(context.Background(), p.Plan.Digest, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range runDirs(t, h) {
		if filepath.Base(d) == rec.RunID {
			return d
		}
	}
	t.Fatalf("the run %s is recorded nowhere", rec.RunID)
	return ""
}

// first is the answers of the first experiment: two intents, a reviewer, two
// builders, one try each.
func first() Answers {
	a := chosen()
	a.Tries = 1
	return a
}

func earlierOf(t *testing.T, h Host) ([]EarlierRun, []string) {
	t.Helper()
	runs, notes, err := h.Earlier(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return runs, notes
}

// An earlier run is listed with what it ran with: its commit, work, reviewer,
// builders and their levels, tries and limit.
func TestAnEarlierRunIsListedWithWhatItRanWith(t *testing.T) {
	r, h := pricedMachine(t)
	standInRunner(t)
	at := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	dir := ran(t, h, first())
	runs, notes := earlierOf(t, h)
	if len(runs) != 1 || len(notes) != 0 {
		t.Fatalf("the earlier runs are %+v with the notes %v; want the one", runs, notes)
	}
	e := runs[0]
	if e.Run != filepath.Base(dir) || e.Commit != at || e.LimitMinutes != 60 || e.Tries != 1 || e.Reason != "" || e.Started.IsZero() {
		t.Errorf("the run is %+v", e)
	}
	if !slices.Equal(e.Work, chosen().Work) {
		t.Errorf("the work is %v; want %v", e.Work, chosen().Work)
	}
	if e.Reviewer == nil || *e.Reviewer != (EarlierModel{"claude", "paid/claude-opus-5-5", "high"}) {
		t.Errorf("the reviewer is %+v", e.Reviewer)
	}
	want := []EarlierModel{{"opencode", "openrouter/vendor/model", "medium"}, {"opencode", "openrouter/vendor/other", ""}}
	if !slices.Equal(e.Builders, want) {
		t.Errorf("the builders are %v; want %v", e.Builders, want)
	}
}

// Repeating starts from the earlier run's answers and ENTER through every step
// records the same declaration; another builder changes only the builders.
func TestRepeatingRecordsTheSameDeclarationAndAnotherBuilderChangesOnlyThat(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	a := first()
	ran(t, h, a)
	runs, _ := earlierOf(t, h)
	models, _, err := h.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r := runs[0].Repeat(models)
	if r.Reviewer != ReviewerKept || len(r.GoneBuilders) != 0 || r.Answers.Pick != PickRepeat || r.Answers.Earlier != runs[0].Run {
		t.Fatalf("the repeat is %+v", r)
	}
	again, _, err := h.declaration(r.Answers)
	if err != nil {
		t.Fatal(err)
	}
	was, _, err := h.declaration(a)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(was) {
		t.Errorf("a repeat declares\n%s\nwant the earlier run's\n%s", again, was)
	}
	other := r.Answers
	other.Builders = slices.Clone(other.Builders)
	other.Builders[1] = ModelAnswer{Runner: "opencode", Model: "local/a"}
	changed := declared(t, h, other)
	same := declared(t, h, r.Answers)
	if len(changed.Builders) != 2 || changed.Builders[1].ID == same.Builders[1].ID {
		t.Fatalf("the builders are %+v", changed.Builders)
	}
	for _, d := range []*matrix.Declaration{&changed, &same} {
		d.Builders, d.Concurrency, d.LoadCap, d.Name = nil, 0, nil, ""
		d.Experiment.Levels = nil
	}
	if !slices.Equal(mustJSON(t, changed), mustJSON(t, same)) {
		t.Errorf("another builder changed more than the builders:\n%s\nagainst\n%s", mustJSON(t, changed), mustJSON(t, same))
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// A second run at one commit starts: a repeat is made at the earlier run's
// commit, whatever is checked out since, in a lab of its own, and both runs
// stand.
func TestARepeatStartsASecondRunAtTheEarlierCommit(t *testing.T) {
	r, h := pricedMachine(t)
	standInRunner(t)
	at := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	ran(t, h, first())
	r.Write("later.txt", "later\n")
	r.Commit("later")
	runs, _ := earlierOf(t, h)
	models, _, _ := h.Models(context.Background())
	p, err := Prepare(context.Background(), h, runs[0].Repeat(models).Answers)
	if err != nil {
		t.Fatal(err)
	}
	if p.Plan.FrozenCommit != at {
		t.Errorf("the repeat is at %s; want the earlier run's %s", p.Plan.FrozenCommit, at)
	}
	if _, _, err := p.Start(context.Background(), p.Plan.Digest, nil, nil); err != nil {
		t.Fatal(err)
	}
	if now, _ := earlierOf(t, h); len(now) != 2 || now[0].Commit != at || now[1].Commit != at {
		t.Errorf("the runs are %+v; want two at %s", now, at)
	}
}

// A reviewer or a builder the machine no longer offers is named and left out; a
// commit the checkout no longer has makes the run one that cannot be repeated.
func TestAMissingReviewerBuilderOrCommitIsSaid(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	dir := ran(t, h, first())
	runs, _ := earlierOf(t, h)
	cfg := strings.ReplaceAll(machineConfig, "PIN", localPin)
	// No price for the reviewer, and one builder gone from its provider.
	noOther := regexp.MustCompile(`,\n "vendor/other":\{[^}]*\}`)
	h.configure(t, strings.Replace(strings.Replace(noOther.ReplaceAllString(cfg, ""), `"vendor/model","vendor/other"`, `"vendor/model"`, 1), `"matrix":{`, `"matrix":{"cost_per_copy":{"openrouter/vendor/model":{"amount":0.05,"unit":"usd"}},`, 1))
	models, _, err := h.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r := runs[0].Repeat(models)
	if r.Reviewer != ReviewerGone || r.GoneReviewer != "paid/claude-opus-5-5" || !slices.Equal(r.GoneBuilders, []string{"openrouter/vendor/other"}) ||
		len(r.Answers.Builders) != 1 || r.Answers.Reviewer != (ModelAnswer{}) {
		t.Errorf("the repeat is %+v; want the reviewer and one builder gone and named", r)
	}

	rec := filepath.Join(dir, "run.json")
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
	if gone, _ := earlierOf(t, h); len(gone) != 1 || !strings.Contains(gone[0].Reason, "commit") {
		t.Errorf("a run whose commit is not here = %+v; want it listed with the reason", gone)
	}
}

// An earlier run made without reviews has no reviewer to keep: the repeat says
// so, and says it again where none can run now.
func TestAnEarlierRunWithoutReviewsHasNoReviewerToKeep(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	cfg := strings.ReplaceAll(machineConfig, "PIN", localPin)
	// No reviewer can run: no price for the one model that might.
	h.configure(t, strings.Replace(cfg, `"matrix":{`, `"matrix":{"cost_per_copy":{"openrouter/vendor/model":{"amount":0.05,"unit":"usd"},"openrouter/vendor/other":{"amount":0.10,"unit":"usd"}},`, 1))
	a := first()
	a.Reviewer, a.NoReviews = ModelAnswer{}, true
	ran(t, h, a)
	runs, _ := earlierOf(t, h)
	if runs[0].Reviewer != nil {
		t.Fatalf("the earlier run's reviewer is %+v", runs[0].Reviewer)
	}
	models, _, err := h.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r := runs[0].Repeat(models); r.Reviewer != ReviewerNone || !r.Answers.NoReviews || r.Answers.Reviewer != (ModelAnswer{}) {
		t.Errorf("where no reviewer can run, the repeat is %+v; want no reviews", r)
	}
	// A reviewer can run now.
	h.configure(t, strings.Replace(strings.ReplaceAll(machineConfig, "PIN", localPin), `"matrix":{`, `"matrix":{"cost_per_copy":{"paid/claude-opus-5-5":{"amount":0.15,"unit":"usd"},"openrouter/vendor/model":{"amount":0.05,"unit":"usd"},"openrouter/vendor/other":{"amount":0.10,"unit":"usd"}},`, 1))
	models, _, err = h.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r := runs[0].Repeat(models); r.Reviewer != ReviewerNone || r.Answers.NoReviews || r.Answers.Reviewer != (ModelAnswer{}) {
		t.Errorf("where a reviewer can run, the repeat is %+v; want the reviewer to be asked, with none chosen", r)
	}
}

// A run recorded before experiments recorded their limit and levels is listed
// and repeats with none of them; hidden tests an earlier run kept are carried
// into the declaration.
func TestARunRecordedBeforeThisSpecAndOneWithHiddenTestsRepeat(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	dir := ran(t, h, first())
	hidden := t.TempDir()
	path := filepath.Join(dir, "declaration.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	delete(d, "experiment")
	task := d["tasks"].([]any)[0].(map[string]any)
	task["hidden_tests"], task["test_command"] = hidden, []any{"sh", "-c", "true"}
	if raw, err = json.Marshal(d); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	runs, _ := earlierOf(t, h)
	e := runs[0]
	if e.LimitMinutes != 0 || e.Reason != "" || e.Hidden[chosen().Work[0].ID].Folder != hidden || e.Builders[0].Level != "" {
		t.Fatalf("the run recorded before this spec is %+v", e)
	}
	models, _, _ := h.Models(context.Background())
	r := e.Repeat(models)
	r.Answers.LimitMinutes = 60
	decl := declared(t, h, r.Answers)
	if decl.Tasks[0].HiddenTests != hidden || len(decl.Tasks[0].TestCommand) != 3 || decl.Tasks[1].HiddenTests != "" {
		t.Errorf("the repeat's tasks are %+v; want the first with its hidden tests", decl.Tasks)
	}
	if err := os.RemoveAll(hidden); err != nil {
		t.Fatal(err)
	}
	if gone, _ := earlierOf(t, h); gone[0].Reason == "" {
		t.Error("a run whose hidden tests are gone can be repeated")
	}
}

// A lab or run that cannot be read is left out with a note, and the rest are
// listed; only the newest are read.
func TestARunThatCannotBeReadIsLeftOutWithANote(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	good, bad := ran(t, h, first()), ran(t, h, first())
	if err := os.WriteFile(filepath.Join(bad, "declaration.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	runs, notes := earlierOf(t, h)
	if len(runs) != 1 || runs[0].Run != filepath.Base(good) || len(notes) != 1 || !strings.Contains(notes[0], "could not be read") {
		t.Errorf("the runs are %v with the notes %v; want the good one and a note", runs, notes)
	}
}

func TestOnlyTheNewestRunsAreRead(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	for range 3 {
		ran(t, h, first())
	}
	defer func(l, r int) { maxLabsRead, maxRunsRead = l, r }(maxLabsRead, maxRunsRead)
	maxLabsRead, maxRunsRead = 2, 1
	runs, notes := earlierOf(t, h)
	if len(runs) != 1 || len(notes) != 1 || !strings.Contains(notes[0], "older") {
		t.Errorf("the runs are %d with the notes %v; want the newest one and a note", len(runs), notes)
	}
	all := slices.Sorted(slices.Values(mapRuns(runDirs(t, h))))
	if runs[0].Run != all[len(all)-1] {
		t.Errorf("the run listed is %s; want the newest, %s", runs[0].Run, all[len(all)-1])
	}
}

func mapRuns(dirs []string) []string {
	var out []string
	for _, d := range dirs {
		out = append(out, filepath.Base(d))
	}
	return out
}

// Reading earlier runs changes none of them: every file of every lab is as it
// was, byte for byte.
func TestReadingEarlierRunsChangesNothing(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	ran(t, h, first())
	ran(t, h, first())
	before := treeDigest(t, filepath.Join(abcdhome.Path(h.Home, "lab")))
	earlierOf(t, h)
	if after := treeDigest(t, filepath.Join(abcdhome.Path(h.Home, "lab"))); after != before {
		t.Error("reading the earlier runs changed the labs")
	}
}

// treeDigest is every file's path, mode, size, content and modification time
// under dir.
func treeDigest(t *testing.T, dir string) string {
	t.Helper()
	sum := sha256.New()
	err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		sum.Write([]byte(p + info.Mode().String() + info.ModTime().String() + "\n"))
		if info.Mode().IsRegular() {
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum.Write(raw)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

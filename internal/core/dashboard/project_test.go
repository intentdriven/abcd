package dashboard

import (
	"context"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/figures"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/rules"
)

// TestBoardModelReadsThisProjectOnly: the machine-wide sources are cut to
// this project before the snapshot holds them (D35). Another project's
// session is dropped even when it is the newest, and its launches add
// nothing to Spend; this project's launches from its linked worktree count;
// a dry run in the worktree is this project's.
func TestBoardModelReadsThisProjectOnly(t *testing.T) {
	f := newFixture(t)
	f.fill(t, "this", rules.FillRecord{Model: "Opus", Effort: "high", RootCommit: f.rootCommit,
		At: fixedNow.Add(-10 * time.Minute).Format(time.RFC3339)})
	f.fill(t, "other", rules.FillRecord{Model: "OtherModel", Effort: "other-effort", RootCommit: f.otherRoot,
		At: fixedNow.Add(-time.Minute).Format(time.RFC3339)})
	f.fill(t, "unknown", rules.FillRecord{Model: "NoRootModel", At: fixedNow.Format(time.RFC3339)})
	f.launch(t, map[string]any{"repo": f.repo.Root(), "route": "key", "key": "work", "cost": map[string]any{"amount": 1.25, "unit": "usd"}})
	f.launch(t, map[string]any{"repo": f.worktree, "route": "key", "key": "work", "cost": map[string]any{"amount": 0.75, "unit": "usd"}})
	f.launch(t, map[string]any{"repo": f.repo.Root(), "route": "subscription", "cost": map[string]any{"amount": 3, "unit": "usd"}})
	f.launch(t, map[string]any{"repo": f.other.Root(), "route": "key", "key": "theirs", "cost": map[string]any{"amount": 500, "unit": "usd"}})
	f.launch(t, map[string]any{"repo": f.other.Root(), "route": "subscription", "cost": map[string]any{"amount": 700, "unit": "usd"}})
	preview(t, f.other.Root(), launch.PreflightReport{At: fixedNow.Add(-time.Minute), Verdict: launch.VerdictClear,
		Cut: &launch.ReleaseCut{NextTag: "v9.0.0"}})
	preview(t, f.worktree, launch.PreflightReport{At: fixedNow.Add(-time.Hour), Verdict: launch.VerdictClear,
		Cut: &launch.ReleaseCut{NextTag: "v0.19.0", BaseTag: "v0.18.1"}})

	b := decodeBoard(t, NewHolder(f.sources()).Current(context.Background()))
	if got := tile(t, b, "model").Words.TF.Value; got != "Opus, high" {
		t.Errorf("Model reads %q, want this project's newest session, Opus, high", got)
	}
	spend := tile(t, b, "spend")
	if got := figureOf(t, spend, figures.LaunchesKeySpend).Value; got != "$2.00" {
		t.Errorf("key spend %q, want $2.00 from this project's two key launches", got)
	}
	if got := figureOf(t, spend, figures.LaunchesEstimate).Value; got != "$3.00" {
		t.Errorf("estimate %q, want $3.00", got)
	}
	if got := figureOf(t, tile(t, b, "release"), figures.ReleaseNext).Value; got != "v0.19.0" {
		t.Errorf("next release %q, want v0.19.0 from this project's worktree", got)
	}
	data := string(NewHolder(f.sources()).Current(context.Background()).BoardJSON())
	for _, gone := range []string{"OtherModel", "other-effort", "NoRootModel", "theirs", "500", "700", "v9.0.0", f.otherRoot} {
		if strings.Contains(data, gone) {
			t.Errorf("the board model carries %q from another project", gone)
		}
	}
}

// TestNoResponseCarriesAPathOrASecret: with every source the status row
// reads seeded with the test's home folder, the checkout's absolute root,
// the root commit, a token and a second checkout of another project with
// its own paths, the board model carries none of them.
func TestNoResponseCarriesAPathOrASecret(t *testing.T) {
	f := newFixture(t)
	f.repo.Git("checkout", "-q", "-b", "feature-"+fakeToken)
	hostile := f.home + "/secret " + f.repo.Root() + " " + fakeToken + " " + f.rootCommit
	f.fill(t, "this", rules.FillRecord{Model: fakeToken, Effort: f.rootCommit, RootCommit: f.rootCommit})
	f.fill(t, "other", rules.FillRecord{Model: "other " + f.otherRoot, RootCommit: f.otherRoot,
		At: fixedNow.Format(time.RFC3339)})
	f.launch(t, map[string]any{"repo": f.repo.Root(), "route": "key", "key": hostile, "reason": hostile,
		"cost": map[string]any{"amount": 1, "unit": "usd"}})
	f.launch(t, map[string]any{"repo": f.other.Root(), "route": "key", "key": f.other.Root(), "reason": f.other.Root(),
		"cost": map[string]any{"amount": 1, "unit": "usd"}})
	preview(t, f.repo.Root(), launch.PreflightReport{At: fixedNow.Add(-time.Hour), Version: hostile, Verdict: launch.VerdictRefused,
		Refusals: []string{hostile}, Warnings: []string{hostile}, Dirty: []string{hostile},
		Gates: []launch.GateSummary{{Name: hostile, Status: "ran", Detail: hostile}},
		Cut:   &launch.ReleaseCut{NextTag: "v0.19.0", Error: hostile, Findings: []launch.CutFinding{{ID: "iss-1", Severity: hostile, Status: hostile}}}})
	preview(t, f.other.Root(), launch.PreflightReport{At: fixedNow.Add(-time.Minute), Version: f.other.Root(), Verdict: launch.VerdictClear})

	data := string(NewHolder(f.sources()).Current(context.Background()).BoardJSON())
	forbidden := []string{f.home, f.repo.Root(), f.worktree, f.rootCommit, fakeToken, f.other.Root(), f.otherRoot}
	for _, p := range []string{f.home, f.repo.Root(), f.worktree, f.other.Root()} {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			forbidden = append(forbidden, real)
		}
	}
	for _, s := range forbidden {
		if strings.Contains(data, s) {
			t.Errorf("the board model carries %q", s)
		}
	}
	if !strings.Contains(data, `"checkout"`) || !strings.Contains(data, "feature-") {
		t.Error("the board model does not draw the checkout's branch; the seeded branch reached nothing")
	}
}

// ptHandleRe is what the product thinker's words never hold (P1): a record
// handle, a command or flag, a path, a code name, a markup character, an
// object name or a lane word.
var ptHandleRe = regexp.MustCompile("(?i)\\b(iss|itd|spc|dcn|adr|cond|lch|run)-[0-9a-z]|\\babcd\\b|--[a-z]|[/\\\\`<>]|\\b[a-z]+\\.[A-Z][A-Za-z]+\\b|\\b[0-9a-f]{12,}\\b|\\blanes?\\b|\\bpre-?flight\\b|\\bdry run\\b")

// ptStrings is every string under a PT field of v: the product thinker's
// words, wherever the model holds them.
func ptStrings(v reflect.Value, inPT bool, out *[]string) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			ptStrings(v.Elem(), inPT, out)
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			ptStrings(v.Field(i), inPT || v.Type().Field(i).Name == "PT", out)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			ptStrings(v.Index(i), inPT, out)
		}
	case reflect.String:
		if inPT && v.String() != "" {
			*out = append(*out, v.String())
		}
	}
}

// TestProductThinkersWordsCarryNoHandles: over a board whose sources carry
// record ids, a branch, a model and a refused dry run, every one of the
// product thinker's words is free of a record handle, command, path or lane
// word, as are the registry's words each tile carries; the facilitator's
// words may name them.
func TestProductThinkersWordsCarryNoHandles(t *testing.T) {
	f := newFixture(t)
	f.fill(t, "this", rules.FillRecord{Model: "Opus", Effort: "high", RootCommit: f.rootCommit,
		FiveHour: &rules.UsageWindow{UsedPercentage: ptr(95), ResetsAt: fixedNow.Add(time.Hour).Format(time.RFC3339)}})
	f.launch(t, map[string]any{"repo": f.repo.Root(), "route": "key", "key": "work", "cost": map[string]any{"amount": 1, "unit": "usd"}})
	preview(t, f.repo.Root(), launch.PreflightReport{At: fixedNow.Add(-time.Hour), Verdict: launch.VerdictRefused, Refusals: []string{"x"},
		Cut: &launch.ReleaseCut{NextTag: "v0.19.0", BaseTag: "v0.18.1", Findings: []launch.CutFinding{
			{ID: "iss-2612010000000001", Severity: "major", Status: launch.CutFindingUnfixed},
			{ID: "iss-2612010000000002", Severity: "minor", Status: launch.CutFindingWaived}}}})
	b := decodeBoard(t, NewHolder(f.sources()).Current(context.Background()))
	var pt []string
	ptStrings(reflect.ValueOf(b), false, &pt)
	if len(pt) < 10 {
		t.Fatalf("found only %d strings in the product thinker's words; the walk is not reading the model", len(pt))
	}
	for _, tl := range b.Status.Tiles {
		for _, fg := range tl.Figures {
			pt = append(pt, fg.Name, fg.Definition, fg.Basis, fg.Source)
		}
	}
	for _, s := range pt {
		if m := ptHandleRe.FindString(s); m != "" {
			t.Errorf("the product thinker's words carry %q: %s", m, s)
		}
	}
	if !strings.Contains(string(NewHolder(f.sources()).Current(context.Background()).BoardJSON()), "iss-2612010000000001") {
		t.Error("the facilitator's words do not name the finding; the fixture did not reach the model")
	}
	for _, bad := range []string{"iss-12", "abcd launch", "--dry-run", "a/b", "`x`", "launch.ReadLatestPreview", "a lane", "0123456789abcdef"} {
		if !ptHandleRe.MatchString(bad) {
			t.Errorf("the check passes %q", bad)
		}
	}
}

func ptr(f float64) *float64 { return &f }

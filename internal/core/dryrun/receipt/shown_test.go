package receipt

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/refusal"
)

// shownFixture is a folder holding the named files, and a draw of a plan that
// rewrites whatever paths holds when it is drawn.
func shownFixture(t *testing.T, paths *[]string, files ...string) (string, func() (dryrun.Plan, error)) {
	t.Helper()
	dir := t.TempDir()
	for _, f := range files {
		put(t, dir, f, "first\n")
	}
	return dir, func() (dryrun.Plan, error) {
		var p dryrun.Plan
		for _, path := range *paths {
			p.Writes = append(p.Writes, dryrun.Write{Path: path, Action: dryrun.Replace})
		}
		return p, nil
	}
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// changedNames is the paths err names as changed, failing the test where err is
// not the refusal of a plan that differs.
func changedNames(t *testing.T, err error) []string {
	t.Helper()
	var c *ChangedSinceShown
	if !errors.As(err, &c) {
		t.Fatalf("want the refusal of a changed plan, got %v", err)
	}
	if got := refusal.CodeOf(err); got != refusal.DryRunRequired {
		t.Fatalf("the refusal carries %q, want %q", got, refusal.DryRunRequired)
	}
	return c.Changed
}

func TestAnActWhoseDryRunStillHoldsIsAdmitted(t *testing.T) {
	paths := []string{"a.md"}
	dir, draw := shownFixture(t, &paths, "a.md")
	if err := Show(dir, draw).Again(); err != nil {
		t.Fatalf("nothing changed: %v", err)
	}
}

func TestAChangeAfterTheDryRunRefusesNamingTheDifference(t *testing.T) {
	paths := []string{"a.md", "b.md"}
	dir, draw := shownFixture(t, &paths, "a.md", "b.md")

	s := Show(dir, draw)
	put(t, dir, "b.md", "second\n")
	if got := changedNames(t, s.Again()); !slices.Equal(got, []string{"b.md"}) {
		t.Fatalf("the rewritten file is named: %v", got)
	}

	s = Show(dir, draw)
	paths = []string{"a.md", "c.md"}
	if got := changedNames(t, s.Again()); !slices.Equal(got, []string{"c.md", "b.md"}) {
		t.Fatalf("the path each plan has and the other lacks is named: %v", got)
	}
}

// drawing is a draw of a plan that writes the given text to each path.
func drawing(writes map[string]string) func() (dryrun.Plan, error) {
	return func() (dryrun.Plan, error) {
		var p dryrun.Plan
		for _, path := range slices.Sorted(maps.Keys(writes)) {
			p.Writes = append(p.Writes, dryrun.Write{Path: path, Action: dryrun.Replace, Content: []byte(writes[path])})
		}
		return p, nil
	}
}

// TestWhatTheStepItselfMovedIsNoDifference: a step that draws all its moves
// before its first does not refuse its second move over what its first wrote,
// as long as each such file holds exactly what the first move was to leave.
func TestWhatTheStepItselfMovedIsNoDifference(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.md", "b.md", "linking.md"} {
		put(t, dir, f, "first\n")
	}
	a := Show(dir, drawing(map[string]string{"a.md": "moved\n", "linking.md": "repointed\n"}))
	b := Show(dir, drawing(map[string]string{"b.md": "moved\n", "linking.md": "repointed twice\n"}))
	if err := a.Again(); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "a.md", "moved\n")
	put(t, dir, "linking.md", "repointed\n")
	if err := b.Again(a); err != nil {
		t.Fatalf("what the first move was to leave is no difference: %v", err)
	}
	put(t, dir, "b.md", "someone else\n")
	if got := changedNames(t, b.Again(a)); !slices.Equal(got, []string{"b.md"}) {
		t.Fatalf("a change outside what the step moved is still named: %v", got)
	}
	put(t, dir, "b.md", "first\n")
	put(t, dir, "linking.md", "someone else\n")
	if got := changedNames(t, b.Again(a)); !slices.Equal(got, []string{"linking.md"}) {
		t.Fatalf("a file the first move wrote and someone changed since is named: %v", got)
	}
}

// TestADryRunThatCouldNotReadAPathAdmitsNothing: two answers that the path
// could not be read are never equal.
func TestADryRunThatCouldNotReadAPathAdmitsNothing(t *testing.T) {
	paths := []string{"a.md"}
	dir, draw := shownFixture(t, &paths, "a.md")
	locked := filepath.Join(dir, "a.md")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o600) })
	err := Show(dir, draw).Again()
	if err == nil || refusal.CodeOf(err) != refusal.DryRunRequired {
		t.Fatalf("a path that cannot be read admits nothing: %v", err)
	}
}

func TestADryRunThatCannotBeDrawnAdmitsNothing(t *testing.T) {
	broken := errors.New("the record cannot be read")
	draws := 0
	s := Show(t.TempDir(), func() (dryrun.Plan, error) { draws++; return dryrun.Plan{}, broken })
	if err := s.Again(); !errors.Is(err, broken) || refusal.CodeOf(err) != refusal.DryRunRequired {
		t.Fatalf("want the draw's own error, under the preview gate's code, got %v", err)
	}

	draws = 0
	s = Show(t.TempDir(), func() (dryrun.Plan, error) {
		draws++
		if draws == 1 {
			return dryrun.Plan{}, broken
		}
		return dryrun.Plan{}, nil
	})
	if err := s.Again(); !errors.Is(err, broken) {
		t.Fatalf("a first draw that failed admits nothing: %v", err)
	}
}

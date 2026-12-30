package receipt

import (
	"errors"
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

// TestWhatTheStepItselfMovedIsNoDifference: a step that draws all its moves
// before its first does not refuse its second move over what its first wrote.
func TestWhatTheStepItselfMovedIsNoDifference(t *testing.T) {
	first := []string{"a.md", "linking.md"}
	second := []string{"b.md", "linking.md"}
	dir, drawFirst := shownFixture(t, &first, "a.md", "b.md", "linking.md")
	_, drawSecond := shownFixture(t, &second)
	a, b := Show(dir, drawFirst), Show(dir, drawSecond)
	if err := a.Again(); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "a.md", "moved\n")
	put(t, dir, "linking.md", "repointed\n")
	if err := b.Again(a); err != nil {
		t.Fatalf("the first move's own writes are not a difference: %v", err)
	}
	put(t, dir, "b.md", "someone else\n")
	if got := changedNames(t, b.Again(a)); !slices.Equal(got, []string{"b.md"}) {
		t.Fatalf("a change outside what the step moved is still named: %v", got)
	}
}

func TestADryRunThatCannotBeDrawnAdmitsNothing(t *testing.T) {
	broken := errors.New("the record cannot be read")
	draws := 0
	s := Show(t.TempDir(), func() (dryrun.Plan, error) { draws++; return dryrun.Plan{}, broken })
	if err := s.Again(); !errors.Is(err, broken) {
		t.Fatalf("want the draw's own error, got %v", err)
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

package loop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The landing's spec close and issue resolves stand on dry runs the drive
// draws itself (iss-2611281623098395): nobody runs one for an unattended run.
// Each is made only when its dry run, drawn again immediately before it, is
// the same; a record changed in between refuses the step, naming it.

// onLandingMoveShown runs act once, when the named move's dry run has been
// drawn and before the move is made.
func onLandingMoveShown(t *testing.T, move string, act func(worktree string)) {
	t.Helper()
	was := afterLandingMoveShown
	t.Cleanup(func() { afterLandingMoveShown = was })
	done := false
	afterLandingMoveShown = func(shown, worktree string) {
		if shown == move && !done {
			done = true
			act(worktree)
		}
	}
}

// appendTo adds a line to the one record the pattern matches under root and
// returns its repository-relative path and what it held before.
func appendTo(t *testing.T, root, pattern string) (string, []byte) {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
	if err != nil || len(m) != 1 {
		t.Fatalf("want one record at %s, got %v %v", pattern, m, err)
	}
	was, err := os.ReadFile(m[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m[0], append(was, "\nChanged after the dry run.\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(root, m[0])
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(rel), was
}

// assertStandsOnce fails the test unless the pattern matches one file under root.
func assertStandsOnce(t *testing.T, root, pattern string) {
	t.Helper()
	if m, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern))); len(m) != 1 {
		t.Fatalf("want one record at %s, got %v", pattern, m)
	}
}

func TestALandingsMoveWhoseRecordChangedAfterItsDryRunIsNotMade(t *testing.T) {
	for _, tc := range []struct {
		move, record string
		stands       []string
	}{
		{move: "close", record: ".abcd/development/intents/planned/itd-10-*.md", stands: []string{
			".abcd/development/specs/open/spc-1-*.md", ".abcd/development/intents/planned/itd-10-*.md"}},
		{move: "resolve", record: ".abcd/work/issues/open/iss-*.md", stands: []string{
			".abcd/work/issues/open/iss-*.md"}},
	} {
		t.Run(tc.move, func(t *testing.T) {
			f := newLandFixture(t, queueRuleset("MERGE"))
			l := f.validatedOnce(t)
			var changed string
			var was []byte
			onLandingMoveShown(t, tc.move, func(worktree string) { changed, was = appendTo(t, worktree, tc.record) })

			var err error
			for range 2 {
				if _, err = advance(f.repo.Root(), f.runID, f.stages, Options{}); err != nil {
					break
				}
			}
			r := mustRefusal(t, err)
			if r.Stage != string(StageLand) || !strings.Contains(r.Reason, "dry run") || !strings.Contains(r.Reason, changed) {
				t.Fatalf("the landing refuses, naming the record that changed since its dry run (%q): %+v", changed, r)
			}
			for _, pattern := range tc.stands {
				assertStandsOnce(t, l.Worktree, pattern)
			}
			if got := currentLane(t, f.repo, f.runID).HeadSHA; got != l.HeadSHA {
				t.Fatalf("nothing is committed: head %s, was %s", got, l.HeadSHA)
			}

			// With the record put back, the next step draws afresh and lands.
			if err := os.WriteFile(filepath.Join(l.Worktree, filepath.FromSlash(changed)), was, 0o644); err != nil {
				t.Fatal(err)
			}
			f.step(t)
			if got := currentLane(t, f.repo, f.runID).HeadSHA; got == l.HeadSHA {
				t.Fatal("the landing's records are committed once the dry run holds")
			}
			assertStandsOnce(t, l.Worktree, ".abcd/development/specs/closed/spc-1-*.md")
			assertStandsOnce(t, l.Worktree, ".abcd/work/issues/resolved/iss-*.md")
		})
	}
}

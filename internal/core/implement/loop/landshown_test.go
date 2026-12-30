package loop

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/gittest"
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

// TestALandingWhoseDryRunCannotBeReadWholeMovesNothing: a folder the link walk
// cannot read leaves the close's dry run unable to say what it would rewrite,
// so the step is refused before the first record moves.
func TestALandingWhoseDryRunCannotBeReadWholeMovesNothing(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.validatedOnce(t)
	exclude := filepath.Join(f.repo.Root(), ".git", "info", "exclude")
	was, _ := os.ReadFile(exclude)
	if err := os.WriteFile(exclude, append(was, "\nlocked/\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(l.Worktree, "locked")
	if err := os.Mkdir(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	var err error
	for range 2 {
		if _, err = advance(f.repo.Root(), f.runID, f.stages, Options{}); err != nil {
			break
		}
	}
	r := mustRefusal(t, err)
	if r.Stage != string(StageLand) || !strings.Contains(r.Reason, "dry run") {
		t.Fatalf("the landing refuses over the dry run it could not read whole: %+v", r)
	}
	for _, pattern := range []string{".abcd/development/specs/open/spc-1-*.md",
		".abcd/development/intents/planned/itd-10-*.md", ".abcd/work/issues/open/iss-*.md"} {
		assertStandsOnce(t, l.Worktree, pattern)
	}
}

// TestALandingWhoseResolveCannotBeDrawnClosesNothing: the close draws, the
// lane's resolution does not, and the step is refused before the close moves a
// record.
func TestALandingWhoseResolveCannotBeDrawnClosesNothing(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.validatedOnce(t)
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[st.current()].Resolves[0].Impact = "sideways"
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}

	var err error
	for range 2 {
		if _, err = advance(f.repo.Root(), f.runID, f.stages, Options{}); err != nil {
			break
		}
	}
	r := mustRefusal(t, err)
	if r.Stage != string(StageLand) || !strings.Contains(r.Reason, "capture resolve "+f.issue) || !strings.Contains(r.Reason, "sideways") {
		t.Fatalf("the landing refuses over the resolution it could not draw: %+v", r)
	}
	for _, pattern := range []string{".abcd/development/specs/open/spc-1-*.md",
		".abcd/development/intents/planned/itd-10-*.md", ".abcd/work/issues/open/iss-*.md"} {
		assertStandsOnce(t, l.Worktree, pattern)
	}
}

// TestALandingWhoseMovesRewriteEachOthersFilesLands: the intent and the spec
// link the lane's issue, and a second issue the lane resolves links it too, so
// the close, the ingest and the first resolve each rewrite a file a later dry
// run read. None of that is a change. A landing cut off after the first
// resolve, before its links were repointed, lands as well: the repair is made
// before the dry runs are drawn.
func TestALandingWhoseMovesRewriteEachOthersFilesLands(t *testing.T) {
	for _, cutOff := range []bool{false, true} {
		t.Run(map[bool]string{false: "whole", true: "cut off"}[cutOff], func(t *testing.T) {
			f := newLandFixtureThen(t, map[string]string{".abcd/work/rulesets/main-protection.json": queueRuleset("MERGE")},
				"linked", func(repo *gittest.Repo, issue string) {
					link := "See [the issue](../../../work/issues/open/" + issue + ").\n\n"
					repo.Write(plannedRel, readyIntent("impact: additive\n", settledQuestions+link))
					repo.Write(specRel, specWithSteps("")+"\n"+link)
					if _, err := capture.Capture(capture.CaptureRequest{RepoRoot: repo.Root(), ForceID: secondIssue,
						Text:     "The widget page does not say what a blank name does\n\nSee [the other](" + issue + ").\n",
						Severity: "minor", Category: "ux", Source: "agent-observation", FoundDuring: "a landing test",
						Remedy: "say it"}); err != nil {
						t.Fatal(err)
					}
				})
			f.also = []string{secondIssue}
			l := f.validatedOnce(t)
			// A landing's first step prepares it; the records are the second's.
			f.step(t)
			if cutOff {
				r := l.Resolves[0]
				linking, err := filepath.Glob(filepath.Join(l.Worktree, ".abcd/work/issues/open", secondIssue+"-*.md"))
				if err != nil || len(linking) != 1 {
					t.Fatalf("want the linking record, got %v %v", linking, err)
				}
				was, err := os.ReadFile(linking[0])
				if err != nil {
					t.Fatal(err)
				}
				if _, err := capture.Resolve(capture.ResolveRequest{RepoRoot: l.Worktree, ID: r.Issue, Resolution: r.Note,
					Impact: r.Impact, ByCommit: r.Commit, Grounds: r.Grounds}); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(linking[0], was, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			f.step(t)
			if got := currentLane(t, f.repo, f.runID).HeadSHA; got == l.HeadSHA {
				t.Fatal("the landing's records are committed")
			}
			assertStandsOnce(t, l.Worktree, ".abcd/development/specs/closed/spc-1-*.md")
			for _, id := range []string{f.issue, secondIssue} {
				assertStandsOnce(t, l.Worktree, ".abcd/work/issues/resolved/"+id+"-*.md")
			}
		})
	}
}

// TestALandingsRefusedIngestNamesAStepThatHelps: restoring the verdict helps
// only where the verdict was at fault.
func TestALandingsRefusedIngestNamesAStepThatHelps(t *testing.T) {
	changed := refusal.Wrap(refusal.DryRunRequired, errors.New("a record changed"))
	if got := ingestRemedy(changed); strings.Contains(got, "restore") || !strings.Contains(got, "abcd implement step") {
		t.Fatalf("a dry run that did not hold is no fault of the verdict: %q", got)
	}
	if got := ingestRemedy(errors.New("a criterion is missing")); !strings.Contains(got, "restore it") {
		t.Fatalf("a refused verdict is restored: %q", got)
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

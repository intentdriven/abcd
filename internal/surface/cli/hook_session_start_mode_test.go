package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// The session-start reset (spc-2611281205023617 step 2; decisions 34 and 36;
// iss-2609291032194222): a session start sets back to managed a mode an
// agent's admitted question set, where the asking session is the one
// starting or is no longer live, and leaves a question another live session
// holds, and a mode a person set by hand, with their ages.

// parkedRepo is a managed checkout on a fixture machine whose mode an agent's
// question, asked by asker, set to st two hours ago.
func parkedRepo(t *testing.T, st mode.State, asker string) (repo string, f *nameFixture, since time.Time) {
	t.Helper()
	repo = managedCheckout(t)
	f = newNameFixture(t)
	if err := mode.MarkQuestionOpen(repo, st, asker); err != nil {
		t.Fatal(err)
	}
	if err := mode.SetAt(repo, st); err != nil {
		t.Fatal(err)
	}
	since = time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	for _, rel := range []string{mode.FileRelPath, mode.QuestionOpenRelPath, mode.QuestionSessionRelPath} {
		if err := os.Chtimes(filepath.Join(repo, filepath.FromSlash(rel)), since, since); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
	return repo, f, since
}

func modeSince(t *testing.T, repo string) (mode.State, time.Time) {
	t.Helper()
	fi, err := os.Stat(filepath.Join(repo, filepath.FromSlash(mode.FileRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	st, err := mode.ReadAt(repo)
	if err != nil {
		t.Fatal(err)
	}
	return st, fi.ModTime()
}

func questionMarked(t *testing.T, repo string) bool {
	t.Helper()
	open, err := mode.QuestionOpenForTest(repo)
	if err != nil {
		t.Fatal(err)
	}
	return open
}

// TestSessionStartResetsAQuestionItsAskerLeft: the asking session resuming,
// or no longer live, resets the mode to managed and clears the marker.
func TestSessionStartResetsAQuestionItsAskerLeft(t *testing.T) {
	for _, asker := range []string{"s-me", "s-gone"} {
		t.Run(asker, func(t *testing.T) {
			repo, f, _ := parkedRepo(t, mode.ProductThinker, asker)
			f.launch(7101)
			runHook(t, startJSON(t, "s-me", repo, nil), "hook", "session-start")
			if st, _ := modeSince(t, repo); st != mode.Managed {
				t.Errorf("mode = %q after the start; want managed", st)
			}
			if questionMarked(t, repo) {
				t.Error("the marker survived the reset")
			}
			if _, err := os.Lstat(filepath.Join(repo, filepath.FromSlash(mode.QuestionSessionRelPath))); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("the session file survived the reset: %v", err)
			}
		})
	}
}

// TestSessionStartLeavesAQuestionALiveSessionHolds: a second session started
// in the same checkout while the first is mid-question changes nothing:
// mode, marker and age.
func TestSessionStartLeavesAQuestionALiveSessionHolds(t *testing.T) {
	repo, f, since := parkedRepo(t, mode.Facilitator, "s-first")
	f.procs = []machineload.Proc{{PID: 7002, PPID: 1, Name: "claude", Age: time.Hour}}
	tab, _ := f.machine().ReadTable()
	if err := occupancy.Note(f.home, "s-first", repo, sessionname.Host{PID: 7002, StartUnix: f.made.Add(-time.Hour).Unix()}, tab); err != nil {
		t.Fatal(err)
	}
	f.launch(7101)
	f.procs = append(f.procs, machineload.Proc{PID: 7002, PPID: 1, Name: "claude", Age: time.Hour})

	runHook(t, startJSON(t, "s-second", repo, nil), "hook", "session-start")
	st, at := modeSince(t, repo)
	if st != mode.Facilitator || !at.Equal(since) {
		t.Errorf("mode = %q since %v; want the first session's facilitator since %v", st, at, since)
	}
	if !questionMarked(t, repo) {
		t.Error("the live session's marker was cleared")
	}
}

// TestSessionStartKeepsAModeSetByHand: no marker, or a marker naming another
// word, is a mode a person set; it survives the start with its age.
func TestSessionStartKeepsAModeSetByHand(t *testing.T) {
	repo := managedCheckout(t)
	f := newNameFixture(t)
	f.launch(7101)
	if err := mode.SetAt(repo, mode.ProductThinker); err != nil {
		t.Fatal(err)
	}
	since := time.Now().Add(-3 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(filepath.Join(repo, filepath.FromSlash(mode.FileRelPath)), since, since); err != nil {
		t.Fatal(err)
	}
	runHook(t, startJSON(t, "s-me", repo, nil), "hook", "session-start")
	if st, at := modeSince(t, repo); st != mode.ProductThinker || !at.Equal(since) {
		t.Errorf("a hand-set mode moved: %q since %v", st, at)
	}
	if err := mode.MarkQuestionOpen(repo, mode.Facilitator, "s-me"); err != nil {
		t.Fatal(err)
	}
	runHook(t, startJSON(t, "s-me", repo, nil), "hook", "session-start")
	if st, at := modeSince(t, repo); st != mode.ProductThinker || !at.Equal(since) {
		t.Errorf("a marker naming another word reset a hand-set mode: %q since %v", st, at)
	}
}

// TestAClearResetsItsOwnEarlierQuestion is the /clear case: the same host
// starts a new session id over the question its earlier session asked. The
// reset runs after noteOccupancy has replaced that session's occupancy
// marker, so the earlier session reads as gone and the mode resets; a status
// line run for the fresh session then shows no `waiting`.
func TestAClearResetsItsOwnEarlierQuestion(t *testing.T) {
	widenBudgets(t)
	repo := managedCheckout(t)
	f := newNameFixture(t)
	f.launch(7101)
	runHook(t, startJSON(t, "s-before", repo, nil), "hook", "session-start")
	if err := mode.MarkQuestionOpen(repo, mode.ProductThinker, "s-before"); err != nil {
		t.Fatal(err)
	}
	if err := mode.SetAt(repo, mode.ProductThinker); err != nil {
		t.Fatal(err)
	}

	stdout, _, err := runSplit(t, payloadFor(repo), "statusline")
	if err != nil || !strings.Contains(stdout, "waiting") {
		t.Fatalf("precondition: the parked row shows waiting: %q (%v)", stdout, err)
	}

	runHook(t, startJSON(t, "s-after", repo, nil), "hook", "session-start")
	if st, _ := modeSince(t, repo); st != mode.Managed {
		t.Errorf("mode = %q after the clear; want managed", st)
	}
	stdout, _, err = runSplit(t, payloadFor(repo), "statusline")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stdout, "waiting") || !strings.Contains(stdout, "abcd-managed") {
		t.Errorf("the fresh session's row = %q; want abcd-managed and no waiting", stdout)
	}
}

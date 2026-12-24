package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// The declared check is run once on the frozen commit after the yes and before
// the first paid launch. A check that fails there is shown, with what its copy
// lacks, and asked about: Enter means no and nothing is started; y goes on, and
// the end screen then says why each try failed and where its output is kept.
func TestACheckThatFailsOnTheFrozenCommitAsksBeforeAnythingIsPaid(t *testing.T) {
	for name, key := range map[string]string{"Enter": typeEnter, "y": "y"} {
		t.Run(name, func(t *testing.T) {
			w := newExperimentWorld(t)
			writeRel(t, w.repo, "Makefile", "test:\n\t@echo the frozen commit does not pass; false\n")
			w.commit(t, "a check that fails")
			s := w.start(t, 80, 40)
			s.toStart()
			s.presses("y")
			s.asks("Go on anyway?")
			asked := s.pty.Output()
			for _, want := range []string{"the frozen commit does not pass", "no installed packages", "no .git", "(y/N)"} {
				if !strings.Contains(asked, want) {
					t.Errorf("the question does not say %q: %q", want, asked)
				}
			}
			if _, runs := w.labs(t); len(runs) != 0 || w.reviews(t) != 0 {
				t.Fatalf("a run is recorded (%v) before the answer", runs)
			}
			if _, err := os.Stat(filepath.Join(w.bin, "tries")); err == nil {
				t.Fatal("a try was started before the answer")
			}
			s.presses(key)
			s.exitsWith(0)
			out := s.pty.Output()
			_, runs := w.labs(t)
			if key == typeEnter {
				if _, err := os.Stat(filepath.Join(w.bin, "tries")); err == nil || len(runs) != 0 || !strings.Contains(out, "nothing was started") {
					t.Errorf("Enter started something (runs %v): %q", runs, out)
				}
				return
			}
			if len(runs) != 1 || builderStarts(t, w) != 2 {
				t.Fatalf("y did not go on: runs %v, %d tries", runs, builderStarts(t, w))
			}
			shown := strings.Join(s.screen().Rows(), " ")
			for _, want := range []string{"1 failed: ", "exited", "check-output"} {
				if !strings.Contains(shown, want) {
					t.Errorf("the end screen does not say %q:\n%s", want, strings.Join(s.screen().Rows(), "\n"))
				}
			}
		})
	}
}

// A stop says what a call that never said its price was counted at, and names no
// resume that the cap would refuse.
func TestAStopNamesNoResumeTheCapWouldRefuse(t *testing.T) {
	w := newExperimentWorld(t)
	w.holdAfter(t, 1)
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	pids := w.held(t, s)
	_, runs := w.labs(t)
	if len(runs) != 1 {
		t.Fatalf("the runs are %v", runs)
	}
	run := filepath.Base(runs[0])
	held := `{"schema_version":1,"run":"` + run + `","what":"copy a/b/1","cell":"model","held_usd":25}`
	if err := os.WriteFile(filepath.Join(runs[0], "spending", "00000000deadbeef.held.json"), []byte(held), 0o600); err != nil {
		t.Fatal(err)
	}
	s.pty.Type(t, typeCtrlC)
	s.exitsWith(130)
	for _, pid := range pids {
		gone(t, pid)
	}
	out := strings.Join(s.screen().Rows(), " ")
	if !strings.Contains(out, "counted at $25.00") {
		t.Errorf("the stop does not say what the call was counted at: %q", out)
	}
	if strings.Contains(out, "abcd experiment resume "+run) {
		t.Errorf("the stop advises a resume the cap would refuse: %q", out)
	}
}

// The plan the y answers says the money each paid try stops at.
func TestTryLimitRows(t *testing.T) {
	one := tryLimitRows([]experiment.TryLimit{{Model: "a", USD: 0.75}, {Model: "b", USD: 0.75}})
	if len(one) != 1 || one[0].Value != "$0.75" || !strings.Contains(one[0].Note, "each paid try on a, b stops there") {
		t.Errorf("one limit for both is shown as %+v", one)
	}
	two := tryLimitRows([]experiment.TryLimit{{Model: "a", USD: 0.5}, {Model: "b", USD: 0.0005}})
	if len(two) != 1 || two[0].Value != "a $0.50, b $0.0005" {
		t.Errorf("two limits are shown as %+v", two)
	}
	if rows := tryLimitRows(nil); rows != nil {
		t.Errorf("no limit is shown as %+v", rows)
	}
}

// The screen before the question says of a check that never ran that it could
// not, and of one whose output is withheld that it is.
func TestTheFailedCheckScreenSaysWhatWasNotSeen(t *testing.T) {
	commit := strings.Repeat("a", 40)
	unrun := strings.Join(firstCheckFailedLines(&matrix.FirstCheck{Commit: commit, Unexported: true,
		Reason: "a copy of the frozen commit cannot be exported: the copy's link abs is absolute"}, "make test"), "\n")
	for _, want := range []string{"could not run", "link abs", "will not be scored"} {
		if !strings.Contains(unrun, want) {
			t.Errorf("the screen of a check that could not run does not say %q:\n%s", want, unrun)
		}
	}
	if strings.Contains(unrun, "failed") || strings.Contains(unrun, "It ran in") {
		t.Errorf("the screen of a check that could not run says it ran:\n%s", unrun)
	}
	withheld := strings.Join(firstCheckFailedLines(&matrix.FirstCheck{Commit: commit, Withheld: true,
		Reason: "its declared check failed: the test command exited 1"}, "make test"), "\n")
	if !strings.Contains(withheld, "withheld") {
		t.Errorf("the screen does not say the output is withheld:\n%s", withheld)
	}
}

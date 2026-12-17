package matrix

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// A resume asks every runner cell for its key again under the lock, before it
// writes anything: a key that went between the resume screen and the person's
// yes refuses the resume with the cell's own refusal, and no copy is scored or
// made again, no clone removed and no start reported (iss-2612170927133953).
func TestAResumeWhoseKeyWentRefusesBeforeItWritesAnything(t *testing.T) {
	r := thinkingMachine(t)
	m, err := lab.MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.Preflight(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	home, decl := os.Getenv("HOME"), thinkingDecl("")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	plan, _, err := PlanExperimentIn(r.Root(), m.ID, decl, 16)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := StartExperiment(r.Root(), m.ID, decl, plan.Digest, 16, exe, "1.0", &Launcher{RepoRoot: r.Root(), Home: home})
	if err != nil {
		t.Fatal(err)
	}
	// A copy of the run, handed off with its clone, is cut short: its launch
	// began and wrote no end, and the run's launch lock is free, so it reads as
	// interrupted, the state a resume would otherwise make again.
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	writeBegun(t, r, m, rec, key, nil)
	h := handOffNow(t, r, m, rec, key)
	if h.State != HandOffInterrupted {
		t.Fatalf("the fixture's copy is %q; want it cut short (interrupted)", h.State)
	}
	if _, err := os.Stat(h.Clone); err != nil {
		t.Fatalf("the copy's clone is not there to begin with: %v", err)
	}
	handFile := filepath.Join(runDir(home, m, rec.RunID), "copies", key.Task, key.Cell, "1.json")
	before, err := os.ReadFile(handFile)
	if err != nil {
		t.Fatal(err)
	}
	res, err := PlanResume(t.Context(), r.Root(), home, m.ID, rec.RunID, 16)
	if err != nil {
		t.Fatalf("PlanResume with its keys = %v", err)
	}
	// The key goes while the screen is open.
	for _, v := range append(runner.PersonsConfigVarsForTest(), "OPENROUTER_API_KEY") {
		t.Setenv(v, "")
	}
	began := 0
	_, err = res.Resume(t.Context(), plan.Digest, func() { began++ }, nil)
	if err == nil || !strings.Contains(err.Error(), "key") {
		t.Fatalf("Resume with a key gone = %v; want the cell's key refusal", err)
	}
	if began != 0 {
		t.Errorf("Resume reported a start %d times before it was refused", began)
	}
	if after, err := os.ReadFile(handFile); err != nil || string(after) != string(before) {
		t.Errorf("the hand-off changed: %q, %v; want it untouched", after, err)
	}
	if _, err := os.Stat(h.Clone); err != nil {
		t.Errorf("the clone was removed: %v", err)
	}
}

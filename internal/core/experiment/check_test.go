package experiment

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/matrix"
)

// The repository's own check is read at the experiment's commit, shown in its
// plan and run on every try: the stand-in builder's one change passes it, and
// the report says which kind of check that was.
func TestTheRepositorysOwnCheckScoresEveryTry(t *testing.T) {
	r, h := machine(t)
	standInRunner(t)
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","test -f made.txt"]}}`)
	r.Commit("declare the check")
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 1
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	if c := p.Plan.DeclaredCheck; c == nil || !slices.Equal(c.Command, []string{"sh", "-c", "test -f made.txt"}) {
		t.Fatalf("the plan shows the check %+v", c)
	}
	// The check asks for the file the builder's change adds, so it fails on
	// the frozen commit, and the person goes on past that.
	first, err := p.CheckFirst(context.Background())
	if err != nil || first == nil || first.Passed {
		t.Fatalf("the check's first run = %+v, %v; want it failed on the frozen commit", first, err)
	}
	first.Accept()
	rec, res, err := p.Start(context.Background(), p.Plan.Digest, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range res.Copies {
		if c.Status != matrix.StatusPassed {
			t.Errorf("copy %s is %s (%s); want it passed by the check", c.Key, c.Status, c.Reason)
		}
	}
	rep, err := matrix.BuildReport(h.RepoRoot, rec.Lab, rec.RunID)
	if err != nil || len(rep.Code) != 1 || rep.Code[0].Check != matrix.ScoredByDeclaredCheck {
		t.Errorf("the report = %+v, %v; want the declared check named", rep.Code, err)
	}
}

// What was shown is the check that starts: one changed since has another
// digest, and one that is not the commit's is refused before its digest is
// asked about.
func TestACheckChangedAfterItWasShownIsRefused(t *testing.T) {
	r, h := machine(t)
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","true"]}}`)
	r.Commit("declare the check")
	shown, err := Prepare(context.Background(), h, chosen())
	if err != nil {
		t.Fatal(err)
	}
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","exit 0"]}}`)
	r.Commit("change the check")
	now, err := Prepare(context.Background(), h, chosen())
	if err != nil {
		t.Fatal(err)
	}
	never := func(matrix.RunRecord) { t.Error("a refused start is announced") }
	if _, _, err := now.Start(context.Background(), shown.Plan.Digest, never, nil); err == nil || !strings.Contains(err.Error(), "digest") {
		t.Errorf("a yes to the check shown before = %v; want the changed one refused", err)
	}
	swapped := shown
	swapped.declaration = now.declaration
	if _, _, err := swapped.Start(context.Background(), shown.Plan.Digest, never, nil); err == nil || !strings.Contains(err.Error(), matrix.ExperimentCheckKey) {
		t.Errorf("another check in the lab of the one shown = %v; want it refused", err)
	}
	if runs := runDirs(t, h); len(runs) != 0 {
		t.Errorf("a refused start recorded %v", runs)
	}
}

// A check that cannot run is refused by its setting's name, before a lab is
// made.
func TestACheckThatCannotRunLeavesNoLabBehind(t *testing.T) {
	r, h := machine(t)
	r.Write(".abcd/config.json", `{"experiment":{"check":"make test"}}`)
	r.Commit("declare a line")
	if _, err := Prepare(context.Background(), h, chosen()); err == nil || !strings.Contains(err.Error(), matrix.ExperimentCheckKey) {
		t.Errorf("a check that is a line = %v; want it refused by name", err)
	}
	if l := labs(t, h.Home); len(l) != 0 {
		t.Errorf("the refusal left %v", l)
	}
	if _, err := os.Stat(filepath.Join(h.RepoRoot, ".abcd", ".work.local")); err == nil {
		t.Error("the refusal wrote to the checkout")
	}
}

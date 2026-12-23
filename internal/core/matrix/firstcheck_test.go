package matrix

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
)

// failingCheckDecl is experimentDecl scored by a check that fails wherever it
// runs.
var failingCheckDecl = strings.Replace(experimentDecl, `"metrics":[]}`, `"metrics":[],"check":["false"]}`, 1)

// A check that fails on the frozen commit starts no run: nothing is recorded,
// so no runner starts and nothing is spent, unless the person says yes.
func TestAFailingCheckOnTheFrozenCommitStartsNothing(t *testing.T) {
	r := experimentMachine(t)
	r.Write(".abcd/config.json", `{"experiment":{"check":["false"]}}`)
	r.Commit("a check that fails")
	m, err := lab.MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.Preflight(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	home, decl := os.Getenv("HOME"), []byte(failingCheckDecl)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	plan, _, err := PlanExperimentIn(r.Root(), m.ID, decl, 16)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := StartExperiment(r.Root(), m.ID, decl, plan.Digest, 16, exe, "1.0", &Launcher{RepoRoot: r.Root(), Home: home})
	if err == nil || rec.RunID != "" {
		t.Fatalf("a start over a check that fails on the frozen commit = run %q, %v; want it refused with no run recorded", rec.RunID, err)
	}
}

package experiment

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// The repository's own check is read at the experiment's commit, shown in its
// plan and run on every try: the stand-in builder's one change passes it, and
// the report says which kind of check that was.
func TestTheRepositorysOwnCheckScoresEveryTry(t *testing.T) {
	r, h := machine(t)
	standInRunner(t)
	// The reviewer's block sits at the one address a claude cell's key goes to.
	cfg := abcdhome.Path(h.Home, "config.json")
	raw, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(strings.Replace(string(raw), "https://api.example.com/v1", "https://api.anthropic.com/v1", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := credential.Set(h.Home, "paid", credential.Choice{Home: credential.HomeABCD, Value: testsecret.Synthetic(610, 40)}); err != nil {
		t.Fatal(err)
	}
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","test -f made.txt"]}}`)
	r.Commit("declare the check")
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 1
	p, err := prepare(h, a)
	if err != nil {
		t.Fatal(err)
	}
	if c := p.Plan.DeclaredCheck; c == nil || !slices.Equal(c.Command, []string{"sh", "-c", "test -f made.txt"}) {
		t.Fatalf("the plan shows the check %+v", c)
	}
	rec, res, err := p.start(context.Background(), p.Plan.Digest, nil)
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
	shown, err := prepare(h, chosen())
	if err != nil {
		t.Fatal(err)
	}
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","exit 0"]}}`)
	r.Commit("change the check")
	now, err := prepare(h, chosen())
	if err != nil {
		t.Fatal(err)
	}
	never := func(matrix.RunRecord) { t.Error("a refused start is announced") }
	if _, _, err := now.start(context.Background(), shown.Plan.Digest, never); err == nil || !strings.Contains(err.Error(), "digest") {
		t.Errorf("a yes to the check shown before = %v; want the changed one refused", err)
	}
	swapped := shown
	swapped.declaration = now.declaration
	if _, _, err := swapped.start(context.Background(), shown.Plan.Digest, never); err == nil || !strings.Contains(err.Error(), matrix.ExperimentCheckKey) {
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
	if _, err := prepare(h, chosen()); err == nil || !strings.Contains(err.Error(), matrix.ExperimentCheckKey) {
		t.Errorf("a check that is a line = %v; want it refused by name", err)
	}
	if l := labs(t, h.Home); len(l) != 0 {
		t.Errorf("the refusal left %v", l)
	}
	if _, err := os.Stat(filepath.Join(h.RepoRoot, ".abcd", ".work.local")); err == nil {
		t.Error("the refusal wrote to the checkout")
	}
}

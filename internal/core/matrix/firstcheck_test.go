package matrix

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/gittest"
)

// firstChecked runs the check words once on the frozen commit of a repository
// that commits them, with what add puts in it, and returns that run with the
// start that is handed it.
func firstChecked(t *testing.T, add func(r *gittest.Repo), words ...string) (*FirstCheck, func() (RunRecord, error)) {
	t.Helper()
	r := experimentMachine(t)
	r.Write(".abcd/config.json", checkedFiles(words...)[".abcd/config.json"])
	if add != nil {
		add(r)
	}
	r.Commit("a check")
	m, err := lab.MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.Preflight(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	home := os.Getenv("HOME")
	decl := []byte(strings.Replace(experimentDecl, `"metrics":[]}`, `"metrics":[],"check":`+jsonWords(words)+`}`, 1))
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	plan, _, err := PlanExperimentIn(r.Root(), m.ID, decl, 16)
	if err != nil {
		t.Fatal(err)
	}
	first, err := RunFirstCheck(context.Background(), r.Root(), home, m.ID, decl, plan.Digest, 16)
	if err != nil || first == nil {
		t.Fatalf("the check's first run = %+v, %v", first, err)
	}
	return first, func() (RunRecord, error) {
		rec, _, err := StartExperiment(r.Root(), m.ID, decl, plan.Digest, 16, exe, "1.0", &Launcher{RepoRoot: r.Root(), Home: home}, first)
		return rec, err
	}
}

// A check that fails on the frozen commit starts no run: nothing is recorded,
// so no runner starts and nothing is spent, unless the person says yes.
func TestAFailingCheckOnTheFrozenCommitStartsNothing(t *testing.T) {
	first, start := firstChecked(t, nil, "false")
	if first.Passed {
		t.Fatalf("a check that fails = %+v", first)
	}
	if rec, err := start(); !errors.Is(err, ErrCheckFailedFirst) || rec.RunID != "" {
		t.Fatalf("a start over a check that fails on the frozen commit = run %q, %v; want it refused with no run recorded", rec.RunID, err)
	}
	first.Accept()
	if rec, err := start(); err != nil || rec.RunID == "" {
		t.Errorf("a start the person went on with = run %q, %v; want it recorded", rec.RunID, err)
	}
}

// What is shown of a check that printed more than is held is the end of it,
// where a failing command says why.
func TestAFailedFirstChecksOutputIsItsEnd(t *testing.T) {
	first, _ := firstChecked(t, nil, "sh", "-c", "yes filler | head -c 300000; echo the-error; exit 1")
	if first.Passed || !strings.HasSuffix(strings.TrimSpace(first.Output), "the-error") {
		end := first.Output[max(0, len(first.Output)-80):]
		t.Errorf("a failed check's output ends %q (passed %v); want the last line it printed", end, first.Passed)
	}
}

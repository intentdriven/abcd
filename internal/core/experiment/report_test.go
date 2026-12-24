package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// recorded is one run of one intent, two builders and one try, recorded and its
// copies handed off with none launched, and its lab. hidden, where not "", is the
// folder of hidden tests its task is given.
func recorded(t *testing.T, h Host, hidden string) (labID, run string) {
	t.Helper()
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 1
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	decl := p.declaration
	if hidden != "" {
		var d matrix.Declaration
		if err := json.Unmarshal(decl, &d); err != nil {
			t.Fatal(err)
		}
		d.Tasks[0].HiddenTests, d.Tasks[0].TestCommand = hidden, []string{"true"}
		if decl, err = json.Marshal(d); err != nil {
			t.Fatal(err)
		}
	}
	plan, _, err := matrix.PlanExperimentIn(h.RepoRoot, p.lab, decl, h.Cores)
	if err != nil {
		t.Fatal(err)
	}
	first, err := matrix.RunFirstCheck(context.Background(), h.RepoRoot, h.Home, p.lab, decl, plan.Digest, h.Cores)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := matrix.StartExperiment(h.RepoRoot, p.lab, decl, plan.Digest, h.Cores, h.Executable, h.Version,
		&matrix.Launcher{RepoRoot: h.RepoRoot, Home: h.Home}, first)
	if err != nil {
		t.Fatal(err)
	}
	return p.lab, rec.RunID
}

// hiddenTests is a folder outside the checkout holding one hidden test.
func hiddenTests(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hidden_test.txt"), []byte("a test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A recorded run is found by its id in whichever lab holds it, and the latest
// when none is named; the figures are the lab's own report's, with the kind of
// check each task used beside them.
func TestARecordedRunIsReportedByIDAndAsTheLatest(t *testing.T) {
	_, h := machine(t)
	lab1, run1 := recorded(t, h, "")
	lab2, run2 := recorded(t, h, hiddenTests(t))
	kind := map[string]string{run1: "not recorded", run2: "hidden tests"}
	if run2 < run1 { // two runs of one second sort by their random digits
		lab1, run1, lab2, run2 = lab2, run2, lab1, run1
	}
	for _, c := range []struct {
		ask, lab, run string
	}{{run1, lab1, run1}, {run2, lab2, run2}, {"", lab2, run2}} {
		got, err := ReadReport(h.RepoRoot, c.ask)
		if err != nil {
			t.Fatalf("ReadReport(%q) = %v", c.ask, err)
		}
		if got.Run.Run != c.run || got.Run.Lab != c.lab || got.Latest != (c.ask == "") || got.UnreadLabs != 0 {
			t.Errorf("ReadReport(%q) is run %s of %s, latest %v, %d labs unread; want %s of %s", c.ask, got.Run.Run, got.Run.Lab, got.Latest, got.UnreadLabs, c.run, c.lab)
		}
		own, err := matrix.BuildReport(h.RepoRoot, c.lab, c.run)
		if err != nil {
			t.Fatal(err)
		}
		a, _ := json.Marshal(got.Run)
		b, _ := json.Marshal(own)
		if string(a) != string(b) {
			t.Errorf("the report of %s is not the lab's own:\n%s\n%s", c.run, a, b)
		}
		if len(got.Checks) != 1 || got.Checks[0] != (TaskCheck{Task: own.Code[0].Task, Check: kind[c.run]}) {
			t.Errorf("the checks of %s are %+v; want its one task's, %s", c.run, got.Checks, kind[c.run])
		}
	}
}

// An id no lab records, text that is no id, and a repository with no run are
// each refused as no run, and what was typed is not repeated.
func TestAReportOfNoRecordedRunIsRefused(t *testing.T) {
	_, h := machine(t)
	if _, err := ReadReport(h.RepoRoot, ""); !errors.Is(err, ErrNoRun) {
		t.Errorf("the latest of no runs = %v; want %v", err, ErrNoRun)
	}
	recorded(t, h, "")
	for _, id := range []string{"mx-261023012949-ffff", "../../x", "mx-261023012949-ffff/..", "latest"} {
		if _, err := ReadReport(h.RepoRoot, id); !errors.Is(err, ErrNoRun) || strings.Contains(err.Error(), id) {
			t.Errorf("ReadReport(%q) = %v; want %v, the text not repeated", id, err, ErrNoRun)
		}
	}
}

// The latest run standing in a lab a gate holds halted is refused as that, and
// an earlier run is never reported in its place.
func TestAHaltedLabsRunIsNotPassedOverForAnEarlierOne(t *testing.T) {
	_, h := machine(t)
	lab1, run1 := recorded(t, h, "")
	lab2, run2 := recorded(t, h, "")
	if run2 < run1 {
		run1, lab2 = run2, lab1
	}
	homes := labs(t, h.Home)
	for _, dir := range homes {
		if filepath.Base(dir) == lab2 {
			if err := os.RemoveAll(filepath.Join(dir, "snapshot")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if res, err := lab.Preflight(h.RepoRoot, lab2); !errors.Is(err, lab.ErrHalted) {
		t.Fatalf("the preflight of a lab with no snapshot = %+v, %v; want it halted", res, err)
	}
	if _, err := ReadReport(h.RepoRoot, ""); !errors.Is(err, lab.ErrHalted) {
		t.Errorf("the latest run, in a halted lab = %v; want %v", err, lab.ErrHalted)
	}
	if got, err := ReadReport(h.RepoRoot, run1); err != nil || got.Run.Run != run1 {
		t.Errorf("the earlier run by its id = %s, %v", got.Run.Run, err)
	}
	// A lab whose home is gone took its runs with it, so the earlier is the latest.
	for _, dir := range homes {
		if filepath.Base(dir) == lab2 {
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
		}
	}
	if got, err := ReadReport(h.RepoRoot, ""); err != nil || got.Run.Run != run1 || got.UnreadLabs != 0 {
		t.Errorf("the latest with that lab gone = %s, %d unread, %v; want %s", got.Run.Run, got.UnreadLabs, err, run1)
	}
}

// A run whose tries the repository's own check scores says so from its start,
// and only a run that has neither kind says none is recorded.
func TestARunScoredByTheRepositorysOwnCheckSaysSo(t *testing.T) {
	r, h := machine(t)
	kind := func(want string) {
		t.Helper()
		_, run := recorded(t, h, "")
		rep, err := ReadReport(h.RepoRoot, run)
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Checks) != 1 || rep.Checks[0].Check != want {
			t.Errorf("the checks are %+v; want %q", rep.Checks, want)
		}
	}
	kind("not recorded")
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","true"]}}`)
	r.Commit("set the check")
	kind("the repository's own check")
}

// A try can be scored where the committed configuration sets experiment.check
// or an earlier run had hidden tests; a setting not committed counts for
// nothing.
func TestATryCanBeScoredByACommittedCheckOrEarlierHiddenTests(t *testing.T) {
	r, h := machine(t)
	has := func(want bool, when string) {
		t.Helper()
		if got, err := HasCheck(h.RepoRoot); err != nil || got != want {
			t.Errorf("%s: HasCheck = %v, %v; want %v", when, got, err, want)
		}
	}
	has(false, "nothing set")
	recorded(t, h, "")
	has(false, "an earlier run with no hidden tests")
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","true"]}}`)
	has(false, "a setting not committed")
	r.Commit("set the check")
	has(true, "a committed setting")
	r.Write(".abcd/config.json", `{"experiment":{}}`)
	r.Commit("drop the check")
	has(false, "a committed file with no check")
	r.Write(".abcd/config.json", `{`)
	r.Commit("break the file")
	if _, err := HasCheck(h.RepoRoot); err == nil || errors.Is(err, matrix.ErrCheckSetting) {
		t.Errorf("a committed file that does not parse = %v; want it refused as that", err)
	}
	r.Write(".abcd/config.json", `{}`)
	r.Commit("mend the file")
	recorded(t, h, hiddenTests(t))
	has(true, "an earlier run with hidden tests")
}

// A setting that could not run is refused for the reason prepare refuses it,
// and is never taken for no check, whether or not an earlier run had hidden
// tests.
func TestACheckThatCannotRunIsNotNoCheck(t *testing.T) {
	r, h := machine(t)
	recorded(t, h, hiddenTests(t))
	for name, setting := range map[string]string{"a line": `{"check":"make test"}`, "empty": `{"check":[]}`, "a program not here": `{"check":["no-such-program-here"]}`,
		"a script the commit lacks": `{"check":["scripts/check.sh"]}`, "a misspelt key": `{"chek":["sh"]}`} {
		t.Run(name, func(t *testing.T) {
			r.Write(".abcd/config.json", `{"experiment":`+setting+`}`)
			r.Commit("set " + name)
			_, err := HasCheck(h.RepoRoot)
			if !errors.Is(err, matrix.ErrCheckSetting) {
				t.Fatalf("HasCheck = %v; want %v", err, matrix.ErrCheckSetting)
			}
			if _, perr := Prepare(context.Background(), h, chosen()); perr == nil || perr.Error() != err.Error() {
				t.Errorf("HasCheck refuses it for %q, and prepare for %v", err, perr)
			}
		})
	}
}

// A write below an experiment's records is refused to an agent on a shell line
// and through a file tool, and a read of them is not.
func TestTheGuardRefusesAWriteBelowAnExperimentsRecords(t *testing.T) {
	_, h := machine(t)
	recorded(t, h, "")
	dir := runDirs(t, h)[0]
	reg := guard.Defaults().ReadingFrom(guard.NewFiles(h.RepoRoot))
	for _, rel := range []string{"run.json", "declaration.json", filepath.Join("trials", "x.json")} {
		p := filepath.Join(dir, rel)
		if !guard.LabMatrixStorePath(p) {
			t.Errorf("a file tool may write %s", rel)
		}
		for _, line := range []string{"echo {} > " + p, "tee " + p, "cp x.json " + p} {
			if d, err := reg.Check(line); err != nil || d.EntryID != "lab-matrix-store-write" {
				t.Errorf("a line writing %s = %+v, %v; want it refused", rel, d, err)
			}
		}
		if d, err := reg.Check("cat " + p); err != nil || d.Verdict == guard.VerdictBlock {
			t.Errorf("a line reading %s = %+v, %v; want it allowed", rel, d, err)
		}
	}
}

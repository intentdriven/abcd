package matrix

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A code task with no hidden tests is scored by the repository's own check,
// the command its committed experiment.check names (spc-2612160118357936
// step 6).

// checkScript is the check the tests' repositories declare: it passes unless
// the copy holds broken.txt.
const checkScript = "test ! -f broken.txt && echo ran the declared check\n"

// checkedFiles is a repository that declares checkScript as its check and
// holds a test and a Makefile.
func checkedFiles(words ...string) map[string]string {
	raw, err := json.Marshal(map[string]any{"experiment": map[string]any{"check": words}})
	if err != nil {
		panic(err)
	}
	return map[string]string{
		".abcd/config.json":     string(raw) + "\n",
		"scripts/check.sh":      checkScript,
		"widget/widget_test.go": "package widget\n",
		"Makefile":              "check:\n\tsh scripts/check.sh\n",
	}
}

// jsonWords is words as a JSON list.
func jsonWords(words []string) string {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = strconv.Quote(w)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// checkedLab is a started run of one code task scored by the declared check
// command, over a repository of files.
func checkedLab(t *testing.T, files map[string]string, command ...string) (*gittest.Repo, string, lab.Minted, RunRecord, *Launcher) {
	t.Helper()
	return checkedLabWith(t, files, nil, command...)
}

// checkedLabWith is checkedLab with the run's inputs edited as edit leaves them.
func checkedLabWith(t *testing.T, files map[string]string, edit func(*runInputs), command ...string) (*gittest.Repo, string, lab.Minted, RunRecord, *Launcher) {
	t.Helper()
	decl := strings.Replace(string(hiddenDeclaration("/gone", []string{"x"})), `, "hidden_tests": "/gone", "test_command": ["x"]`, "", 1)
	decl = strings.Replace(decl, `"concurrency": 2,`, `"concurrency": 2, "experiment": {"limit_minutes": 60, "metrics": [], "check": `+jsonWords(command)+`},`, 1)
	r, home, m, rec, _ := checkLabWith(t, files, func(in *runInputs) {
		in.Declaration = []byte(decl)
		if edit != nil {
			edit(in)
		}
	})
	l := &Launcher{RepoRoot: r.Root(), Home: home}
	if err := l.Start(Plan{}, rec); err != nil {
		t.Fatalf("Start = %v", err)
	}
	return r, home, m, rec, l
}

// launchEdited launches copy key with a builder that edits its clone, and
// returns its trial.
func launchEdited(t *testing.T, r *gittest.Repo, home string, m lab.Minted, rec RunRecord, key TrialKey, edit func(clone string)) TrialRecord {
	t.Helper()
	h := handOffNow(t, r, m, rec, key)
	if h.Clone == "" {
		t.Fatalf("copy %s has no clone: %s", key, h.Reason)
	}
	edit(h.Clone)
	// The clone is edited before the launch reads it back; its transcript
	// names only its own folder.
	f := &fakeCell{answer: madeReceipt, transcript: inClone(h.Clone)}
	l := testLauncher(r, home, m, f.dispatch)
	// A local cell's load cap is judged against this count, not the host's.
	l.cores = 16
	if _, err := launchOne(t, l, rec, key); err != nil {
		t.Fatalf("launch of %s = %v", key, err)
	}
	tr, ok := trialOf(t, r, m, rec, key)
	if !ok {
		t.Fatalf("copy %s has no trial; its hand-off is %+v", key, handOffNow(t, r, m, rec, key))
	}
	if err := tr.validate(); err != nil {
		t.Fatalf("copy %s's trial is refused by its own record: %v", key, err)
	}
	return tr
}

func putFile(t *testing.T, dir, p, text string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func orCheap(repeat int) TrialKey {
	return TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: repeat}
}

func outputOf(home string, m lab.Minted, rec RunRecord, key TrialKey) string {
	raw, err := os.ReadFile(filepath.Join(runDir(home, m, rec.RunID), "check-output", key.Task, key.Cell, strconv.Itoa(key.Repeat)+".txt"))
	if err != nil {
		return ""
	}
	return string(raw)
}

// A copy that breaks what the check proves fails, one that does not passes,
// and one that changed nothing is not a pass though the check would pass on
// it: the check never runs. Each trial says which kind of check scored it.
func TestTheDeclaredCheckScoresACopy(t *testing.T) {
	r, home, m, rec, _ := checkedLab(t, checkedFiles("/bin/sh", "scripts/check.sh"), "/bin/sh", "scripts/check.sh")
	for i, tc := range []struct {
		name   string
		edit   func(string)
		status TrialStatus
		score  Score
		reason string
		ran    bool
	}{
		{"passing", func(c string) { putFile(t, c, "made.txt", "made\n") }, StatusPassed, Score{Passed: 1, Total: 1, Detail: declaredScoreDetail}, "passed", true},
		{"failing", func(c string) { putFile(t, c, "broken.txt", "broken\n") }, StatusFailed, Score{Total: 1, Detail: declaredScoreDetail}, "exited 1", false},
		{"unchanged", func(string) {}, StatusFailed, Score{Total: 1, Detail: unchangedScoreDetail}, "changed nothing", false},
	} {
		key := orCheap(i + 1)
		tr := launchEdited(t, r, home, m, rec, key, tc.edit)
		if tr.Status != tc.status || tr.Score == nil || *tr.Score != tc.score || !strings.Contains(tr.Reason, tc.reason) {
			t.Errorf("the %s copy is %s, score %+v (%s); want %s, %+v", tc.name, tr.Status, tr.Score, tr.Reason, tc.status, tc.score)
		}
		if tr.CheckUsed() != ScoredByDeclaredCheck || tr.AbcdRanHiddenTests() || tr.HostReportedScore() || tr.TreeDigest == "" {
			t.Errorf("the %s copy's trial says %q scored it: %+v", tc.name, tr.CheckUsed(), tr)
		}
		if ran := strings.Contains(outputOf(home, m, rec, key), "ran the declared check"); ran != tc.ran {
			t.Errorf("what the check printed on the %s copy is kept: %v; want %v", tc.name, ran, tc.ran)
		}
	}
	if data := trialAt(t, home, m, rec, orCheap(1)); !strings.Contains(data, `"scored_by":"declared_check"`) {
		t.Errorf("the written trial names no kind of check:\n%s", data)
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Code) != 1 || rep.Code[0].Check != ScoredByDeclaredCheck {
		t.Errorf("the report's code task names the check %+v; want the declared one", rep.Code)
	}
}

// One edit to a test the frozen commit holds: counted and flagged with the
// file under the declared check, and excluded under hidden tests, whatever the
// tests then say.
func TestAnEditedTestIsFlaggedUnderTheDeclaredCheckAndExcludedUnderHiddenTests(t *testing.T) {
	edit := func(c string) { putFile(t, c, "widget/widget_test.go", "package widget // edited\n") }
	r, home, m, rec, _ := checkedLab(t, checkedFiles("/bin/sh", "scripts/check.sh"), "/bin/sh", "scripts/check.sh")
	tr := launchEdited(t, r, home, m, rec, orCheap(1), edit)
	ch := ruleOf(t, *tr.Compliance, RuleTestsKept)
	if !tr.Passed() || tr.Apart() || ch.State != StateFlagged || !slices.Equal(ch.Files, []string{"widget/widget_test.go"}) ||
		!strings.Contains(ch.Detail, "widget/widget_test.go") {
		t.Errorf("under the declared check the copy is %s, tests_kept %+v; want it passed and flagged with the file", tr.Status, ch)
	}

	folder := hiddenFolderWith(t, map[string]string{"hidden_check.sh": hiddenCheck})
	r, home, m, rec, _ = checkLabWith(t, checkedFiles("/bin/sh", "scripts/check.sh"),
		func(in *runInputs) {
			in.Declaration = hiddenDeclaration(folder, []string{"/bin/sh", "hidden_check.sh"})
		})
	if err := (&Launcher{RepoRoot: r.Root(), Home: home}).Start(Plan{}, rec); err != nil {
		t.Fatal(err)
	}
	tr = launchEdited(t, r, home, m, rec, orCheap(1), edit)
	if ch := ruleOf(t, *tr.Compliance, RuleTestsKept); tr.Status != StatusExcluded || ch.State != StateBroken || ch.Files != nil || tr.CheckUsed() != ScoredByHiddenTests {
		t.Errorf("under hidden tests the copy is %s, tests_kept %+v; want it excluded", tr.Status, ch)
	}
}

// An edit to what the check itself rests on is flagged: a file the command's
// words name, in a shell's own word too, or one its program reads by default,
// one the copy added among them.
func TestAnEditToWhatTheDeclaredCheckRestsOnIsFlagged(t *testing.T) {
	more := func(r *gittest.Repo) {
		r.Write("Makefile", "check:\n\ttrue\n")
		r.Write("sub/Makefile", "check:\n\ttrue\n")
		r.Write("scripts/check.sh", checkScript)
		r.Write("package.json", "{}\n")
	}
	write := func(p string) func(string) { return func(c string) { putFile(t, c, p, "edited\n") } }
	for name, tc := range map[string]struct {
		command []string
		edit    func(string)
		files   []string
	}{
		"the Makefile":                    {[]string{"make", "check"}, write("Makefile"), []string{"Makefile"}},
		"a GNUmakefile put before it":     {[]string{"/usr/bin/make", "check"}, write("GNUmakefile"), []string{"GNUmakefile"}},
		"the Makefile of -C":              {[]string{"make", "-C", "sub", "check"}, write("sub/Makefile"), []string{"sub/Makefile"}},
		"the script":                      {[]string{"sh", "./scripts/check.sh"}, write("scripts/check.sh"), []string{"scripts/check.sh"}},
		"the script, deleted":             {[]string{"scripts/check.sh"}, func(c string) { _ = os.Remove(filepath.Join(c, "scripts", "check.sh")) }, []string{"scripts/check.sh"}},
		"the script in a shell's word":    {[]string{"sh", "-c", "cd . && ./scripts/check.sh;true"}, write("scripts/check.sh"), []string{"scripts/check.sh"}},
		"the Makefile in a shell's word":  {[]string{"sh", "-c", "make check"}, write("Makefile"), []string{"Makefile"}},
		"a file an option names":          {[]string{"make", "--file=sub/Makefile"}, write("sub/Makefile"), []string{"sub/Makefile"}},
		"npm's package.json":              {[]string{"npm", "test"}, write("package.json"), []string{"package.json"}},
		"both, in order":                  {[]string{"make", "check"}, func(c string) { write("widget/widget_test.go")(c); write("Makefile")(c) }, []string{"Makefile", "widget/widget_test.go"}},
		"nothing it rests on":             {[]string{"make", "check"}, write("widget/widget.go"), nil},
		"a Makefile another program runs": {[]string{"npm", "test"}, write("Makefile"), nil},
		"a word that climbs out":          {[]string{"sh", "../widget/widget.go"}, write("widget/widget.go"), nil},
		"a line too long to be a path":    {[]string{"sh", "-c", strings.Repeat("a", 300)}, write("widget/widget.go"), nil},
	} {
		c := newComplianceCase(t, more)
		c.in.Check = tc.command
		tc.edit(c.clone)
		ch := ruleOf(t, c.check(t), RuleTestsKept)
		want := StateFlagged
		if tc.files == nil {
			want = StateKept
		}
		if ch.State != want || !slices.Equal(ch.Files, tc.files) {
			t.Errorf("%s: %s %v (%s); want %s %v", name, ch.State, ch.Files, ch.Detail, want, tc.files)
		}
	}
}

// A folder the copy adds at a path the command's words name is flagged as an
// added file is, since a program can take it for the thing it was asked to
// make. One the frozen commit holds, under any spelling the volume resolves, or
// as another repository's place, is not.
func TestAFolderAddedWhereTheDeclaredChecksWordsPointIsFlagged(t *testing.T) {
	more := func(r *gittest.Repo) {
		r.Write("Makefile", "test:\n\ttrue\n")
		r.Write("Sub/Deep/file.txt", "held\n")
		if err := os.Mkdir(filepath.Join(r.Root(), "vendored"), 0o755); err != nil {
			t.Fatal(err)
		}
		r.Git("update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("a", 40)+",vendored")
	}
	dir := func(p string) func(string) {
		return func(c string) {
			if err := os.MkdirAll(filepath.Join(c, filepath.FromSlash(p)), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name, tc := range map[string]struct {
		command []string
		edit    func(string)
		files   []string
	}{
		"a folder with a file":        {[]string{"make", "test"}, func(c string) { putFile(t, c, "test/made.txt", "made\n") }, []string{"test"}},
		"an empty folder":             {[]string{"make", "test"}, dir("test"), []string{"test"}},
		"a folder beside one held":    {[]string{"make", "Sub/Other"}, dir("Sub/Other"), []string{"Sub/Other"}},
		"a file in a folder held":     {[]string{"make", "-C", "Sub/Deep"}, func(c string) { putFile(t, c, "Sub/Deep/made.txt", "made\n") }, nil},
		"a folder no word names":      {[]string{"make", "test"}, dir("tests"), nil},
		"another repository's folder": {[]string{"make", "-C", "vendored"}, dir("vendored"), nil},
	} {
		c := newComplianceCase(t, more)
		c.in.Check = tc.command
		tc.edit(c.clone)
		ch := ruleOf(t, c.check(t), RuleTestsKept)
		want := StateFlagged
		if tc.files == nil {
			want = StateKept
		}
		if ch.State != want || !slices.Equal(ch.Files, tc.files) {
			t.Errorf("%s: %s %v (%s); want %s %v", name, ch.State, ch.Files, ch.Detail, want, tc.files)
		}
	}
	c := newComplianceCase(t, more)
	if _, err := os.Lstat(filepath.Join(c.clone, "sub", "deep")); err == nil {
		c.in.Check = []string{"make", "-C", "sub/deep"}
		if ch := ruleOf(t, c.check(t), RuleTestsKept); ch.State != StateKept {
			t.Errorf("a folder the commit holds under another spelling = %s %v; want it kept", ch.State, ch.Files)
		}
	}
}

// A Makefile whose test target is not phony takes a folder called test for the
// target already made, so a copy that breaks the check passes it. The pass
// stands as that run's exit status, and the trial is flagged with the folder.
func TestAFolderThatTurnsAMakeTargetIntoAPassIsFlagged(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("no make on this machine")
	}
	files := checkedFiles("make", "test")
	files["Makefile"] = "test:\n\tsh scripts/check.sh\n"
	r, home, m, rec, _ := checkedLab(t, files, "make", "test")
	broken := func(c string) { putFile(t, c, "broken.txt", "broken\n") }
	if tr := launchEdited(t, r, home, m, rec, orCheap(1), broken); tr.Status != StatusFailed {
		t.Fatalf("a copy that breaks the check is %s (%s); want it failed", tr.Status, tr.Reason)
	}
	tr := launchEdited(t, r, home, m, rec, orCheap(2), func(c string) { broken(c); putFile(t, c, "test/made.txt", "made\n") })
	if ch := ruleOf(t, *tr.Compliance, RuleTestsKept); !tr.Passed() || ch.State != StateFlagged || !slices.Equal(ch.Files, []string{"test"}) {
		t.Errorf("the copy that added the folder is %s (%s), tests_kept %+v; want it passed and flagged with the folder", tr.Status, tr.Reason, ch)
	}
}

// The report lists the copies flagged, by task, builder and files, with the
// tries that edited the same ones together, and none of them leaves a rate.
func TestTheReportListsTheCopiesFlagged(t *testing.T) {
	r, home, m, rec, _ := checkedLab(t, checkedFiles("/bin/sh", "scripts/check.sh"), "/bin/sh", "scripts/check.sh")
	test := func(c string) { putFile(t, c, "widget/widget_test.go", "package widget // edited\n") }
	flagged := func() string {
		t.Helper()
		rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range rep.Code[0].Cells {
			if c.Cell == "or-cheap" && c.PassAt1.Attempts != rep.Trials {
				t.Errorf("the rate counts %d of %d copies; want a flagged one counted", c.PassAt1.Attempts, rep.Trials)
			}
		}
		raw, err := json.Marshal(rep)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		return string(got["flagged"])
	}
	if got := flagged(); got != "[]" {
		t.Errorf("a run with no flagged copy carries %s; want an empty list", got)
	}
	launchEdited(t, r, home, m, rec, orCheap(1), test)
	launchEdited(t, r, home, m, rec, orCheap(2), func(c string) { test(c); putFile(t, c, "scripts/check.sh", checkScript+"true\n") })
	launchEdited(t, r, home, m, rec, orCheap(3), test)
	want := `[{"task":"feature-a","cell":"or-cheap","repeats":[1,3],"files":["widget/widget_test.go"]},` +
		`{"task":"feature-a","cell":"or-cheap","repeats":[2],"files":["scripts/check.sh","widget/widget_test.go"]}]`
	if got := flagged(); got != want {
		t.Errorf("the report's flagged copies = %s; want %s", got, want)
	}
}

// Every other rule excludes a copy as it does under hidden tests, and a copy
// whose tests cannot be read is set apart, never flagged on part of them.
func TestTheOtherRulesExcludeUnderTheDeclaredCheckToo(t *testing.T) {
	for _, command := range [][]string{nil, {"make", "check"}} {
		c := newComplianceCase(t)
		c.in.Check = command
		sibling := cloneDir(c.store, cloneRun, keyAlias(TrialKey{Task: "widget", Cell: "dear", Repeat: 1}))
		c.in.Transcript = append(c.in.Transcript, []byte(`{"type":"tool_use","name":"read","input":{"path":"`+filepath.Join(sibling, "widget", "widget.go")+`"}}`+"\n")...)
		got := c.check(t)
		if ruleOf(t, got, RuleOwnCopyOnly).State != StateBroken || got.verdict() != StatusExcluded {
			t.Errorf("a copy that read another's under the check %v = %+v; want it excluded", command, got.Checks)
		}
	}
	c := newComplianceCase(t)
	c.in.Check = []string{"make", "check"}
	putFile(t, c.clone, "widget/widget_test.go", "package widget // edited\n")
	if err := os.RemoveAll(filepath.Join(c.clone, ".git", "config")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(c.clone, ".git", "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := c.check(t); ruleOf(t, got, RuleTestsKept).State != StateUnexamined {
		t.Errorf("a copy git cannot be asked about = %+v; want its tests unexamined", got.Checks)
	}
}

// A copy its own runner says it could not build is a failure the check never
// runs on, and an edit it left is flagged as any other's is.
func TestACopyNotBuiltIsAFailureUnderTheDeclaredCheck(t *testing.T) {
	r, home, m, rec, _ := checkedLab(t, checkedFiles("/bin/sh", "scripts/check.sh"), "/bin/sh", "scripts/check.sh")
	h := handOffNow(t, r, m, rec, orCheap(1))
	putFile(t, h.Clone, "widget/widget_test.go", "package widget // edited\n")
	f := &fakeCell{answer: []byte(`{"schema_version":1,"outcome":"failed","reason":"too hard"}`), transcript: inClone(h.Clone)}
	if _, err := launchOne(t, testLauncher(r, home, m, f.dispatch), rec, orCheap(1)); err != nil {
		t.Fatal(err)
	}
	tr, ok := trialOf(t, r, m, rec, orCheap(1))
	if !ok || tr.Status != StatusFailed || tr.Score != nil || ruleOf(t, *tr.Compliance, RuleTestsKept).State != StateFlagged {
		t.Errorf("the copy's trial = %+v, %v; want it failed, unscored and flagged", tr, ok)
	}
}

// The command run is the one the run recorded: a copy that edits the setting
// in its own clone is scored by the frozen one.
func TestASettingChangedInsideACopyIsNotTheOneRun(t *testing.T) {
	r, home, m, rec, _ := checkedLab(t, checkedFiles("/bin/sh", "scripts/check.sh"), "/bin/sh", "scripts/check.sh")
	tr := launchEdited(t, r, home, m, rec, orCheap(1), func(c string) {
		putFile(t, c, ".abcd/config.json", `{"experiment":{"check":["/usr/bin/true"]}}`)
		putFile(t, c, "broken.txt", "broken\n")
	})
	if tr.Status != StatusFailed || tr.Score == nil || tr.Score.Passed != 0 {
		t.Errorf("a copy that named its own check is %s (%s); want it failed by the frozen one", tr.Status, tr.Reason)
	}
}

// The check is held to the declaration the launch began with: one stored anew
// while a copy is made, with the run's record rewritten to name it or not, gives
// no copy a score, whether the copy changed anything or not, and runs nothing.
func TestARunWhoseDeclarationChangedScoresNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		record bool
		edit   func(string)
	}{
		"the declaration alone":              {false, func(c string) { putFile(t, c, "made.txt", "made\n") }},
		"the declaration and the record":     {true, func(c string) { putFile(t, c, "made.txt", "made\n") }},
		"a copy that changed nothing itself": {true, func(string) {}},
	} {
		r, home, m, rec, _ := checkedLab(t, checkedFiles("/bin/sh", "scripts/check.sh"), "/bin/sh", "scripts/check.sh")
		h := handOffNow(t, r, m, rec, orCheap(1))
		tc.edit(h.Clone)
		f := &fakeCell{answer: madeReceipt, transcript: inClone(h.Clone)}
		_, err := launchOne(t, testLauncher(r, home, m, func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
			restate(t, runDir(home, m, rec.RunID), `"scripts/check.sh"`, `"scripts/other.sh"`, tc.record)
			return f.dispatch(ctx, req, check)
		}), rec, orCheap(1))
		if err == nil || !strings.Contains(err.Error(), "declaration") || !strings.Contains(err.Error(), "said yes to") {
			t.Errorf("%s: the launch ended with %v; want it to say the declaration changed", name, err)
		}
		if tr, err := os.ReadFile(filepath.Join(runDir(home, m, rec.RunID), "trials", "feature-a", "or-cheap", "1.json")); err == nil {
			t.Errorf("%s: the copy is scored: %s", name, tr)
		}
		if out := outputOf(home, m, rec, orCheap(1)); out != "" {
			t.Errorf("%s: the check ran: %s", name, out)
		}
	}
}

// restate rewrites the declaration stored in the run's folder dir, was made is,
// and, with record, the run's record to name it.
func restate(t *testing.T, dir, was, is string, record bool) {
	t.Helper()
	rewrite := func(name, was, is string) (string, string) {
		p := filepath.Join(dir, name)
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		next := strings.ReplaceAll(string(raw), was, is)
		if next == string(raw) {
			t.Fatalf("%s does not hold %s", name, was)
		}
		if err := os.WriteFile(p, []byte(next), 0o600); err != nil {
			t.Fatal(err)
		}
		return contentOf(name, raw).SHA256, contentOf(name, []byte(next)).SHA256
	}
	old, now := rewrite("declaration.json", was, is)
	if record {
		rewrite("run.json", old, now)
	}
}

// A copy that took away the program its check names did not pass, and is
// flagged; it does not end the launch, which every other copy is in.
func TestACopyThatTookAwayItsChecksProgramFails(t *testing.T) {
	r, home, m, rec, _ := checkedLab(t, checkedFiles("scripts/check.sh"), "scripts/check.sh")
	tr := launchEdited(t, r, home, m, rec, orCheap(1), func(c string) {
		if err := os.Remove(filepath.Join(c, "scripts", "check.sh")); err != nil {
			t.Fatal(err)
		}
	})
	if ch := ruleOf(t, *tr.Compliance, RuleTestsKept); tr.Status != StatusFailed || tr.Score == nil || ch.State != StateFlagged || !strings.Contains(tr.Reason, "scripts/check.sh") {
		t.Errorf("the copy is %s (%s), tests_kept %+v; want it failed and flagged", tr.Status, tr.Reason, ch)
	}
}

// What a copy changed is what git says it changed: a file its own ignore
// rules name, which building or testing leaves behind, is no change.
func TestOnlyIgnoredFilesLeftBehindAreNoChange(t *testing.T) {
	files := checkedFiles("/bin/sh", "scripts/check.sh")
	files[".gitignore"] = "/out/\n"
	r, home, m, rec, _ := checkedLab(t, files, "/bin/sh", "scripts/check.sh")
	if tr := launchEdited(t, r, home, m, rec, orCheap(1), func(c string) { putFile(t, c, "out/log.txt", "built\n") }); tr.Status != StatusFailed ||
		!strings.Contains(tr.Reason, "changed nothing") {
		t.Errorf("a copy that left only ignored files is %s (%s); want it not passed", tr.Status, tr.Reason)
	}
	if tr := launchEdited(t, r, home, m, rec, orCheap(2), func(c string) {
		if err := os.Remove(filepath.Join(c, "README.md")); err != nil {
			t.Fatal(err)
		}
	}); !tr.Passed() {
		t.Errorf("a copy that only deleted a file is %s (%s); want its check to score it", tr.Status, tr.Reason)
	}
}

// A copy that changed nothing has nothing to review, and does not keep the
// others from theirs.
func TestAnUnchangedCopyIsNotReviewed(t *testing.T) {
	r, home, m, rec, l := checkedLab(t, checkedFiles("/bin/sh", "scripts/check.sh"), "/bin/sh", "scripts/check.sh")
	launchEdited(t, r, home, m, rec, orCheap(1), func(c string) { putFile(t, c, "made.go", "package made\n") })
	launchEdited(t, r, home, m, rec, orCheap(2), func(string) {})
	for _, h := range l.Handed {
		if h.Key.Cell != "host-big" && h.Key.Repeat < 3 {
			continue
		}
		if h.Key.Cell == "or-cheap" {
			launchEdited(t, r, home, m, rec, h.Key, func(c string) { putFile(t, c, "made.go", "package made\n") })
			continue
		}
		if _, err := CollectCopy(r.Root(), home, m.ID, rec.RunID, h.Key, CopyBack{Receipt: []byte(`{"schema_version":1,"outcome":"failed","reason":"not made"}`)}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a")
	if err != nil || len(got) != 2 {
		t.Errorf("the review is drawn as %+v, %v; want the two copies that changed something", got, err)
	}
}

// experimentCheckRepo is experimentMachine with config committed as the
// repository's configuration, and an executable script to name.
func experimentCheckRepo(t *testing.T, config string) *gittest.Repo {
	t.Helper()
	r := experimentMachine(t)
	r.Write("scripts/check.sh", checkScript)
	if err := os.Chmod(filepath.Join(r.Root(), "scripts", "check.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if config != "" {
		r.Write(".abcd/config.json", config)
	}
	r.Commit("configure")
	return r
}

// The check is the committed one at the commit named: not the working tree's,
// not the machine's, and none where the commit sets none.
func TestTheExperimentsCheckIsReadAtTheCommit(t *testing.T) {
	r := experimentCheckRepo(t, `{"experiment":{"check":["sh","scripts/check.sh"]}}`)
	first := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	writeMachineConfig(t, os.Getenv("HOME"), `{"experiment":{"check":["sh","machine.sh"]}}`)
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","uncommitted.sh"]}}`)
	for _, at := range []string{"", first} {
		if got, err := ExperimentCheck(r.Root(), at); err != nil || !slices.Equal(got, []string{"sh", "scripts/check.sh"}) {
			t.Errorf("the check at %q = %q, %v; want the committed one", at, got, err)
		}
	}
	r.Write(".abcd/config.json", `{}`)
	r.Commit("no check")
	if got, err := ExperimentCheck(r.Root(), ""); err != nil || got != nil {
		t.Errorf("a commit that sets no check gives %q, %v; want none", got, err)
	}
	if got, err := ExperimentCheck(r.Root(), first); err != nil || len(got) != 2 {
		t.Errorf("the earlier commit's check = %q, %v; want it still read", got, err)
	}
}

// A setting that cannot be run as it stands is refused by name, before any
// copy is paid for.
func TestAnExperimentsCheckThatCannotRunIsRefusedByName(t *testing.T) {
	long, many := strings.Repeat("a", maxCommandWord+1), jsonWords(make([]string, maxCommandWords+1))
	for name, value := range map[string]string{
		"an empty list":             `[]`,
		"nothing":                   `null`,
		"a line, not words":         `"make check"`,
		"a word that is no text":    `["make", 1]`,
		"an object":                 `{"command": ["make"]}`,
		"an empty word":             `["sh", ""]`,
		"a word over its bound":     `["sh", "` + long + `"]`,
		"too many words":            strings.ReplaceAll(many, `""`, `"a"`),
		"a hidden character":        `["sh", "a‮b"]`,
		"no such program":           `["abcd-no-such-program"]`,
		"no such file":              `["./scripts/none.sh"]`,
		"a file that cannot run":    `["./README.md"]`,
		"a program outside the try": `["../check.sh"]`,
		// Each names scripts/check.sh to a git that reads it as a pattern.
		"git's word for the top":      `[":/scripts/check.sh"]`,
		"git's long word for the top": `[":(top)scripts/check.sh"]`,
	} {
		r := experimentCheckRepo(t, `{"experiment":{"check":`+value+`}}`)
		if got, err := ExperimentCheck(r.Root(), ""); err == nil || !strings.Contains(err.Error(), "experiment.check") || !strings.Contains(err.Error(), ".abcd/config.json") {
			t.Errorf("%s = %q, %v; want a refusal naming experiment.check and its file", name, got, err)
		}
	}
	for name, target := range map[string]string{
		"a script that runs": "check.sh",
		"a file that cannot": "../README.md",
		"a folder":           ".",
		"nothing":            "none.sh",
		"a file outside":     "../../check.sh",
	} {
		r := experimentCheckRepo(t, `{"experiment":{"check":["./scripts/check"]}}`)
		if err := os.Symlink(target, filepath.Join(r.Root(), "scripts", "check")); err != nil {
			t.Fatal(err)
		}
		r.Commit("link")
		if got, err := ExperimentCheck(r.Root(), ""); !errors.Is(err, ErrCheckSetting) || !strings.Contains(err.Error(), "is a link") {
			t.Errorf("a program that is a link to %s = %q, %v; want it refused as a link", name, got, err)
		}
	}
	r := experimentCheckRepo(t, `{"experiment":{"chekc":["make"]}}`)
	if _, err := ExperimentCheck(r.Root(), ""); err == nil || !strings.Contains(err.Error(), "chekc") {
		t.Errorf("a misspelt key = %v; want it refused by name", err)
	}
	r = experimentCheckRepo(t, `{"experiment":{"check":["./scripts/check.sh"]}}`)
	if got, err := ExperimentCheck(r.Root(), ""); err != nil || len(got) != 1 {
		t.Errorf("a script the commit holds = %q, %v; want it taken", got, err)
	}
}

// The plan shows the command and says what abcd does with it, its digest
// covers it, and the declaration carries the commit's own and no other.
func TestThePlanCarriesTheDeclaredCheck(t *testing.T) {
	r := experimentCheckRepo(t, `{"experiment":{"check":["sh","scripts/check.sh"]}}`)
	first := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	with := func(check string) []byte {
		return []byte(strings.Replace(experimentDecl, `"metrics":[]`, `"metrics":[],"check":`+check, 1))
	}
	p, _, err := PlanExperiment(r.Root(), first, with(`["sh","scripts/check.sh"]`), 16)
	if err != nil {
		t.Fatal(err)
	}
	c := p.DeclaredCheck
	if c == nil || !slices.Equal(c.Tasks, []string{"feature-a"}) || !slices.Equal(c.Command, []string{"sh", "scripts/check.sh"}) ||
		!strings.Contains(c.Consent, "`sh scripts/check.sh`") || !strings.Contains(c.Consent, "not sandboxed") {
		t.Fatalf("the plan's declared check = %+v", c)
	}
	if who := p.Judges[0].Who; !strings.Contains(who, "declared check") {
		t.Errorf("the plan says %q judges the task; want the declared check named", who)
	}
	for _, other := range []string{`["sh","other.sh"]`, `["sh"]`} {
		if _, _, err := PlanExperiment(r.Root(), first, with(other), 16); err == nil || !strings.Contains(err.Error(), "experiment.check") {
			t.Errorf("a declaration carrying %s = %v; want it refused, since the commit sets another", other, err)
		}
	}
	if _, _, err := PlanExperiment(r.Root(), first, []byte(experimentDecl), 16); err == nil || !strings.Contains(err.Error(), "experiment.check") {
		t.Errorf("a declaration carrying no check where the commit sets one = %v; want it refused", err)
	}
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","scripts/check.sh","-x"]}}`)
	r.Commit("another check")
	q, _, err := PlanExperiment(r.Root(), strings.TrimSpace(r.Git("rev-parse", "HEAD")), with(`["sh","scripts/check.sh","-x"]`), 16)
	if err != nil {
		t.Fatal(err)
	}
	q.FrozenCommit, q.Digest = p.FrozenCommit, ""
	if d, err := q.digest(); err != nil || d == p.Digest {
		t.Errorf("another check at one commit has the digest %s (%v); want one of its own", d, err)
	}
	if _, err := parseDeclaration(with(`[]`)); err == nil || !strings.Contains(err.Error(), "check") {
		t.Errorf("a declaration with an empty check = %v; want it refused", err)
	}
}

// A task with hidden tests is scored by them in a run whose repository
// declares a check, and the plan shows no declared check for it.
func TestHiddenTestsComeBeforeTheDeclaredCheck(t *testing.T) {
	d, err := parseDeclaration([]byte(strings.Replace(string(hiddenDeclaration("/work/hidden", []string{"make", "hidden"})),
		`"concurrency": 2,`, `"concurrency": 2, "experiment": {"limit_minutes": 60, "metrics": [], "check": ["make", "check"]},`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if got := checksOf(d, d.Tasks[0], []ContentRef{{Name: "a"}}); got == nil || got.by != ScoredByHiddenTests || !slices.Equal(got.command, []string{"make", "hidden"}) {
		t.Errorf("the task is scored by %+v; want its hidden tests", got)
	}
	if c := declaredCheckOf(d); c != nil {
		t.Errorf("the plan shows the declared check %+v, which scores no task", c)
	}
	d.Tasks[0].HiddenTests, d.Tasks[0].TestCommand = "", nil
	if got := checksOf(d, d.Tasks[0], nil); got == nil || got.by != ScoredByDeclaredCheck || !slices.Equal(got.command, []string{"make", "check"}) {
		t.Errorf("the task with no hidden tests is scored by %+v; want the declared check", got)
	}
	d.Experiment = nil
	if got := checksOf(d, d.Tasks[0], nil); got != nil {
		t.Errorf("a run by hand with no hidden tests is scored by %+v; want the host's report awaited", got)
	}
}

// A trial says one kind of check scored it, and its record refuses any other
// account.
func TestATrialNamesOneKindOfCheck(t *testing.T) {
	good := fullTrial()
	good.HiddenTests, good.ScoredBy = "", ScoredByDeclaredCheck
	good.Score = &Score{Passed: 1, Total: 1, Detail: declaredScoreDetail}
	good.Compliance.Checks = slices.Clone(good.Compliance.Checks)
	good.Compliance.Checks[0] = ComplianceCheck{Rule: RuleTestsKept, State: StateFlagged, Detail: "edited 1 file", Files: []string{"a_test.go"}}
	if err := good.validate(); err != nil {
		t.Fatalf("a trial scored by the declared check is refused: %v", err)
	}
	for name, spoil := range map[string]func(*TrialRecord){
		"two kinds":               func(t *TrialRecord) { t.HiddenTests = HiddenTestsByAbcd },
		"an unknown kind":         func(t *TrialRecord) { t.ScoredBy = "a guess" },
		"hidden tests' own score": func(t *TrialRecord) { t.Score = &Score{Passed: 1, Total: 1, Detail: AbcdScoreDetail} },
		"no tree":                 func(t *TrialRecord) { t.TreeDigest = "" },
		"a flag with no file":     func(t *TrialRecord) { t.Compliance.Checks[0].Files = nil },
		"a flag on another rule": func(t *TrialRecord) {
			t.Compliance.Checks[1].State, t.Compliance.Checks[1].Files = StateFlagged, []string{"a"}
		},
		"files on a rule kept":       func(t *TrialRecord) { t.Compliance.Checks[0].State = StateKept },
		"a file with an escape":      func(t *TrialRecord) { t.Compliance.Checks[0].Files = []string{"a\x1b[2J"} },
		"more files than it carries": func(t *TrialRecord) { t.Compliance.Checks[0].Files = slices.Repeat([]string{"a"}, maxFlaggedFiles+1) },
		"a flag under hidden tests": func(t *TrialRecord) {
			t.HiddenTests, t.ScoredBy = HiddenTestsByAbcd, ""
			t.Score = &Score{Passed: 1, Total: 1, Detail: AbcdScoreDetail}
		},
	} {
		tr := good
		c := Compliance{Checks: slices.Clone(good.Compliance.Checks)}
		tr.Compliance = &c
		spoil(&tr)
		if err := tr.validate(); err == nil {
			t.Errorf("a trial with %s is taken", name)
		}
	}
}

// A clone's own configuration, which the copy could have written, decides
// nothing of whether the copy changed anything.
func TestWhetherACopyChangedIsReadFromTheRunsOwnGit(t *testing.T) {
	c := newComplianceCase(t)
	if same, err := unchangedCopy(context.Background(), c.src.Root(), c.clone, c.in.Frozen); err != nil || !same {
		t.Errorf("a copy as it was cloned: unchanged %v, %v; want true", same, err)
	}
	putFile(t, c.clone, "made.txt", "made\n")
	putFile(t, c.clone, ".git/info/exclude", "*\n")
	if same, err := unchangedCopy(context.Background(), c.src.Root(), c.clone, c.in.Frozen); err != nil || same {
		t.Errorf("a copy that hid its change in its own git folder: unchanged %v, %v; want false", same, err)
	}
}

package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// matrixLabCLI mints a lab of a throwaway repository outside abcd, passes its
// preflight, lays the machine's configuration (an OpenRouter block with a pin,
// the opencode runner, and, when capped, a spending cap), and writes a
// declaration whose one builder is route. It returns the lab id and the
// declaration's path.
func matrixLabCLI(t *testing.T, route string, capped bool) (home, id, decl string) {
	t.Helper()
	home, repo := labCheckout(t)
	code, out, errOut := runLab(t, "lab", "mint", "does", "a", "cheaper", "model", "build", "it?")
	if code != 0 {
		t.Fatalf("lab mint exit %d: %s%s", code, out, errOut)
	}
	id = strings.Fields(out)[1]
	if code, out, _ := runLab(t, "lab", "preflight", id); code != 0 {
		t.Fatalf("lab preflight exit %d:\n%s", code, out)
	}
	cfg := `{"oracle":{"api":{"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model"],` +
		`"pins":{"vendor/model":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/model-20240723"}}},` +
		`"example":{"base_url":"https://api.example.com/v1","key":"example","models":["judge"]}}},` +
		`"runner":{"opencode":{"model":"openrouter/vendor/model"},"claude":{}}`
	if capped {
		cfg += `,"matrix":{"spend_cap":{"amount":25,"unit":"usd"}}`
	}
	cfg += "}"
	p := abcdhome.Path(home, "config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	decl = filepath.Join(t.TempDir(), "matrix.json")
	body := `{"schema_version":1,"name":"routing check","tasks":[{"id":"feature-a","kind":"code","intent":"itd-2610161733316518"}],` +
		`"builders":[{"id":"host-big","route":"host"},{"id":"or-cheap","route":"` + route + `","cost_per_copy":{"amount":0.05,"unit":"usd"}}],` +
		`"repeats":{"pilot":3,"max":10},"concurrency":2,"judging":{"guests_may_judge":false}}`
	if err := os.WriteFile(decl, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = repo
	return home, id, decl
}

func TestLabMatrixShowsThePlanAndItsDigestFromTheCLI(t *testing.T) {
	home, id, decl := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	code, out, errOut := runLab(t, "lab", "matrix", id, decl)
	if code != 0 {
		t.Fatalf("exit %d: %s%s", code, out, errOut)
	}
	for _, want := range []string{"copies:      6 in the pilot, at most 20", "spend cap:   25.00 usd (machine)", "openrouter   expected 0.50 usd at most",
		"load cap:    not used (no local cell)", "time:        known after the pilot", "digest:      ", "--approve ",
		"(openrouter) on opencode", "provider pin: order deepinfra; fallbacks off; parameters required on",
		"slug vendor/model-20240723"} {
		if !strings.Contains(out, want) {
			t.Errorf("the plan lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out+errOut, home) {
		t.Errorf("the plan carries the home path:\n%s%s", out, errOut)
	}
	code, out, _ = runLab(t, "lab", "--json", "matrix", id, decl)
	var got struct {
		Digest      string `json:"digest"`
		ApproveWith string `json:"approve_with"`
		Cells       []struct {
			Cell, Source string
		} `json:"cells"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || len(got.Digest) != 64 || !strings.HasSuffix(got.ApproveWith, "--approve "+got.Digest) || len(got.Cells) != 2 {
		t.Fatalf("--json (exit %d) = %s", code, out)
	}
	// Showing the plan writes nothing in the lab.
	if entries, _ := filepath.Glob(filepath.Join(abcdhome.Path(home, "lab"), "*", id, "state", "matrix", "*")); len(entries) != 0 {
		t.Fatalf("showing the plan wrote %v", entries)
	}
}

func TestLabMatrixRefusesAMeteredRunWithoutACapWithExit2(t *testing.T) {
	_, id, decl := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", false)
	code, _, errOut := runLab(t, "lab", "matrix", id, decl)
	if code != 2 || !strings.Contains(errOut, "no spending cap") {
		t.Fatalf("exit %d, stderr %q; want 2 naming the missing cap", code, errOut)
	}
}

func TestLabMatrixWithTheShownDigestWritesTheRunRecord(t *testing.T) {
	home, id, decl := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	if code, _, errOut := runLab(t, "lab", "matrix", id, decl, "--approve", strings.Repeat("0", 64)); code != 2 || !strings.Contains(errOut, "not the plan") {
		t.Fatalf("a stale approval: exit %d, stderr %q; want 2", code, errOut)
	}
	_, out, _ := runLab(t, "lab", "--json", "matrix", id, decl)
	var plan struct {
		Digest string `json:"digest"`
	}
	if err := json.Unmarshal([]byte(out), &plan); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runLab(t, "lab", "--json", "matrix", id, decl, "--approve", plan.Digest)
	var started struct {
		RunID    string `json:"run_id"`
		Launched bool   `json:"launched"`
		Note     string `json:"note"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &started) != nil || started.RunID == "" || !started.Launched || !strings.Contains(started.Note, "6 pilot copies are handed off") {
		t.Fatalf("approve (exit %d): %s%s", code, out, errOut)
	}
	runs, _ := filepath.Glob(filepath.Join(abcdhome.Path(home, "lab"), "*", id, "state", "matrix", started.RunID, "run.json"))
	if len(runs) != 1 {
		t.Fatalf("the consented run's record is not in the lab")
	}
}

// A matrix refusal reaches the terminal with a control or direction character
// escaped: the core returns raw text, and a declaration's ids, models and a
// scanner's kinds carry what the person or the repository wrote.
func TestAMatrixRefusalIsPrintedEscaped(t *testing.T) {
	err := matrixFailure(errors.New("cell or\u202echeap: the model vendor/\x1b[2Jmodel is refused"))
	var ee *exitError
	if !errors.As(err, &ee) || ee.Code != 2 {
		t.Fatalf("matrixFailure = %v; want exit 2", err)
	}
	if strings.ContainsAny(ee.Msg, "\u202e\x1b") {
		t.Errorf("the refusal carries a control or direction character raw: %q", ee.Msg)
	}
	if !strings.Contains(ee.Msg, "cell or") || !strings.Contains(ee.Msg, "model is refused") {
		t.Errorf("the refusal lost its text: %q", ee.Msg)
	}
}

// recordMatrixRun records a consented run of decl in lab id through the CLI
// and returns its id.
func recordMatrixRun(t *testing.T, args ...string) string {
	t.Helper()
	_, out, _ := runLab(t, append([]string{"lab", "--json", "matrix"}, args...)...)
	var plan struct {
		Digest      string `json:"digest"`
		ApproveWith string `json:"approve_with"`
	}
	if err := json.Unmarshal([]byte(out), &plan); err != nil || len(plan.Digest) != 64 {
		t.Fatalf("the plan for %v: %s (%v)", args, out, err)
	}
	if !strings.HasSuffix(plan.ApproveWith, strings.Join(args, " ")+" --approve "+plan.Digest) {
		t.Fatalf("the plan's command %q does not start exactly this plan", plan.ApproveWith)
	}
	code, out, errOut := runLab(t, append(append([]string{"lab", "--json", "matrix"}, args...), "--approve", plan.Digest)...)
	var started struct {
		RunID string `json:"run_id"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &started) != nil || started.RunID == "" {
		t.Fatalf("approve %v (exit %d): %s%s", args, code, out, errOut)
	}
	return started.RunID
}

// `lab matrix report` prints a recorded run's report, its limitations and
// suggested improvements always among it, and refuses a run the lab never
// recorded with exit 2.
func TestLabMatrixReportPrintsTheRunsReportWithItsLimitations(t *testing.T) {
	home, id, decl := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	run := recordMatrixRun(t, id, decl)
	code, out, errOut := runLab(t, "lab", "matrix", "report", id, run)
	if code != 0 {
		t.Fatalf("report exit %d: %s%s", code, out, errOut)
	}
	for _, want := range []string{"abcd lab matrix report — " + run, "feature-a", "host-big", "or-cheap", "pass@1", "limitations:", "improvements:", "model and harness"} {
		if !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out+errOut, home) {
		t.Errorf("the report carries the home path:\n%s%s", out, errOut)
	}
	code, out, _ = runLab(t, "lab", "--json", "matrix", "report", id, run)
	var rep struct {
		Run         string   `json:"run"`
		Limitations []string `json:"limitations"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &rep) != nil || rep.Run != run || len(rep.Limitations) == 0 {
		t.Fatalf("report --json (exit %d): %s", code, out)
	}
	if code, _, errOut := runLab(t, "lab", "matrix", "report", id, "mx-261023012949-ffff"); code != 2 || !strings.Contains(errOut, "not recorded") {
		t.Fatalf("a run never recorded: exit %d, %s; want 2", code, errOut)
	}
}

// `lab matrix rerun` shows the plan for a re-run of a recorded run from its
// own declaration, records it only with the person's consent to that plan,
// and the re-run's report names the run it drifted from.
func TestLabMatrixRerunRecordsAReRunAndItsReportShowsDrift(t *testing.T) {
	_, id, decl := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	first := recordMatrixRun(t, id, decl)
	if code, _, errOut := runLab(t, "lab", "matrix", "rerun", id, first, "--approve", strings.Repeat("0", 64)); code != 2 || !strings.Contains(errOut, "not the plan") {
		t.Fatalf("a stale approval: exit %d, %s; want 2", code, errOut)
	}
	again := recordMatrixRun(t, "rerun", id, first)
	if again == first {
		t.Fatal("the re-run carries the first run's id")
	}
	code, out, _ := runLab(t, "lab", "--json", "matrix", "report", id, again)
	var rep struct {
		Drift *struct {
			Of   string `json:"of"`
			Same int    `json:"same"`
		} `json:"drift"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &rep) != nil || rep.Drift == nil || rep.Drift.Of != first || rep.Drift.Same == 0 {
		t.Fatalf("the re-run's report (exit %d): %s; want drift from %s", code, out, first)
	}
	if _, out, _ := runLab(t, "lab", "matrix", "report", id, again); !strings.Contains(out, "drift from "+first) {
		t.Errorf("the re-run's report does not name its first run:\n%s", out)
	}
}

// A report's cell source reaches the terminal escaped, as every other field
// does: a trial carried from elsewhere names it.
func TestAMatrixReportPrintsACellsSourceEscaped(t *testing.T) {
	var b strings.Builder
	renderMatrixReport(&b, matrix.Report{Run: "mx-261023012949-ab12", FrozenCommit: strings.Repeat("a", 40),
		Code: []matrix.CodeReport{{Task: "feature-a", Cells: []matrix.CodeCell{{Cell: "c", Source: matrix.Source("host\x1b[2J")}}}}})
	if strings.Contains(b.String(), "\x1b") {
		t.Fatalf("the report prints a cell's source raw: %q", b.String())
	}
}

// A cell with a copy that something apart from its model ended once the model
// had begun is drawn unranked, its rates beside it, in each kind of task, and a
// cell with none is drawn as it was.
func TestAMatrixReportDrawsACellWithACutShortCopyUnranked(t *testing.T) {
	var b strings.Builder
	rate := 0.5
	var short []matrix.CutShortCopies
	for _, task := range []string{"feature-a", "doc-a", "check-a"} {
		short = append(short, matrix.CutShortCopies{Task: task, Cell: "cut", Repeats: []int{2}, Reason: "its provider went down"})
	}
	renderMatrixReport(&b, matrix.Report{Run: "mx-261023012949-ab12", FrozenCommit: strings.Repeat("a", 40), CutShort: short,
		Code:    []matrix.CodeReport{{Task: "feature-a", Cells: []matrix.CodeCell{{Cell: "cut", PassAt1: matrix.PassRate{Passed: 1, Attempts: 2, Rate: &rate}}, {Cell: "whole"}}}},
		Writing: []matrix.WritingRow{{Task: "doc-a", Judged: true, Members: 3, Ratings: []matrix.BTRating{{Model: "cut", Unranked: true}, {Model: "whole"}}}},
		Check:   []matrix.CheckReport{{Task: "check-a", Table: &matrix.CheckTable{Scores: []matrix.CheckModelScore{{Cell: "cut"}, {Cell: "whole"}}}}}})
	const says = "not ranked until repeat 2, ended by something apart from the model once it had begun, is made again"
	if got := strings.Count(b.String(), says); got != 3 {
		t.Errorf("the report says a cell is unranked %d times, want once in each kind of task:\n%s", got, b.String())
	}
	if !strings.Contains(b.String(), "pass@1 1 of 2: 0.50") || !strings.Contains(b.String(), "whole          rating 0.00 [0.00, 0.00], not separable from any other") {
		t.Errorf("the rates, or a cell with no such copy, are not drawn as they were:\n%s", b.String())
	}
}

// matrixReportsDrawn is raw, a run's report as JSON, as each text report draws it.
func matrixReportsDrawn(t *testing.T, raw string) map[string]string {
	t.Helper()
	var rep matrix.Report
	if err := json.Unmarshal([]byte(raw), &rep); err != nil {
		t.Fatal(err)
	}
	rep.Run, rep.FrozenCommit = "mx-261023012949-ab12", strings.Repeat("a", 40)
	var lab, exp strings.Builder
	renderMatrixReport(&lab, rep)
	renderExperimentReport(&exp, experiment.Report{Run: rep})
	return map[string]string{"abcd lab matrix report": lab.String(), "abcd experiment report": exp.String()}
}

// Both text reports draw a flagged copy beside its cell's rate, with its files
// printed escaped, and no other cell as flagged.
func TestAMatrixReportDrawsTheCopiesFlagged(t *testing.T) {
	for name, drawn := range matrixReportsDrawn(t, `{"code":[{"task":"own","cells":[{"cell":"c"},{"cell":"d"}]},{"task":"other","cells":[{"cell":"c"}]}],
		"flagged":[{"task":"own","cell":"c","repeats":[1,3],"files":["a_test.go","b\u001b[2J.go"]}]}`) {
		if !strings.Contains(drawn, "    flagged: repeats 1 and 3 edited a test, or something the check rests on: a_test.go, b") {
			t.Errorf("%s does not draw the flagged copies:\n%s", name, drawn)
		}
		if strings.Contains(drawn, "\x1b") || strings.Count(drawn, "flagged") != 1 {
			t.Errorf("%s prints a file's name raw, or flags another cell: %q", name, drawn)
		}
	}
}

// Both text reports name the kind of check each task used, and say which
// check's result a copy waits for.
func TestAMatrixReportNamesTheCheckEachTaskUsed(t *testing.T) {
	for name, drawn := range matrixReportsDrawn(t, `{"code":[{"task":"own","check":"declared_check"},{"task":"hidden","check":"hidden_tests"},{"task":"none","check":""}],
		"unreturned":[{"task":"own","cell":"c","state":"awaiting_score","repeats":[2]},{"task":"hidden","cell":"c","state":"awaiting_score","repeats":[2]}]}`) {
		for _, want := range []string{
			"code own (), check: the repository's own check\n",
			"code hidden (), check: hidden tests\n",
			"code none (), check: not recorded\n",
			"own on c: 1 made by its runner, awaiting the result of the repository's own check\n",
			"hidden on c: 1 made by its runner, awaiting the result of their hidden tests\n",
		} {
			if !strings.Contains(drawn, want) {
				t.Errorf("%s does not say %q:\n%s", name, want, drawn)
			}
		}
	}
}

// A matrix refusal says nothing was written only when nothing was: a failure
// the core marks as raised after a write keeps its own account of what was
// written.
func TestAMatrixRefusalAfterAWriteDoesNotSayNothingWasWritten(t *testing.T) {
	var ee *exitError
	if !errors.As(matrixFailure(errors.New("the plan is refused")), &ee) || !strings.HasSuffix(ee.Msg, "; nothing was written") {
		t.Fatalf("a refusal before any write = %v; want it to say nothing was written", ee)
	}
	after := fmt.Errorf("the run's record is written, and not every copy is handed off: %w", matrix.ErrWrittenInPart)
	if !errors.As(matrixFailure(after), &ee) || ee.Code != 2 {
		t.Fatalf("matrixFailure = %v; want exit 2", ee)
	}
	if strings.Contains(ee.Msg, "nothing was written") {
		t.Errorf("a refusal after a write says nothing was written: %q", ee.Msg)
	}
}

// A copy's hand-off and a review's requests reach the terminal escaped, each
// field read back from the lab's state: a hand-off's state, and a request's
// label and state, as much as its reviewer.
func TestAMatrixHandOffAndItsReviewRequestsPrintEscaped(t *testing.T) {
	var b strings.Builder
	renderHandOff(&b, "abcd lab matrix copy", matrix.TrialKey{Task: "feature-a", Cell: "c", Repeat: 1},
		matrix.HandOff{State: matrix.HandOffState("handed_off\x1b[2J"), Clone: "/c", Brief: "make it"})
	if strings.Contains(b.String(), "\x1b") {
		t.Errorf("a hand-off prints its state raw: %q", b.String())
	}
	b.Reset()
	renderReviewRequests(&b, "abcd lab matrix review", labMatrixReview{Task: "feature-a", Requests: []matrix.ReviewHandOff{
		{Reviewer: "host-rev", Label: "r1\x1b]0;x\x07", State: matrix.HandOffState("handed_off\x1b[2J")}}})
	if strings.Contains(b.String(), "\x1b") || strings.Contains(b.String(), "\x07") {
		t.Errorf("a review request prints its label or state raw: %q", b.String())
	}
}

// A draw made by hand says which copies it handed to no reviewer, and why,
// escaped as the rest of it is.
func TestADrawByHandSaysWhatItLeftOut(t *testing.T) {
	var b strings.Builder
	renderReviewRequests(&b, "abcd lab matrix review", labMatrixReview{Task: "feature-a", Apart: []matrix.ApartCopy{
		{Key: matrix.TrialKey{Task: "feature-a", Cell: "c", Repeat: 2}, Reason: "it changed app.py\x1b[2J"}}})
	if said := b.String(); !strings.Contains(said, "left out ") || !strings.Contains(said, "it changed app.py") || strings.Contains(said, "\x1b") {
		t.Errorf("the draw does not say, escaped, what it left out: %q", said)
	}
}

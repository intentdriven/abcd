package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// matrixCheckRun records a consented run of one check task over the
// throwaway repository's README, built by the host cell alone with extra
// declaration fields after its builders, and hands back each host copy with
// the class of its one finding ("" hands the copy back failed). It returns the
// home, the lab and the run.
func matrixCheckRun(t *testing.T, extra string, classes ...string) (home, id, run string) {
	t.Helper()
	home, id, _ = matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	decl := filepath.Join(t.TempDir(), "matrix.json")
	body := `{"schema_version":1,"name":"check judging","tasks":[{"id":"check-a","kind":"check","material":["README.md"]}],` +
		`"builders":[{"id":"host-big","route":"host"}]` + extra + `,` +
		`"repeats":{"pilot":3,"max":10},"concurrency":2,"judging":{"guests_may_judge":false}}`
	if err := os.WriteFile(decl, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, out, _ := runLab(t, "lab", "--json", "matrix", id, decl)
	var plan struct {
		Digest string `json:"digest"`
		Cells  []struct {
			Cell string `json:"cell"`
			Role string `json:"role"`
		} `json:"cells"`
	}
	if err := json.Unmarshal([]byte(out), &plan); err != nil || plan.Digest == "" {
		t.Fatalf("the plan: %s (%v)", out, err)
	}
	code, out, errOut := runLab(t, "lab", "--json", "matrix", id, decl, "--approve", plan.Digest)
	var started struct {
		RunID  string          `json:"run_id"`
		Copies []matrixHandOff `json:"copies"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &started) != nil || len(started.Copies) != 3 {
		t.Fatalf("approve (exit %d): %s%s", code, out, errOut)
	}
	now := time.Now().UTC().Truncate(time.Second)
	transcript := filepath.Join(t.TempDir(), "transcript.txt")
	if err := os.WriteFile(transcript, []byte("read README.md\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i, h := range started.Copies {
		args := []string{"lab", "matrix", "copy", id, started.RunID, h.key(), "--transcript", transcript, "--form", "consistency"}
		if class := classes[i]; class != "" {
			answer := writeJSONFile(t, "answer.json", map[string]any{"schema_version": 1, "findings": []any{
				map[string]any{"class": class, "summary": "the README says root twice",
					"ends": []any{map[string]string{"path": "README.md", "quote": "root"}, map[string]string{"path": "README.md", "quote": "root"}}}}})
			receipt := writeJSONFile(t, "receipt.json", map[string]any{"schema_version": 1, "outcome": "made", "started_at": now, "finished_at": now.Add(time.Minute)})
			args = append(args, "--receipt", receipt, "--answer", answer)
		} else {
			args = append(args, "--receipt", writeJSONFile(t, "receipt.json", map[string]any{"schema_version": 1, "outcome": "failed", "reason": "gave up"}))
		}
		if code, out, errOut := runLab(t, args...); code != 0 {
			t.Fatalf("handing back %s (exit %d): %s%s", h.key(), code, out, errOut)
		}
	}
	return home, id, started.RunID
}

// checkJudged is a check's judging as `lab matrix judge --json` prints it.
type checkJudged struct {
	Stage     string `json:"stage"`
	Copies    int    `json:"copies"`
	Leftovers int    `json:"leftovers"`
	Matcher   *struct {
		Cell           string `json:"cell"`
		AwaitingRunner bool   `json:"awaiting_runner"`
	} `json:"matcher"`
	MatcherRequest *struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	} `json:"matcher_request"`
	Packet *struct {
		Items []struct {
			Code string `json:"code"`
		} `json:"items"`
	} `json:"packet"`
	PacketDigest string `json:"packet_digest"`
}

// A check task is judged from the command line in two phases: the packet is
// drawn with no model named and no verdict proposed, the findings no exact key
// joins stay rows of their own with no matcher declared, the person's verdicts
// lock once, the table is refused until they do, and every refusal reaches the
// terminal through the sanitiser (spec step 9).
func TestACheckIsJudgedThroughTheCLIInTwoPhases(t *testing.T) {
	home, id, run := matrixCheckRun(t, "", "contradiction", "contradiction", "drift")
	if code, _, errOut := runLab(t, "lab", "matrix", "judge", id, run, "check-a", "--good", "good.md"); code != 2 || !strings.Contains(errOut, "writing task") {
		t.Fatalf("a writing flag on a check: exit %d, %s; want 2", code, errOut)
	}
	if code, _, errOut := runLab(t, "lab", "matrix", "judge", id, run, "check-a", "--verdicts", "v.json", "--table"); code != 2 || !strings.Contains(errOut, "one at a time") {
		t.Fatalf("two steps at once: exit %d, %s; want 2", code, errOut)
	}
	code, out, errOut := runLab(t, "lab", "--json", "matrix", "judge", id, run, "check-a")
	var j checkJudged
	if code != 0 || json.Unmarshal([]byte(out), &j) != nil {
		t.Fatalf("drawing the check's judging (exit %d): %s%s", code, out, errOut)
	}
	if j.Stage != "awaiting_verdicts" || j.Copies != 3 || j.Leftovers != 1 || j.Packet == nil || len(j.Packet.Items) != 2 || j.Matcher != nil {
		t.Fatalf("judging = %s; want the packet of two findings, one left apart, no matcher", out)
	}
	for _, leak := range []string{"host-big", home, run, "proposed", "valid"} {
		if strings.Contains(out, leak) {
			t.Errorf("the first phase carries %q: %s", leak, out)
		}
	}
	if code, _, errOut := runLab(t, "lab", "matrix", "judge", id, run, "check-a", "--table"); code != 2 || !strings.Contains(errOut, "locked") {
		t.Fatalf("the table before the verdicts: exit %d, %s; want 2", code, errOut)
	}
	// A verdict file is untrusted input, and its refusal is printed escaped.
	hostile := writeJSONFile(t, "verdicts.json", map[string]any{"schema_version": 1, "packet": j.PacketDigest, "locked": true,
		"verdicts": []any{map[string]any{"code": "\x1b]0;owned\x07", "valid": true}}})
	if code, out, errOut := runLab(t, "lab", "matrix", "judge", id, run, "check-a", "--verdicts", hostile); code != 2 ||
		strings.ContainsAny(out+errOut, "\x1b\x07") || !strings.Contains(errOut, "nothing of it is recorded") {
		t.Fatalf("a hostile verdict file: exit %d, %q%q; want 2, printed escaped", code, out, errOut)
	}
	var given []any
	for i, it := range j.Packet.Items {
		given = append(given, map[string]any{"code": it.Code, "valid": i == 0})
	}
	verdicts := writeJSONFile(t, "verdicts.json", map[string]any{"schema_version": 1, "packet": j.PacketDigest, "locked": true, "verdicts": given})
	if code, out, errOut := runLab(t, "lab", "matrix", "judge", id, run, "check-a", "--verdicts", verdicts); code != 0 || !strings.Contains(out, "locked 2 verdict(s), 1 valid") {
		t.Fatalf("locking the verdicts (exit %d): %s%s", code, out, errOut)
	}
	if code, _, errOut := runLab(t, "lab", "matrix", "judge", id, run, "check-a", "--verdicts", verdicts); code != 2 || !strings.Contains(errOut, "locked already") {
		t.Fatalf("a second verdict file: exit %d, %s; want 2", code, errOut)
	}
	if code, _, errOut := runLab(t, "lab", "matrix", "judge", id, run, "check-a", "--table", "--proposals", verdicts); code != 2 || !strings.Contains(errOut, "no proposer") {
		t.Fatalf("proposals with no proposer declared: exit %d, %s; want 2", code, errOut)
	}
	code, out, errOut = runLab(t, "lab", "--json", "matrix", "judge", id, run, "check-a", "--table")
	var table struct {
		Rows []struct {
			MatchedBy string `json:"matched_by"`
		} `json:"rows"`
		Matcher struct {
			NotEstimable string `json:"not_estimable"`
		} `json:"matcher"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &table) != nil || len(table.Rows) != 2 || !strings.Contains(table.Matcher.NotEstimable, "no matcher") {
		t.Fatalf("the table (exit %d): %s%s; want two rows, the matcher's agreement not estimable", code, out, errOut)
	}
	if code, out, _ := runLab(t, "lab", "matrix", "judge", id, run, "check-a"); code != 0 || !strings.Contains(out, "tabled") {
		t.Fatalf("the judging once tabled (exit %d): %s", code, out)
	}
	code, out, _ = runLab(t, "lab", "--json", "matrix", "report", id, run)
	var rep struct {
		Check []struct {
			Table *json.RawMessage `json:"table"`
		} `json:"check"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &rep) != nil || len(rep.Check) != 1 || rep.Check[0].Table == nil {
		t.Fatalf("the report (exit %d): %s; want the check's table", code, out)
	}
}

// A matcher declared on a runner route is planned in its own role, its request
// about the findings no exact key joins is drawn and waits for the run's
// launch to ask its runner, and the host never answers for it.
func TestARunnerMatcherWaitsForTheLaunchThroughTheCLI(t *testing.T) {
	_, id, run := matrixCheckRun(t, `,"matcher":{"id":"match-or","route":"matcher=runner:claude@example/judge"}`,
		"contradiction", "drift", "gap")
	code, out, errOut := runLab(t, "lab", "--json", "matrix", "judge", id, run, "check-a")
	var j checkJudged
	if code != 0 || json.Unmarshal([]byte(out), &j) != nil {
		t.Fatalf("drawing the check's judging (exit %d): %s%s", code, out, errOut)
	}
	if j.Stage != "awaiting_matcher" || j.Matcher == nil || !j.Matcher.AwaitingRunner || j.MatcherRequest == nil || len(j.MatcherRequest.Items) != 3 {
		t.Fatalf("judging = %s; want the request about three leftovers, waiting for the runner matcher", out)
	}
	answer := writeJSONFile(t, "answer.json", map[string]any{"schema_version": 1,
		"same": [][]string{{j.MatcherRequest.Items[0].ID, j.MatcherRequest.Items[1].ID}}})
	if code, _, errOut := runLab(t, "lab", "matrix", "judge", id, run, "check-a", "--matcher", answer); code != 2 || !strings.Contains(errOut, "runner cell") {
		t.Fatalf("a host answer for a runner matcher: exit %d, %s; want 2", code, errOut)
	}
	if code, out, _ := runLab(t, "lab", "matrix", "judge", id, run, "check-a"); code != 0 || !strings.Contains(out, "abcd lab matrix launch asks its own runner") || strings.Contains(out, "launcher") ||
		!strings.Contains(out, "waiting: the matcher cell match-or is a runner cell") {
		t.Fatalf("the printed judging (exit %d): %s; want it to say the matcher waits, and why", code, out)
	}
}

// The printed plan, the one the person reads before the approve line, shows
// each code task's hidden tests: the folder quoted, the command word by word
// with every word quoted, and the line consented to, all before the digest.
func TestThePrintedPlanShowsEachCodeTasksHiddenTestsBeforeItsDigest(t *testing.T) {
	_, id, decl := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	body, err := os.ReadFile(decl)
	if err != nil {
		t.Fatal(err)
	}
	with := strings.Replace(string(body), `"intent":"itd-2610161733316518"}`,
		`"intent":"itd-2610161733316518","hidden_tests":"/work/hidden tests","test_command":["go","test","-run","Hidden\u00a0One","./..."]}`, 1)
	if with == string(body) {
		t.Fatal("the fixture's code task was not found")
	}
	if err := os.WriteFile(decl, []byte(with), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runLab(t, "lab", "matrix", id, decl)
	if code != 0 {
		t.Fatalf("the plan (exit %d): %s%s", code, out, errOut)
	}
	hidden, digest := strings.Index(out, "hidden tests:"), strings.Index(out, "digest:")
	if hidden < 0 || digest < 0 || hidden > digest {
		t.Fatalf("the printed plan shows no hidden tests before its digest:\n%s", out)
	}
	for _, want := range []string{`"/work/hidden tests"`, `"go"`, `"./..."`, strconv.Quote("Hidden\u00a0One"), "host's report"} {
		if !strings.Contains(out[hidden:digest], want) {
			t.Errorf("the printed plan's hidden tests lack %s:\n%s", want, out)
		}
	}
}

// The printed plan shows the repository's own check as it shows hidden tests:
// the tasks it scores, its command word by word and the line consented to, all
// before the digest; and a plan with none draws no such line. The plan is made
// here, since this verb refuses an experiment's declaration, the one that
// carries a check.
func TestThePrintedPlanShowsTheRepositorysOwnCheckBeforeItsDigest(t *testing.T) {
	view := labMatrixView{Plan: matrix.Plan{Lab: "lab-1", FrozenCommit: strings.Repeat("a", 40), Digest: strings.Repeat("b", 64)}}
	var bare strings.Builder
	renderMatrixPlan(&bare, view)
	if strings.Contains(bare.String(), "own check") {
		t.Errorf("a plan with no check draws one:\n%s", bare.String())
	}
	view.DeclaredCheck = &matrix.DeclaredCheckConsent{Tasks: []string{"itd-1", "itd-2"}, Command: []string{"make", "t\u0435st all"},
		Consent: "abcd will run the repository's own check,\nand this is the line"}
	var b strings.Builder
	renderMatrixPlan(&b, view)
	out := b.String()
	check, digest := strings.Index(out, "own check:"), strings.Index(out, "digest:")
	if check < 0 || digest < check {
		t.Fatalf("the printed plan shows no check of the repository's before its digest:\n%s", out)
	}
	for _, want := range []string{"scores itd-1, itd-2\n", `command:   "make" "t\u0435st all"` + "\n", "consent:   abcd will run the repository's own check,", "and this is the line\n"} {
		if !strings.Contains(out[check:digest], want) {
			t.Errorf("the printed plan's own check lacks %q:\n%s", want, out)
		}
	}
	if strings.Count(out[check:digest], "\n") != 4 {
		t.Errorf("a line break in the check's text breaks the plan's lines:\n%s", out)
	}
}

// A check with a host matcher and a host proposer is judged through the
// command line to its table: the matcher's answer, the people's labels and
// the proposer's verdicts are each taken. Its builder is a runner cell, whose
// copies no launcher makes yet, so the copies are a host run's, moved into it
// as a launch would leave them.
func TestACheckWithAHostMatcherAndProposerIsJudgedThroughTheCLIToItsTable(t *testing.T) {
	home, id, hostRun := matrixCheckRun(t, "", "contradiction", "drift", "")
	decl := filepath.Join(t.TempDir(), "judged.json")
	body := `{"schema_version":1,"name":"check judged","tasks":[{"id":"check-a","kind":"check","material":["README.md"]}],` +
		`"builders":[{"id":"host-big","route":"builder=runner:opencode@openrouter/vendor/model","cost_per_copy":{"amount":0.05,"unit":"usd"}}],` +
		`"matcher":{"id":"match-host","route":"host"},"proposer":{"id":"propose-host","route":"host"},` +
		`"repeats":{"pilot":3,"max":10},"concurrency":2,"judging":{"guests_may_judge":false}}`
	if err := os.WriteFile(decl, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, out, errOut := runLab(t, "lab", "--json", "matrix", id, decl)
	var plan struct {
		Digest string `json:"digest"`
	}
	if err := json.Unmarshal([]byte(out), &plan); err != nil || plan.Digest == "" {
		t.Fatalf("the plan: %s%s (%v)", out, errOut, err)
	}
	code, out, errOut := runLab(t, "lab", "--json", "matrix", id, decl, "--approve", plan.Digest)
	var started struct {
		RunID string `json:"run_id"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &started) != nil || started.RunID == "" {
		t.Fatalf("approve (exit %d): %s%s", code, out, errOut)
	}
	run := started.RunID
	proc, err := lab.OpenProcedure(filepath.Join(home, "repo"), id)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"trials/check-a/host-big", "check/check-a/copies/host-big"} {
		names, err := proc.ListState(hostRun + "/" + dir)
		if err != nil || len(names) != 3 {
			t.Fatalf("the host run's %s: %v, %v", dir, names, err)
		}
		for _, n := range names {
			raw, err := proc.ReadState(hostRun + "/" + dir + "/" + n)
			if err != nil {
				t.Fatal(err)
			}
			var rec map[string]any
			if err := json.Unmarshal(raw, &rec); err != nil {
				t.Fatal(err)
			}
			rec["run"] = run
			moved, _ := json.Marshal(rec)
			if err := proc.WriteState(run+"/"+dir+"/"+n, moved); err != nil {
				t.Fatal(err)
			}
		}
	}
	proc.Close()

	judge := func(extra ...string) (int, string, string) {
		return runLab(t, append([]string{"lab", "--json", "matrix", "judge", id, run, "check-a"}, extra...)...)
	}
	code, out, errOut = judge()
	var j checkJudged
	if code != 0 || json.Unmarshal([]byte(out), &j) != nil || j.Stage != "awaiting_matcher" || j.MatcherRequest == nil || len(j.MatcherRequest.Items) != 2 {
		t.Fatalf("the draw (exit %d): %s%s; want the matcher asked about the two leftovers", code, out, errOut)
	}
	a, b := j.MatcherRequest.Items[0].ID, j.MatcherRequest.Items[1].ID
	answer := writeJSONFile(t, "matcher.json", map[string]any{"schema_version": 1, "same": [][]string{{a, b}}})
	code, out, errOut = judge("--matcher", answer)
	var drawn struct {
		checkJudged
		Sample [][2]string `json:"sample"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &drawn) != nil || drawn.Stage != "awaiting_verdicts" || drawn.Packet == nil || len(drawn.Sample) != 1 {
		t.Fatalf("the matcher's answer (exit %d): %s%s; want it taken, the packet drawn and one pair to label", code, out, errOut)
	}
	var verdicts, proposed []map[string]any
	for _, it := range drawn.Packet.Items {
		verdicts = append(verdicts, map[string]any{"code": it.Code, "valid": true})
		proposed = append(proposed, map[string]any{"code": it.Code, "valid": false, "reason": "the README says root once"})
	}
	if code, out, errOut := judge("--verdicts", writeJSONFile(t, "verdicts.json", map[string]any{"schema_version": 1,
		"packet": drawn.PacketDigest, "locked": true, "verdicts": verdicts})); code != 0 {
		t.Fatalf("the verdicts (exit %d): %s%s", code, out, errOut)
	}
	proposals := writeJSONFile(t, "proposals.json", map[string]any{"schema_version": 1, "packet": drawn.PacketDigest, "proposed": proposed})
	labels := writeJSONFile(t, "labels.json", map[string]any{"schema_version": 1, "labels": []map[string]any{
		{"a": drawn.Sample[0][0], "b": drawn.Sample[0][1], "same": true}}})
	code, out, errOut = judge("--table", "--proposals", proposals, "--labels", labels)
	var table struct {
		Rows []struct {
			Proposed *struct {
				Valid  bool   `json:"valid"`
				Reason string `json:"reason"`
			} `json:"proposed"`
		} `json:"rows"`
		Matcher *struct {
			Joined int `json:"joined"`
			Agreed struct {
				Hits int `json:"hits"`
				Of   int `json:"of"`
			} `json:"agreed"`
			NotEstimable string `json:"not_estimable"`
		} `json:"matcher"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &table) != nil || len(table.Rows) != 1 || table.Matcher == nil {
		t.Fatalf("the table (exit %d): %s%s; want one row, the matcher's pair joined", code, out, errOut)
	}
	if p := table.Rows[0].Proposed; p == nil || p.Valid || p.Reason != "the README says root once" {
		t.Errorf("the row's proposed verdict = %+v; want the proposer's", p)
	}
	if m := table.Matcher; m.Joined != 1 || m.Agreed.Hits != 1 || m.Agreed.Of != 1 || !strings.Contains(m.NotEstimable, "under the floor") {
		t.Errorf("the matcher's agreement = %+v; want its one labelled pair agreed, under the floor", m)
	}
	// The person's own rendering of the same table says so too.
	code, out, _ = runLab(t, "lab", "matrix", "judge", id, run, "check-a")
	if code != 0 || !strings.Contains(out, "tabled") {
		t.Fatalf("the judging after the table (exit %d): %s", code, out)
	}
}

// A letter from another script that looks like an ASCII one is shown in the
// printed plan as its escape, in the folder and in every word, so a command
// one look-alike letter away from the expected one reads as different.
func TestThePrintedPlanShowsALookAlikeLetterAsItsEscape(t *testing.T) {
	_, id, decl := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	body, err := os.ReadFile(decl)
	if err != nil {
		t.Fatal(err)
	}
	with := strings.Replace(string(body), `"intent":"itd-2610161733316518"}`,
		`"intent":"itd-2610161733316518","hidden_tests":"/work/t\u0435sts","test_command":["true","g\u043e"]}`, 1)
	if err := os.WriteFile(decl, []byte(with), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runLab(t, "lab", "matrix", id, decl)
	if code != 0 {
		t.Fatalf("the plan (exit %d): %s%s", code, out, errOut)
	}
	for _, want := range []string{`"true" "g\u043e"`, `"/work/t\u0435sts"`} {
		if !strings.Contains(out, want) {
			t.Errorf("the printed plan lacks %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\u043e") || strings.Contains(out, "\u0435") {
		t.Errorf("the printed plan shows a look-alike letter as itself:\n%s", out)
	}
}

// A run that cannot be read is refused as that, whatever flag the task's
// kind would take, never as a task of the wrong kind.
func TestAJudgeOnARunThatCannotBeReadSaysSo(t *testing.T) {
	_, id, run := matrixCheckRun(t, "", "contradiction", "drift", "gap")
	other := run[:len(run)-1] + string("0123456789abcdef"[(strings.IndexByte("0123456789abcdef", run[len(run)-1])+1)%16])
	code, _, errOut := runLab(t, "lab", "matrix", "judge", id, other, "check-a", "--table")
	if code == 0 || strings.Contains(errOut, "not one of the run's check tasks") || strings.Contains(errOut, "goes with a check task") {
		t.Fatalf("judging a run that does not exist: exit %d, %s; want the run's read refused as it is", code, errOut)
	}
}

// The printed plan of a check with a runner matcher says, in its judges note
// before the person consents, that the run's launch asks its runner.
func TestThePrintedPlanSaysARunnerJudgeIsAnsweredByTheLaunch(t *testing.T) {
	_, id, _ := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	decl := filepath.Join(t.TempDir(), "matrix.json")
	body := `{"schema_version":1,"name":"check judging","tasks":[{"id":"check-a","kind":"check","material":["README.md"]}],` +
		`"builders":[{"id":"host-big","route":"host"}],"matcher":{"id":"match-or","route":"matcher=runner:claude@example/judge"},` +
		`"repeats":{"pilot":3,"max":10},"concurrency":2,"judging":{"guests_may_judge":false}}`
	if err := os.WriteFile(decl, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runLab(t, "lab", "matrix", id, decl)
	if code != 0 || !strings.Contains(out, "match-or is a runner cell, and its own runner gives its answer when abcd lab matrix launch asks it") {
		t.Fatalf("the plan (exit %d): %s%s; want its judges note to name the runner matcher's wait", code, out, errOut)
	}
}

// A judge cell on the claude runner whose model is on OpenRouter or a local
// provider, each pinned on this machine, is refused when the matrix is read,
// naming the cell and the model a claude judge takes, and never sent to
// another runner or told to drop its pin.
func TestAClaudeJudgeOnAPinnedModelIsRefusedWhenTheMatrixIsRead(t *testing.T) {
	home, id, _ := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	p := abcdhome.Path(home, "config.json")
	cfg, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	local := `"local":{"base_url":"http://127.0.0.1:11535/v1","models":["qwen"],"pins":{"qwen":{"runtime":"ollama","runtime_version":"0.14.2",` +
		`"weights_sha256":"sha256:06C1097EFCE0431C2045FE7B2E5108366E43BEE1B4603A7ADED8F21689E90BCA","quantisation":"Q4_K_M","context_length":32768,"kv_cache_type":"f16"}}},"example":{`
	withLocal := strings.Replace(string(cfg), `"example":{`, local, 1)
	if withLocal == string(cfg) {
		t.Fatal("the fixture's configuration lists no example provider")
	}
	if err := os.WriteFile(p, []byte(withLocal), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"matcher=runner:claude@openrouter/vendor/model", "matcher=runner:claude@local/qwen"} {
		decl := filepath.Join(t.TempDir(), "matrix.json")
		body := `{"schema_version":1,"name":"check judging","tasks":[{"id":"check-a","kind":"check","material":["README.md"]}],` +
			`"builders":[{"id":"host-big","route":"host"}],"matcher":{"id":"match-or","route":"` + route + `"},` +
			`"repeats":{"pilot":3,"max":10},"load_cap":2,"concurrency":2,"judging":{"guests_may_judge":false}}`
		if err := os.WriteFile(decl, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := runLab(t, "lab", "matrix", id, decl)
		if code != 2 || !strings.Contains(errOut, "cell match-or") || !strings.Contains(errOut, "takes a model with no provider or local pin") ||
			strings.Contains(errOut, "route the role through opencode") {
			t.Errorf("%s: the plan (exit %d): %s%s; want it refused, naming the cell and the model a claude judge takes", route, code, out, errOut)
		}
	}
}

// A judge cell naming the claude runner and no model, on a machine whose
// layer pins claude's own model, is refused when the matrix is read, naming
// the cell and the model a claude judge takes, and never sent to another
// runner or told to drop its pin.
func TestAClaudeJudgeNamingNoModelIsRefusedWhenTheMatrixIsRead(t *testing.T) {
	home, id, _ := matrixLabCLI(t, "builder=runner:opencode@openrouter/vendor/model", true)
	p := abcdhome.Path(home, "config.json")
	cfg, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	pinned := strings.Replace(string(cfg), `"claude":{}`, `"claude":{"model":"openrouter/vendor/model"}`, 1)
	if pinned == string(cfg) {
		t.Fatal("the fixture's configuration does not enable claude")
	}
	if err := os.WriteFile(p, []byte(pinned), 0o600); err != nil {
		t.Fatal(err)
	}
	decl := filepath.Join(t.TempDir(), "matrix.json")
	body := `{"schema_version":1,"name":"check judging","tasks":[{"id":"check-a","kind":"check","material":["README.md"]}],` +
		`"builders":[{"id":"host-big","route":"host"}],"matcher":{"id":"match-or","route":"matcher=runner:claude"},` +
		`"repeats":{"pilot":3,"max":10},"concurrency":2,"judging":{"guests_may_judge":false}}`
	if err := os.WriteFile(decl, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runLab(t, "lab", "matrix", id, decl)
	if code != 2 || !strings.Contains(errOut, "cell match-or") || !strings.Contains(errOut, "takes a model with no provider or local pin") ||
		strings.Contains(errOut, "route the role through opencode") {
		t.Errorf("the plan (exit %d): %s%s; want it refused, naming the cell and the model a claude judge takes", code, out, errOut)
	}
}

package loop

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The loop writes its rounds to the review fact sheet (itd-2612181318193433,
// spc-2612181856357566 step 3).

// sheetFile is one file of a sheet as the test reads it: a round, a set of
// dispositions or an event, decoded from the JSON the writer left.
type sheetFile struct {
	Kind    string `json:"kind"`
	Writer  string `json:"writer"`
	Round   string `json:"round"`
	Number  int    `json:"number"`
	Head    string `json:"head"`
	Cause   string `json:"cause"`
	Full    bool   `json:"full"`
	Name    string `json:"name"`
	LogPath string `json:"log_path"`

	Reviewers []struct {
		ID          string `json:"id"`
		Role        string `json:"role"`
		Tier        string `json:"tier"`
		Model       string `json:"model"`
		ModelStatus string `json:"model_status"`
		NamedModel  string `json:"named_model"`
		Verdict     string `json:"verdict"`
		Digest      string `json:"digest"`
	} `json:"reviewers"`
	Findings []struct {
		Reviewer string `json:"reviewer"`
		Location string `json:"location"`
		Severity string `json:"severity"`
		Security bool   `json:"security"`
	} `json:"findings"`
	Entries []struct {
		Reviewer    string `json:"reviewer"`
		Location    string `json:"location"`
		Disposition string `json:"disposition"`
	} `json:"entries"`
	Builder *struct {
		Model  string `json:"model"`
		Status string `json:"status"`
	} `json:"builder"`
	ChangedFiles int `json:"changed_files"`
}

// withSheets points the loop's review sheets at a home of the test's own and
// returns it.
func withSheets(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	was := reviewSheetHome
	reviewSheetHome = func() (string, error) { return home, nil }
	t.Cleanup(func() { reviewSheetHome = was })
	return home
}

// sheetsOf reads every sheet the loop wrote for the repository at dir: each
// sheet's files, in the order they were written.
func sheetsOf(t *testing.T, home, dir string) [][]sheetFile {
	t.Helper()
	root, err := gitutil.RootCommit(dir)
	if err != nil {
		t.Fatal(err)
	}
	store := abcdhome.Path(home, reviewsheet.StoreLeaf, root)
	dirs, err := os.ReadDir(store)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out [][]sheetFile
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(store, d.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var sheet []sheetFile
		for _, f := range files {
			if f.Name() == "open.json" {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(store, d.Name(), f.Name()))
			if err != nil {
				t.Fatal(err)
			}
			var sf sheetFile
			if err := json.Unmarshal(raw, &sf); err != nil {
				t.Fatalf("%s: %v", f.Name(), err)
			}
			sheet = append(sheet, sf)
		}
		out = append(out, sheet)
	}
	return out
}

func ofKind(sheet []sheetFile, kind string) []sheetFile {
	var out []sheetFile
	for _, f := range sheet {
		if f.Kind == kind {
			out = append(out, f)
		}
	}
	return out
}

// featureRepo is a repository with the default branch's root commit and, on a
// branch of its own, n commits more: the sheet closes a branch whose last head
// the default branch reaches, so a lane's heads are never the default branch's.
func featureRepo(t *testing.T, n int) (*gittest.Repo, []string) {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Commit("root")
	r.Git("checkout", "-b", "build/x")
	var heads []string
	for i := range n {
		r.Commit("lane commit " + string(rune('a'+i)))
		heads = append(heads, r.Git("rev-parse", "HEAD"))
	}
	return r, heads
}

// taggedReturn is a ruthless reviewer's return with findings, each tagged.
func taggedReturn(verdict string, findings ...string) string {
	return capReturn(verdict, strings.Join(findings, ""))
}

// TestALaneReviewedAtThreeHeadsWritesThreeRounds: a lane reviewed at three
// heads, the first two failing, writes three rounds whose causes are a first
// review and two fixes, a fix-round count of two, each round's reviewers with
// role, model, status and verdict, and each finding with reviewer, location,
// severity and, once the fix report is verified, disposition. The auditor's
// criterion not met is a finding at the criterion, whose severity the verdict
// does not give.
func TestALaneReviewedAtThreeHeadsWritesThreeRounds(t *testing.T) {
	home := withSheets(t)
	repo := briefRepo(t, agentsMarked)
	start, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	l := implementedOnce(t, repo, id, "one.txt")

	// Round 1: the ruthless reviewers fail it with a major and a minor finding.
	handBack(t, repo, id, stages, RoleRuthless, taggedReturn("FIX FIRST",
		"- **a.go:3** [major] — a defect.\n", "- **b.go:5** [minor] — another.\n"))
	passRound(t, repo, id, stages, RoleSecurity, RoleAuditor)
	if got := sheetsOf(t, home, repo.Root()); len(got) != 1 || len(ofKind(got[0], "round")) != 1 || len(ofKind(got[0], "disp")) != 0 {
		t.Fatalf("a round that closed is written, its dispositions waiting for the fix report: %+v", got)
	}
	fix1 := laneCommit(t, repo, l, "fix1.txt")
	fixed(t, repo, id, stages, "- a.go:3 applied in "+fix1+"\n- b.go:5 rejected: harmless\n", fix1)

	// Round 2: the security reviewers and the auditor fail it.
	handBack(t, repo, id, stages, RoleRuthless, reviewerReturn("SHIP"))
	handBack(t, repo, id, stages, RoleSecurity, ReviewerModelPrefix+" "+capReviewerModel+"\n\n### Findings\n\n- **c.go:7** — a flaw.\n\n### Verdict\n\n- **BLOCK** — as stated.\n")
	handBack(t, repo, id, stages, RoleAuditor, "NOT_MET")
	fix2 := laneCommit(t, repo, l, "fix2.txt")
	fixed(t, repo, id, stages, "- c.go:7 applied in "+fix2+"\n", fix2)

	// Round 3 passes.
	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity, RoleAuditor)

	sheets := sheetsOf(t, home, repo.Root())
	if len(sheets) != 1 {
		t.Fatalf("one lane run is one sheet: %d", len(sheets))
	}
	rounds := ofKind(sheets[0], "round")
	if len(rounds) != 3 {
		t.Fatalf("three heads reviewed, three rounds: %+v", rounds)
	}
	causes := []string{rounds[0].Cause, rounds[1].Cause, rounds[2].Cause}
	if !slices.Equal(causes, []string{"first", "fix", "fix"}) {
		t.Fatalf("causes = %v, want a first review and two fixes", causes)
	}
	fixes := 0
	for _, r := range rounds {
		if r.Cause == "fix" {
			fixes++
		}
		if !r.Full || r.Writer != "loop" {
			t.Errorf("a round over the lane's own change is full and the loop's: %+v", r)
		}
	}
	if fixes != 2 {
		t.Errorf("fix-round count = %d, want 2", fixes)
	}
	if rounds[0].Head != l.HeadSHA || rounds[1].Head != fix1 || rounds[2].Head != fix2 || rounds[0].Number != 1 || rounds[2].Number != 3 {
		t.Errorf("each round names the head it judged and the run state's number: %+v", rounds)
	}

	// The reviewers: a pair per code-review role and the auditor.
	var ids []string
	for _, v := range rounds[0].Reviewers {
		ids = append(ids, v.ID+"/"+v.Role+"/"+v.Verdict)
		if v.Role == "auditor" {
			if v.Model != "unknown" || v.ModelStatus != "unknown" {
				t.Errorf("an agent whose model was not recorded reads unknown: %+v", v)
			}
			continue
		}
		if v.Model == "" || v.Model == "unknown" || v.ModelStatus != "asked" || v.Tier == "" || len(v.Digest) != 64 {
			t.Errorf("a host-run reviewer's model is asked, with its class and the digest of its return: %+v", v)
		}
	}
	want := []string{"ruthless.0/ruthless/fail", "ruthless.1/ruthless/fail", "security.0/security/pass", "security.1/security/pass", "auditor.0/auditor/pass"}
	if !slices.Equal(ids, want) {
		t.Errorf("round 1's reviewers = %v, want %v", ids, want)
	}

	// Findings: reviewer, location and severity; the security reviewers' carry the mark.
	type finding struct{ reviewer, location, severity string }
	var got []finding
	for _, f := range rounds[0].Findings {
		got = append(got, finding{f.Reviewer, f.Location, f.Severity})
	}
	for _, w := range []finding{{"ruthless.0", "a.go:3", "major"}, {"ruthless.0", "b.go:5", "minor"}, {"ruthless.1", "a.go:3", "major"}, {"ruthless.1", "b.go:5", "minor"}} {
		if !slices.Contains(got, w) {
			t.Errorf("round 1 holds %+v: %+v", w, got)
		}
	}
	var r2 []finding
	marked := true
	for _, f := range rounds[1].Findings {
		r2 = append(r2, finding{f.Reviewer, f.Location, f.Severity})
		if strings.HasPrefix(f.Reviewer, "security") && !f.Security {
			marked = false
		}
	}
	if !slices.Contains(r2, finding{"security.0", "c.go:7", "unknown"}) || !slices.Contains(r2, finding{"auditor.0", "criterion:ac-1", "unknown"}) || !marked {
		t.Errorf("round 2 holds a security finding with its mark and a criterion not met at the criterion: %+v", r2)
	}
	for _, f := range rounds[0].Findings {
		if strings.Contains(f.Location, " ") {
			t.Errorf("a location is never the return's words: %q", f.Location)
		}
	}

	// Dispositions arrive with the verified fix report: applied is fixed, rejected is left.
	disp := ofKind(sheets[0], "disp")
	if len(disp) != 2 || disp[0].Round != "1" || disp[1].Round != "2" {
		t.Fatalf("one disposition set per fix report: %+v", disp)
	}
	type entry struct{ reviewer, location, disposition string }
	var es []entry
	for _, e := range disp[0].Entries {
		es = append(es, entry{e.Reviewer, e.Location, e.Disposition})
	}
	for _, w := range []entry{{"ruthless.0", "a.go:3", "fixed"}, {"ruthless.0", "b.go:5", "left"}, {"ruthless.1", "a.go:3", "fixed"}} {
		if !slices.Contains(es, w) {
			t.Errorf("round 1's dispositions hold %+v: %+v", w, es)
		}
	}
	// The builder is the lane's first writer model, with its status.
	var builder string
	for _, e := range ofKind(sheets[0], "event") {
		if e.Name == "builder" && e.Builder != nil {
			builder = e.Builder.Model
		}
	}
	if builder == "" || builder == "unknown" {
		t.Errorf("the sheet names the lane's builder: %q", builder)
	}
}

// TestACauseIsDerivedFromTheRunState: a records round is a records review and
// not full, a round a sync opened is a re-review after merging the default
// branch and a fix-round count of zero, a preflight's fix round is a fix of a
// failed full check, and neither is a fix of the last round's findings.
func TestACauseIsDerivedFromTheRunState(t *testing.T) {
	round := func(n int, head, fix string) ValidationRound {
		return ValidationRound{Round: n, HeadSHA: head, Fix: fix}
	}
	lane := Lane{
		Validation: []ValidationRound{round(1, "h1", ""), round(2, "h2", ""), round(3, "h3", ""), round(4, "h4", "")},
		Syncs:      []Sync{{Merged: "m", Head: "h2", Round: 2}, {Merged: "h3x", Head: "h4", Round: 4, PreflightLog: "log"}},
		Landing:    &Landing{Records: "h3"},
	}
	for idx, want := range []reviewsheet.Cause{reviewsheet.CauseFirst, reviewsheet.CauseSync, reviewsheet.CauseRecords, reviewsheet.CauseFullCheckFix} {
		if got := sheetCause(lane, idx); got != want {
			t.Errorf("round %d: cause %q, want %q", idx+1, got, want)
		}
	}
	fixed := Lane{Validation: []ValidationRound{round(1, "h1", "r.json"), round(2, "h2", "")}}
	if got := sheetCause(fixed, 1); got != reviewsheet.CauseFix {
		t.Errorf("a round after a fix report is a fix: %q", got)
	}
	if got := sheetCause(Lane{Validation: []ValidationRound{round(1, "h1", ""), round(2, "h1", "")}}, 1); got != reviewsheet.CauseUnknown {
		t.Errorf("a round with no cause the run state shows reads unknown: %q", got)
	}
}

// TestARecordsRoundAndAMergeUpRoundAreWrittenAsTheyAre writes a records
// round and a re-review after merging through the writer: the records round is
// not full, and the merge-up round is no fix round.
func TestARecordsRoundAndAMergeUpRoundAreWrittenAsTheyAre(t *testing.T) {
	home := withSheets(t)
	r, hs := featureRepo(t, 3)
	audit := func(n int, head string) ValidationRound {
		return ValidationRound{Round: n, HeadSHA: head, Validators: []ValidatorRun{{Role: RoleAuditor, Verdict: "MET", Pass: true}}}
	}
	// round 3 reads the landing's records commit
	lane := Lane{ID: "lane-1", Branch: "build/x", Validation: []ValidationRound{audit(1, hs[0]), audit(2, hs[1]), audit(3, hs[2])},
		Syncs: []Sync{{Merged: hs[0], Head: hs[1], Round: 2}}, Landing: &Landing{Records: hs[2]}}
	c := Context{RepoRoot: r.Root(), State: State{RunID: "run-1"}}
	for i := range lane.Validation {
		if line := sheetRoundClosed(c, lane, i); line != "" {
			t.Fatalf("round %d: %s", i+1, line)
		}
	}
	rounds := ofKind(sheetsOf(t, home, r.Root())[0], "round")
	if len(rounds) != 3 || rounds[0].Cause != "first" || rounds[1].Cause != "sync" || rounds[2].Cause != "records" {
		t.Fatalf("causes: %+v", rounds)
	}
	if !rounds[0].Full || !rounds[1].Full || rounds[2].Full {
		t.Errorf("a records round is not a full round: %+v", rounds)
	}
	for _, r := range rounds {
		if r.Cause == "fix" {
			t.Errorf("a merge-up re-review is not a fix round: %+v", r)
		}
	}
}

// TestADispositionIsMappedAsTheRunStateSaysIt: applied is fixed in the change,
// rejected is left, struck by the judge is struck, and a finding the fix report
// says nothing of is unknown; a finding of a reviewer that passed was handed
// on to no one and is written no disposition.
func TestADispositionIsMappedAsTheRunStateSaysIt(t *testing.T) {
	for status, want := range map[string]reviewsheet.Disposition{FindingApplied: reviewsheet.DispFixed, FindingRejected: reviewsheet.DispLeft,
		FindingStruck: reviewsheet.DispStruck, FindingUnknown: reviewsheet.DispUnknown, "": reviewsheet.DispUnknown} {
		if got := sheetDisposition(status); got != want {
			t.Errorf("sheetDisposition(%q) = %q, want %q", status, got, want)
		}
	}
	home := withSheets(t)
	r, hs := featureRepo(t, 1)
	h := hs[0]
	c := Context{RepoRoot: r.Root(), State: State{RunID: "run-1"}}
	lane := Lane{ID: "lane-1", Branch: "build/x", Validation: []ValidationRound{{Round: 1, HeadSHA: h, Fix: "fix.json", Validators: []ValidatorRun{
		{Role: RoleAuditor, Verdict: "NOT_MET", Audit: &AuditRun{NotMet: []string{"ac-1"}}},
		{Role: RoleRuthless, Verdict: "FIX FIRST", Findings: []Finding{
			{File: "a.go", Line: 1, Status: FindingApplied}, {File: "b.go", Line: 2, Status: FindingRejected},
			{File: "c.go", Line: 3, Status: FindingStruck}, {File: "d.go", Line: 4, Status: FindingUnknown}}},
		{Role: RoleSecurity, Verdict: "APPROVE", Pass: true, Reviewer: 1, Findings: []Finding{{File: "e.go", Line: 5}}},
	}}}}
	w, err := reviewsheet.Open(home, r.Root())
	if err != nil {
		t.Fatal(err)
	}
	in := reviewsheet.RoundInput{Target: reviewsheet.Target{Branch: "build/x", Route: reviewsheet.RouteLoop, Run: "run-1"}, Number: 1, Head: h,
		Cause: reviewsheet.CauseFirst, Full: true}
	for _, v := range lane.Validation[0].Validators {
		in.Reviewers = append(in.Reviewers, sheetReviewer(v))
	}
	if _, err := w.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	if line := sheetFixVerified(c, lane, 0); line != "" {
		t.Fatal(line)
	}
	disp := ofKind(sheetsOf(t, home, r.Root())[0], "disp")
	if len(disp) != 1 {
		t.Fatalf("one disposition set: %+v", disp)
	}
	got := map[string]string{}
	for _, e := range disp[0].Entries {
		got[e.Location] = e.Disposition
	}
	want := map[string]string{"a.go:1": "fixed", "b.go:2": "left", "c.go:3": "struck", "d.go:4": "unknown"}
	if len(got) != len(want) {
		t.Fatalf("dispositions = %v, want %v (a passing reviewer's finding is written none)", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %q, want %q", k, got[k], v)
		}
	}
}

// TestAFailedSheetWriteStopsNothingAndIsSaidInOneLine: a store that cannot be
// written leaves the verdict recorded and the step going, and the run's record
// carries one line saying so.
func TestAFailedSheetWriteStopsNothingAndIsSaidInOneLine(t *testing.T) {
	home := withSheets(t)
	// a file stands where the store's folder belongs
	if err := os.MkdirAll(filepath.Join(home, abcdhome.Rel()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, reviewsheet.StoreLeaf), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	repo := briefRepo(t, agentsMarked)
	start, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	implementedOnce(t, repo, id, "one.txt")
	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity, RoleAuditor)

	st, err := ReadState(repo.Root(), id)
	if err != nil {
		t.Fatal(err)
	}
	if v := st.Lanes[0].Validation[0]; len(v.Validators) != 5 || slices.ContainsFunc(v.Validators, func(v ValidatorRun) bool { return !v.Pass }) {
		t.Fatalf("every verdict is recorded though the sheet cannot be written: %+v", v.Validators)
	}
	var lines []string
	for _, e := range st.Record {
		if strings.Contains(e.Note, "the review sheet could not be written") {
			if strings.Contains(e.Note, "\n") {
				t.Errorf("the failure is said in one line: %q", e.Note)
			}
			lines = append(lines, e.Note)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("the failure is said once, where the round closed: %v", lines)
	}
	if res, err := advance(repo.Root(), id, stages, Options{}); err != nil || res.PerformedStage != StageValidate {
		t.Fatalf("the step goes on past a sheet that cannot be written: %+v %v", res, err)
	}
}

// TestAModelMatrixTrialWritesNoSheet: a trial run lands nothing and is no
// change, so its lanes write no sheet and are counted nowhere.
func TestAModelMatrixTrialWritesNoSheet(t *testing.T) {
	home := withSheets(t)
	r, hs := featureRepo(t, 1)
	h := hs[0]
	lane := Lane{ID: "lane-1", Branch: "build/x", Validation: []ValidationRound{{Round: 1, HeadSHA: h,
		Validators: []ValidatorRun{{Role: RoleAuditor, Verdict: "MET", Pass: true}}}}}
	c := Context{RepoRoot: r.Root(), State: State{RunID: "run-1", Trial: true}}
	if line := sheetRoundClosed(c, lane, 0); line != "" {
		t.Fatal(line)
	}
	if got := sheetsOf(t, home, r.Root()); len(got) != 0 {
		t.Fatalf("a trial run wrote %+v", got)
	}
	c.State.Trial = false
	if line := sheetRoundClosed(c, lane, 0); line != "" {
		t.Fatal(line)
	}
	if got := sheetsOf(t, home, r.Root()); len(got) != 1 {
		t.Fatalf("the same lane outside a trial writes its sheet: %+v", got)
	}
}

// TestAPreflightFixWritesTheFullCheckFailureWithItsHeadAndLog: when the
// landing opens a fix round over a preflight that failed at its landing head,
// the sheet is told the head it failed on and where its log was kept.
func TestAPreflightFixWritesTheFullCheckFailureWithItsHeadAndLog(t *testing.T) {
	home := withSheets(t)
	r, hs := featureRepo(t, 1)
	h := hs[0]
	lane := Lane{ID: "lane-1", Branch: "build/x", Validation: []ValidationRound{{Round: 1, HeadSHA: h,
		Validators: []ValidatorRun{{Role: RoleAuditor, Verdict: "MET", Pass: true}}}}}
	c := Context{RepoRoot: r.Root(), State: State{RunID: "run-1"}}
	if line := sheetRoundClosed(c, lane, 0); line != "" {
		t.Fatal(line)
	}
	s := Sync{Merged: h, PreflightLog: ".abcd/.work.local/run/run-1/lane-1/land/preflight-fix/1/preflight.log"}
	if line := sheetPreflightFailed(c, lane, s); line != "" {
		t.Fatal(line)
	}
	var got []sheetFile
	for _, e := range ofKind(sheetsOf(t, home, r.Root())[0], "event") {
		if e.Name == "full-check-failed" {
			got = append(got, e)
		}
	}
	if len(got) != 1 || got[0].Head != h || got[0].LogPath != filepath.Join(r.Root(), filepath.FromSlash(s.PreflightLog)) {
		t.Fatalf("the failure names its head and the path of its log: %+v", got)
	}
}

// TestALaneLandedAtTheCapIsMarkedWithItsFiledFindings: a lane that lands at its
// fix-round cap writes the cap mark with its builder and changed-file count,
// and each finding the landing's records commit files as an issue reads filed.
func TestALaneLandedAtTheCapIsMarkedWithItsFiledFindings(t *testing.T) {
	home := withSheets(t)
	f, _ := capLandingAt(t, minorFinding)
	for range 2 {
		if res := f.step(t); res.Stage != StageLand {
			t.Fatalf("a landing step leaves the lane at land: %+v", res)
		}
	}
	sheets := sheetsOf(t, home, f.repo.Root())
	if len(sheets) != 1 {
		t.Fatalf("sheets: %+v", sheets)
	}
	var cap *sheetFile
	for _, e := range ofKind(sheets[0], "event") {
		if e.Name == "cap-landed" {
			cap = &e
		}
	}
	if cap == nil || cap.Builder == nil || cap.Builder.Model == "" || cap.Builder.Model == "unknown" || cap.ChangedFiles < 1 {
		t.Fatalf("the cap mark carries the builder and the changed-file count: %+v", cap)
	}
	rounds := ofKind(sheets[0], "round")
	if len(rounds) < 1 || rounds[0].Cause != "first" || cap.Head != rounds[0].Head {
		t.Fatalf("the cap mark names the round it landed from: %+v %+v", cap, rounds)
	}
	filed := 0
	for _, d := range ofKind(sheets[0], "disp") {
		for _, e := range d.Entries {
			if e.Location == "one.txt:1" && e.Disposition == "filed" {
				filed++
			}
		}
	}
	if filed < 1 {
		t.Fatalf("the finding the records commit filed reads filed: %+v", ofKind(sheets[0], "disp"))
	}
}

// TestTheLoopsReceiptWritesNoRoundAndAHandRoundTakesTheHSeries: the review
// receipt the loop writes for the merge gate is written through the receipt
// writer that writes no round, so a return the run state holds is written once;
// and a return recorded by hand that the run state does not hold is a round on
// the same sheet in a series of its own, which the loop's next round never
// collides with.
func TestTheLoopsReceiptWritesNoRoundAndAHandRoundTakesTheHSeries(t *testing.T) {
	home := withSheets(t)
	r, hs := featureRepo(t, 2)
	h1, h2 := hs[0], hs[1]
	audit := func(n int, head string) ValidationRound {
		return ValidationRound{Round: n, HeadSHA: head, Validators: []ValidatorRun{{Role: RoleAuditor, Verdict: "MET", Pass: true}}}
	}
	lane := Lane{ID: "lane-1", Branch: "build/x", Validation: []ValidationRound{audit(1, h1), audit(2, h2)}}
	c := Context{RepoRoot: r.Root(), State: State{RunID: "run-1"}}
	if line := sheetRoundClosed(c, lane, 0); line != "" {
		t.Fatal(line)
	}
	store, err := reviewsheet.Open(home, r.Root())
	if err != nil {
		t.Fatal(err)
	}
	hand := reviewsheet.RoundInput{Target: reviewsheet.Target{Branch: "build/x", Route: reviewsheet.RouteLoop, Run: "run-1"}, Number: 0, Head: h1}
	hand.Target.Route = reviewsheet.RouteHand
	hand.Cause = reviewsheet.CauseFix
	hand.Reviewers = []reviewsheet.Reviewer{{ID: "x", Role: reviewsheet.RoleRuthless, Model: "m", ModelStatus: reviewsheet.StatusDeclared,
		Verdict: reviewsheet.VerdictFail, Digest: strings.Repeat("c", 64)}}
	// a hand recording opens its own sheet unless it is on the loop's: record it
	// through the loop's target so it joins the same sheet
	hand.Target = reviewsheet.Target{Branch: "build/x", Route: reviewsheet.RouteHand}
	if _, err := store.WriteRound(hand); err != nil {
		t.Fatal(err)
	}
	if line := sheetRoundClosed(c, lane, 1); line != "" {
		t.Fatal(line)
	}
	var labels []string
	for _, sh := range sheetsOf(t, home, r.Root()) {
		for _, rd := range ofKind(sh, "round") {
			labels = append(labels, rd.Round)
		}
	}
	slices.Sort(labels)
	if !slices.Equal(labels, []string{"1", "2", "h1"}) {
		t.Fatalf("labels = %v: the loop's rounds keep the run state's numbers and the hand round the h series", labels)
	}
}

// TestTheReceiptTheLoopWritesIsTheOneThatWritesNoRound: the loop's landing
// writes its review receipt through landing.WriteReviewReceipt and refers to
// none of the landing package's round-recording entry points
// (RecordReviewDeclared, RecordDeltaReviewDeclared, RecordRound), which a hand
// recording writes its round through. Every non-test file of the package is
// parsed, the landing import's local name is read from each file's imports, and
// any selector on it fails whether called or taken as a value.
func TestTheReceiptTheLoopWritesIsTheOneThatWritesNoRound(t *testing.T) {
	banned := []string{"RecordReviewDeclared", "RecordDeltaReviewDeclared", "RecordRound"}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	receipt := false
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		local := ""
		for _, imp := range file.Imports {
			if strings.Trim(imp.Path.Value, `"`) != "github.com/intentdriven/abcd/internal/core/landing" {
				continue
			}
			local = "landing"
			if imp.Name != nil {
				local = imp.Name.Name
			}
		}
		if local == "" || local == "_" || local == "." {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || id.Name != local {
				return true
			}
			if slices.Contains(banned, sel.Sel.Name) {
				t.Errorf("%s refers to landing.%s: the loop's receipt path writes no round", fset.Position(sel.Pos()), sel.Sel.Name)
			}
			if name == "land.go" && sel.Sel.Name == "WriteReviewReceipt" {
				receipt = true
			}
			return true
		})
	}
	if !receipt {
		t.Fatal("the loop writes its own review receipt through landing.WriteReviewReceipt alone")
	}
}

// TestTheFindingsCountAndTheCapHoldOneSection: a finding after a heading
// indented under Findings is counted by the recorded count and read, and held
// as untagged, by the fix-round cap alike (iss-2612191313450933).
func TestTheFindingsCountAndTheCapHoldOneSection(t *testing.T) {
	text := capReturn("FIX FIRST", "- **a.go:1** [minor] — tagged.\n  ## Notes\n- **b.go:2** — untagged, after an indented heading.\n")
	var v ValidatorRun
	v.Role = RoleRuthless
	v.recordFindings(text, "/wt")
	if v.Located == nil || *v.Located != 2 || len(v.Findings) != 2 || v.Findings[1].File != "b.go" {
		t.Fatalf("the count reads the finding after an indented heading: %+v", v)
	}
	found, unread := readCapFindings(text, "/wt")
	if unread != "" || len(found) != 2 || found[1].file != "b.go" || found[1].severity != "" {
		t.Fatalf("the cap reads it too, untagged: %+v %q", found, unread)
	}
}

// TestTheLoopImportsOnlyTheSheetWriter holds the loop to its side of the seam
// (itd-2612181318193433, D2): the sheets are written from the loop and read
// by a package the loop never imports, so no choice of a reviewer's model or
// tier can read what a sheet holds.
func TestTheLoopImportsOnlyTheSheetWriter(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	writer := false
	for _, pkg := range pkgs {
		for name, file := range pkg.Files {
			for _, imp := range file.Imports {
				path := strings.Trim(imp.Path.Value, `"`)
				if strings.Contains(path, "reviewsheet/") {
					t.Errorf("%s imports %s: the loop imports the sheet's writer alone", name, path)
				}
				if strings.HasSuffix(path, "/internal/core/reviewsheet") {
					writer = true
				}
			}
		}
	}
	if !writer {
		t.Error("the loop no longer imports the sheet's writer")
	}
}

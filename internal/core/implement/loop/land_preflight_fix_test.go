package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// recordsCut takes a validated lane through its landing's records commit, so
// its head is the landing head the preflight runs on.
func (f *landFixture) recordsCut(t *testing.T) Lane {
	t.Helper()
	l := f.validatedOnce(t)
	judged := l.HeadSHA
	f.step(t)
	f.step(t)
	l = currentLane(t, f.repo, f.runID)
	if l.Landing == nil || !l.Landing.RecordsDone || l.HeadSHA == judged || l.Landing.Records != l.HeadSHA {
		t.Fatalf("the landing's records commit is the lane's head: %+v", l.Landing)
	}
	return l
}

// handInPreflightFix commits a fix on top of the landing head in the lane's
// worktree and hands in the receipt the fix brief asks for.
func (f *landFixture) handInPreflightFix(t *testing.T, l Lane, s Sync) string {
	t.Helper()
	fix := laneCommit(t, f.repo, l, "fixed-test.txt")
	laneDir := filepath.Join(f.repo.Root(), filepath.FromSlash(RunRelDir), f.runID, l.ID)
	receipt := filepath.Join(f.repo.Root(), filepath.FromSlash(s.Receipt))
	rel, err := filepath.Rel(laneDir, filepath.Dir(receipt))
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{ReportFileName: "the test reads shipped/ too\n", DoDFileName: "ok\n"} {
		if err := os.WriteFile(filepath.Join(laneDir, rel, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rc := LaneReceipt{SchemaVersion: ReceiptSchemaVersion, RunID: f.runID, Lane: l.ID, Branch: l.Branch, Commits: []string{fix},
		DefinitionOfDone: &DoDRun{Command: "make check", ExitCode: zero(), Output: filepath.ToSlash(filepath.Join(rel, DoDFileName))},
		Report:           filepath.ToSlash(filepath.Join(rel, ReportFileName)), Model: f.model}
	data, err := json.Marshal(rc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(receipt, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Receipt(f.repo.Root(), f.runID, receipt, f.stages, Options{}); err != nil {
		t.Fatalf("the fix implementer's receipt verifies: %v", err)
	}
	return fix
}

// TestAPreflightFailedAtTheLandingHeadOpensAFixRound is iss-2612090850190295:
// the preflight fails on the landing's own records commit (a test the lane
// added reads the intent's planned/ folder, which the records commit moved to
// shipped/). The failure, noted with its log, opens a fix round on the lane: a
// fresh implementer is handed a brief naming the log and the landing head, its
// fix goes on top of the records commit through a round of its own, and the
// landing then asks for a preflight receipt at the new head rather than
// telling anyone to restore the branch.
func TestAPreflightFailedAtTheLandingHeadOpensAFixRound(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.recordsCut(t)
	landingHead := l.HeadSHA

	const output = "--- FAIL: TestTheIntentIsPlanned\n    reads .abcd/development/intents/planned/itd-10-alpha.md: no such file\n"
	logRel, err := NotePreflightFailed(f.repo.Root(), f.runID, []byte(output), Options{})
	if err != nil {
		t.Fatalf("a failed preflight at the landing head is noted: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(f.repo.Root(), filepath.FromSlash(logRel))); err != nil || string(got) != output {
		t.Fatalf("the preflight's output is kept in the lane's directory at %q: %q %v", logRel, got, err)
	}

	// The next step opens the fix round: back to validate, the branch untouched.
	res := f.step(t)
	l = currentLane(t, f.repo, f.runID)
	s := l.pendingSync()
	if l.Stage != StageValidate || s == nil || s.PreflightLog != logRel || s.Merged != landingHead || l.HeadSHA != landingHead {
		t.Fatalf("the failure opens a fix round on the lane at the landing head: %+v %+v", res, l)
	}
	if l.Landing == nil || !l.Landing.RecordsDone || l.Landing.Records != landingHead || l.Landing.PreflightFailed != nil {
		t.Fatalf("the records commit is kept and the failure is taken up: %+v", l.Landing)
	}
	brief, err := os.ReadFile(filepath.Join(f.repo.Root(), filepath.FromSlash(s.Brief)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{logRel, landingHead, "records commit", "never rewrite"} {
		if !strings.Contains(string(brief), want) {
			t.Fatalf("the fix brief names %q:\n%s", want, brief)
		}
	}

	// A fresh implementer is handed the brief.
	res = f.step(t)
	if res.Awaiting == nil || res.Awaiting.Role != RoleImplementer || res.Awaiting.Receipt != s.Receipt {
		t.Fatalf("a fresh implementer is handed the fix brief: %+v", res)
	}
	fix := f.handInPreflightFix(t, currentLane(t, f.repo, f.runID), *s)
	l = currentLane(t, f.repo, f.runID)
	if l.HeadSHA != fix || l.pendingSync() != nil || !l.syncRoundDue() {
		t.Fatalf("the fix is the lane's head, and a round of its own is due over it: %+v", l)
	}
	if got := diffBase(l); got != l.BaseSHA {
		t.Fatalf("the fix round moves no diff base: the lane's changes still start at its base %s, not %s", l.BaseSHA, got)
	}

	// A round of its own judges the fix; the landing then asks for a receipt
	// at the new head, with the records commit below it.
	passRound(t, f.repo, f.runID, f.stages, RoleRuthless, RoleSecurity)
	if r := currentLane(t, f.repo, f.runID).Validation; slices.ContainsFunc(r[len(r)-1].Validators, func(v ValidatorRun) bool { return v.Role == RoleAuditor }) {
		t.Fatalf("the fix's round takes no audit: the intent shipped with the records commit below it: %+v", r[len(r)-1])
	}
	stepTo(t, f.repo, f.runID, f.stages, StageLand)
	_, err = advance(f.repo.Root(), f.runID, f.stages, Options{})
	r := mustRefusal(t, err)
	if !r.Contention || !strings.Contains(r.Reason, "no preflight receipt names the lane's head "+fix) || strings.Contains(r.Remedy, "restore the branch") {
		t.Fatalf("the landing asks for a preflight receipt at the fixed head: %+v", r)
	}
	l = currentLane(t, f.repo, f.runID)
	preflighted(t, l, l.HeadSHA)
	f.step(t)
	if got := f.remoteBranch(t, l.Branch); got != fix {
		t.Fatalf("the fixed head is pushed on its receipt: remote %q, fix %s", got, fix)
	}
	if on := f.repo.Git("merge-base", "--is-ancestor", landingHead, fix); on != "" {
		t.Fatalf("the records commit stays below the fix: %q", on)
	}
}

// TestAPreflightFailureIsNotedOnlyAtAnUnpushedLanding: a lane that has no
// records commit yet, or whose landing pushed already, takes no note, and the
// fix rounds a landing opens are bounded.
func TestAPreflightFailureIsNotedOnlyAtAnUnpushedLanding(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	f.validatedOnce(t)
	if _, err := NotePreflightFailed(f.repo.Root(), f.runID, []byte("FAIL\n"), Options{}); err == nil {
		t.Fatal("a lane whose landing made no records commit has no landing head to note a failure at")
	}
	f.step(t)
	f.step(t)
	for n := 0; n < MaxPreflightFixes; n++ {
		if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
			l := &st.Lanes[st.current()]
			l.Syncs = append(l.Syncs, Sync{Merged: l.HeadSHA, PreflightLog: "a.log", Head: l.HeadSHA, Round: 1})
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	_, err := NotePreflightFailed(f.repo.Root(), f.runID, []byte("FAIL\n"), Options{})
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "fix round") || r.final == "" {
		t.Fatalf("a landing past its fix rounds is refused for good, so the drive hands it back: %+v", r)
	}
}

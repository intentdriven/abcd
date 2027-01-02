package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// handBackAtRound hands in, at a later round's receipt path, the hand-back the
// lane's brief describes, and checks that it ends the lane: handed back with
// its reason, its home and the head it discarded recorded, and the run standing
// as handed back, which is what holds the lanes beside it.
func handBackAtRound(t *testing.T, root, runID string, l Lane, receiptRel, discarded string, stages Stages, o Options) {
	t.Helper()
	receipt := filepath.Join(root, filepath.FromSlash(receiptRel))
	rel, err := filepath.Rel(filepath.Join(root, filepath.FromSlash(RunRelDir), runID, l.ID), filepath.Dir(receipt))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(receipt), ReportFileName), []byte("The two steps cannot both hold.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(LaneReceipt{SchemaVersion: ReceiptSchemaVersion, RunID: runID, Lane: l.ID, Branch: l.Branch,
		Report: filepath.ToSlash(filepath.Join(rel, ReportFileName)), Model: "claude-mythos-5",
		HandBack: &LaneHandBack{Kind: HandBackDesignFinding, Reason: "step 1 writes the file step 2 says is never written", Home: "the spec"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(receipt, data, 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Receipt(root, runID, receipt, stages, o)
	if err != nil {
		t.Fatalf("the round takes the hand-back the lane's brief describes: %v", err)
	}
	if res.HandBack == nil || res.HandBack.Kind != HandBackDesignFinding || res.HandBack.Discarded != discarded {
		t.Fatalf("the result names the kind and the discarded head %q: %+v", discarded, res.HandBack)
	}
	st, err := ReadState(root, runID)
	if err != nil {
		t.Fatal(err)
	}
	for _, got := range st.Lanes {
		if got.ID != l.ID {
			continue
		}
		if got.Stage != StageHandedBack || got.HandBack == nil || got.HandBack.Home != "the spec" ||
			!strings.Contains(got.HandBack.Reason, "never written") {
			t.Fatalf("the lane stands handed back with its reason and home: %+v", got)
		}
	}
	if !st.handedBack() {
		t.Fatalf("the run stands handed back, so the lanes beside it are held: %+v", st)
	}
}

// TestASyncRoundTakesAHandBack (iss-2612230824572484): a conflicting sync's
// implementer reads the lane's brief, which offers the hand-back. The sync's
// verifier discarded the lane's work and then asked its branch for the merged
// sha, so the receipt was refused over a lane that no longer had a branch and
// nothing recorded why.
func TestASyncRoundTakesAHandBack(t *testing.T) {
	f := newParFixture(t, "1. One\n2. Two\n   - needs: none\n", Options{SubAgents: strp("4")})
	f.bothImplementersOut(t)
	f.implement(t, "lane-1", "same.txt")
	l2 := f.lane(t, "lane-2")
	if err := os.WriteFile(filepath.Join(l2.Worktree, "same.txt"), []byte("lane two's words\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.repo.Git("-C", l2.Worktree, "add", "--", "same.txt")
	f.repo.Git("-C", l2.Worktree, "commit", "-q", "-m", "lane two")
	f.receipt(t, "lane-2", f.await(t, "lane-2", RoleImplementer), strings.TrimSpace(f.repo.Git("-C", l2.Worktree, "rev-parse", "HEAD")))
	f.roundPassed(t, "lane-1")
	f.roundPassed(t, "lane-2")
	f.landed(t, "lane-1")
	f.step(t)
	res := f.step(t)
	l2 = f.lane(t, "lane-2")
	if res.Awaiting == nil || res.Awaiting.Role != RoleImplementer || len(l2.Syncs) != 1 || res.Awaiting.Receipt != l2.Syncs[0].Receipt {
		t.Fatalf("a fresh implementer is handed the sync brief: %+v", res)
	}
	handBackAtRound(t, f.repo.Root(), f.runID, l2, res.Awaiting.Receipt, l2.HeadSHA, f.stages, f.opts())
}

// TestAPreflightFixRoundTakesAHandBack: the same for the implementer a landing
// head's failed preflight goes to, whose receipt was refused as carrying no fix
// once the lane's work was discarded.
func TestAPreflightFixRoundTakesAHandBack(t *testing.T) {
	f, l := preflightFixAwaited(t)
	handBackAtRound(t, f.repo.Root(), f.runID, l, l.pendingSync().Receipt, l.HeadSHA, f.stages, Options{})
}

// TestAHandBackIsTakenAgainAfterItsDiscard: the hand-in discards the lane's
// work before it saves the run's state, so one cut off between the two leaves a
// lane that still awaits its receipt, with no branch. The same receipt was then
// refused for good past the landing's records commit, or with a pick's commit to
// keep, over the branch the first hand-in had discarded.
func TestAHandBackIsTakenAgainAfterItsDiscard(t *testing.T) {
	f, l := preflightFixAwaited(t)
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[0].PickSHA = l.BaseSHA
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	f.repo.Git("worktree", "remove", "--force", l.Worktree)
	f.repo.Git("branch", "-D", l.Branch)
	handBackAtRound(t, f.repo.Root(), f.runID, l, l.pendingSync().Receipt, "", f.stages, Options{})
}

// preflightFixAwaited drives a lane past its landing's records commit to the
// fresh implementer a failed preflight is handed to.
func preflightFixAwaited(t *testing.T) (*landFixture, Lane) {
	t.Helper()
	f := newLandFixture(t, queueRuleset("MERGE"))
	f.recordsCut(t)
	if _, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestX\n"), Options{}); err != nil {
		t.Fatal(err)
	}
	f.step(t)
	f.step(t)
	return f, currentLane(t, f.repo, f.runID)
}

// bundleResolvingTwo is a bundle run whose first receipt fixed the lead and the
// second issue, each in a commit of its own, and handed the third back, so the
// run holds two issues, both declared fixed. It returns the two commits.
func bundleResolvingTwo(t *testing.T) (repo *gittest.Repo, runID, lead, two string) {
	t.Helper()
	repo, _, runID, l, dir := bundleAwaiting(t)
	lead, two = bundleFix(t, repo, l, bundleLead), bundleFix(t, repo, l, bundleTwo)
	rc := goodReceipt(t, runID, l, dir, lead, two)
	// The landing's Assisted-by: trailer takes a model in this form.
	rc.Model = "claude-mythos-5"
	rc.Resolves = []Resolution{resolving(bundleLead, lead), resolving(bundleTwo, two)}
	rc.HandBacks = []IssueHandBack{handingBack(bundleThree)}
	if _, err := Receipt(repo.Root(), runID, writeReceipt(t, dir, rc), DefaultStages(), Options{}); err != nil {
		t.Fatal(err)
	}
	return repo, runID, lead, two
}

// toImplementer steps the run until it hands a fresh implementer its lane, and
// returns the lane and the receipt that implementer writes.
func toImplementer(t *testing.T, repo *gittest.Repo, runID string) (Lane, string) {
	t.Helper()
	for range 4 {
		res, err := advance(repo.Root(), runID, DefaultStages(), Options{})
		if err != nil {
			t.Fatal(err)
		}
		if res.Awaiting != nil && res.Awaiting.Role == RoleImplementer {
			return currentLane(t, repo, runID), res.Awaiting.Receipt
		}
	}
	t.Fatal("no fresh implementer was handed the lane")
	return Lane{}, ""
}

// bundlePreflightFixAwaited drives bundleResolvingTwo's run past its landing's
// records commit to the fresh implementer a failed preflight is handed to.
func bundlePreflightFixAwaited(t *testing.T) (repo *gittest.Repo, runID, lead string, l Lane, receiptRel string) {
	t.Helper()
	repo, runID, lead, _ = bundleResolvingTwo(t)
	passRound(t, repo, runID, DefaultStages(), RoleRuthless, RoleSecurity)
	stepTo(t, repo, runID, DefaultStages(), StageLand)
	for range 2 {
		if _, err := advance(repo.Root(), runID, DefaultStages(), Options{}); err != nil {
			t.Fatal(err)
		}
	}
	if got := currentLane(t, repo, runID); !got.pastRecords() || got.Landing.Records != got.HeadSHA {
		t.Fatalf("premise: the landing's records commit is the lane's head: %+v", got.Landing)
	}
	if _, err := NotePreflightFailed(repo.Root(), runID, "", []byte("--- FAIL: TestX\n"), Options{}); err != nil {
		t.Fatal(err)
	}
	l, receiptRel = toImplementer(t, repo, runID)
	return repo, runID, lead, l, receiptRel
}

// handInRound hands rc in at a later round's receipt path, with its report and
// definition of done written beside it.
func handInRound(t *testing.T, root, runID string, l Lane, receiptRel string, rc LaneReceipt) (StepResult, error) {
	t.Helper()
	receipt := filepath.Join(root, filepath.FromSlash(receiptRel))
	rel, err := filepath.Rel(filepath.Join(root, filepath.FromSlash(RunRelDir), runID, l.ID), filepath.Dir(receipt))
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{ReportFileName: "read the failure\n", DoDFileName: "ok\n"} {
		if err := os.WriteFile(filepath.Join(filepath.Dir(receipt), name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rc.SchemaVersion, rc.RunID, rc.Lane, rc.Branch, rc.Model = ReceiptSchemaVersion, runID, l.ID, l.Branch, "claude-mythos-5"
	rc.DefinitionOfDone = &DoDRun{Command: "make check", ExitCode: zero(), Output: filepath.ToSlash(filepath.Join(rel, DoDFileName))}
	rc.Report = filepath.ToSlash(filepath.Join(rel, ReportFileName))
	data, err := json.Marshal(rc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(receipt, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return Receipt(root, runID, receipt, DefaultStages(), Options{})
}

// TestOneIssueIsNotHandedBackPastTheRecordsCommit (iss-2612230902078904,
// dcn-2612231146398095): the records commit stands on the issue's fix, so the
// branch cannot drop the one and keep the other. The refusal names the two
// receipts that pass, and the fix on top is one of them.
func TestOneIssueIsNotHandedBackPastTheRecordsCommit(t *testing.T) {
	repo, runID, lead, l, receiptRel := bundlePreflightFixAwaited(t)
	fix := laneCommit(t, repo, l, "fixed-test.txt")
	_, err := handInRound(t, repo.Root(), runID, l, receiptRel, LaneReceipt{Commits: []string{lead, fix},
		Resolves: []Resolution{resolving(bundleLead, lead)}, HandBacks: []IssueHandBack{handingBack(bundleTwo)}})
	if err == nil {
		t.Fatal("one issue of two is not handed back past the records commit")
	}
	r := mustRefusal(t, err)
	for _, want := range []string{
		"the landing has already recorded " + bundleTwo + " as resolved, so it is not handed back alone",
		"fix it on top of " + l.Branch + " and name it in resolves",
		"hand back every issue the run still holds (" + bundleLead + " and " + bundleTwo + ")",
	} {
		if !strings.Contains(r.Reason, want) {
			t.Errorf("the refusal says %q: %s", want, r.Reason)
		}
	}
	if strings.Contains(r.Reason, "change off the lane's branch") {
		t.Errorf("the refusal no longer asks for the fix off the branch: %s", r.Reason)
	}
	if _, err := handInRound(t, repo.Root(), runID, l, receiptRel, LaneReceipt{Commits: []string{lead, fix},
		Resolves: []Resolution{resolving(bundleLead, lead), resolving(bundleTwo, fix)}}); err != nil {
		t.Fatalf("the fix on top of the branch, named in resolves, is taken: %v", err)
	}
}

// TestEveryIssueIsHandedBackPastTheRecordsCommit: the other way out ends the
// lane, its commits saved.
func TestEveryIssueIsHandedBackPastTheRecordsCommit(t *testing.T) {
	repo, runID, _, l, receiptRel := bundlePreflightFixAwaited(t)
	res, err := handInRound(t, repo.Root(), runID, l, receiptRel, LaneReceipt{
		HandBacks: []IssueHandBack{handingBack(bundleLead), handingBack(bundleTwo)}})
	if err != nil {
		t.Fatalf("every issue handed back ends the lane: %v", err)
	}
	if res.Stage != StageHandedBack {
		t.Fatalf("the lane is handed back: %+v", res)
	}
	wantHandBackSaved(t, repo, runID, res, l, l.HeadSHA)
}

// TestOneIssueIsHandedBackBeforeTheRecordsCommitOnceItsFixIsOff: before the
// records commit the rule and its message are unchanged.
func TestOneIssueIsHandedBackBeforeTheRecordsCommitOnceItsFixIsOff(t *testing.T) {
	repo, runID, lead, two := bundleResolvingTwo(t)
	handBack(t, repo, runID, DefaultStages(), RoleRuthless, reviewerReturn("FIX FIRST"))
	handBack(t, repo, runID, DefaultStages(), RoleSecurity, reviewerReturn("APPROVE"))
	l, receiptRel := toImplementer(t, repo, runID)
	rc := LaneReceipt{Commits: []string{lead}, Resolves: []Resolution{resolving(bundleLead, lead)},
		HandBacks: []IssueHandBack{handingBack(bundleTwo)}}
	_, err := handInRound(t, repo.Root(), runID, l, receiptRel, rc)
	want := bundleTwo + "'s change off the lane's branch: it is handed back, and " + shortSHA(two)
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, want) || strings.Contains(r.Reason, "already recorded") {
		t.Fatalf("refused asking for the fix off the branch: %s", r.Reason)
	}
	repo.Git("-C", l.Worktree, "reset", "-q", "--hard", lead)
	if _, err := handInRound(t, repo.Root(), runID, l, receiptRel, rc); err != nil {
		t.Fatalf("taken once the commit is off the branch: %v", err)
	}
}

// TestOneIssueIsNotHandedBackAfterASecondFixRound: a fix on top of the records
// commit can be taken off again in the round after it, while the fix that
// commit filed stays on the branch, so the issue is still not handed back
// alone.
func TestOneIssueIsNotHandedBackAfterASecondFixRound(t *testing.T) {
	repo, runID, lead, l, receiptRel := bundlePreflightFixAwaited(t)
	records := l.HeadSHA
	fix := laneCommit(t, repo, l, "fixed-test.txt")
	if _, err := handInRound(t, repo.Root(), runID, l, receiptRel, LaneReceipt{Commits: []string{lead, fix},
		Resolves: []Resolution{resolving(bundleLead, lead), resolving(bundleTwo, fix)}}); err != nil {
		t.Fatalf("the fix on top is taken: %v", err)
	}
	handBack(t, repo, runID, DefaultStages(), RoleRuthless, reviewerReturn("FIX FIRST"))
	handBack(t, repo, runID, DefaultStages(), RoleSecurity, reviewerReturn("APPROVE"))
	l, receiptRel = toImplementer(t, repo, runID)
	brief, err := os.ReadFile(abs(repo.Root(), l.awaiting().Brief))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(brief), "so none of them is handed back alone") {
		t.Errorf("the round's brief does not offer handing one back alone:\n%s", brief)
	}
	repo.Git("-C", l.Worktree, "reset", "-q", "--hard", records)
	other := laneCommit(t, repo, l, "other.txt")
	_, err = handInRound(t, repo.Root(), runID, l, receiptRel, LaneReceipt{Commits: []string{lead, other},
		Resolves: []Resolution{resolving(bundleLead, lead)}, HandBacks: []IssueHandBack{handingBack(bundleTwo)}})
	if err == nil {
		t.Fatal("an issue the records commit filed is not handed back alone")
	}
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "the landing has already recorded "+bundleTwo+" as resolved") {
		t.Fatalf("refused with the two ways out: %+v", r)
	}
}

// TestTheFixBriefPastTheRecordsCommitOffersNoHandBackOfOne: the brief says
// what a receipt is refused for, before and after the records commit.
func TestTheFixBriefPastTheRecordsCommitOffersNoHandBackOfOne(t *testing.T) {
	repo, _, runID, l, _ := bundleAwaiting(t)
	c := bundleFix(t, repo, l, bundleLead)
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	ctx := Context{RepoRoot: repo.Root(), RunDir: runRel(runID), State: st, Now: time.Now()}
	render := func(l Lane, round int) string {
		brief, _, err := writeFixBrief(ctx, l, ValidationRound{Round: round, HeadSHA: c}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(abs(repo.Root(), brief))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(strings.Fields(string(data)), " ")
	}
	alone, either := "once its changes are off the branch", "or hand back every issue the run still holds"
	if text := render(l, 1); !strings.Contains(text, alone) || strings.Contains(text, either) {
		t.Fatalf("before the records commit an issue is handed back alone:\n%s", text)
	}
	l.Landing = &Landing{RecordsDone: true, Records: c}
	text := render(l, 2)
	for _, want := range []string{"so none of them is handed back alone", "fix what is wrong on top of `" + l.Branch + "`",
		"name the commit in `resolves`", either, "`handbacks`", "exactly once in this receipt"} {
		if !strings.Contains(text, want) {
			t.Fatalf("past the records commit the brief says %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, alone) {
		t.Fatalf("past the records commit no issue is offered alone:\n%s", text)
	}
}

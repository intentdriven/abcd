package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if _, err := NotePreflightFailed(f.repo.Root(), f.runID, []byte("--- FAIL: TestX\n"), Options{}); err != nil {
		t.Fatal(err)
	}
	f.step(t)
	f.step(t)
	return f, currentLane(t, f.repo, f.runID)
}

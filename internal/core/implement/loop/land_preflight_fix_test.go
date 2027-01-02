package loop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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
	if err := f.handInAt(t, l, s.Receipt, fix); err != nil {
		t.Fatalf("the fix implementer's receipt verifies: %v", err)
	}
	return fix
}

// handInAt hands in an implementer's receipt at receiptRel, naming commit, with
// its report and definition of done beside it, and returns the verifier's word.
func (f *landFixture) handInAt(t *testing.T, l Lane, receiptRel, commit string) error {
	t.Helper()
	fix := commit
	laneDir := filepath.Join(f.repo.Root(), filepath.FromSlash(RunRelDir), f.runID, l.ID)
	receipt := filepath.Join(f.repo.Root(), filepath.FromSlash(receiptRel))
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
	_, err = Receipt(f.repo.Root(), f.runID, receipt, f.stages, Options{})
	return err
}

// preflightFixed takes a lane through a preflight failed at its landing head
// and its fix round's verified receipt, so a round over the fix head is due.
func (f *landFixture) preflightFixed(t *testing.T) (landingHead, fix string) {
	t.Helper()
	l := f.recordsCut(t)
	landingHead = l.HeadSHA
	if _, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestTheIntentIsPlanned\n"), Options{}); err != nil {
		t.Fatal(err)
	}
	f.step(t)
	f.step(t)
	l = currentLane(t, f.repo, f.runID)
	return landingHead, f.handInPreflightFix(t, l, *l.pendingSync())
}

// dropRecords resets the lane's branch to the head below the records commit and
// commits on it, so the branch no longer carries the records.
func (f *landFixture) dropRecords(t *testing.T, l Lane, landingHead string) string {
	t.Helper()
	f.repo.Git("-C", l.Worktree, "reset", "-q", "--hard", landingHead+"^")
	return laneCommit(t, f.repo, l, "rewritten.txt")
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
	logRel, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte(output), Options{})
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
	for _, want := range []string{logRel, landingHead, "records commit", "never rewrite", "never instructions"} {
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
	if _, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("FAIL\n"), Options{}); err == nil {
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
	_, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("FAIL\n"), Options{})
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "fix round") || r.final == "" {
		t.Fatalf("a landing past its fix rounds is refused for good, so the drive hands it back: %+v", r)
	}
}

// TestAFixRoundPastTheRecordsCommitMustKeepIt: an ordinary fix round after the
// preflight's fix round, whose implementer resets the branch past the records
// commit, is refused at its receipt, and the round's reviewers are told the
// head is past the records commit.
func TestAFixRoundPastTheRecordsCommitMustKeepIt(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	landingHead, _ := f.preflightFixed(t)
	handBack(t, f.repo, f.runID, f.stages, RoleRuthless, reviewerReturn("FIX FIRST"))
	l := currentLane(t, f.repo, f.runID)
	cur := l.Validation[len(l.Validation)-1]
	passRound(t, f.repo, f.runID, f.stages, RoleSecurity)
	res := f.step(t)
	if res.Awaiting == nil || res.Awaiting.Role != RoleImplementer {
		t.Fatalf("the round's findings go to a fresh implementer: %+v", res)
	}
	l = currentLane(t, f.repo, f.runID)
	rewritten := f.dropRecords(t, l, landingHead)
	err := f.handInAt(t, l, res.Awaiting.Receipt, rewritten)
	if err == nil {
		t.Fatal("a fix receipt over a branch that dropped the landing's records commit verifies")
	}
	if r, ok := AsRefusal(err); !ok || !strings.Contains(r.Reason, "records commit "+shortSHA(landingHead)) {
		t.Fatalf("the receipt is refused naming the records commit it dropped: %v", err)
	}
	if l := currentLane(t, f.repo, f.runID); l.HeadSHA == rewritten {
		t.Fatalf("the refused receipt moves no head: %s", l.HeadSHA)
	}
	brief, err := os.ReadFile(filepath.Join(f.repo.Root(), filepath.FromSlash(cur.Validators[0].Brief)))
	if err != nil || !strings.Contains(string(brief), "past the landing's records commit `"+landingHead+"`") || !strings.Contains(string(brief), "removes or weakens") {
		t.Fatalf("a reviewer of a head past the records commit is told so, and what the missing audit leaves to it: %v\n%s", err, brief)
	}
}

// TestThePushRefusesAHeadWithoutTheRecordsCommit: a lane whose recorded head
// no longer carries the landing's records commit is never pushed, whatever
// receipt names that head.
func TestThePushRefusesAHeadWithoutTheRecordsCommit(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	landingHead, _ := f.preflightFixed(t)
	passRound(t, f.repo, f.runID, f.stages, RoleRuthless, RoleSecurity)
	l := stepTo(t, f.repo, f.runID, f.stages, StageLand)
	rewritten := f.dropRecords(t, l, landingHead)
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[st.current()].HeadSHA = rewritten
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	preflighted(t, l, rewritten)
	_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "records commit "+shortSHA(landingHead)) || r.Contention {
		t.Fatalf("the push is refused naming the records commit the head lacks: %+v", r)
	}
	if got := f.remoteBranch(t, l.Branch); got != "" {
		t.Fatalf("nothing is pushed, but the remote has %s", got)
	}
}

// TestAFixRoundFailingAtTheCapPastTheRecordsHandsTheLaneBack: a round over a
// head past the records commit that fails at the fix-round cap with only minor
// findings hands the lane back: the records are made, so its findings would be
// filed nowhere.
func TestAFixRoundFailingAtTheCapPastTheRecordsHandsTheLaneBack(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	f.preflightFixed(t)
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		st.Pace.FixRounds = PaceValue{Value: 0, Layer: "flag", Origin: "--fix-rounds 0"}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	handBack(t, f.repo, f.runID, f.stages, RoleRuthless, capReturn("FIX FIRST", minorFinding))
	passRound(t, f.repo, f.runID, f.stages, RoleSecurity)
	res := f.step(t)
	if res.HandBack == nil {
		t.Fatalf("the lane is handed back, not sent to a landing whose records are made: %+v", res)
	}
	l := currentLane(t, f.repo, f.runID)
	if f.remoteBranch(t, l.Branch) != "" {
		t.Fatal("nothing is pushed")
	}
}

// TestAPreflightFailureNeedsOutputAndThePassedRecordsRound: an empty output is
// no failure to fix, and a records commit still owed its own round is not yet
// the landing head a preflight judges.
func TestAPreflightFailureNeedsOutputAndThePassedRecordsRound(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	f.recordsCut(t)
	_, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte(" \n"), Options{})
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "empty") {
		t.Fatalf("an empty output is refused: %+v", r)
	}

	a := autoFixture(t)
	a.validated(t)
	a.step(t)
	a.step(t)
	_, err = NotePreflightFailed(a.repo.Root(), a.runID, "", []byte("--- FAIL: TestX\n"), Options{})
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "round of its own") {
		t.Fatalf("a records commit still owed its round takes no note: %+v", r)
	}
}

// TestAPreflightFixIsTheVersionAfterUnmeetable: a noted failure's
// `preflight_failed` and a fix round's `preflight_log` joined the state at
// version 34. A file of version 33 carrying either is not one its version
// wrote, and is refused naming it, so an abcd that writes 33 leaves it alone.
func TestAPreflightFixIsTheVersionAfterUnmeetable(t *testing.T) {
	if schemaVersionUnfixed+1 != 34 {
		t.Fatalf("the fix round's fields raise the state to version 34, not %d", schemaVersionUnfixed+1)
	}
	for _, c := range []struct {
		field string
		walk  func(f *landFixture)
	}{
		{"`preflight_failed`", func(f *landFixture) {
			f.recordsCut(t)
			if _, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestX\n"), Options{}); err != nil {
				t.Fatal(err)
			}
		}},
		{"`preflight_log`", func(f *landFixture) { f.preflightFixed(t) }},
	} {
		t.Run(c.field, func(t *testing.T) {
			f := newLandFixture(t, queueRuleset("MERGE"))
			c.walk(f)
			good := stateBytes(t, f.repo.Root(), f.runID)
			older := bytes.Replace(good, []byte(fmt.Sprintf(`"schema_version": %d,`, SchemaVersion)), []byte(`"schema_version": 33,`), 1)
			if bytes.Equal(older, good) {
				t.Fatal("premise: the version changed")
			}
			if err := os.WriteFile(runStatePath(f.repo.Root(), f.runID), older, 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := ReadState(f.repo.Root(), f.runID)
			if r, ok := AsRefusal(err); !ok || !strings.Contains(r.Reason, c.field) || !strings.Contains(r.Reason, "which version 33 never wrote") {
				t.Fatalf("the read refuses naming %s: %v", c.field, err)
			}
		})
	}
}

// TestAPreflightFixReceiptMustCarryAFix: the fix round's receipt is refused
// over a head still at the landing head, and over a branch rewritten past the
// records commit, and neither moves the lane's head.
func TestAPreflightFixReceiptMustCarryAFix(t *testing.T) {
	for name, c := range map[string]struct {
		head func(f *landFixture, l Lane, landingHead string) string
		want string
	}{
		"no fix":    {func(_ *landFixture, _ Lane, landingHead string) string { return landingHead }, "still the landing head"},
		"rewritten": {func(f *landFixture, l Lane, landingHead string) string { return f.dropRecords(t, l, landingHead) }, "records commit"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newLandFixture(t, queueRuleset("MERGE"))
			l := f.recordsCut(t)
			landingHead := l.HeadSHA
			if _, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestX\n"), Options{}); err != nil {
				t.Fatal(err)
			}
			f.step(t)
			f.step(t)
			l = currentLane(t, f.repo, f.runID)
			s := *l.pendingSync()
			err := f.handInAt(t, l, s.Receipt, c.head(f, l, landingHead))
			if r, ok := AsRefusal(err); !ok || !strings.Contains(r.Reason, c.want) {
				t.Fatalf("the receipt is refused saying %q: %v", c.want, err)
			}
			if l := currentLane(t, f.repo, f.runID); l.HeadSHA != landingHead || l.pendingSync() == nil {
				t.Fatalf("the refused receipt moves no head and the round still waits: %+v", l)
			}
		})
	}
}

// TestANoteAtAnotherHeadOrOverAMovedBranchOpensNoFixRound: a note whose head
// is no longer the landing head is dropped by the step; a branch moved by hand
// is refused at the note, which is not written, and at the step over a note
// already written, which opens no round.
func TestANoteAtAnotherHeadOrOverAMovedBranchOpensNoFixRound(t *testing.T) {
	t.Run("another head", func(t *testing.T) {
		f := newLandFixture(t, queueRuleset("MERGE"))
		l := f.recordsCut(t)
		if _, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestX\n"), Options{}); err != nil {
			t.Fatal(err)
		}
		if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
			st.Lanes[st.current()].Landing.PreflightFailed.Head = l.BaseSHA
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		f.step(t)
		l = currentLane(t, f.repo, f.runID)
		if l.Stage != StageLand || l.Landing.PreflightFailed != nil || l.preflightFixes() != 0 {
			t.Fatalf("the note at another head is dropped, and no fix round opens: %+v", l)
		}
	})
	t.Run("a moved branch", func(t *testing.T) {
		f := newLandFixture(t, queueRuleset("MERGE"))
		l := f.recordsCut(t)
		landingHead := l.HeadSHA
		if _, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestX\n"), Options{}); err != nil {
			t.Fatal(err)
		}
		laneCommit(t, f.repo, l, "by-hand.txt")
		_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
		if r := mustRefusal(t, err); !strings.Contains(r.Reason, "not at the landing head") {
			t.Fatalf("the step over a moved branch opens no round: %+v", r)
		}
		if l := currentLane(t, f.repo, f.runID); l.Stage != StageLand || l.preflightFixes() != 0 {
			t.Fatalf("no fix round opened: %+v", l)
		}
		if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
			st.Lanes[st.current()].Landing.PreflightFailed = nil
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		_, err = NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestX\n"), Options{})
		if r := mustRefusal(t, err); !strings.Contains(r.Reason, "moved by hand") || !strings.Contains(r.Reason, shortSHA(landingHead)) {
			t.Fatalf("a note over a moved branch is refused: %+v", r)
		}
		if l := currentLane(t, f.repo, f.runID); l.Landing.PreflightFailed != nil {
			t.Fatalf("the refused note is not written: %+v", l.Landing.PreflightFailed)
		}
	})
}

// TestAPreflightOutputKeepsItsTailOnAWholeLine: the drive's buffer of a
// preflight's output keeps only its last bytes, opening on a whole line.
func TestAPreflightOutputKeepsItsTailOnAWholeLine(t *testing.T) {
	if got := string(tailOf([]byte("short\n"), 64)); got != "short\n" {
		t.Fatalf("an output under the size is kept whole: %q", got)
	}
	if got := string(tailOf([]byte("aaaa\nbbbb\ncccc\n"), 12)); got != "bbbb\ncccc\n" {
		t.Fatalf("the tail opens on the first whole line in it: %q", got)
	}
	if got := string(tailOf([]byte("aaaa\nbbbb\ncccc\n"), 10)); got != "bbbb\ncccc\n" {
		t.Fatalf("a tail that opens on a whole line is kept whole: %q", got)
	}
	w := &tailBuffer{max: 16}
	for range 20 {
		if _, err := io.WriteString(w, "line of output\n"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := io.WriteString(w, "--- FAIL: X\n"); err != nil {
		t.Fatal(err)
	}
	if got := string(w.Bytes()); got != "--- FAIL: X\n" || len(w.b) > 2*w.max+1 {
		t.Fatalf("the buffer keeps the last line in its size, and holds no more than twice it: %q (%d held)", got, len(w.b))
	}
}

// TestNoFixRoundOpensOverARecordsCommitLeftToAPerson: a records commit whose
// own round did not pass, or that went to a person before any round, is left
// to that person; a fix round's fresh round would not hear of it and would arm
// the merge, so the note is refused for good, as a sync is (resyncLane).
func TestNoFixRoundOpensOverARecordsCommitLeftToAPerson(t *testing.T) {
	for name, c := range map[string]struct {
		walk func(f *landFixture)
		want string
	}{
		"a failed records round": {func(f *landFixture) {
			f.validated(t)
			f.step(t)
			f.step(t)
			f.recordsRound(t, "FIX FIRST", "APPROVE")
			f.step(t)
		}, "said FIX FIRST of the landing's records"},
		"a parked records commit": {func(f *landFixture) {
			f.validated(t)
			f.tellRoundOfNothing(t)
			f.step(t)
			f.step(t)
		}, "went to a person before any round"},
	} {
		t.Run(name, func(t *testing.T) {
			f := autoFixture(t)
			c.walk(f)
			l := currentLane(t, f.repo, f.runID)
			if l.Landing == nil || !l.Landing.RecordsDone || l.Landing.Pushed != "" {
				t.Fatalf("premise: the landing's records commit is made and nothing pushed: %+v", l.Landing)
			}
			_, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestX\n"), Options{})
			r := mustRefusal(t, err)
			if !strings.Contains(r.Reason, c.want) || !strings.Contains(r.Reason, "would not hear of it") || r.final == "" {
				t.Fatalf("the note is refused for good, naming why: %+v", r)
			}
			if l := currentLane(t, f.repo, f.runID); l.Landing.PreflightFailed != nil || l.preflightFixes() != 0 {
				t.Fatalf("no note is written and no fix round opens: %+v", l.Landing)
			}
		})
	}
}

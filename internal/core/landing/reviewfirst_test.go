package landing

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestAutoAsksForTheReviewPairBeforeThePush (iss-2612130843513687): in auto
// mode, a head no review receipt names is refused before land announces or
// pushes anything, saying that land --record-review is needed, rather than
// pushed and then left unarmed at the enqueue step.
func TestAutoAsksForTheReviewPairBeforeThePush(t *testing.T) {
	f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
	// The pull request is open at the branch's earlier head, as the release
	// pull request was when a commit was added to it.
	f.forge.prs = f.prFor(f.repo.Git("rev-parse", "main"))
	_, err := f.land(f.options())
	wantRefusal(t, err, "abcd land --record-review")
	wantRefusal(t, err, "nothing was pushed")
	// The receipt needs nothing the preflight makes, so it is read first.
	if len(f.gates) != 0 {
		t.Fatalf("the preflight ran %d time(s) before the refusal", len(f.gates))
	}
	if len(f.pushes()) != 0 || f.onOrigin("feat/x") != "" {
		t.Fatalf("pushes %v: the unreviewed head reached origin", f.pushes())
	}
	if f.forge.called("pr", "merge") != 0 {
		t.Fatalf("calls %v: something was armed", f.forge.calls)
	}
}

// TestAReviewedHeadInAutoIsPushedAndArmed: a head a review receipt names
// lands as before, pushed and armed.
func TestAReviewedHeadInAutoIsPushedAndArmed(t *testing.T) {
	f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewQueued}
	f.reviewed(t)
	s := landGate(t, f)
	if f.onOrigin("feat/x") != f.head() {
		t.Fatal("the reviewed head was not pushed")
	}
	wantArmed(t, f, s)
}

// TestTheReviewIsNotAskedForBeforeThePushWhereTheGateWouldNotAskForIt: human
// mode, land.enqueue off, a head origin already holds and a head the forge
// already lists the pull request at are landed and reported as before, with
// no refusal for a missing review receipt.
func TestTheReviewIsNotAskedForBeforeThePushWhereTheGateWouldNotAskForIt(t *testing.T) {
	t.Run("human mode", func(t *testing.T) {
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": humanConfig})
		f.forge.prs = f.prFor(f.head())
		f.forge.reviews = "[]"
		res, err := f.land(f.options())
		if err != nil {
			t.Fatal(err)
		}
		wantLeft(t, f, step(t, res, "enqueue"), "waits for the technical facilitator's approval")
	})
	t.Run("enqueue off", func(t *testing.T) {
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		o := f.options()
		o.NoEnqueue = true
		if _, err := f.land(o); err != nil {
			t.Fatal(err)
		}
		if f.onOrigin("feat/x") != f.head() {
			t.Fatal("the head was not pushed with enqueue off")
		}
	})
	t.Run("origin already holds the head", func(t *testing.T) {
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		f.repo.Git("push", "-q", "origin", "feat/x")
		f.forge.prs = f.prFor(f.head())
		res, err := f.land(f.options())
		if err != nil {
			t.Fatal(err)
		}
		wantLeft(t, f, step(t, res, "enqueue"), "no review receipt names")
	})
	t.Run("the forge lists the pull request at the head", func(t *testing.T) {
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		f.forge.prs = f.prFor(f.head())
		res, err := f.land(f.options())
		if err != nil {
			t.Fatal(err)
		}
		wantLeft(t, f, step(t, res, "enqueue"), "no review receipt names")
	})
}

// olderPR is a pull request from feat/x into base, open at the default
// branch's head, which the push moves on.
func olderPR(f *fixture, base string) string {
	return `[{"number":7,"url":"https://example.com/o/r/pull/7","isCrossRepository":false,"headRefOid":"` +
		f.repo.Git("rev-parse", "main") + `","baseRefName":"` + base + `"}]`
}

// landsUnrefused lands f and holds that the head was pushed with no refusal
// for a missing review receipt, returning the result.
func landsUnrefused(t *testing.T, f *fixture, o Options) Result {
	t.Helper()
	res, err := f.land(o)
	if err != nil && strings.Contains(err.Error(), "abcd land --record-review <return>") {
		t.Fatalf("refused before the push for want of a receipt: %v", err)
	}
	if f.onOrigin(res.Branch) != f.head() {
		t.Fatalf("the head was not pushed (err %v, steps %+v)", err, res.Steps)
	}
	return res
}

// TestTheReviewIsAskedForBeforeThePushOnlyWhereTheGateAsks: each case the
// merge gate decides without a review receipt, or cannot read one in, is
// pushed and left to the enqueue step as before: a pull request into
// another branch than the default, a person's own machine-wide auto, a head
// that changes the facilitator.mode line, receipts that cannot be read and a
// drive lane's worktree. A head that changes another key of the same file is
// still asked for its pair, since the gate judges the merge it lands.
func TestTheReviewIsAskedForBeforeThePushOnlyWhereTheGateAsks(t *testing.T) {
	t.Run("a pull request into another branch", func(t *testing.T) {
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		// The forge shows the older head until the push, and the pushed one after.
		pushed := strings.Replace(olderPR(f, "release/y"), f.repo.Git("rev-parse", "main"), f.head(), 1)
		f.forge.prsSeq = []string{olderPR(f, "release/y"), olderPR(f, "release/y"), pushed}
		res := landsUnrefused(t, f, f.options())
		if s := step(t, res, "enqueue"); s.Status != StatusLeft || !strings.Contains(s.Note, "merges into release/y") {
			t.Fatalf("enqueue step %+v", s)
		}
	})
	t.Run("a full page of pull requests into other branches", func(t *testing.T) {
		// One into the default branch may lie past the page, so a full
		// page does not pass the head on.
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		old := f.repo.Git("rev-parse", "main")
		var rows []string
		for i := 0; i < maxListedPRs; i++ {
			rows = append(rows, fmt.Sprintf(`{"number":%d,"url":"https://example.com/o/r/pull/%d","isCrossRepository":false,"headRefOid":"%s","baseRefName":"release/%d"}`, 10+i, 10+i, old, i))
		}
		f.forge.prs = "[" + strings.Join(rows, ",") + "]"
		_, err := f.land(f.options())
		if len(f.pushes()) != 0 || f.onOrigin("feat/x") != "" {
			t.Fatalf("pushes %v (err %v): the unreviewed head reached origin", f.pushes(), err)
		}
		wantRefusal(t, err, "abcd land --record-review")
	})
	t.Run("one pull request into another branch beside one into the default", func(t *testing.T) {
		// The one into the default branch is armed through the gate, so
		// the other's base does not pass the head on.
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		old := f.repo.Git("rev-parse", "main")
		f.forge.prs = `[{"number":7,"url":"https://example.com/o/r/pull/7","isCrossRepository":false,"headRefOid":"` + old + `","baseRefName":"main"},` +
			`{"number":8,"url":"https://example.com/o/r/pull/8","isCrossRepository":false,"headRefOid":"` + old + `","baseRefName":"release/y"}]`
		_, err := f.land(f.options())
		if len(f.pushes()) != 0 || f.onOrigin("feat/x") != "" {
			t.Fatalf("pushes %v (err %v): the unreviewed head reached origin", f.pushes(), err)
		}
		wantRefusal(t, err, "abcd land --record-review")
	})
	t.Run("a person's own machine-wide auto", func(t *testing.T) {
		f := newFixture(t, queueRuleset)
		t.Setenv("HOME", f.home)
		dir := abcdhome.Path(f.home)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(autoConfig), 0o600); err != nil {
			t.Fatal(err)
		}
		f.forge.prs = olderPR(f, "main")
		landsUnrefused(t, f, f.options())
	})
	t.Run("a head that changes the facilitator.mode line", func(t *testing.T) {
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		f.repo.Write(".abcd/config.json", humanConfig)
		f.repo.Commit("the branch says human")
		f.forge.prs = olderPR(f, "main")
		landsUnrefused(t, f, f.options())
	})
	t.Run("a head that changes another key of the file", func(t *testing.T) {
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		f.repo.Write(".abcd/config.json", `{"facilitator":{"mode":"auto"},"docs":{"target":"agents_md"}}`+"\n")
		f.repo.Commit("another key")
		f.forge.prs = olderPR(f, "main")
		_, err := f.land(f.options())
		wantRefusal(t, err, "abcd land --record-review")
		if len(f.pushes()) != 0 {
			t.Fatalf("pushes %v", f.pushes())
		}
	})
	t.Run("receipts the gate cannot judge", func(t *testing.T) {
		// A delta resting on a base git cannot answer for: the gate reads
		// it as unread, never as a refusal of the head.
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		const base = "0123456789abcdef0123456789abcdef01234567"
		writeReceiptAt(t, f.repo.Root(), base, fullPairBody(base), 0o600)
		writeReceiptAt(t, f.repo.Root(), f.head(), `{"commit":"`+f.head()+`","verdict_rule":2,"delta":{"base":"`+base+`"},"reviews":[{"name":"a","verdict":"SHIP","sha256":"x"},{"name":"b","verdict":"APPROVE","sha256":"y"}]}`, 0o600)
		f.forge.prs = olderPR(f, "main")
		landsUnrefused(t, f, f.options())
	})
	t.Run("a drive lane's worktree", func(t *testing.T) {
		f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": autoConfig})
		lane := filepath.Join(t.TempDir(), driveLaneDir)
		f.repo.Git("worktree", "add", "-q", "-b", "lane/x", lane, "feat/x")
		f.forge.prs = olderPR(f, "main")
		f.forge.head = f.head()
		res, err := Land(lane, f.options())
		if err != nil && strings.Contains(err.Error(), "abcd land --record-review <return>") {
			t.Fatalf("refused before the push for want of a receipt: %v", err)
		}
		if f.onOrigin("lane/x") != f.head() {
			t.Fatalf("the lane's head was not pushed (err %v, steps %+v)", err, res.Steps)
		}
	})
}

package landing

import (
	"testing"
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

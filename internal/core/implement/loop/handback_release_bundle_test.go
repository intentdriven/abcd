package loop

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// A failed bundle is split (itd-2611201450052326, spc-2611201455051897 step
// 5, criterion 7): the step that hands a run with members back as a whole,
// its fix rounds spent or stuck, releases every issue it still holds plainly,
// with no tombstone, so the drain can take each up again on its own; an issue
// handed back alone keeps its own tombstone and is never released again.
// Each runs against the fixture's bare origin.

// handBackWhole hands the run's lane back whole with hb in one save and
// releases its reservations once the save has written it, as the fix-round
// cap does (schedule.go), and returns the run as the release left it.
func handBackWhole(t *testing.T, repo *gittest.Repo, runID string, hb HandBack, now time.Time) State {
	t.Helper()
	var release *handBackRelease
	if err := saveRun(repo.Root(), runID, Options{Now: func() time.Time { return now }}, func(_ *os.Root, st *State) (bool, error) {
		i := st.current()
		lane := st.Lanes[i]
		handBackLane(st, &lane, hb, "", now)
		st.Lanes[i] = lane
		st.UpdatedAt = now
		release = releaseAfterWrite(repo.Root(), st, lane.ID, now)
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if release == nil || !release.ran {
		t.Fatal("the hand-back's release ran after its write")
	}
	return release.state
}

// unachievable is the hand-back of a lane whose fix rounds are spent.
func unachievable() HandBack {
	return HandBack{Verdict: VerdictUnachievable, Round: 2, FixRounds: 1, Verdicts: "NOT_MET"}
}

// wantReleasedPlainly fails unless origin's reservation of each of ids is
// released with no hand-back marked on it.
func wantReleasedPlainly(t *testing.T, bare string, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if r := tipOf(t, bare, id); !r.released {
			t.Fatalf("%s is released: %+v", id, r)
		}
		if kind, _ := tombstoneTrailers(t, bare, id); kind != "" {
			t.Fatalf("%s is released plainly, with no tombstone: %q", id, kind)
		}
	}
}

// releasesOf counts the run record's release lines for id.
func releasesOf(st State, id string) int {
	n := 0
	for _, e := range linesAt(st, StageReservationReleased) {
		if e.Issue == id {
			n++
		}
	}
	return n
}

// TestABundleWhoseFixRoundsAreSpentIsReleasedPlainly: a run of three whose
// lane is handed back at the fix-round cap pushes no tombstone in that step
// and releases all three plainly, each line naming its issue.
func TestABundleWhoseFixRoundsAreSpentIsReleasedPlainly(t *testing.T) {
	repo, bare := bundleRepo(t)
	now := time.Now().UTC().Truncate(time.Second)
	runID := bundleRun(t, repo, now.Add(-10*time.Minute))
	st := handBackWhole(t, repo, runID, unachievable(), now)
	wantReleasedPlainly(t, bare, bundleIssues...)
	if got := issuesOf(linesAt(st, StageReservationReleased)); !slices.Equal(got, bundleIssues) {
		t.Fatalf("each release's line names its issue: %v", got)
	}
}

// TestABundleHandedBackStuckIsReleasedPlainly: a run of three whose lane is
// handed back as stuck pushes no tombstone in that step and releases all
// three plainly.
func TestABundleHandedBackStuckIsReleasedPlainly(t *testing.T) {
	repo, bare := bundleRepo(t)
	now := time.Now().UTC().Truncate(time.Second)
	runID := bundleRun(t, repo, now.Add(-10*time.Minute))
	if err := mutate(repo.Root(), runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[st.current()].Refused = &LaneRefused{Stage: string(StageImplement), Reason: "the issue finished", Count: 1, Since: now, Last: now, Final: "finished"}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	b := stuckBounds{refusals: PaceValue{Value: BundledStuckRefusals}, minutes: PaceValue{Value: BundledStuckMinutes}}
	st, err := handBackStuck(repo.Root(), runID, b, now, Options{}.laneSave(true))
	if err != nil {
		t.Fatal(err)
	}
	if l := st.Lanes[0]; l.HandBack == nil || l.HandBack.Kind != HandBackStuck {
		t.Fatalf("premise: the lane is handed back as stuck: %+v", l)
	}
	wantReleasedPlainly(t, bare, bundleIssues...)
	if got := issuesOf(linesAt(st, StageReservationReleased)); !slices.Equal(got, bundleIssues) {
		t.Fatalf("each release's line names its issue: %v", got)
	}
}

// TestAReceiptHandingEveryIssueBackTombstonesEachOnceByItsOwnKind: a lane
// handed back because its receipt handed every issue back (loop.go) leaves
// each tombstoned once, by its own kind, with no plain release after.
func TestAReceiptHandingEveryIssueBackTombstonesEachOnceByItsOwnKind(t *testing.T) {
	repo, bare, runID, l, dir := bundleAwaiting(t)
	a := bundleFix(t, repo, l, bundleLead)
	rc := goodReceipt(t, runID, l, dir, a)
	rc.DefinitionOfDone = nil
	kinds := map[string]IssueHandBack{
		bundleLead:  handingBack(bundleLead),
		bundleTwo:   {Issue: bundleTwo, Kind: HandBackDesignFinding, Reason: "a design call", Home: "the brief"},
		bundleThree: {Issue: bundleThree, Kind: HandBackSecondPackage, Reason: "it reaches another package", Home: "an intent"},
	}
	rc.HandBacks = []IssueHandBack{kinds[bundleLead], kinds[bundleTwo], kinds[bundleThree]}
	if _, err := Receipt(repo.Root(), runID, writeReceipt(t, dir, rc), DefaultStages(), Options{}); err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Lanes[0].Stage != StageHandedBack {
		t.Fatalf("premise: the lane is handed back: %+v", st.Lanes[0])
	}
	for id, hb := range kinds {
		if kind, _ := tombstoneTrailers(t, bare, id); kind != hb.Kind {
			t.Fatalf("%s is tombstoned by its own kind %s: %q", id, hb.Kind, kind)
		}
		if n := releasesOf(st, id); n != 1 {
			t.Fatalf("%s is released once: %d", id, n)
		}
		if under := reservationCommit(t, bare, tipOf(t, bare, id).parent); under.released {
			t.Fatalf("%s's tombstone stands over its hold, not over a release: %+v", id, under)
		}
	}
}

// aloneThenWhole is a run of three whose first member was handed back alone,
// its release made, and whose lane was then handed back whole at the
// fix-round cap; refused names an issue whose release origin refuses in that
// step ("" for none). It returns the repository, its origin and the run.
func aloneThenWhole(t *testing.T, refused string) (*gittest.Repo, string, State) {
	t.Helper()
	repo, bare := bundleRepo(t)
	now := time.Now().UTC().Truncate(time.Second)
	runID := bundleRun(t, repo, now.Add(-10*time.Minute))
	var alone *aloneRelease
	if err := saveRun(repo.Root(), runID, Options{}, func(_ *os.Root, st *State) (bool, error) {
		hb := HandBack{Kind: HandBackDesignFinding, Reason: "the guard needs a decision", Home: "the brief"}
		handBackAlone(st, st.Lanes[st.current()].ID, []issueHandedBack{{issue: bundleTwo, hb: hb}}, now)
		alone = releaseAloneAfterWrite(repo.Root(), st, now)
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if alone == nil || len(alone.clauses) != 1 || alone.failed {
		t.Fatalf("premise: the member handed back alone is released: %+v", alone)
	}
	if kind, _ := tombstoneTrailers(t, bare, bundleTwo); kind != HandBackDesignFinding {
		t.Fatalf("premise: the member keeps its own tombstone: %q", kind)
	}
	if refused != "" {
		undo := refuseReservationPush(t, bare, refused)
		defer undo()
	}
	return repo, bare, handBackWhole(t, repo, runID, unachievable(), now.Add(time.Minute))
}

// TestAMemberHandedBackAloneIsNotReleasedAgainWhenTheBundleFails: a run with
// one member handed back alone and then failed whole releases the two still
// held plainly, and never releases the first again.
func TestAMemberHandedBackAloneIsNotReleasedAgainWhenTheBundleFails(t *testing.T) {
	_, bare, st := aloneThenWhole(t, "")
	wantReleasedPlainly(t, bare, bundleLead, bundleThree)
	if kind, _ := tombstoneTrailers(t, bare, bundleTwo); kind != HandBackDesignFinding {
		t.Fatalf("the member handed back alone keeps its own tombstone: %q", kind)
	}
	for _, id := range bundleIssues {
		if n := releasesOf(st, id); n != 1 {
			t.Fatalf("%s is released once: %d in %+v", id, n, linesAt(st, StageReservationReleased))
		}
	}
}

// TestTheDrainReleasesPlainlyWhatTheFailedStepCouldNot: the step's plain
// release of the lead did not reach origin; releaseHandedBack, as the drain
// reads the lane, releases it plainly, reuses the step's line for the other
// issue still held, and never releases the member handed back alone again.
func TestTheDrainReleasesPlainlyWhatTheFailedStepCouldNot(t *testing.T) {
	repo, bare, st := aloneThenWhole(t, bundleLead)
	if r := tipOf(t, bare, bundleLead); r.released {
		t.Fatalf("premise: the step's release of the lead did not reach origin: %+v", r)
	}
	two, three := tipOf(t, bare, bundleTwo), tipOf(t, bare, bundleThree)
	read, err := ReadState(repo.Root(), st.RunID)
	if err != nil {
		t.Fatal(err)
	}
	hb := *read.Lanes[0].HandBack
	releaseHandedBack(repo.Root(), read, hb, time.Now().UTC())
	wantReleasedPlainly(t, bare, bundleLead, bundleThree)
	if got := tipOf(t, bare, bundleTwo); got.commit != two.commit {
		t.Fatalf("the member handed back alone is not released again: %+v", got)
	}
	if got := tipOf(t, bare, bundleThree); got.commit != three.commit {
		t.Fatalf("the issue the step released is not released again: %+v", got)
	}
	after, err := ReadState(repo.Root(), st.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if n := releasesOf(after, bundleLead); n != 1 {
		t.Fatalf("the lead's release is recorded once, naming it: %+v", after.Record)
	}
	// A second read of the lane releases nothing more.
	lead := tipOf(t, bare, bundleLead)
	releaseHandedBack(repo.Root(), after, hb, time.Now().UTC())
	if got := tipOf(t, bare, bundleLead); got.commit != lead.commit {
		t.Fatalf("the lead is not released twice: %+v", got)
	}
}

// TestARunWithoutMembersIsTombstonedAsToday: a lane of one issue handed back
// at the fix-round cap tombstones its issue with the hand-back's kind, as
// before bundles.
func TestARunWithoutMembersIsTombstonedAsToday(t *testing.T) {
	repo, bare := bundleRepo(t)
	now := time.Now().UTC().Truncate(time.Second)
	start, err := Start(repo.Root(), bundleLead, Options{Now: func() time.Time { return now.Add(-10 * time.Minute) }})
	if err != nil {
		t.Fatal(err)
	}
	handBackWhole(t, repo, start.RunID, unachievable(), now)
	if kind, _ := tombstoneTrailers(t, bare, bundleLead); kind != "unachievable" {
		t.Fatalf("a lane of one issue is tombstoned as unachievable: %q", kind)
	}
}

// TestADiscardOfABundleHandedBackStuckReleasesPlainly: a run of three handed
// back as stuck whose plain release of the lead did not reach origin is then
// discarded; the discard releases the lead plainly, as the step would have,
// with no tombstone, since the drain splits a bundle that fails as a whole.
func TestADiscardOfABundleHandedBackStuckReleasesPlainly(t *testing.T) {
	repo, bare := bundleRepo(t)
	now := time.Now().UTC().Truncate(time.Second)
	runID := bundleRun(t, repo, now.Add(-10*time.Minute))
	if err := mutate(repo.Root(), runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[st.current()].Refused = &LaneRefused{Stage: string(StageImplement), Reason: "the issue finished", Count: 1, Since: now, Last: now, Final: "finished"}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	undo := refuseReservationPush(t, bare, bundleLead)
	b := stuckBounds{refusals: PaceValue{Value: BundledStuckRefusals}, minutes: PaceValue{Value: BundledStuckMinutes}}
	st, err := handBackStuck(repo.Root(), runID, b, now, Options{}.laneSave(true))
	undo()
	if err != nil {
		t.Fatal(err)
	}
	if l := st.Lanes[0]; l.HandBack == nil || l.HandBack.Kind != HandBackStuck {
		t.Fatalf("premise: the lane is handed back as stuck: %+v", l)
	}
	if r := tipOf(t, bare, bundleLead); r.released {
		t.Fatalf("premise: the step's release of the lead did not reach origin: %+v", r)
	}
	if res, err := Discard(repo.Root(), runID, st.Lanes[0].ID, Options{}); err != nil || res.Stage != StageDiscarded {
		t.Fatalf("the lane handed back stuck is discarded: %+v %v", res, err)
	}
	wantReleasedPlainly(t, bare, bundleIssues...)
}

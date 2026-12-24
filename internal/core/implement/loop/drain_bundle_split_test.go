//go:build unix

package loop

import (
	"encoding/binary"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A failed bundle is split (itd-2611201450052326, spc-2611201455051897 step
// 5, criterion 7): through the drain's own moves, a bundle whose lane is
// handed back as a whole routes nothing for the issues it still held; the
// drain marks its lane split, keeps every judgement, and takes each issue up
// again in drain order as a lane of one issue it never bundles again, so only
// an issue that fails its own fix rounds is handed back. A bundle the drive
// drops on one member routes that member alone and splits the rest.

// laneRoutes are the routes in rs a lane made, by issue.
func laneRoutes(rs []DrainRoute) []string {
	var out []string
	for _, r := range rs {
		if r.From == "lane" {
			out = append(out, r.Issue)
		}
	}
	return out
}

// wantSplit fails unless the drain's first lane is the split bundle, handed
// back, its run marked split and carrying no issue, and res, the move that
// read it, asked no judgement again and routed nothing a lane made but the
// issues in routed.
func wantSplit(t *testing.T, repo *gittest.Repo, res DrainResult, judgements int, routed ...string) DrainState {
	t.Helper()
	st := formedState(t, repo)
	if l := st.Lanes[0]; !l.Split || l.Outcome != DrainLaneHandedBack {
		t.Fatalf("the bundle's lane is split: %+v", l)
	}
	if got := laneRoutes(res.Routed); !slices.Equal(got, routed) {
		t.Fatalf("the split routes %v from the lane: %v", routed, got)
	}
	if len(st.Judgements) != judgements || res.Judging != nil {
		t.Fatalf("no judgement is asked again: %d judgements (want %d), judging %+v", len(st.Judgements), judgements, res.Judging)
	}
	run, err := ReadState(repo.Root(), st.Lanes[0].RunID)
	if err != nil {
		t.Fatal(err)
	}
	if !run.split() {
		t.Fatalf("the bundle's run is marked split: %+v", run.Bundle)
	}
	for _, id := range formIssues {
		if run.covers(id) {
			t.Fatalf("the split run carries %s no longer", id)
		}
	}
	return st
}

// wantAlone fails unless res opened a lane of id alone.
func wantAlone(t *testing.T, res DrainResult, id string) DrainLane {
	t.Helper()
	if res.Start == nil || res.Lane == nil || res.Lane.Issue != id || len(res.Lane.Bundle) != 0 {
		t.Fatalf("the move opens %s's lane alone: %+v", id, res.Lane)
	}
	return *res.Lane
}

// TestABundleWhoseFixRoundsAreSpentIsSplit: the bundle's lane is handed back
// at the fix-round cap; the drain splits it, routes none of its issues, and
// takes each up again alone in drain order, never bundled again though the
// cap would take them together: of the two singles that follow, one handed
// back at its own cap is handed back as today, and one lands.
func TestABundleWhoseFixRoundsAreSpentIsSplit(t *testing.T) {
	repo, bare := bundleDrainRepo(t)
	lead, m1, m2, runID := openedBundleLane(t, repo)
	judged := len(formedState(t, repo).Judgements)
	handBackWhole(t, repo, runID, unachievable(), time.Now().UTC())

	res := mustDrain(t, repo, Options{}, DrainOptions{})
	wantSplit(t, repo, res, judged)
	single := wantAlone(t, res, lead)

	// The lead fails its own fix rounds: handed back as today, tombstoned.
	handBackWhole(t, repo, single.RunID, unachievable(), time.Now().UTC())
	res = mustDrain(t, repo, Options{}, DrainOptions{})
	if got := laneRoutes(res.Routed); !slices.Equal(got, []string{lead}) {
		t.Fatalf("the lead's own lane is routed as today: %v", got)
	}
	if kind, _ := tombstoneTrailers(t, bare, lead); kind != "unachievable" {
		t.Fatalf("the lead's own lane tombstones it as today: %q", kind)
	}
	one := wantAlone(t, res, m1)

	// The first member lands; the second is then taken up alone.
	was := drainFinish
	drainFinish = func(string, []DrainLane, time.Time, Options, []string) ([]DrainFinished, []DrainParked, error) {
		return []DrainFinished{{Issue: m1, RunID: one.RunID, PR: 9, Done: true}}, nil, nil
	}
	t.Cleanup(func() { drainFinish = was })
	res = mustDrain(t, repo, Options{}, DrainOptions{})
	wantAlone(t, res, m2)
	st := formedState(t, repo)
	if i := slices.IndexFunc(st.Lanes, func(l DrainLane) bool { return l.RunID == one.RunID }); i < 0 || st.Lanes[i].Outcome != DrainLaneDone {
		t.Fatalf("the first member's lane is done: %+v", st.Lanes)
	}
	if len(st.Judgements) != judged {
		t.Fatalf("no issue of the split bundle was judged again: %d judgements, want %d", len(st.Judgements), judged)
	}
}

// TestABundleHandedBackStuckIsSplit: the drain's own move finds the bundle's
// lane stuck, hands it back, releasing its issues plainly, and splits it.
func TestABundleHandedBackStuckIsSplit(t *testing.T) {
	repo, bare := bundleDrainRepo(t)
	lead, m1, m2, runID := openedBundleLane(t, repo)
	judged := len(formedState(t, repo).Judgements)
	now := time.Now().UTC()
	if err := mutate(repo.Root(), runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[st.current()].Refused = &LaneRefused{Stage: string(StageImplement), Reason: "the issue finished", Count: 1, Since: now, Last: now, Final: "finished"}
		st.Lanes[st.current()].PR = 7
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	res := mustDrain(t, repo, Options{}, DrainOptions{})
	wantSplit(t, repo, res, judged)
	wantAlone(t, res, lead)
	for _, id := range []string{m1, m2} {
		if kind, _ := tombstoneTrailers(t, bare, id); kind != "" {
			t.Fatalf("%s is released plainly, not tombstoned: %q", id, kind)
		}
	}
	// The split bundle's open pull request can still merge beside the lanes
	// its issues are taken up in, so the split's line names it.
	if said := res.Next; !strings.Contains(said, "its pull request #7 is left on the forge") {
		t.Fatalf("the split's line names the pull request the bundle left open:\n%s", said)
	}
}

// TestAMemberHandedBackAloneIsNotTakenUpAfterTheSplit: a member handed back
// alone before its bundle fails is routed alone and stays a person's; the
// split takes the lead and the other member up again, never the first.
func TestAMemberHandedBackAloneIsNotTakenUpAfterTheSplit(t *testing.T) {
	repo, _ := bundleDrainRepo(t)
	lead, m1, m2, runID := openedBundleLane(t, repo)
	handBackMember(t, repo, runID, m1)
	res := mustDrain(t, repo, Options{}, DrainOptions{})
	if got := laneRoutes(res.Routed); !slices.Equal(got, []string{m1}) {
		t.Fatalf("premise: the member handed back alone is routed alone: %v", got)
	}
	judged := len(formedState(t, repo).Judgements)
	handBackWhole(t, repo, runID, unachievable(), time.Now().UTC())
	res = mustDrain(t, repo, Options{}, DrainOptions{})
	st := wantSplit(t, repo, res, judged)
	wantAlone(t, res, lead)
	blobs := &originBlobs{}
	if !st.taken(m1, blobs) {
		t.Fatal("the member handed back alone is a person's, not taken up again")
	}
	if st.taken(m2, blobs) {
		t.Fatal("the member still held when the bundle failed is the drain's to take up again")
	}
}

// TestAReceiptHandingEveryIssueBackIsRoutedNotSplit: a lane handed back
// because its receipt handed every issue back routes each, and is no split.
// The pull request it left open is named once, on the first of them.
func TestAReceiptHandingEveryIssueBackIsRoutedNotSplit(t *testing.T) {
	repo, _ := bundleDrainRepo(t)
	lead, m1, m2, runID := openedBundleLane(t, repo)
	if err := mutate(repo.Root(), runID, func(_ *os.Root, st *State) (bool, error) {
		hb := HandBack{Kind: HandBackDesignFinding, Reason: "the guard needs a decision", Home: "the brief"}
		lane := st.Lanes[st.current()]
		lane.PR = 7
		handBackAlone(st, lane.ID, []issueHandedBack{{issue: lead, hb: hb}, {issue: m1, hb: hb}, {issue: m2, hb: hb}}, time.Now())
		handBackLane(st, &lane, hb, "", time.Now())
		st.Lanes[st.current()] = lane
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	res := mustDrain(t, repo, Options{}, DrainOptions{})
	if got := laneRoutes(res.Routed); !slices.Equal(got, []string{lead, m1, m2}) {
		t.Fatalf("each issue its receipt handed back is routed: %v", got)
	}
	for id, want := range map[string]bool{lead: true, m1: false, m2: false} {
		if r := routeOf(t, res.Routed, id); strings.Contains(r.Wrote, "its pull request #7 is left on the forge") != want {
			t.Errorf("the route of %s names the open pull request: want %v: %q", id, want, r.Wrote)
		}
	}
	if st := formedState(t, repo); st.Lanes[0].Split {
		t.Fatalf("a lane whose every issue was handed back is not split: %+v", st.Lanes[0])
	}
}

// TestADroppedBundleIsSplit: the drive's take-up of a bundle backs off on one
// member another person reserved; the drop is recorded on it alone, so the
// drain routes it alone, as a dropped lane of one issue, and takes the lead
// and the other member up again on their own.
func TestADroppedBundleIsSplit(t *testing.T) {
	repo, bare := bundleDrainRepo(t)
	lead, m1, _, runID := openedBundleLane(t, repo)
	judged := len(formedState(t, repo).Judgements)
	c := &clock{t: time.Now().UTC().Truncate(time.Second)}
	tm := newTerminal(repo.Root(), TerminalOptions{Options: Options{Now: c.now}})
	run, r := backedOffOn(t, repo, bare, runID, m1, footprintOf(t, bare, m1), c, tm)
	tm.dropLane(run, r)

	res := mustDrain(t, repo, Options{}, DrainOptions{})
	wantSplit(t, repo, res, judged, m1)
	if rs := routedFor(res.Routed, m1); len(rs) != 1 || rs[0].Kind != HandBackStuck {
		t.Fatalf("the member the drop names is routed alone as a dropped lane is: %+v", rs)
	}
	wantAlone(t, res, lead)
	if st := formedState(t, repo); !st.taken(m1, &originBlobs{}) {
		t.Fatal("the member the drop names is a person's, not taken up again")
	}
}

// TestAnIssueAPeerTookAfterTheSplitsReleaseIsPassedOver: between the step's
// plain release and the drain's take-up another person reserves the lead; the
// split passes it over as held and routes nothing for it, and takes the next
// issue up alone.
func TestAnIssueAPeerTookAfterTheSplitsReleaseIsPassedOver(t *testing.T) {
	repo, bare := bundleDrainRepo(t)
	lead, m1, _, runID := openedBundleLane(t, repo)
	judged := len(formedState(t, repo).Judgements)
	fp := footprintOf(t, bare, lead)
	handBackWhole(t, repo, runID, unachievable(), time.Now().UTC())
	q := otherCopy(t, bare, quinnEmail)
	now := time.Now().UTC()
	if _, err := claim.Reserve(q, claim.Request{Record: lead, Footprint: fp}, as(t, q, clockAt(now))); err != nil {
		t.Fatalf("Q reserves the lead: %v", err)
	}
	res := mustDrain(t, repo, Options{}, DrainOptions{})
	wantSplit(t, repo, res, judged)
	if p := passedFor(t, res, lead); p.Check != CheckReservation {
		t.Fatalf("the lead another holds is passed over as held: %+v", p)
	}
	if rs := routedFor(res.Routed, lead); len(rs) != 0 {
		t.Fatalf("nothing is routed for the lead another holds: %+v", rs)
	}
	wantAlone(t, res, m1)
}

// TestABuildAfterTheSplitNeverResumesTheBundle: after a split, a build of the
// lead resumes the lead's own lane, a build of a member no run carries opens
// that member's own run, and neither resumes the bundle's run, which
// superseded reports once a newer run carries any issue of it.
func TestABuildAfterTheSplitNeverResumesTheBundle(t *testing.T) {
	repo, _ := bundleDrainRepo(t)
	lead, _, m2, runID := openedBundleLane(t, repo)
	handBackWhole(t, repo, runID, unachievable(), time.Now().UTC())
	single := wantAlone(t, mustDrain(t, repo, Options{}, DrainOptions{}), lead)

	again, err := Start(repo.Root(), lead, Options{})
	if err != nil || again.RunID != single.RunID {
		t.Fatalf("a build of the lead resumes its own lane's run %s: %+v, %v", single.RunID, again, err)
	}
	own, err := Start(repo.Root(), m2, Options{})
	if err != nil || own.RunID == runID || own.Resumed {
		t.Fatalf("a build of a member opens its own run, never the bundle's: %+v, %v", own, err)
	}
	runs, err := Runs(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(runs, func(r State) bool { return r.RunID == runID })
	if i < 0 || !superseded(runs, i) {
		t.Fatalf("the split bundle's run is superseded by the runs that carry its issues: %d", i)
	}
}

// TestRunsMintedInOneSecondListInStartOrderWhateverTheirDigits: the split of
// TestABuildAfterTheSplitNeverResumesTheBundle with every run minted in one
// second and each later id's random digits smaller than the one before, so
// the ids sort newest first. Runs lists the runs in the order they were
// started, and the bundle's run is superseded by the runs that carry its
// issues; ordered by id, it would be listed last and taken as live.
func TestRunsMintedInOneSecondListInStartOrderWhateverTheirDigits(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	clock := func() time.Time { return at }
	o := Options{Now: clock, Minter: recordid.Minter{Now: clock, Entropy: &fallingDigits{next: 9999}}}
	repo, _ := bundleDrainRepo(t)
	lead, _, m2, runID := openedBundleLaneWith(t, repo, o)
	handBackWhole(t, repo, runID, unachievable(), at)
	single := wantAlone(t, mustDrain(t, repo, o, DrainOptions{}), lead)
	own, err := Start(repo.Root(), m2, o)
	if err != nil || own.RunID == runID || own.Resumed {
		t.Fatalf("a build of a member opens its own run, never the bundle's: %+v, %v", own, err)
	}
	if !(own.RunID < single.RunID && single.RunID < runID) {
		t.Fatalf("each later run's id sorts before the one before it: %s, %s, %s", runID, single.RunID, own.RunID)
	}
	runs, err := Runs(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range runs {
		got = append(got, r.RunID)
	}
	if want := []string{runID, single.RunID, own.RunID}; !slices.Equal(got, want) {
		t.Fatalf("Runs lists %v, want the runs in the order they started: %v", got, want)
	}
	if !superseded(runs, 0) {
		t.Fatal("the split bundle's run is superseded by the runs that carry its issues")
	}
	again, err := Start(repo.Root(), lead, o)
	if err != nil || again.RunID != single.RunID {
		t.Fatalf("a build of the lead resumes its own lane's run %s: %+v, %v", single.RunID, again, err)
	}
}

// fallingDigits is a mint's entropy whose every draw is one smaller than the
// last, so each run id minted in one second sorts before the one before it.
type fallingDigits struct {
	mu   sync.Mutex
	next uint16
}

func (f *fallingDigits) Read(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := 0; i+1 < len(p); i += 2 {
		binary.BigEndian.PutUint16(p[i:], f.next)
		f.next--
	}
	return len(p) &^ 1, nil
}

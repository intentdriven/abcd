package loop

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
)

// A drain waits at the cap and when only held work is left
// (spc-2610161044461448 step 6; iss-2610161015371794, iss-2610161015422836;
// dcn-2610161040364312): at the holder's cap of live reservations, counted in
// the move's view before any reservation or judgement, or when every eligible
// issue left is held by another, the move asks nothing, writes waiting_until
// fifteen minutes on, apart from the pace window, names what it waits on and
// keeps its judgements; it stops as empty only when nothing eligible is left,
// held or not.

// TestADrainAtTheCapWaitsAndNamesThePullRequests: Pat holds ten live
// reservations, one of them a lane whose pull request waits to merge; the
// drain's next move asks no judgement, does not refuse, writes waiting_until
// fifteen minutes on without touching the pace window, names the pull
// request and advises waiting for a merge rather than releasing one.
func TestADrainAtTheCapWaitsAndNamesThePullRequests(t *testing.T) {
	f := drainLandFixture(t)
	first := f.firstMove(t)
	if first.Start == nil || first.Lane.Issue != secondIssue {
		t.Fatalf("the drain opens the documentation issue's lane: %+v", first)
	}
	f.runID, f.issue = first.Start.RunID, secondIssue
	f.parkIssueLaneOnce(t)
	for i := 1; i <= claim.MaxLive-1; i++ {
		id := fmt.Sprintf("iss-26093000000002%02d", i)
		if _, err := claim.Reserve(f.repo.Root(), claim.Request{Record: id, Footprint: []string{fmt.Sprintf("other/f%d.go", i)}}, claim.Options{}); err != nil {
			t.Fatalf("Pat's reservation %d: %v", i, err)
		}
	}
	before, _, err := readDrain(f.repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	from := time.Now().UTC().Truncate(time.Second)
	res, err := Drain(f.repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatalf("a drain at the cap does not refuse: %v", err)
	}
	to := time.Now().UTC()
	if res.Judging != nil || res.Start != nil || res.Complete || res.Stopped != "" {
		t.Fatalf("at the cap the move asks no judgement, opens nothing and does not end: %+v", res)
	}
	if res.WaitingUntil == nil || res.WaitingUntil.Before(from.Add(15*time.Minute)) || res.WaitingUntil.After(to.Add(15*time.Minute)) {
		t.Fatalf("the move writes waiting_until fifteen minutes on: %v", res.WaitingUntil)
	}
	st, _, err := readDrain(f.repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if st.WaitingUntil == nil || !st.WaitingUntil.Equal(*res.WaitingUntil) || st.Waiting != DrainWaitCap {
		t.Fatalf("the drain's state keeps the wait: %v %q", st.WaitingUntil, st.Waiting)
	}
	if st.NextEligibleAt != nil || !st.WindowStartedAt.Equal(*before.WindowStartedAt) {
		t.Fatalf("the wait leaves the pace window as it was: %v %v", st.NextEligibleAt, st.WindowStartedAt)
	}
	for _, want := range []string{"10 live reservations", "#7", secondIssue, "wait for one of their pull requests to merge",
		"0 of 1 lane in work; you hold 10 of the 10 reservations abcd's default allows"} {
		if !strings.Contains(res.Next, want) {
			t.Fatalf("next names %q: %s", want, res.Next)
		}
	}
	if len(st.Judgements) != len(before.Judgements) || len(st.Judgements) == 0 {
		t.Fatalf("the drain keeps its judgements: %d, before %d", len(st.Judgements), len(before.Judgements))
	}
}

// TestADrainWaitsAtTheRepositorysCeiling (itd-2611251809580662): with the
// repository's file on origin's default branch setting reservation.max_live
// 4, a drain whose person holds four, its parked lane among them, waits at
// the cap of four, while the working tree's own file saying 50 changes
// nothing.
func TestADrainWaitsAtTheRepositorysCeiling(t *testing.T) {
	f := drainLandFixture(t)
	first := f.firstMove(t)
	if first.Start == nil || first.Lane.Issue != secondIssue {
		t.Fatalf("the drain opens the documentation issue's lane: %+v", first)
	}
	f.runID, f.issue = first.Start.RunID, secondIssue
	f.parkIssueLaneOnce(t)
	for i := 1; i <= 3; i++ {
		id := fmt.Sprintf("iss-26093000000002%02d", i)
		if _, err := claim.Reserve(f.repo.Root(), claim.Request{Record: id, Footprint: []string{fmt.Sprintf("other/f%d.go", i)}}, claim.Options{}); err != nil {
			t.Fatalf("Pat's reservation %d: %v", i, err)
		}
	}
	ceilingOnOrigin(t, f.repo, `{"reservation": {"max_live": 4}}`)
	f.repo.Write(".abcd/config.json", `{"reservation": {"max_live": 50}}`)
	res, err := Drain(f.repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatalf("a drain at the repository's cap does not refuse: %v", err)
	}
	st, _, err := readDrain(f.repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if res.Start != nil || res.WaitingUntil == nil || st.Waiting != DrainWaitCap || !strings.Contains(res.Next, "4 live reservations") {
		t.Fatalf("holding four under the repository's 4, the drain waits at the cap: %q, next %s", st.Waiting, res.Next)
	}
	if !strings.Contains(res.Next, "you hold 4 of the 4 reservations the repository allows") {
		t.Fatalf("the wait names the person's holds against the repository's ceiling: %s", res.Next)
	}
}

// TestADrainWithOnlyHeldWorkLeftWaitsAndKeepsItsJudgements: once Pat's lane
// is handed back and the one eligible issue left is Quinn's, Pat's drain does
// not stop: it waits, says when it looks again and keeps every judgement;
// once Quinn releases the issue, the next move asks the judgement over it,
// and once that issue is handed back too, nothing eligible is left and the
// drain stops as empty.
func TestADrainWithOnlyHeldWorkLeftWaitsAndKeepsItsJudgements(t *testing.T) {
	c := &clock{t: time.Date(2026, 10, 17, 9, 0, 0, 0, time.UTC)}
	o := Options{Now: c.now}
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	first := drainToLane(t, repo, o, DrainOptions{})
	if first.Start == nil || first.Lane.Issue != secondIssue {
		t.Fatalf("the drain opens the documentation issue's lane: %+v", first)
	}
	q := otherCopy(t, bare, quinnEmail)
	quinn := claim.Options{Now: c.now}
	if _, err := claim.Reserve(q, claim.Request{Record: eligibleIssue, Footprint: []string{"AGENTS.md"}}, as(t, q, quinn)); err != nil {
		t.Fatalf("Quinn reserves the bug: %v", err)
	}
	handBackLaneOf(t, repo, first.Start.RunID, o, LaneHandBack{Kind: HandBackDesignFinding, Reason: "the page needs a decision", Home: "the brief"})
	res, err := Drain(repo.Root(), o, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Complete || res.Stopped != "" || res.Judging != nil {
		t.Fatalf("with only held work left the drain neither ends nor asks: %+v", res)
	}
	if res.WaitingUntil == nil || !res.WaitingUntil.Equal(c.t.Add(15*time.Minute)) {
		t.Fatalf("the drain says when it looks again: %v", res.WaitingUntil)
	}
	if !strings.Contains(res.Next, eligibleIssue) || !strings.Contains(res.Next, "reserved by "+heldBy(t, quinnEmail)) {
		t.Fatalf("next names the hold it waits on: %s", res.Next)
	}
	if len(res.Judgements) != 1 {
		t.Fatalf("the drain keeps its judgements: %+v", res.Judgements)
	}
	// Still held at a later move before the wait ends: the wait stands as written.
	c.t = c.t.Add(5 * time.Minute)
	again, err := Drain(repo.Root(), o, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if again.Complete || again.WaitingUntil == nil || !again.WaitingUntil.Equal(*res.WaitingUntil) {
		t.Fatalf("a move before the wait ends keeps it: %+v", again.WaitingUntil)
	}

	if _, err := claim.Reserve(q, claim.Request{Record: eligibleIssue, Release: true}, as(t, q, quinn)); err != nil {
		t.Fatalf("Quinn releases the bug: %v", err)
	}
	c.t = c.t.Add(15 * time.Minute)
	asked, err := Drain(repo.Root(), o, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if asked.Judging == nil || asked.Judging.Issue != eligibleIssue || asked.WaitingUntil != nil {
		t.Fatalf("once the hold is gone the drain asks the judgement over the issue and waits no more: %+v", asked)
	}
	done := judge(t, repo, o, asked, JudgementYes, HandBackTrustRule, "the fix turns on a trust rule")
	if !done.Complete || done.Stopped != DrainStoppedEmpty {
		t.Fatalf("with nothing eligible left, held or not, the drain stops as empty: %+v", done)
	}
}

// TestBothWaitSentencesNameBothCounts (itd-2611251809580662 step 2): the
// sentence that names the lanes to drive and the wait at the cap each name
// the lanes in work against the drain's limit and the person's holds against
// the ceiling with the layer that set it, and name no ceiling where the
// holder cannot be told.
func TestBothWaitSentencesNameBothCounts(t *testing.T) {
	h := &HeldCount{Live: 7, Limit: 10, Layer: claim.LimitRepository}
	working := []inWorkLane{{lane: DrainLane{Issue: secondIssue, RunID: "run-1"}}}
	drive := inHandNext(working, 1, h, stuckBounds{})
	if !strings.Contains(drive, "1 of 1 lane in work; you hold 7 of the 10 reservations the repository allows") || !strings.Contains(drive, "--run run-1") {
		t.Errorf("the drive-this-lane sentence names both counts: %s", drive)
	}
	capped := capWaitText([]string{eligibleIssue}, nil, countsPhrase(0, 2, &HeldCount{Live: 10, Limit: 10, Layer: claim.LimitMachine}))
	if !strings.Contains(capped, "0 of 2 lanes in work; you hold 10 of the 10 reservations this machine allows") {
		t.Errorf("the wait at the cap names both counts: %s", capped)
	}
	for _, s := range []string{inHandNext(working, 1, nil, stuckBounds{}), capWaitText([]string{eligibleIssue}, nil, countsPhrase(0, 1, nil))} {
		if !strings.Contains(s, "lane in work") || strings.Contains(s, "you hold") {
			t.Errorf("with no holder told, a sentence names the lanes in work and no ceiling: %s", s)
		}
	}
}

// TestALaneInWorksNextStandsAloneOnTheWait (reverses dcn-2612050649549997):
// the drain's Next for its lanes in work, one or more, and for a lane in
// progress only for the withdrawal its hand-back owes, names a host session's
// step for the session that reads it, and a drive's wait leaves that step
// out: each clause the wait keeps stands alone, so no line says to drive a
// lane with its command left out, and the lane, its run, both counts, a
// refusing lane's word and the act of running the drain again are all said.
func TestALaneInWorksNextStandsAloneOnTheWait(t *testing.T) {
	b := stuckBounds{refusals: PaceValue{Value: BundledStuckRefusals}, minutes: PaceValue{Value: BundledStuckMinutes}}
	h := &HeldCount{Live: 7, Limit: 10, Layer: claim.LimitRepository}
	const run2 = "run-2612010000000002"
	refusing := State{RunID: run2, Lanes: []Lane{{ID: "lane-1", Stage: StageImplement,
		Refused: &LaneRefused{Stage: string(StageImplement), Reason: "a peer holds the path", Count: 2, Since: driveT0, Last: driveT0}}}}
	one := []inWorkLane{{lane: DrainLane{Issue: evIssue, RunID: evRun}}}
	two := []inWorkLane{one[0], {lane: DrainLane{Issue: secondIssue, RunID: run2}, run: refusing}}
	owedRun := State{RunID: evRun, Lanes: []Lane{{ID: "lane-1", Stage: StageImplement, PR: 41}}}
	note := refusingNote(refusing, b)
	if note == "" {
		t.Fatal("premise: the refusing lane has a word")
	}
	cases := []struct {
		name, next string
		lanes      map[string]string // issue: run, each said as a lane in work
		want       []string
	}{
		{"one lane in work", inHandNext(one, 1, h, b), map[string]string{evIssue: evRun},
			[]string{evIssue + "'s lane, run " + evRun + ", is in work", "1 of 1 lane in work", "you hold 7 of the 10 reservations the repository allows",
				"run `abcd drain` again once it is handed back or its pull request is open"}},
		{"two lanes in work", inHandNext(two, 2, h, b), map[string]string{evIssue: evRun, secondIssue: run2},
			[]string{evIssue + "'s lane, run " + evRun + ", is in work", secondIssue + "'s lane, run " + run2 + ", is in work", "2 of 2 lanes in work",
				"you hold 7 of the 10 reservations", note, "run `abcd drain` again once one is handed back or its pull request is open"}},
		{"a withdrawal owed", owedNext(DrainLane{Issue: evIssue, RunID: evRun}, owedRun, b, driveT0), map[string]string{evIssue: evRun},
			[]string{evIssue + "'s lane, run " + evRun + ", is handed back with pull request #41 still armed", "tries the withdrawal again",
				"the drain renews its reservation", "run `abcd drain` again routes the hand-back once the forge reports no arming"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, run := range c.lanes {
				if !strings.Contains(c.next, "`abcd implement step --run "+run+"`") {
					t.Fatalf("the Next no longer names the host session's step for %s: %s", run, c.next)
				}
			}
			d := newEventDrive(t, stateRoot(t, 60, 3), true)
			d.tm.sleep(t.Context(), time.Minute, d.tm.drainNext(DrainResult{Next: c.next}, "the drain waits on its lanes in work"))
			e := d.one(t, EventWait)
			if !e.Host || hostCommand(e.Sentence) || !strings.Contains(e.Full, c.next) || !strings.Contains(e.Detail, "abcd implement step --run") {
				t.Fatalf("the wait does not keep the host step out of its sentence and in its detail: %+v", e)
			}
			for issue := range c.lanes {
				if strings.Contains(e.Sentence, "drive "+issue+"'s lane") {
					t.Errorf("the wait says to drive %s's lane with its command left out: %s", issue, e.Sentence)
				}
			}
			if strings.Contains(e.Sentence, "drive each lane in work") {
				t.Errorf("the wait says to drive each lane with their commands left out: %s", e.Sentence)
			}
			for _, w := range c.want {
				if !strings.Contains(e.Sentence, w) {
					t.Errorf("the wait leaves out %q: %s", w, e.Sentence)
				}
			}
		})
	}
}

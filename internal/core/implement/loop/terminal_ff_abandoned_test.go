package loop

// terminal_ff_abandoned_test.go holds which runs with a lane in progress hold
// a drive's start back from fast-forwarding its checkout
// (iss-2612022203551074): a run no live driver holds that has not moved
// within the longest lease a run can take is let go for the fast-forward,
// said on one line naming it and why, and the checkout is brought up to
// origin's tip; a run a live driver holds still holds it back, and the start's
// refusal names, for that run, the act that frees it. Watched failing: before
// the change, the month-old run held the fast-forward back like any other,
// and the refusal said only to settle it.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"

	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/gittest"
)

// staleLane writes an issue's run into repo with its lane at the implement
// stage and its state last written days ago, as a drive killed weeks back
// leaves it; driver, when not nil, is the driver its control record names,
// which claimed the run as long ago. It returns the run's id.
func staleLane(t *testing.T, repo *gittest.Repo, driver *LiveDriver) string {
	t.Helper()
	start, err := Start(repo.Root(), "itd-10", Options{noReserve: true})
	if err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(repo.Root(), start.RunID)
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	days := time.Now().UTC().Add(-72 * time.Hour)
	st.Key = "iss-2612020000000001"
	st.Lanes = []Lane{{ID: "lane-1", Stage: StageImplement}}
	st.Pending = nil
	st.UpdatedAt = days
	if err := writeState(root, st); err != nil {
		t.Fatal(err)
	}
	c, err := readControl(root, start.RunID)
	if err != nil {
		t.Fatal(err)
	}
	c.Driver = driver
	if driver != nil {
		c.Driver.At = days
	}
	if err := writeControl(root, start.RunID, c); err != nil {
		t.Fatal(err)
	}
	return start.RunID
}

// procsAre has every read of the process table answer tab.
func procsAre(t *testing.T, tab sessionname.Table) {
	t.Helper()
	was := readProcs
	readProcs = func() (sessionname.Table, error) { return tab, nil }
	t.Cleanup(func() { readProcs = was })
}

// TestAStartLetsGoARunNoDriverHasMovedForDays: a run whose recorded driver is
// gone and whose state has not moved for days does not hold the start's
// fast-forward back: the start says on one line that it lets the run go and
// why, and brings the checkout up to origin's tip, leaving the run's lane as
// it stands for the sweep.
func TestAStartLetsGoARunNoDriverHasMovedForDays(t *testing.T) {
	repo, merged := behindCheckout(t)
	tab := terminalProcs(time.Now())
	procsAre(t, tab)
	runID := staleLane(t, repo, &LiveDriver{PID: 4242, StartUnix: time.Now().Add(-100 * time.Hour).Unix()})
	tm, err, said := startSaying(t, repo)
	if err != nil || tm.o.Options.remote == nil {
		t.Fatalf("the drive lets the dead run go and starts: %v\n%s", err, strings.Join(*said, "\n"))
	}
	headIs(t, repo, merged, "the checkout is fast-forwarded to origin's tip")
	var gone []string
	for _, l := range *said {
		if strings.Contains(l, "run "+runID) && strings.Contains(l, "lets it go") {
			gone = append(gone, l)
		}
	}
	if len(gone) != 1 || !strings.Contains(gone[0], "no live driver") || !strings.Contains(gone[0], "has not moved since") {
		t.Fatalf("one line names the run let go and why: %q", *said)
	}
	st, err := ReadState(repo.Root(), runID)
	if err != nil || len(st.Lanes) != 1 || st.Lanes[0].Stage != StageImplement {
		t.Fatalf("the run's lane is left as it stands: %+v %v", st.Lanes, err)
	}
}

// TestAStartIsHeldByARunALiveDriverHolds: the same run, with its driver alive,
// still holds the fast-forward back, however long ago it last moved, and the
// refusal names the run, its driver and the act that frees it, never a bare
// "settle that".
func TestAStartIsHeldByARunALiveDriverHolds(t *testing.T) {
	repo, _ := behindCheckout(t)
	first := repo.Git("rev-parse", "HEAD")
	tab := terminalProcs(time.Now())
	procsAre(t, tab)
	h, ok := procOf(tab, otherDrive)
	if !ok {
		t.Fatal("the other tab's drive is in the stand-in table")
	}
	runID := staleLane(t, repo, &LiveDriver{PID: h.PID, StartUnix: h.StartUnix, SlackMS: h.Slack.Milliseconds()})
	tm, err, said := startSaying(t, repo)
	r := startRefused(t, tm, err, "the checkout is behind origin's tip")
	headIs(t, repo, first, "no fast-forward is made under a run a live driver holds")
	if strings.Contains(r.Remedy, "settle that") {
		t.Fatalf("the remedy names the act that frees the run, not a bare settle: %+v", r)
	}
	free := "run " + runID + " is driven by process 5220"
	at, pull := strings.Index(r.Remedy, free), strings.Index(r.Remedy, "git pull --ff-only")
	if at < 0 || pull < 0 || at > pull || !strings.Contains(r.Remedy, "once that driver ends") {
		t.Fatalf("the remedy names the run, its driver and what frees it before `git pull --ff-only`: %+v", r)
	}
	if strings.Contains(strings.Join(*said, "\n"), "lets it go") {
		t.Fatalf("a run a live driver holds is not let go: %q", *said)
	}
}

// staleIssue is the issue staleLane's run is for.
const staleIssue = "iss-2612020000000001"

// reserveStale reserves staleIssue from repo's copy as at claimed, and marks
// runID's state as holding it from then.
func reserveStale(t *testing.T, repo *gittest.Repo, runID string, claimed time.Time) {
	t.Helper()
	asPat(t, repo)
	if _, err := claim.Reserve(repo.Root(), claim.Request{Record: staleIssue, Footprint: []string{".githooks"}},
		claim.Options{Now: func() time.Time { return claimed }}); err != nil {
		t.Fatal(err)
	}
	if _, err := claim.Fetch(repo.Root(), claim.Options{}); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	at := claimed.UTC()
	st.ReservedAt = &at
	if err := writeState(root, st); err != nil {
		t.Fatal(err)
	}
}

// reservationRefs is every reservation ref origin holds, with its commit.
func reservationRefs(t *testing.T, repo *gittest.Repo) string {
	t.Helper()
	return repo.Git("ls-remote", originOf(repo))
}

// stagesOf are the stages of runID's record.
func stagesOf(t *testing.T, repo *gittest.Repo, runID string) ([]string, State) {
	t.Helper()
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range st.Record {
		out = append(out, e.Stage)
	}
	return out, st
}

// TestAStartDeclinedForAnotherReasonLetsNothingGo: a stale run that would be
// let go is not, where something else in the checkout declines the
// fast-forward: nothing is said of it and nothing is written to its record.
func TestAStartDeclinedForAnotherReasonLetsNothingGo(t *testing.T) {
	repo, first, _ := behindWithNotes(t)
	runID := staleLane(t, repo, nil)
	repo.Write("notes/a.md", "mine\n")
	tm, err, said := startSaying(t, repo)
	startRefused(t, tm, err, "the checkout is behind origin's tip")
	headIs(t, repo, first, "nothing moved")
	if strings.Contains(strings.Join(*said, "\n"), "lets it go") {
		t.Fatalf("a start declined for a dirty path lets no run go: %q", *said)
	}
	if stages, _ := stagesOf(t, repo, runID); slices.Contains(stages, StageFFLetGo) {
		t.Fatalf("nothing is written to the run: %q", stages)
	}
}

// TestAnUnreadableControlRecordHoldsTheFastForward: a run whose control record
// cannot be read, its checkout not even opened, is held, never read as naming
// no driver, however long ago it moved.
func TestAnUnreadableControlRecordHoldsTheFastForward(t *testing.T) {
	run := State{RunID: "run-2612020000000001", Key: staleIssue, UpdatedAt: time.Now().Add(-72 * time.Hour),
		Lanes: []Lane{{ID: "lane-1", Stage: StageImplement}}}
	got := judgeFFRun(filepath.Join(t.TempDir(), "gone"), run, time.Now(), readProcs)
	if got.gone || !strings.Contains(got.why, "control record cannot be read") {
		t.Fatalf("an unreadable control record holds: %+v", got)
	}
}

// TestAProcessTableThatCannotBeReadHoldsTheFastForward: a run whose recorded
// driver cannot be judged, the process table unread, is held however long ago
// it moved, and what holds it says what the read failed with before the act
// that frees it; the start's refusal carries both to the person, the read's own
// words outside the remedy's steps, and lets no run go.
func TestAProcessTableThatCannotBeReadHoldsTheFastForward(t *testing.T) {
	repo, _ := behindCheckout(t)
	first := repo.Git("rev-parse", "HEAD")
	runID := staleLane(t, repo, &LiveDriver{PID: 4242, StartUnix: time.Now().Add(-100 * time.Hour).Unix()})
	readerProcs(t, sessionname.Table{}, fmt.Errorf("/proc/7/stat: %w", os.ErrPermission))
	run, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	held := judgeFFRuns(repo.Root(), []State{run}, time.Now())
	if len(held) != 1 || held[0].gone {
		t.Fatalf("a run whose driver cannot be judged is held: %+v", held)
	}
	why := "run " + runID + ": the process table cannot be read, so whether its driver or an agent of it lives cannot be told; " +
		"the read of the process table failed with: /proc/7/stat: permission denied; start the drive again once the table can be read"
	if held[0].why != why {
		t.Errorf("what holds the run is said as:\n%s\nwant:\n%s", held[0].why, why)
	}
	tm, err, said := startSaying(t, repo)
	r := startRefused(t, tm, err, "the checkout is behind origin's tip")
	headIs(t, repo, first, "no fast-forward is made under a run that cannot be judged")
	remedy := "the drive did not fast-forward the checkout, since a lane of run " + runID + " is in progress: " + why +
		"; once each is free, or instead, bring the checkout up to origin's tip (`git pull --ff-only`), then start the drive again; nothing was made"
	if r.Remedy != remedy {
		t.Errorf("the refusal's remedy is:\n%s\nwant:\n%s", r.Remedy, remedy)
	}
	if strings.Contains(strings.Join(*said, "\n"), "lets it go") {
		t.Fatalf("a run that cannot be judged is not let go: %q", *said)
	}
}

// TestAStartLetsGoAReservedStaleRunWithoutAPushAndOnce: a stale run whose
// hold had lapsed is let go with nothing pushed, the line saying so and
// naming the discard that ends it; the save keeps the run's date and writes no
// drive's mark, so no later start takes it up; and a later start behind
// origin again names it no more, counting it on one line.
func TestAStartLetsGoAReservedStaleRunWithoutAPushAndOnce(t *testing.T) {
	repo, merged := behindCheckout(t)
	bare := originOf(repo)
	runID := staleLane(t, repo, nil)
	reserveStale(t, repo, runID, time.Now().Add(-73*time.Hour))
	_, before := stagesOf(t, repo, runID)
	refs := reservationRefs(t, repo)
	tm, err, said := startSaying(t, repo)
	if err != nil || tm.o.Options.remote == nil {
		t.Fatalf("the drive lets the run go and starts: %v\n%s", err, strings.Join(*said, "\n"))
	}
	headIs(t, repo, merged, "the checkout is fast-forwarded")
	lines := strings.Join(*said, "\n")
	// The discard that ends the run for good is a host session's step: the
	// line leaves it to its Host detail (TestTheFastForwardsLetGoLineNamesNoHostVerb).
	if !strings.Contains(lines, staleIssue+": its hold had lapsed") || strings.Contains(lines, "implement step") {
		t.Fatalf("the line says the hold had lapsed and names no host session's step: %q", *said)
	}
	if got := reservationRefs(t, repo); got != refs {
		t.Fatalf("nothing is pushed for a lapsed hold:\n%s\nthen\n%s", refs, got)
	}
	stages, after := stagesOf(t, repo, runID)
	if !after.UpdatedAt.Equal(before.UpdatedAt) || slices.Contains(stages, StageDriveReleased) || !slices.Contains(stages, StageFFLetGo) {
		t.Fatalf("the save keeps the date, writes the let-go mark and no drive's mark: %v then %v, %q", before.UpdatedAt, after.UpdatedAt, stages)
	}
	peerPushes(t, repo, bare)
	tm, err, said = startSaying(t, repo)
	if err != nil || tm.o.Options.remote == nil {
		t.Fatalf("the second start starts: %v\n%s", err, strings.Join(*said, "\n"))
	}
	lines = strings.Join(*said, "\n")
	if strings.Contains(lines, "run "+runID) || !strings.Contains(lines, "1 run an earlier drive let go stays let go") {
		t.Fatalf("a later start names the run no more and counts it: %q", *said)
	}
}

// TestALetGoReleasesOnlyAHoldThatCanBeTheRuns: the let-go releases, fenced, a
// hold of this copy's still inside its lease and claimed before the run last
// moved, as a plain release with the run's date kept; it leaves standing a
// hold claimed after the run last moved, and pushes nothing for one that had
// lapsed.
func TestALetGoReleasesOnlyAHoldThatCanBeTheRuns(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name           string
		claimed, moved time.Time
		state, says    string
	}{
		{name: "live, claimed before the run moved", claimed: now.Add(-time.Minute), moved: now, state: claim.StateReleased, says: staleIssue + ": "},
		{name: "claimed after the run moved", claimed: now.Add(-time.Minute), moved: now.Add(-time.Hour), state: claim.StateLive, says: "after the run last moved"},
		{name: "lapsed", claimed: now.Add(-30 * time.Hour), moved: now.Add(-29 * time.Hour), state: claim.StateExpired, says: "its hold had lapsed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo, _, _ := hookedOrigin(t)
			runID := staleLane(t, repo, nil)
			reserveStale(t, repo, runID, tc.claimed)
			_, before := stagesOf(t, repo, runID)
			refs := reservationRefs(t, repo)
			var said []string
			tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Say: func(s string) { said = append(said, s) }})
			tm.letGoForFF(ffRun{run: before, gone: true, why: "let go", moved: tc.moved})
			if len(said) != 1 || !strings.Contains(said[0], tc.says) {
				t.Fatalf("one line says what became of the hold, %q: %q", tc.says, said)
			}
			if r := reservationOfRoot(t, repo.Root(), staleIssue, time.Now()); r.State != tc.state {
				t.Fatalf("the hold is %s, want %s", r.State, tc.state)
			}
			stages, after := stagesOf(t, repo, runID)
			released := slices.Contains(stages, StageReservationReleased)
			if released != (tc.state == claim.StateReleased) || slices.Contains(stages, StageDriveReleased) || !after.UpdatedAt.Equal(before.UpdatedAt) {
				t.Fatalf("a plain release line only for a release, no drive's mark, the date kept: %q, %v then %v", stages, before.UpdatedAt, after.UpdatedAt)
			}
			if tc.state != claim.StateReleased && reservationRefs(t, repo) != refs {
				t.Fatal("nothing is pushed for a hold left as it stands")
			}
		})
	}
}

// TestTheLetGoNamesADiscardOnlyForALaneIdItCanHoldTo: a lane id hand-edited
// into the state with shell words is never put in a command to paste; the
// line says plainly that the lane's id is not one the loop gives, and a valid
// lane beside it is still named with its discard.
func TestTheLetGoNamesADiscardOnlyForALaneIdItCanHoldTo(t *testing.T) {
	run := State{RunID: "run-2612020000000001", Lanes: []Lane{
		{ID: "lane-1; rm -rf ~", Stage: StageImplement},
		{ID: "lane-2", Stage: StageImplement},
	}}
	got := ffEndsFor(run)
	if strings.Contains(got, "rm -rf") || strings.Contains(got, "--discard lane-1") {
		t.Fatalf("no command carries the hand-edited lane id: %q", got)
	}
	if !strings.Contains(got, "`abcd implement step --run run-2612020000000001 --discard lane-2`") || !strings.Contains(got, "not one the loop gives") {
		t.Fatalf("the valid lane is named with its discard and the other said plainly: %q", got)
	}
}

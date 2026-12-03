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
	"os"
	"strings"
	"testing"
	"time"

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

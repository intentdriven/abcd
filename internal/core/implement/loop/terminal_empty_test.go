package loop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// A drive waits on an empty ledger (spc-2611251810508418 step 5; criterion 9):
// a drain that ends with nothing eligible no longer ends a bounded drive. The
// drive says so once per wait, looks again fifteen minutes on, and its next
// pass begins a drain, which reads origin afresh. The wait names its end, so
// the drive reads waiting however long the ledger stays empty.

// emptyLookLine is the start of the line the drive says once per wait on an
// empty ledger.
const emptyLookLine = "nothing is eligible; looking again at "

// emptyLooks are the lines of said that name an empty look, in order.
func emptyLooks(said []string) []string {
	var out []string
	for _, l := range said {
		if strings.Contains(l, "nothing is eligible;") {
			out = append(out, l)
		}
	}
	return out
}

// stopAtEmptyLook has the drive o stop, through stop, at its first wait on an
// empty ledger: a test that runs a bounded drive until nothing is eligible
// still reads the drain that ended there, rather than the next look's.
func stopAtEmptyLook(o *TerminalOptions, stop chan struct{}) {
	o.Stop = stop
	say := o.Say
	stopped := false
	o.Say = func(s string) {
		say(s)
		if !stopped && strings.Contains(s, emptyLookLine) {
			stopped = true
			close(stop)
		}
	}
}

// TestADriveOnAnEmptyLedgerWaitsAndLooksAgain: with every issue skipped, a
// drive bounded two hours and forty minutes on does not end at its first empty
// look. It says the look once per wait, naming the next look fifteen minutes
// on, waits fifteen minutes each time, and ends at its end time, the last wait
// cut there. Its state reads waiting on an empty queue, with its Until at the
// next look, and still reads waiting after two stuck bounds of nothing
// moving. The looks reserve and push nothing, add nothing under run/drains/,
// and never say they began a drain.
func TestADriveOnAnEmptyLedgerWaitsAndLooksAgain(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 2*time.Hour+40*time.Minute)
	o.MaxLanes = 0
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	var states []DriveState
	o.State = func(s DriveState) { states = append(states, s) }
	// No release is taken between two drains, so the boundary is never
	// offered while the drive waits on the empty ledger.
	boundaries := 0
	o.AtBoundary = func(context.Context) bool { boundaries++; return false }
	var at []time.Time
	refs := ""
	w.onSleep = func(time.Duration) {
		at = append(at, w.clock.now())
		if refs == "" {
			refs = w.repo.Git("ls-remote", "origin")
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalUntil {
		t.Fatalf("the drive ended %q, want its end time\n%s", res.Ended, w.said())
	}
	if boundaries != 0 {
		t.Fatalf("the boundary was offered %d time(s) between empty looks, want none", boundaries)
	}
	if st, _, err := readDrain(w.repo.Root()); err != nil || len(st.Skips) != 0 {
		t.Fatalf("the drive ended leaving skips %v in the drain's state (%v), want the list cleared with the drive", skipTargets(st), err)
	}
	if w.launches(t) != 0 {
		t.Fatalf("%d agent runs on an empty ledger", w.launches(t))
	}
	if len(w.sleeps) != 11 {
		t.Fatalf("the waits are %v, want eleven: ten of fifteen minutes and the last cut at the end\n%s", w.sleeps, w.said())
	}
	for i, d := range w.sleeps[:10] {
		if d != drainWaitMinutes*time.Minute {
			t.Fatalf("wait %d is %v, want %d minutes: %v", i+1, d, drainWaitMinutes, w.sleeps)
		}
	}
	if last := w.sleeps[10]; last != 10*time.Minute {
		t.Fatalf("the last wait is %v, want it cut at the end time ten minutes on", last)
	}
	looks := emptyLooks(w.lines)
	if len(looks) != len(w.sleeps) {
		t.Fatalf("%d lines name an empty look over %d waits, want one per wait:\n%s", len(looks), len(w.sleeps), w.said())
	}
	for i := range 10 {
		if want := emptyLookLine + stamp(at[i].Add(drainWaitMinutes*time.Minute)); !strings.Contains(looks[i], want) {
			t.Fatalf("look %d says %q, want %q", i+1, looks[i], want)
		}
	}
	if !strings.Contains(looks[10], "the drive ends at "+stamp(o.Until)) {
		t.Fatalf("the last look says %q, want it to name the drive's end, which comes first", looks[10])
	}
	if strings.Contains(w.said(), "began drain") {
		t.Fatalf("a drain that found nothing is said to have begun:\n%s", w.said())
	}
	if after := w.repo.Git("ls-remote", "origin"); after != refs {
		t.Fatalf("the empty looks pushed to origin:\nbefore %s\nafter %s", refs, after)
	}
	if copies := archived(t, w.repo.Root()); len(copies) != 0 {
		t.Fatalf("the empty looks left copies under run/drains: %v", copies)
	}

	var empty []DriveState
	for _, s := range states {
		if s.State == DriveStalled {
			t.Fatalf("the drive read stalled on an empty ledger: %+v", s)
		}
		if s.On == driveOnEmpty {
			empty = append(empty, s)
		}
	}
	if len(empty) == 0 {
		t.Fatalf("no state names the empty queue: %+v", states)
	}
	for _, s := range empty {
		if s.State != DriveWaiting || s.Until == nil || !s.Until.After(s.Written) || s.Until.Sub(s.Written) > drainWaitMinutes*time.Minute || s.Until.After(o.Until) {
			t.Fatalf("a wait on the empty queue reads %+v, want waiting until the next look, never past the end %s", s, o.Until)
		}
	}
	if u := empty[len(empty)-1].Until; u == nil || !u.Equal(o.Until) {
		t.Fatalf("the last wait names its end as %v, want the drive's end %s, which comes before the look", u, o.Until)
	}
	last := empty[len(empty)-1]
	minutes, _ := newTerminal(w.repo.Root(), o).stateBounds()
	if last.Written.Sub(last.Since) < 2*minutes {
		t.Fatalf("the last wait was written %v after anything moved, want at least two stuck bounds (%v)", last.Written.Sub(last.Since), 2*minutes)
	}
}

// TestSkipsLastAcrossEmptyLooks: a path skipped at the start, and a path
// skipped mid-drive from another terminal, are still skipped in the drain
// the drive begins after an empty look has ended the one before, and a path
// unskipped mid-drive stays unskipped: that drain opens its issue's lane and
// none other. The next drive's start holds no skip it was not given.
func TestSkipsLastAcrossEmptyLooks(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.Drain.Skip, o.Drain.SkipReason = []string{"AGENTS.md", "commands/other.md", secondIssue}, "not yet"
	seen := watchDrains(t, w.repo.Root(), &o)
	waits := 0
	w.onSleep = func(d time.Duration) {
		if d != drainWaitMinutes*time.Minute {
			return
		}
		waits++
		if waits > 2 {
			return
		}
		st, live, err := readDrain(w.repo.Root())
		if err != nil || live {
			t.Fatalf("the drain is live %v in an empty look's wait: %v", live, err)
		}
		switch waits {
		case 1:
			// From another terminal: the path of the second issue is skipped,
			// and its id unskipped, so only the path holds it back.
			st.Skips = slices.DeleteFunc(st.Skips, func(s DrainSkip) bool { return s.Target == secondIssue })
			st.Skips = append(st.Skips, DrainSkip{Target: "commands/drain.md", Reason: "from another terminal", At: w.clock.now()})
		case 2:
			if want := []string{"AGENTS.md", "commands/drain.md", "commands/other.md"}; !slices.Equal(skipTargets(st), want) {
				t.Fatalf("an empty look's drain ended with skips %v, want %v kept for the next", skipTargets(st), want)
			}
			st.Skips = slices.DeleteFunc(st.Skips, func(s DrainSkip) bool { return s.Target == "commands/other.md" })
		}
		if err := writeDrain(w.repo.Root(), st); err != nil {
			t.Fatal(err)
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalCap {
		t.Fatalf("the drive ended %q, want its cap of one lane\n%s", res.Ended, w.said())
	}
	if waits < 2 {
		t.Fatalf("the drive waited on the empty ledger %d time(s), want at least two\n%s", waits, w.said())
	}
	opened := seen.drain(len(seen.starts))
	if !slices.Equal(drainLaneIssues(opened), []string{thirdIssue}) {
		t.Fatalf("the drain after the looks opened %v, want the unskipped %s alone\n%s", drainLaneIssues(opened), thirdIssue, w.said())
	}
	if want := []string{"AGENTS.md", "commands/drain.md"}; !slices.Equal(skipTargets(seen.begun(len(seen.starts))), want) {
		t.Fatalf("the drain after the looks began with skips %v, want %v", skipTargets(seen.begun(len(seen.starts))), want)
	}

	next := w.bounded(t, 6*time.Hour)
	next.Stop = make(chan struct{})
	again := watchDrains(t, w.repo.Root(), &next)
	if _, err := RunTerminal(context.Background(), w.repo.Root(), next); err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if got := skipTargets(again.begun(1)); len(got) != 0 {
		t.Fatalf("the next drive's first drain began with skips %v it was not given", got)
	}
}

// TestAnIssueFiledOnOriginBetweenLooksIsTakenAtTheNext: with every issue
// skipped, an issue another copy files on origin during the first wait has its
// lane opened by the next look.
func TestAnIssueFiledOnOriginBetweenLooksIsTakenAtTheNext(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	filed := false
	w.onSleep = func(d time.Duration) {
		if filed || d != drainWaitMinutes*time.Minute {
			return
		}
		filed = true
		pushFromOtherCopy(t, w.bare, "file "+originIssue, func(dir string) { fileIssueAtRoot(t, dir, originIssue) })
	}
	seen := watchDrains(t, w.repo.Root(), &o)

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalCap {
		t.Fatalf("the drive ended %q, want its cap of one lane\n%s", res.Ended, w.said())
	}
	if !slices.Equal(drainLaneIssues(seen.drain(len(seen.starts))), []string{originIssue}) {
		t.Fatalf("the drain after the look opened %v, want %s\n%s", drainLaneIssues(seen.drain(len(seen.starts))), originIssue, w.said())
	}
	opened := slices.IndexFunc(w.lines, func(l string) bool { return strings.HasPrefix(l, "opened the lane of "+originIssue) })
	if opened < 0 || len(emptyLooks(w.lines[:opened])) != 1 {
		t.Fatalf("the lane did not open at the look after the one wait:\n%s", w.said())
	}
}

// TestADriveThatEndsMidDrainLeavesTheListToThatDrain: a drive carries its skip
// list from a drain that ended on an empty look into the next drain it begins,
// and, ending at its bound while that drain is still in progress, leaves the list
// on it, to clear as that drain ends (clearKeptSkips): the drive's end clears
// only an ended drain's list, as the pass-over's words say (skipListClears).
func TestADriveThatEndsMidDrainLeavesTheListToThatDrain(t *testing.T) {
	w := newTerminalWorld(t, append([]string{"shape"}, repeated("none", 60)...)...)
	o := w.bounded(t, 2*time.Hour)
	skipped := []string{eligibleIssue, secondIssue, thirdIssue}
	o.Drain.Skip, o.Drain.SkipReason = skipped, "not this drive"
	filed := false
	w.onSleep = func(d time.Duration) {
		if filed || d != drainWaitMinutes*time.Minute {
			return
		}
		filed = true
		pushFromOtherCopy(t, w.bare, "file "+originIssue, func(dir string) { fileIssueAtRoot(t, dir, originIssue) })
	}
	seen := watchDrains(t, w.repo.Root(), &o)

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalUntil || !filed || len(seen.starts) < 2 {
		t.Fatalf("the drive ended %q after an empty look %v and %d drain(s), want its end time after a look began a second drain\n%s",
			res.Ended, filed, len(seen.starts), w.said())
	}
	st, live, err := readDrain(w.repo.Root())
	if err != nil || !live || !st.StartedAt.Equal(seen.starts[len(seen.starts)-1]) || !slices.Equal(drainLaneIssues(st), []string{originIssue}) {
		t.Fatalf("the drain is live %v with lanes %v (%v), want the drain begun after the look still in progress over %s\n%s",
			live, drainLaneIssues(st), err, originIssue, w.said())
	}
	// skipTargets sorts what it reads, so it is held against the list in that order.
	if want := slices.Sorted(slices.Values(skipped)); !slices.Equal(skipTargets(st), want) {
		t.Fatalf("the drive ended leaving skips %v on the drain in progress, want the list it carried, %v, left to clear as that drain ends",
			skipTargets(st), want)
	}
}

// TestTheDrainAfterAQuietSpellSaysItBegan: a drain that opens a lane and then
// finds nothing is followed by empty looks that say no drain began; the drain
// that opens the next lane says, once, that it began drain 2, naming the
// last drain that worked.
func TestTheDrainAfterAQuietSpellSaysItBegan(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.MaxLanes = 2
	o.Drain.Skip, o.Drain.SkipReason = []string{secondIssue, thirdIssue}, "not yet"
	waits := 0
	w.onSleep = func(d time.Duration) {
		if d != drainWaitMinutes*time.Minute {
			return
		}
		if waits++; waits != 3 {
			return
		}
		st, _, err := readDrain(w.repo.Root())
		if err != nil {
			t.Fatal(err)
		}
		st.Skips = slices.DeleteFunc(st.Skips, func(s DrainSkip) bool { return s.Target == thirdIssue })
		if err := writeDrain(w.repo.Root(), st); err != nil {
			t.Fatal(err)
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalCap {
		t.Fatalf("the drive ended %q, want its cap of two lanes\n%s", res.Ended, w.said())
	}
	began := slices.IndexFunc(w.lines, func(l string) bool { return strings.HasPrefix(l, "began drain") })
	opened := slices.IndexFunc(w.lines, func(l string) bool { return strings.HasPrefix(l, "opened the lane of "+thirdIssue) })
	if began < 0 || opened < 0 || began > opened || len(emptyLooks(w.lines[:began])) != 3 {
		t.Fatalf("the drive does not say it began a drain as the lane after three empty looks opens:\n%s", w.said())
	}
	if want := "began drain 2 of this drive: the last opened 1 lane and ended with nothing eligible"; w.lines[began] != want {
		t.Fatalf("the line is %q, want %q", w.lines[began], want)
	}
	if n := strings.Count(w.said(), "began drain"); n != 1 {
		t.Fatalf("%d lines say a drain began, want one:\n%s", n, w.said())
	}
	// The drive's end counts the lane of the drain before the looks and the
	// lane of the drain after them.
	if c := res.Last.Counts; c.LanesOpened != 2 {
		t.Fatalf("the drive's end counts %d lane(s) opened, want both drains' two", c.LanesOpened)
	}
}

// TestAStopEndsTheWaitOnAnEmptyLedger: a stop that comes in an empty look's
// wait ends the drive there.
func TestAStopEndsTheWaitOnAnEmptyLedger(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	waits := 0
	w.onSleep = func(d time.Duration) {
		if d != drainWaitMinutes*time.Minute {
			return
		}
		if waits++; waits == 2 {
			close(w.stop)
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalStopped || waits != 2 {
		t.Fatalf("the drive ended %q after %d empty waits, want the stop in the second\n%s", res.Ended, waits, w.said())
	}
}

// TestADrainASessionStepsStillStopsAsEmpty: a drain a session steps, with no
// drive, stops as empty when nothing is eligible and clears its skip list, as
// before; and a drive with no end time still ends there.
func TestADrainASessionStepsStillStopsAsEmpty(t *testing.T) {
	w := newTerminalWorld(t)
	res, err := Drain(w.repo.Root(), Options{Now: w.clock.now}, DrainOptions{
		Skip: []string{eligibleIssue, secondIssue, thirdIssue}, SkipReason: "not this drain"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != DrainStoppedEmpty || len(res.Skips) != 0 {
		t.Fatalf("the session's drain stopped %q holding skips %v, want empty with none", res.Stopped, res.Skips)
	}

	o := w.options(t)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	w.guardSleeps(t, &o)
	ended, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if ended.Ended != DrainStoppedEmpty || len(emptyLooks(w.lines)) != 0 {
		t.Fatalf("a drive with no end time ended %q after %d empty looks, want empty at the first", ended.Ended, len(emptyLooks(w.lines)))
	}
}

// TestASkipFromAnotherTerminalDuringTheWaitIsKept: while the drive waits on an
// empty ledger, another terminal makes a bare move, then skips a path, then
// unskips an issue the start skipped. The bare move takes the drive's list and
// keeps it; the skip and the unskip change the drive's kept list and begin no
// drain. The drive's next look opens the unskipped issue's lane and no other.
func TestASkipFromAnotherTerminalDuringTheWaitIsKept(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	seen := watchDrains(t, w.repo.Root(), &o)
	session := func(d DrainOptions) DrainResult {
		t.Helper()
		res, err := Drain(w.repo.Root(), Options{Now: w.clock.now}, d)
		if err != nil {
			t.Fatalf("the other terminal's move: %v", err)
		}
		return res
	}
	waits := 0
	w.onSleep = func(d time.Duration) {
		if d != drainWaitMinutes*time.Minute {
			return
		}
		switch waits++; waits {
		case 1:
			before, _, _ := readDrain(w.repo.Root())
			bare := session(DrainOptions{})
			if bare.Stopped != DrainStoppedEmpty || bare.Start != nil || bare.Judging != nil {
				t.Fatalf("the bare move from another terminal stopped %q, opened %v, asked %v; want it to find nothing, holding the drive's list", bare.Stopped, bare.Start, bare.Judging)
			}
			skip := session(DrainOptions{Skip: []string{"commands/never.md"}, SkipReason: "from another terminal"})
			st, live, err := readDrain(w.repo.Root())
			if err != nil || live || skip.Started {
				t.Fatalf("the skip from another terminal began a drain: live %v, started %v, %v", live, skip.Started, err)
			}
			if want := []string{"commands/never.md", thirdIssue, eligibleIssue, secondIssue}; !slices.Equal(skipTargets(st), want) {
				t.Fatalf("the drive's kept list is %v after the other terminal's moves, want %v (it was %v)", skipTargets(st), want, skipTargets(before))
			}
		case 2:
			if res := session(DrainOptions{Unskip: []string{thirdIssue}}); res.Started {
				t.Fatal("the unskip from another terminal began a drain")
			}
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalCap || waits < 2 {
		t.Fatalf("the drive ended %q after %d empty waits, want its cap of one lane after two\n%s", res.Ended, waits, w.said())
	}
	last := seen.drain(len(seen.starts))
	if !slices.Equal(drainLaneIssues(last), []string{thirdIssue}) {
		t.Fatalf("the drive's next drain opened %v, want the unskipped %s alone\n%s", drainLaneIssues(last), thirdIssue, w.said())
	}
	if want := []string{"commands/never.md", eligibleIssue, secondIssue}; !slices.Equal(skipTargets(seen.begun(len(seen.starts))), want) {
		t.Fatalf("the drive's next drain began with skips %v, want %v", skipTargets(seen.begun(len(seen.starts))), want)
	}
}

// TestADrivesCountsSpanItsDrains: a drive that lands a lane and then waits
// three empty looks ends reporting that lane, in its result and in its last
// waiting state, though its last drain found nothing.
func TestADrivesCountsSpanItsDrains(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.MaxLanes = 0
	o.Drain.Skip, o.Drain.SkipReason = []string{secondIssue, thirdIssue}, "not yet"
	// The lane's landing opens a pull request, as a forge's would.
	for i := range w.stages {
		if w.stages[i].Name == StageLand {
			land := w.stages[i].Run
			w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
				out, err := land(c, l)
				if err == nil {
					l.PR = 42
				}
				return out, err
			}
		}
	}
	o.Stages = w.stages
	var empty []DriveState
	o.State = func(s DriveState) {
		if s.State == DriveWaiting && s.On == driveOnEmpty {
			empty = append(empty, s)
		}
	}
	waits := 0
	w.onSleep = func(d time.Duration) {
		if d != drainWaitMinutes*time.Minute {
			return
		}
		if waits++; waits == 3 {
			close(w.stop)
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalStopped || waits != 3 {
		t.Fatalf("the drive ended %q after %d empty waits, want the stop in the third\n%s", res.Ended, waits, w.said())
	}
	if c := res.Last.Counts; c.LanesOpened != 1 || c.PullRequests != 1 {
		t.Fatalf("the drive's end counts %d lane(s) opened and %d pull request(s), want the one it landed", c.LanesOpened, c.PullRequests)
	}
	// Each wait counts the lane once: the first, straight after the drain
	// that landed it, as much as the last.
	if len(empty) != 3 {
		t.Fatalf("the drive wrote %d waits on the empty queue, want three", len(empty))
	}
	for i, s := range empty {
		if s.Lanes.Done != 1 {
			t.Fatalf("wait %d on the empty queue counts %+v, want the one lane landed", i+1, s.Lanes)
		}
	}
}

// TestASkipInTheWaitOfADriveThatHoldsNoListIsKept: a drive started with no
// skip works the ledger empty and waits, so the ended drain holds no list.
// From another terminal an issue is skipped while it lands on origin. The skip
// begins no drain and is kept, and the drive's next look opens no lane for it.
func TestASkipInTheWaitOfADriveThatHoldsNoListIsKept(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.MaxLanes = 0
	waits := 0
	w.onSleep = func(d time.Duration) {
		if d != drainWaitMinutes*time.Minute {
			return
		}
		switch waits++; waits {
		case 1:
			if st, live, err := readDrain(w.repo.Root()); err != nil || live || len(st.Skips) != 0 {
				t.Fatalf("the drive's first wait reads a drain live %v holding skips %v, want an ended one holding none: %v", live, skipTargets(st), err)
			}
			res, err := Drain(w.repo.Root(), Options{Now: w.clock.now}, DrainOptions{Skip: []string{originIssue}, SkipReason: "a peer has it"})
			if err != nil {
				t.Fatalf("the other terminal's skip: %v", err)
			}
			st, live, err := readDrain(w.repo.Root())
			if err != nil || live || res.Started {
				t.Fatalf("the skip from another terminal began a drain: live %v, started %v, %v", live, res.Started, err)
			}
			if !slices.Equal(skipTargets(st), []string{originIssue}) {
				t.Fatalf("the drive's kept list is %v after the other terminal's skip, want %s", skipTargets(st), originIssue)
			}
			pushFromOtherCopy(t, w.bare, "file "+originIssue, func(dir string) { fileIssueAtRoot(t, dir, originIssue) })
		case 2:
			close(w.stop)
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalStopped || waits != 2 {
		t.Fatalf("the drive ended %q after %d empty waits, want the stop in the second\n%s", res.Ended, waits, w.said())
	}
	if strings.Contains(w.said(), "opened the lane of "+originIssue) {
		t.Fatalf("the drive opened the lane of the issue skipped in its wait:\n%s", w.said())
	}
}

// TestAListADeadDriveLeftIsNotKept: a drive killed in its wait on an empty
// ledger leaves a skip list in the ended drain and its state reading waiting
// on an empty queue. With that drive gone, a skip from another terminal begins
// a drain, as over any ended drain: the drain holds the skips it was given
// alone, and clears them as it ends with nothing eligible.
func TestAListADeadDriveLeftIsNotKept(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	all := []string{eligibleIssue, secondIssue, thirdIssue}
	if _, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: all, SkipReason: "not this drain"}); err != nil {
		t.Fatal(err)
	}
	st, live, err := readDrain(root)
	if err != nil || live || st.Stopped != DrainStoppedEmpty {
		t.Fatalf("the session's drain is live %v, stopped %q: %v", live, st.Stopped, err)
	}
	st.Skips = []DrainSkip{{Target: "commands/never.md", Reason: "the dead drive's", At: w.clock.now()}}
	if err := writeDrain(root, st); err != nil {
		t.Fatal(err)
	}
	// The drive's move named the list as its own before it died.
	if err := writeDrainKept(root, st.StartedAt); err != nil {
		t.Fatal(err)
	}
	// The drive's process: this one's id, started at another time, so the
	// table reads it gone; and past the time it said it would write again.
	until := w.clock.now().Add(time.Hour)
	dead := DriveState{State: DriveWaiting, Since: w.clock.now(), Until: &until, On: driveOnEmpty, Process: DriveProcess{PID: os.Getpid(), StartUnix: 1}}
	if _, err := writeDriveState(root, dead, w.clock.now(), time.Minute); err != nil {
		t.Fatal(err)
	}
	w.clock.t = w.clock.t.Add(2 * time.Minute)

	res, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: all, SkipReason: "from another terminal"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Started || res.Stopped != DrainStoppedEmpty || strings.Contains(res.Next, "keeps its skip list") {
		t.Fatalf("the skip over a dead drive's list started %v, stopped %q, said %q; want a drain begun that ends empty", res.Started, res.Stopped, res.Next)
	}
	if st, _, err := readDrain(root); err != nil || len(st.Skips) != 0 {
		t.Fatalf("the ended drain holds skips %v, want none: %v", skipTargets(st), err)
	}
}

// TestADrivesCountsSpanADrainEndedAtItsCap: a drive whose first drain ends at
// its cap of two lanes, and whose next drain opens the third, counts all three
// at its end.
func TestADrivesCountsSpanADrainEndedAtItsCap(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 0
	w.guardSleeps(t, &o)
	liveDrainWithCap(t, w.repo.Root(), 2, w.clock.now())

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if c := res.Last.Counts; c.LanesOpened != 3 {
		t.Fatalf("the drive's end counts %d lane(s) opened, want the first drain's two and the next drain's one\n%s", c.LanesOpened, w.said())
	}
}

// TestAMoveThatEndsPastTheEndTimeWaitsForNothing: an empty look whose move
// ends past the drive's end time says no look and writes no wait on the empty
// queue: the drive ends at its end time.
func TestAMoveThatEndsPastTheEndTimeWaitsForNothing(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, time.Hour)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	until := o.Until
	o.Moved = func() {
		if w.clock.t.Before(until) {
			w.clock.t = until.Add(time.Minute)
		}
	}
	waited := 0
	o.State = func(s DriveState) {
		if s.State == DriveWaiting && s.On == driveOnEmpty {
			waited++
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalUntil || len(emptyLooks(w.lines)) != 0 || waited != 0 {
		t.Fatalf("the drive ended %q after %d empty look line(s) and %d wait(s) on the empty queue, want its end time and none\n%s", res.Ended, len(emptyLooks(w.lines)), waited, w.said())
	}
}

// TestADriveGoesOnFromTheCountsItCarries: a drive re-executed onto a release
// is handed the counts of the drains it went on past before. It adds the
// drains it works to them, hands the sum on as each drain ends, and counts it
// in its waits and at its end. A carried count below zero is refused before
// anything starts.
func TestADriveGoesOnFromTheCountsItCarries(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.MaxLanes = 0
	o.Drain.Skip, o.Drain.SkipReason = []string{secondIssue, thirdIssue}, "not yet"
	o.Carried = DrainCounts{LanesOpened: 2, PullRequests: 2, LanesHandedBack: 1, Judgements: 3, Spend: DrainSpend{AgentRuns: 5}}
	var folded []DrainCounts
	o.Folded = func(c DrainCounts) { folded = append(folded, c) }
	var empty []DriveState
	o.State = func(s DriveState) {
		if s.State == DriveWaiting && s.On == driveOnEmpty {
			empty = append(empty, s)
		}
	}
	waits := 0
	w.onSleep = func(d time.Duration) {
		if d != drainWaitMinutes*time.Minute {
			return
		}
		if waits++; waits == 2 {
			close(w.stop)
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalStopped || waits != 2 {
		t.Fatalf("the drive ended %q after %d empty waits, want the stop in the second\n%s", res.Ended, waits, w.said())
	}
	c := res.Last.Counts
	if c.LanesOpened != 3 || c.PullRequests != 2 || c.LanesHandedBack != 1 || c.Judgements != 4 || c.Spend.AgentRuns <= 5 {
		t.Fatalf("the drive's end counts %+v, want the carried counts and its own lane", c)
	}
	if len(folded) == 0 || folded[0].LanesOpened != 3 || folded[0].Spend.AgentRuns != c.Spend.AgentRuns {
		t.Fatalf("the drive handed on %+v as its drains ended, want the carried counts and its own lane's first", folded)
	}
	if len(empty) == 0 || empty[0].Lanes.Done != 2 || empty[0].Lanes.HandedBack != 1 {
		t.Fatalf("the waits on the empty queue count %+v, want the carried pull requests and hand-back", empty)
	}

	o = w.bounded(t, time.Hour)
	o.Carried = DrainCounts{PullRequests: -1}
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err == nil || !strings.Contains(err.Error(), "carried") {
		t.Fatalf("a carried count below zero was not refused: %v", err)
	}
}

// endedEmpty reports whether the drain's state under root is an ended drain
// that found nothing eligible.
func endedEmpty(t *testing.T, root string) bool {
	t.Helper()
	st, live, err := readDrain(root)
	return err == nil && !live && st.Stopped == DrainStoppedEmpty
}

// TestASkipInTheWaitAfterThreeStuckLanesIsKept: a drive hands back three lanes
// in a row as stuck at the same check and then finds nothing eligible, so its
// wait reads stalled on the streak. A skip from another terminal in that wait
// still begins no drain and is kept, and the drive's next look opens no lane
// for the skipped issue.
func TestASkipInTheWaitAfterThreeStuckLanesIsKept(t *testing.T) {
	w := newTerminalWorld(t)
	for i := range w.stages {
		if w.stages[i].Name == StageImplement {
			w.stages[i].Verify = refusedDifferently(nil)
		}
	}
	o := w.bounded(t, 72*time.Hour)
	o.MaxLanes = 0
	var last DriveState
	o.State = func(s DriveState) { last = s }
	waits := 0
	w.onSleep = func(d time.Duration) {
		if d != drainWaitMinutes*time.Minute || !endedEmpty(t, w.repo.Root()) {
			return
		}
		switch waits++; waits {
		case 1:
			if last.State != DriveStalled {
				t.Fatalf("the wait after three stuck lanes reads %q on %q, want stalled on the streak\n%s", last.State, last.On, w.said())
			}
			res, err := Drain(w.repo.Root(), Options{Now: w.clock.now}, DrainOptions{Skip: []string{originIssue}, SkipReason: "a peer has it"})
			if err != nil {
				t.Fatalf("the other terminal's skip: %v", err)
			}
			st, live, err := readDrain(w.repo.Root())
			if err != nil || live || res.Started || !slices.Equal(skipTargets(st), []string{originIssue}) {
				t.Fatalf("the skip from another terminal began a drain %v (live %v), leaving skips %v: %v", res.Started, live, skipTargets(st), err)
			}
			pushFromOtherCopy(t, w.bare, "file "+originIssue, func(dir string) { fileIssueAtRoot(t, dir, originIssue) })
		case 2:
			close(w.stop)
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalStopped || waits != 2 {
		t.Fatalf("the drive ended %q after %d empty waits, want the stop in the second\n%s", res.Ended, waits, w.said())
	}
	if strings.Contains(w.said(), "opened the lane of "+originIssue) {
		t.Fatalf("the drive opened the lane of the issue skipped in its wait:\n%s", w.said())
	}
}

// TestASkipAsTheDrivesDrainEndsIsKept: a skip from another terminal made the
// moment the drive's drain ends with nothing eligible, before the drive has
// written that it waits, begins no drain and is kept.
func TestASkipAsTheDrivesDrainEndsIsKept(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.bounded(t, 6*time.Hour)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	skipped := false
	o.Moved = func() {
		if skipped || !endedEmpty(t, w.repo.Root()) {
			return
		}
		skipped = true
		res, err := Drain(w.repo.Root(), Options{Now: w.clock.now}, DrainOptions{Skip: []string{"commands/never.md"}, SkipReason: "from another terminal"})
		if err != nil {
			t.Fatalf("the other terminal's skip: %v", err)
		}
		st, live, err := readDrain(w.repo.Root())
		if want := []string{"commands/never.md", thirdIssue, eligibleIssue, secondIssue}; err != nil || live || res.Started || !slices.Equal(skipTargets(st), want) {
			t.Fatalf("the skip as the drain ended began a drain %v (live %v), leaving skips %v, want %v: %v", res.Started, live, skipTargets(st), want, err)
		}
	}
	stopAtEmptyLook(&o, make(chan struct{}))

	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if !skipped {
		t.Fatalf("the drive's drain never ended empty\n%s", w.said())
	}
}

// TestADriveIsNotTakenForAliveOnItsWordAlone: an ended drain named as kept,
// and a drive's state reading waiting on an empty queue with its next write
// still ahead, while the machine's process table cannot be read: with no drive
// holding the checkout's drive lock, a skip from another terminal begins a
// drain as over any ended drain.
func TestADriveIsNotTakenForAliveOnItsWordAlone(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	all := []string{eligibleIssue, secondIssue, thirdIssue}
	if _, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: all, SkipReason: "not this drain"}); err != nil {
		t.Fatal(err)
	}
	st, _, err := readDrain(root)
	if err != nil {
		t.Fatal(err)
	}
	st.Skips = []DrainSkip{{Target: "commands/never.md", Reason: "the drive's", At: w.clock.now()}}
	if err := writeDrain(root, st); err != nil {
		t.Fatal(err)
	}
	if err := writeDrainKept(root, st.StartedAt); err != nil {
		t.Fatal(err)
	}
	until := w.clock.now().Add(time.Hour)
	if _, err := writeDriveState(root, DriveState{State: DriveWaiting, Since: w.clock.now(), Until: &until, On: driveOnEmpty,
		Process: DriveProcess{PID: os.Getpid(), StartUnix: 1}}, w.clock.now(), time.Hour); err != nil {
		t.Fatal(err)
	}
	old := readProcs
	readProcs = func() (sessionname.Table, error) { return sessionname.Table{}, errors.New("the table cannot be read") }
	t.Cleanup(func() { readProcs = old })

	res, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: all, SkipReason: "from another terminal"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Started || res.Stopped != DrainStoppedEmpty || strings.Contains(res.Next, "keeps its skip list") {
		t.Fatalf("the skip with no drive alive started %v, stopped %q, said %q; want a drain begun that ends empty", res.Started, res.Stopped, res.Next)
	}
}

// TestADrainASessionEndedIsNotKeptWhileADriveRuns: while a drive holds the
// checkout, an ended drain that no move kept for it, such as one a session
// stepped to its end, is no drive's: a skip over it begins a drain.
func TestADrainASessionEndedIsNotKeptWhileADriveRuns(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	all := []string{eligibleIssue, secondIssue, thirdIssue}
	if err := fsutil.EnsureRealDirAll(root, RunRelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	err := fsutil.WithFileLock(filepath.Join(root, filepath.FromSlash(driveAliveLockRel)), time.Second, func() error {
		if !driveAlive(root) {
			t.Fatal("a drive holding its lock does not read as alive")
		}
		for i := range 2 {
			res, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: all, SkipReason: "this session's"})
			if err != nil {
				return err
			}
			if !res.Started || res.Stopped != DrainStoppedEmpty || len(res.Skips) != 0 {
				t.Fatalf("session move %d started %v, stopped %q, kept %v; want a drain begun that ends empty and clears its list", i+1, res.Started, res.Stopped, res.Skips)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if driveAlive(root) {
		t.Fatal("the lock let go still reads as a drive alive")
	}
}

// TestASkipAtTheStartOfTheNextDriveIsNotKept: a drive stopped in its wait on
// an empty ledger leaves its ended drain named as kept. While the next drive
// starts, before its first move, a skip from another terminal is not answered
// as kept for a drain that drive does not carry: it begins a drain, the new
// drive works that drain with the skip held, and opens no lane for the issue.
func TestASkipAtTheStartOfTheNextDriveIsNotKept(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	all := []string{eligibleIssue, secondIssue, thirdIssue}
	o := w.bounded(t, 6*time.Hour)
	o.MaxLanes = 0
	o.Drain.Skip, o.Drain.SkipReason = all, "not this drive"
	stopAtEmptyLook(&o, make(chan struct{}))
	if _, err := RunTerminal(context.Background(), root, o); err != nil {
		t.Fatalf("the first drive: %v\n%s", err, w.said())
	}
	if st, live, err := readDrain(root); err != nil || live || !drainKeptFor(root, st.StartedAt) {
		t.Fatalf("the first drive left its drain live %v, not named as kept: %v", live, err)
	}
	from := len(w.lines)

	o = w.bounded(t, 6*time.Hour)
	o.MaxLanes = 0
	o.Drain.Skip, o.Drain.SkipReason = all, "not this drive"
	asked := false
	o.State = func(DriveState) {
		if asked {
			return
		}
		asked = true
		res, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: []string{originIssue}, SkipReason: "a peer has it"})
		if err != nil {
			t.Fatalf("the other terminal's skip: %v", err)
		}
		if !res.Started || strings.Contains(res.Next, "keeps its skip list") {
			t.Fatalf("the skip at the next drive's start began a drain %v and said %q; want a drain begun, not a list kept for a drive", res.Started, res.Next)
		}
		pushFromOtherCopy(t, w.bare, "file "+originIssue, func(dir string) { fileIssueAtRoot(t, dir, originIssue) })
	}
	stopAtEmptyLook(&o, make(chan struct{}))
	if _, err := RunTerminal(context.Background(), root, o); err != nil {
		t.Fatalf("the second drive: %v\n%s", err, w.said())
	}
	if !asked {
		t.Fatalf("the second drive wrote no state\n%s", w.said())
	}
	if said := strings.Join(w.lines[from:], "\n"); strings.Contains(said, "opened the lane of "+originIssue) {
		t.Fatalf("the second drive opened the lane of the issue skipped at its start:\n%s", said)
	}
}

// TestAMarkerNamingAnotherDrainIsNotKept: while a drive holds the checkout, an
// ended drain is not kept for it when the marker names a drain that started at
// another time: a skip over it begins a drain.
func TestAMarkerNamingAnotherDrainIsNotKept(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	all := []string{eligibleIssue, secondIssue, thirdIssue}
	if _, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: all, SkipReason: "not this drain"}); err != nil {
		t.Fatal(err)
	}
	st, live, err := readDrain(root)
	if err != nil || live || st.Stopped != DrainStoppedEmpty {
		t.Fatalf("the session's drain is live %v, stopped %q: %v", live, st.Stopped, err)
	}
	st.Skips = []DrainSkip{{Target: "commands/never.md", Reason: "an earlier drive's", At: w.clock.now()}}
	if err := writeDrain(root, st); err != nil {
		t.Fatal(err)
	}
	if err := writeDrainKept(root, st.StartedAt.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	err = fsutil.WithFileLock(filepath.Join(root, filepath.FromSlash(driveAliveLockRel)), time.Second, func() error {
		res, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: all, SkipReason: "from another terminal"})
		if err != nil {
			return err
		}
		if !res.Started || res.Stopped != DrainStoppedEmpty || strings.Contains(res.Next, "keeps its skip list") {
			t.Fatalf("the skip over a drain the marker does not name started %v, stopped %q, said %q; want a drain begun that ends empty", res.Started, res.Stopped, res.Next)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestASecondDriveIsRefusedWhileOneHoldsTheCheckout: with a drive holding the
// checkout's drive lock, a second drive is refused as contention naming the
// drive that holds it, and writes no drain.
func TestASecondDriveIsRefusedWhileOneHoldsTheCheckout(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	shortLockTimeout(t)
	if err := fsutil.EnsureRealDirAll(root, RunRelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	o := w.bounded(t, 6*time.Hour)
	var got error
	err := fsutil.WithFileLock(filepath.Join(root, filepath.FromSlash(driveAliveLockRel)), time.Second, func() error {
		_, got = RunTerminal(context.Background(), root, o)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	r, ok := AsRefusal(got)
	if !ok || !r.Contention || !strings.Contains(r.Reason, "another drive holds this checkout") {
		t.Fatalf("the second drive got %v, want contention over the drive holding the checkout", got)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(DrainStateRel))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the refused drive wrote a drain: %v", err)
	}
}

// TestASkipAsTheDrivesDrainEndsAtItsCapIsKept: a skip from another terminal
// made the moment the drive's drain ends at its own cap, which the drive goes
// on past, begins no drain and is kept for the drain the drive begins next.
func TestASkipAsTheDrivesDrainEndsAtItsCapIsKept(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	o := w.options(t)
	o.MaxLanes = 0
	w.guardSleeps(t, &o)
	liveDrainWithCap(t, root, 1, w.clock.now())
	skipped := false
	o.Moved = func() {
		st, live, err := readDrain(root)
		if skipped || err != nil || live || st.Stopped != DrainStoppedCap {
			return
		}
		skipped = true
		res, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: []string{"commands/never.md"}, SkipReason: "from another terminal"})
		if err != nil {
			t.Fatalf("the other terminal's skip: %v", err)
		}
		st, live, err = readDrain(root)
		if err != nil || live || res.Started || !slices.Contains(skipTargets(st), "commands/never.md") {
			t.Fatalf("the skip as the drain ended at its cap began a drain %v (live %v), leaving skips %v: %v", res.Started, live, skipTargets(st), err)
		}
	}

	if _, err := RunTerminal(context.Background(), root, o); err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if !skipped {
		t.Fatalf("the drive's drain never ended at its cap\n%s", w.said())
	}
}

// TestADriveStartsUnderAHeldDrainLock: a move from another terminal holds the
// drain's lock past the time a mutation waits for it as a drive starts. The
// drive says it waits, waits the move out, and starts; it is not refused.
func TestADriveStartsUnderAHeldDrainLock(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	shortLockTimeout(t)
	if err := fsutil.EnsureRealDirAll(root, RunRelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	o := w.bounded(t, 6*time.Hour)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	stopAtEmptyLook(&o, make(chan struct{}))
	held, done := make(chan struct{}), make(chan error, 1)
	go func() {
		done <- fsutil.WithFileLock(filepath.Join(root, filepath.FromSlash(drainLockRel)), time.Second, func() error {
			close(held)
			time.Sleep(10 * lockTimeout)
			return nil
		})
	}()
	<-held
	res, err := RunTerminal(context.Background(), root, o)
	if lerr := <-done; lerr != nil {
		t.Fatal(lerr)
	}
	if err != nil || res.Ended == TerminalRefused {
		t.Fatalf("the drive started under a held drain lock ended %q: %v\n%s", res.Ended, err, w.said())
	}
	if !strings.Contains(w.said(), startDrainLockWaitLine) {
		t.Fatalf("the drive did not say it waited on the drain's lock:\n%s", w.said())
	}
}

// TestAStartWhoseDriveIsAliveLeavesTheMarker: with a drive holding the
// checkout, a second start is refused and leaves the marker that names the
// alive drive's kept drain as it was.
func TestAStartWhoseDriveIsAliveLeavesTheMarker(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	shortLockTimeout(t)
	if _, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: []string{eligibleIssue, secondIssue, thirdIssue}, SkipReason: "not this drain"}); err != nil {
		t.Fatal(err)
	}
	st, live, err := readDrain(root)
	if err != nil || live {
		t.Fatalf("the drain is live %v: %v", live, err)
	}
	if err := writeDrainKept(root, st.StartedAt); err != nil {
		t.Fatal(err)
	}
	var got error
	err = fsutil.WithFileLock(filepath.Join(root, filepath.FromSlash(driveAliveLockRel)), time.Second, func() error {
		_, got = RunTerminal(context.Background(), root, w.bounded(t, 6*time.Hour))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if r, ok := AsRefusal(got); !ok || !r.Contention {
		t.Fatalf("the start beside an alive drive got %v, want contention", got)
	}
	if !drainKeptFor(root, st.StartedAt) {
		t.Fatal("a start beside an alive drive removed the marker naming that drive's kept drain")
	}
}

// TestAStartAsTheEarlierDriveEndsRetiresTheMarker: a first drive ends with its
// drain kept, and a second start begins while that drive still holds its lock,
// letting go inside the time the start waits for it. The second drive does not
// run under the first drive's marker: a skip at its first state begins a drain.
func TestAStartAsTheEarlierDriveEndsRetiresTheMarker(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	all := []string{eligibleIssue, secondIssue, thirdIssue}
	o := w.bounded(t, 6*time.Hour)
	o.MaxLanes = 0
	o.Drain.Skip, o.Drain.SkipReason = all, "not this drive"
	stopAtEmptyLook(&o, make(chan struct{}))
	if _, err := RunTerminal(context.Background(), root, o); err != nil {
		t.Fatalf("the first drive: %v\n%s", err, w.said())
	}
	st, live, err := readDrain(root)
	if err != nil || live || !drainKeptFor(root, st.StartedAt) {
		t.Fatalf("the first drive left its drain live %v, not named as kept: %v", live, err)
	}
	// The first drive, still ending, holds its lock for a third of the wait.
	held, done := make(chan struct{}), make(chan error, 1)
	go func() {
		done <- fsutil.WithFileLock(filepath.Join(root, filepath.FromSlash(driveAliveLockRel)), time.Second, func() error {
			close(held)
			time.Sleep(lockTimeout / 3)
			return nil
		})
	}()
	<-held
	o = w.bounded(t, 6*time.Hour)
	o.MaxLanes = 0
	o.Drain.Skip, o.Drain.SkipReason = all, "not this drive"
	asked := false
	o.State = func(DriveState) {
		if asked {
			return
		}
		asked = true
		res, err := Drain(root, Options{Now: w.clock.now}, DrainOptions{Skip: []string{originIssue}, SkipReason: "a peer has it"})
		if err != nil {
			t.Fatalf("the other terminal's skip: %v", err)
		}
		if !res.Started || strings.Contains(res.Next, "keeps its skip list") {
			t.Fatalf("the skip at the second drive's start began a drain %v and said %q; want a drain begun", res.Started, res.Next)
		}
	}
	stopAtEmptyLook(&o, make(chan struct{}))
	_, err = RunTerminal(context.Background(), root, o)
	if lerr := <-done; lerr != nil {
		t.Fatal(lerr)
	}
	if err != nil || !asked {
		t.Fatalf("the second drive ran %v: %v\n%s", asked, err, w.said())
	}
}

// TestAStartEndedInItsWaitEndsAsADrive: a stop that comes while a drive's
// start waits on the drain's lock ends the drive as any drive ends, reporting
// the counts it carried from before this process.
func TestAStartEndedInItsWaitEndsAsADrive(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	shortLockTimeout(t)
	if err := fsutil.EnsureRealDirAll(root, RunRelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	o := w.bounded(t, 6*time.Hour)
	o.Carried = DrainCounts{LanesOpened: 2, PullRequests: 2}
	stop := make(chan struct{})
	o.Stop = stop
	say := o.Say
	o.Say = func(s string) {
		say(s)
		if s == startDrainLockWaitLine {
			close(stop)
		}
	}
	held, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- fsutil.WithFileLock(filepath.Join(root, filepath.FromSlash(drainLockRel)), time.Second, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	res, err := RunTerminal(context.Background(), root, o)
	close(release)
	if lerr := <-done; lerr != nil {
		t.Fatal(lerr)
	}
	if err != nil || res.Ended != TerminalStopped {
		t.Fatalf("the start stopped in its wait ended %q: %v\n%s", res.Ended, err, w.said())
	}
	if c := res.Last.Counts; c.LanesOpened != 2 || c.PullRequests != 2 {
		t.Fatalf("the start stopped in its wait reports %+v, want the counts it carried", c)
	}
}

// TestAStartRefusesAMarkerItCannotRemove: a drain-kept that is a folder with
// something in it is refused, naming the path and what to do.
func TestAStartRefusesAMarkerItCannotRemove(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	if err := fsutil.EnsureRealDirAll(root, drainKeptRel, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(drainKeptRel), "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := RunTerminal(context.Background(), root, w.bounded(t, 6*time.Hour))
	r, ok := AsRefusal(err)
	if !ok || !strings.Contains(r.Reason, drainKeptRel) || r.Remedy == "" {
		t.Fatalf("a marker the start cannot remove got %v, want a refusal naming %s with a remedy", err, drainKeptRel)
	}
}

// TestAStartRefusesAnUnsafeDrainLock: a drain lock that is a link is refused
// with the remedy to remove the link at its path, and so is the drive's own
// lock.
func TestAStartRefusesAnUnsafeDrainLock(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	if err := fsutil.EnsureRealDirAll(root, RunRelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, filepath.FromSlash(drainLockRel))); err != nil {
		t.Fatal(err)
	}
	_, err := RunTerminal(context.Background(), root, w.bounded(t, 6*time.Hour))
	r, ok := AsRefusal(err)
	if want := "remove the link at " + drainLockRel; !ok || !strings.Contains(r.Reason, "drain's lock") || !strings.HasPrefix(r.Remedy, want) {
		t.Fatalf("an unsafe drain lock got %v, want a refusal naming the drain's lock with the remedy %q", err, want)
	}
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(drainLockRel))); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, filepath.FromSlash(driveAliveLockRel))); err != nil {
		t.Fatal(err)
	}
	_, err = RunTerminal(context.Background(), root, w.bounded(t, 6*time.Hour))
	r, ok = AsRefusal(err)
	if want := "remove the link at " + driveAliveLockRel; !ok || !strings.Contains(r.Reason, "its lock") || !strings.HasPrefix(r.Remedy, want) {
		t.Fatalf("an unsafe drive lock got %v, want a refusal naming its lock with the remedy %q", err, want)
	}
}

package loop

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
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
		if s.State != DriveWaiting || s.Until == nil || !s.Until.After(s.Written) || s.Until.Sub(s.Written) > drainWaitMinutes*time.Minute {
			t.Fatalf("a wait on the empty queue reads %+v, want waiting until the next look", s)
		}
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

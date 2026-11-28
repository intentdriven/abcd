package loop

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/drainrule"
)

// A drive begins the next drain itself (spc-2611251810508418 step 4): a drain
// that ends at its own cap, or on an outage or origin under the drive's bound,
// is followed by the next, which the drive numbers, and the drive's own cap
// counts lanes across them.

// liveDrainWithCap writes a drain in progress that has opened nothing and
// caps itself at max lanes, as an earlier release or a session left one,
// begun at at on the pace the layers resolve.
func liveDrainWithCap(t *testing.T, root string, max int, at time.Time) DrainState {
	t.Helper()
	rule, err := drainrule.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	pace, err := resolvePace(Options{}.roots(root), paceFlags{})
	if err != nil {
		t.Fatal(err)
	}
	st := DrainState{SchemaVersion: DrainSchemaVersion, StartedAt: at, UpdatedAt: at, Rule: rule.Record, Max: max,
		Pace: &pace, WindowStartedAt: &at, Lanes: []DrainLane{}, HandBacks: []DrainRoute{}}
	if err := writeDrain(root, st); err != nil {
		t.Fatal(err)
	}
	return st
}

// drainsSeen records the drain state each move leaves, by the drain's start,
// so a test reads a drain the drive has since moved past.
type drainsSeen struct {
	t      *testing.T
	root   string
	starts []time.Time
	first  map[time.Time]DrainState
	last   map[time.Time]DrainState
}

func watchDrains(t *testing.T, root string, o *TerminalOptions) *drainsSeen {
	d := &drainsSeen{t: t, root: root, first: map[time.Time]DrainState{}, last: map[time.Time]DrainState{}}
	moved := o.Moved
	o.Moved = func() {
		st, _, err := readDrain(root)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := d.first[st.StartedAt]; !ok {
			d.starts = append(d.starts, st.StartedAt)
			d.first[st.StartedAt] = st
		}
		d.last[st.StartedAt] = st
		if moved != nil {
			moved()
		}
	}
	return d
}

// drain is the nth drain seen, from one, as its last move left it.
func (d *drainsSeen) drain(n int) DrainState {
	d.t.Helper()
	d.atLeast(n)
	return d.last[d.starts[n-1]]
}

// begun is the nth drain seen, from one, as the move that began it left it.
func (d *drainsSeen) begun(n int) DrainState {
	d.t.Helper()
	d.atLeast(n)
	return d.first[d.starts[n-1]]
}

func (d *drainsSeen) atLeast(n int) {
	d.t.Helper()
	if len(d.starts) < n {
		d.t.Fatalf("%d drain(s) seen, want at least %d", len(d.starts), n)
	}
}

func drainLaneIssues(st DrainState) []string {
	var out []string
	for _, l := range st.Lanes {
		out = append(out, l.Issue)
	}
	return out
}

func skipTargets(st DrainState) []string {
	var out []string
	for _, s := range st.Skips {
		out = append(out, s.Target)
	}
	slices.Sort(out)
	return out
}

// TestADriveBeginsTheNextDrainWhenOneEndsAtItsCap: a drain in progress that
// caps itself at two lanes opens two, ends at its cap, and the drive says it
// began drain 2 and opens a third lane in it, asking nothing; the
// drive has no cap, so no count ends it. The ended drain's state is copied
// under run/drains/.
func TestADriveBeginsTheNextDrainWhenOneEndsAtItsCap(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 0
	w.guardSleeps(t, &o)
	liveDrainWithCap(t, w.repo.Root(), 2, w.clock.now())
	seen := watchDrains(t, w.repo.Root(), &o)

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended == TerminalCap || res.Ended == DrainStoppedCap {
		t.Fatalf("a drive with no cap of its own ended on a count: %+v\n%s", res, w.said())
	}
	if !strings.Contains(w.said(), "began drain 2 of this drive: the last opened 2 lanes and ended at its cap") {
		t.Fatalf("the drive does not say it began drain 2:\n%s", w.said())
	}
	first, second := seen.drain(1), seen.drain(2)
	if len(first.Lanes) != 2 || first.Stopped != DrainStoppedCap {
		t.Fatalf("the first drain opened %v and ended %q, want two lanes at its cap", drainLaneIssues(first), first.Stopped)
	}
	if second.Max != 0 || len(second.Lanes) == 0 {
		t.Fatalf("the drain the drive began has cap %d and lanes %v, want no cap and a third lane", second.Max, drainLaneIssues(second))
	}
	copies := archived(t, w.repo.Root())
	if len(copies) != 1 {
		t.Fatalf("run/drains holds %v, want the first drain's copy", copies)
	}
	raw, err := os.ReadFile(filepath.Join(w.repo.Root(), filepath.FromSlash(drainArchiveRel), copies[0]))
	if err != nil {
		t.Fatal(err)
	}
	var kept DrainState
	if err := json.Unmarshal(raw, &kept); err != nil || !kept.StartedAt.Equal(first.StartedAt) || len(kept.Lanes) != 2 {
		t.Fatalf("the copy is not the first drain's state: %v %+v", err, kept)
	}
}

// TestTheNextDrainTakesTheEndedDrainsSkipListAsItsStateLeftIt: the start skips
// two issues; mid-drive, from another terminal, one of them is unskipped and a
// path is skipped. The drain the drive begins takes the list as the ended
// drain's state left it, and opens the unskipped issue's lane.
func TestTheNextDrainTakesTheEndedDrainsSkipListAsItsStateLeftIt(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 0
	w.guardSleeps(t, &o)
	o.Drain.Skip, o.Drain.SkipReason = []string{secondIssue, thirdIssue}, "not yet"
	liveDrainWithCap(t, w.repo.Root(), 1, w.clock.now())
	edited := false
	o.Moved = func() {
		if edited {
			return
		}
		edited = true
		st, live, err := readDrain(w.repo.Root())
		if err != nil || !live {
			t.Fatalf("the first move left no drain in progress: %v", err)
		}
		st.Skips = slices.DeleteFunc(st.Skips, func(s DrainSkip) bool { return s.Target == thirdIssue })
		st.Skips = append(st.Skips, DrainSkip{Target: "AGENTS.md", Reason: "from another terminal", At: w.clock.now()})
		if err := writeDrain(w.repo.Root(), st); err != nil {
			t.Fatal(err)
		}
	}
	seen := watchDrains(t, w.repo.Root(), &o)

	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	first, second := seen.drain(1), seen.drain(2)
	if !slices.Equal(drainLaneIssues(first), []string{eligibleIssue}) {
		t.Fatalf("the first drain's lanes: %v\n%s", drainLaneIssues(first), w.said())
	}
	begun := seen.begun(2)
	if want := []string{"AGENTS.md", secondIssue}; !slices.Equal(skipTargets(begun), want) {
		t.Fatalf("the next drain began with skips %v, want %v, as the ended drain left them", skipTargets(begun), want)
	}
	if !slices.Equal(drainLaneIssues(second), []string{thirdIssue}) {
		t.Fatalf("the next drain opened %v, want the unskipped %s alone\n%s", drainLaneIssues(second), thirdIssue, w.said())
	}
}

// TestMaxLanesEndsTheDriveAcrossTwoDrains: with a cap of three lanes over a
// drain that caps itself at two, the drive opens two in that drain and one in
// the next, then ends on its own cap, having counted three.
func TestMaxLanesEndsTheDriveAcrossTwoDrains(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 3
	w.guardSleeps(t, &o)
	liveDrainWithCap(t, w.repo.Root(), 2, w.clock.now())
	seen := watchDrains(t, w.repo.Root(), &o)
	var opened, drain int
	o.Counted = func(n, d int) { opened, drain = n, d }

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalCap {
		t.Fatalf("the drive ended %q, want its own cap\n%s", res.Ended, w.said())
	}
	if n := len(seen.drain(1).Lanes) + len(seen.drain(2).Lanes); n != 3 || len(seen.starts) != 2 {
		t.Fatalf("%d lanes over %d drains, want three over two", n, len(seen.starts))
	}
	if opened != 3 || drain != 2 {
		t.Fatalf("the count handed on is %d lanes in drain %d, want 3 in drain 2", opened, drain)
	}
}

// TestTheStartsFlagsReachTheSecondDrain: the pace, sub-agent and fix-round
// flags the start gave reach the drain the drive begins, which also holds the
// drive's one lane in work.
func TestTheStartsFlagsReachTheSecondDrain(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 2
	w.guardSleeps(t, &o)
	o.Options.Pace, o.Options.SubAgents, o.Options.FixRounds = strp("50/10"), strp("2"), strp("1")
	liveDrainWithCap(t, w.repo.Root(), 1, w.clock.now())
	seen := watchDrains(t, w.repo.Root(), &o)

	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	p := seen.drain(2).Pace
	if p == nil || p.WorkMinutes.Value != 50 || p.PauseMinutes.Value != 10 || p.SubAgents.Value != 2 || p.FixRounds.Value != 1 || p.WorkMinutes.Layer != "flag" {
		t.Fatalf("the second drain's pace is %+v, want the start's flags", p)
	}
	if c := seen.drain(2).inWorkCap(); c.Value != 1 {
		t.Fatalf("the second drain holds %d lanes in work, want the drive's one", c.Value)
	}
}

// TestAResumedDriveGivesItsFlagsOnlyToADrainItBegins: a drive going on from
// another process carries the start's pace flags, and gives them to the drain
// it begins and not to the drain in progress, whose pace stands as its state
// holds it.
func TestAResumedDriveGivesItsFlagsOnlyToADrainItBegins(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes, o.Resumed = 2, true
	w.guardSleeps(t, &o)
	o.Options.Pace = strp("50/10")
	before := liveDrainWithCap(t, w.repo.Root(), 1, w.clock.now())
	seen := watchDrains(t, w.repo.Root(), &o)

	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if p := seen.drain(1).Pace; p == nil || p.WorkMinutes != before.Pace.WorkMinutes {
		t.Fatalf("the drain in progress was repaced to %+v from %+v", p, before.Pace)
	}
	if p := seen.drain(2).Pace; p == nil || p.WorkMinutes.Value != 50 {
		t.Fatalf("the drain the drive began has pace %+v, want the kept flags", p)
	}
}

// TestPendingHandBacksAreCarried: a hand-back the first drain could not
// publish is pending in the drain the drive begins.
func TestPendingHandBacksAreCarried(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 2
	w.guardSleeps(t, &o)
	liveDrainWithCap(t, w.repo.Root(), 1, w.clock.now())
	// The issue's hold is live, so the hand-back stays pending: it is
	// published only over the issue's next release.
	o.Drain.Skip, o.Drain.SkipReason = []string{secondIssue}, "its hand-back is pending"
	if _, err := claim.Reserve(w.repo.Root(), claim.Request{Record: secondIssue, Footprint: []string{"commands"}}, claim.Options{}); err != nil {
		t.Fatal(err)
	}
	pending := DrainPendingHandBack{Issue: secondIssue, Kind: HandBackTrustRule, Why: "origin refused the push", At: w.clock.now()}
	added := false
	o.Moved = func() {
		if added {
			return
		}
		added = true
		st, _, err := readDrain(w.repo.Root())
		if err != nil {
			t.Fatal(err)
		}
		st.PendingHandBacks = append(st.PendingHandBacks, pending)
		if err := writeDrain(w.repo.Root(), st); err != nil {
			t.Fatal(err)
		}
	}
	seen := watchDrains(t, w.repo.Root(), &o)

	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	begun := seen.begun(2)
	if !slices.ContainsFunc(begun.PendingHandBacks, func(p DrainPendingHandBack) bool { return p.Issue == pending.Issue && p.Kind == pending.Kind }) {
		t.Fatalf("the drain the drive began holds %+v, want the pending hand-back carried", begun.PendingHandBacks)
	}
}

// TestADrainEndedOnAnOutageOrOnOriginIsFollowedByAWaitAndANewDrain: under the
// drive's bound, a drain that ended on an outage or on origin is followed by a
// wait, and the drive's next move begins a new drain.
func TestADrainEndedOnAnOutageOrOnOriginIsFollowedByAWaitAndANewDrain(t *testing.T) {
	for _, stopped := range []string{DrainStoppedOutage, DrainStoppedOrigin} {
		t.Run(stopped, func(t *testing.T) {
			w := newTerminalWorld(t)
			o := w.options(t)
			o.MaxLanes = 1
			o.Until = w.clock.now().Add(30 * 24 * time.Hour)
			w.guardSleeps(t, &o)
			liveDrainWithCap(t, w.repo.Root(), 0, w.clock.now())
			ended := false
			sleptAt := -1
			began := false
			move := terminalMove
			terminalMove = func(root string, mo Options, d DrainOptions) (DrainResult, error) {
				if !ended {
					ended = true
					st, _, err := readDrain(root)
					if err != nil {
						t.Fatal(err)
					}
					now := w.clock.now()
					st.Stopped, st.EndedAt = stopped, &now
					if err := writeDrain(root, st); err != nil {
						t.Fatal(err)
					}
					return DrainResult{State: DrainStateRel, Stopped: stopped, Complete: true, Lanes: st.Lanes, Next: "the drain stops here"}, nil
				}
				if sleptAt < 0 {
					sleptAt = len(w.sleeps)
				}
				res, err := move(root, mo, d)
				began = began || res.Started
				return res, err
			}
			t.Cleanup(func() { terminalMove = move })

			res, err := RunTerminal(context.Background(), w.repo.Root(), o)
			if err != nil {
				t.Fatalf("%v\n%s", err, w.said())
			}
			if res.Ended != TerminalCap || !began {
				t.Fatalf("the drive ended %q, began a drain %v; want a new drain and the drive's cap\n%s", res.Ended, began, w.said())
			}
			if sleptAt < 1 || w.sleeps[0] < TerminalWaitFloor {
				t.Fatalf("no wait of at least %v came before the new drain: %v", TerminalWaitFloor, w.sleeps)
			}
			if want := "began drain 2 of this drive: the last opened 0 lanes and " + drainEndedWords(stopped); !strings.Contains(w.said(), want) {
				t.Fatalf("the drive does not say %q:\n%s", want, w.said())
			}
		})
	}
}

// TestAnInterruptBetweenTwoDrainsLeavesNothingReserved: a stop that comes as
// the drive begins its next drain ends it with no reservation of this copy
// that no lane in progress works, and the next start carries on, beginning a
// drain and opening a lane.
func TestAnInterruptBetweenTwoDrainsLeavesNothingReserved(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 0
	w.guardSleeps(t, &o)
	liveDrainWithCap(t, w.repo.Root(), 1, w.clock.now())
	say := o.Say
	o.Say = func(s string) {
		say(s)
		if strings.HasPrefix(s, "began drain 2") {
			close(w.stop)
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalStopped {
		t.Fatalf("the drive ended %q, want the stop\n%s", res.Ended, w.said())
	}
	st, live, err := readDrain(w.repo.Root())
	if err != nil || live || len(st.Lanes) != 1 {
		t.Fatalf("the drain left is live %v with %v lanes, %v; want the first drain, ended", live, drainLaneIssues(st), err)
	}
	snap, err := claim.View(w.repo.Root(), w.clock.now())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{eligibleIssue, secondIssue, thirdIssue} {
		if slices.Contains(drainLaneIssues(st), id) {
			continue
		}
		if r, ok := snap.Lookup(id); ok && r.State == claim.StateLive && r.Copy == claim.CopyThis {
			t.Fatalf("%s, which no lane opened, is reserved by this copy after a stop between drains", id)
		}
	}

	next := w.options(t)
	next.MaxLanes = 1
	next.Stop = make(chan struct{})
	w.guardSleeps(t, &next)
	seen := watchDrains(t, w.repo.Root(), &next)
	again, err := RunTerminal(context.Background(), w.repo.Root(), next)
	if err != nil || again.Ended != TerminalCap {
		t.Fatalf("the next start ended %q, %v\n%s", again.Ended, err, w.said())
	}
	if got := seen.drain(1); got.StartedAt.Equal(st.StartedAt) || len(got.Lanes) != 1 {
		t.Fatalf("the next start did not begin a drain and open a lane: %+v", got)
	}
}

// TestADriveGoingOnCountsFromWhatItWasHanded: a drive that a re-execution
// hands one lane opened, in its second drain, under a cap of three, opens one
// lane in that drain and one in the next, which it numbers 3, and ends on its
// cap: the count and the number go on rather than begin again.
func TestADriveGoingOnCountsFromWhatItWasHanded(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes, o.Opened, o.DrainNumber, o.Resumed = 3, 1, 2, true
	w.guardSleeps(t, &o)
	liveDrainWithCap(t, w.repo.Root(), 1, w.clock.now())
	seen := watchDrains(t, w.repo.Root(), &o)
	var opened, drain int
	o.Counted = func(n, d int) { opened, drain = n, d }

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalCap || len(seen.starts) != 2 || len(seen.drain(1).Lanes) != 1 || len(seen.drain(2).Lanes) != 1 {
		t.Fatalf("the drive ended %q over %d drains; want its cap after one lane in each of two\n%s", res.Ended, len(seen.starts), w.said())
	}
	if !strings.Contains(w.said(), "began drain 3 of this drive") || strings.Contains(w.said(), "began drain 2 ") {
		t.Fatalf("the drain's number does not go on from 2:\n%s", w.said())
	}
	if opened != 3 || drain != 3 {
		t.Fatalf("the count handed on is %d lanes in drain %d, want 3 in drain 3", opened, drain)
	}
}

// TestTheStoredEndNamesTheCommandThatCarriesTheDriveOn: a drive stopped with a
// lane left in progress writes its end into its state with the one command
// that carries it on to the same end, the instant and the profile in it, as
// its result does; past that end the command names no --until.
func TestTheStoredEndNamesTheCommandThatCarriesTheDriveOn(t *testing.T) {
	w := newTerminalWorld(t, "shape", "slow")
	w.realWorktree()
	w.stopOnLaunch(t, 2)
	o := w.options(t)
	o.Until = w.clock.now().Add(72 * time.Hour).Truncate(time.Second)
	o.Options.Profile = "walled"
	var last DriveState
	o.State = func(s DriveState) { last = s }

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil || res.Ended != TerminalStopped {
		t.Fatalf("the drive ended %q, %v\n%s", res.Ended, err, w.said())
	}
	want := DriveResumeCommand(o.Until, "walled")
	if !strings.Contains(want, "--until "+o.Until.UTC().Format(time.RFC3339)) || !strings.Contains(want, "--profile walled") {
		t.Fatalf("the command composed is %q", want)
	}
	if res.Resume != want {
		t.Fatalf("the result's way on is %q, want %q", res.Resume, want)
	}
	if last.State != DriveStopped || last.Do != "run `"+want+"` to go on" {
		t.Fatalf("the stored end is %q %q, want the command %q", last.State, last.Do, want)
	}

	past := newTerminal(w.repo.Root(), TerminalOptions{Options: Options{Now: w.clock.now, Profile: "walled"}, Until: w.clock.now().Add(-time.Minute)})
	if got := past.resumeCommand(); got != DriveResumeCommand(time.Time{}, "walled") {
		t.Fatalf("past its end the command is %q", got)
	}
}

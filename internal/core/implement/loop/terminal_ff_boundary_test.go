package loop

// terminal_ff_boundary_test.go holds the fast-forward a drive makes of its own
// checkout between lanes, and the hold it reads again after one that moved
// (spc-2611251808377435, step 5; itd-2611141610201875 decision 3): at a
// boundary with nothing in hand the drive asks origin for its default
// branch's tip and fast-forwards the checkout to that answer where that is
// safe, before it looks for a release; a lane in progress, a dirty path in
// the way or a lost network holds nothing; after a move the hold is read
// again, and may differ from the old one only in what the range changed.
// Watched failing first: on the branch before the boundary was wired, the
// checkout never moved while a drive ran, so every case that waits for a
// move failed, and a tip that changes a hook was never taken in.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// ffWorld is the terminal world with every stage of every lane, every line
// the drive says and every boundary it reaches recorded in one order, each
// stage with the checkout's HEAD as the stage begins.
type ffWorld struct {
	*terminalWorld
	t     *testing.T
	order []string
	// atStage, when set, runs as each stage begins, before the stage itself.
	atStage func(c Context, l *Lane, stage Stage)
	// onSay, when set, runs as each line is said, after it is recorded.
	onSay func(line string)
}

// stageMark is how the order records a stage of issue's lane begun at head.
func stageMark(stage Stage, issue, head string) string {
	return "stage:" + string(stage) + ":" + issue + "@" + head
}

// newFFWorld is the terminal world of three lanes, recording its order, with
// its options; AtBoundary records a boundary and takes no release.
func newFFWorld(t *testing.T, script ...string) (*ffWorld, TerminalOptions) {
	t.Helper()
	w := &ffWorld{terminalWorld: newTerminalWorld(t, script...), t: t}
	for i := range w.stages {
		stage := w.stages[i]
		run := stage.Run
		stage.Run = func(c Context, l *Lane) (Outcome, error) {
			w.order = append(w.order, stageMark(stage.Name, c.State.Key, w.repo.Git("rev-parse", "HEAD")))
			if w.atStage != nil {
				w.atStage(c, l, stage.Name)
			}
			return run(c, l)
		}
		w.stages[i] = stage
	}
	o := w.options(t)
	o.Stages = w.stages
	o.Say = func(s string) {
		w.lines = append(w.lines, s)
		w.order = append(w.order, "say:"+s)
		if w.onSay != nil {
			w.onSay(s)
		}
	}
	o.AtBoundary = func(context.Context) bool {
		w.order = append(w.order, "boundary")
		return false
	}
	return w, o
}

// run drives the world to its end, failing the test on a refusal.
func (w *ffWorld) run(o TerminalOptions) TerminalResult {
	w.t.Helper()
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		w.t.Fatalf("the drive: %v\n%s", err, w.said())
	}
	return res
}

// lanesSeen are the issues whose lanes' stages ran, in the order each first ran.
func (w *ffWorld) lanesSeen() []string {
	var out []string
	for _, e := range w.order {
		if rest, ok := strings.CutPrefix(e, "stage:"); ok {
			_, after, _ := strings.Cut(rest, ":")
			issue, _, _ := strings.Cut(after, "@")
			if !slices.Contains(out, issue) {
				out = append(out, issue)
			}
		}
	}
	return out
}

// headsOf are the checkout's HEADs as each stage of issue's lane began.
func (w *ffWorld) headsOf(issue string) []string {
	var out []string
	for _, e := range w.order {
		if rest, ok := strings.CutPrefix(e, "stage:"); ok {
			_, after, _ := strings.Cut(rest, ":")
			if is, head, _ := strings.Cut(after, "@"); is == issue {
				out = append(out, head)
			}
		}
	}
	return out
}

// firstAt is the index in the order of the first entry, at or after from,
// that has prefix, -1 for none.
func (w *ffWorld) firstAt(from int, prefix string) int {
	for i := from; i < len(w.order); i++ {
		if strings.HasPrefix(w.order[i], prefix) {
			return i
		}
	}
	return -1
}

// count is how many lines the drive said that hold want.
func (w *ffWorld) count(want string) int {
	n := 0
	for _, l := range w.lines {
		if strings.Contains(l, want) {
			n++
		}
	}
	return n
}

// once runs f the first time the stage of the lane that opened first begins.
func (w *ffWorld) once(stage Stage, f func()) {
	done := false
	w.atStage = func(c Context, _ *Lane, s Stage) {
		if !done && s == stage {
			done = true
			f()
		}
	}
}

// land has a second clone of the world's origin land files on its main, and
// returns origin's new tip.
func (w *ffWorld) land(files map[string]string) string {
	w.t.Helper()
	return peerLands(w.t, w.repo, w.bare, files)
}

// hooked commits an in-tree hooks directory to the world, pushed, and has git
// run it (core.hooksPath), so the drive's start proves it against origin.
func (w *ffWorld) hooked(body string) {
	w.t.Helper()
	writeHook(w.t, w.repo, "pre-commit", body)
	w.repo.Commit("hooks")
	w.repo.Git("config", "core.hooksPath", ".githooks")
	w.repo.Git("push", "-q", "origin", "main")
	w.repo.Git("fetch", "-q", "origin")
}

// movedLine is the line a fast-forward to tip of n commits says.
func movedLine(tip string, n int) string {
	return "fast-forwarded this checkout to " + tip[:12] + " (" + ffCommits(n) + ")"
}

// TestABoundaryFastForwardsTheCheckoutBeforeTheNextLaneOpens: origin moves
// while the first lane runs; the checkout stays where it was at every stage of
// that lane, and once the lane ends it is at origin's tip before the next lane
// opens, said on one line, with AtBoundary set and with none; where a release
// is looked for, the fast-forward comes first.
func TestABoundaryFastForwardsTheCheckoutBeforeTheNextLaneOpens(t *testing.T) {
	for _, release := range []bool{true, false} {
		t.Run(map[bool]string{true: "with a release looked for", false: "with none"}[release], func(t *testing.T) {
			w, o := newFFWorld(t)
			if !release {
				o.AtBoundary = nil
			}
			first := w.repo.Git("rev-parse", "HEAD")
			var tip string
			w.once(StageBrief, func() { tip = w.land(map[string]string{"landed.txt": "a\n"}) })
			w.run(o)
			lanes := w.lanesSeen()
			if len(lanes) != 3 {
				t.Fatalf("three lanes ran: %v\n%s", lanes, w.said())
			}
			for _, h := range w.headsOf(lanes[0]) {
				if h != first {
					t.Fatalf("the checkout moved while the first lane was in progress: %v", w.headsOf(lanes[0]))
				}
			}
			for _, issue := range lanes[1:] {
				for _, h := range w.headsOf(issue) {
					if h != tip {
						t.Fatalf("the checkout is at origin's tip %s at every stage of the next lanes: %s %v\n%s", tip[:12], issue, w.headsOf(issue), w.said())
					}
				}
			}
			headIs(t, w.repo, tip, "the checkout ends at origin's tip")
			if n := w.count(movedLine(tip, 1)); n != 1 {
				t.Fatalf("the fast-forward is said on one line, once, not %d times:\n%s", n, w.said())
			}
			landed := w.firstAt(0, stageMark(StageLand, lanes[0], ""))
			ff := w.firstAt(landed, "say:"+movedLine(tip, 1))
			next := w.firstAt(landed, "stage:"+string(StageWorktree)+":"+lanes[1])
			if landed < 0 || ff < landed || next < ff {
				t.Fatalf("the fast-forward falls after the first lane ends and before the next opens: %v", w.order)
			}
			if release {
				if b := w.firstAt(landed, "boundary"); b < ff {
					t.Fatalf("the fast-forward comes before a release is looked for: %v", w.order)
				}
			}
		})
	}
}

// atLand runs f(n) as the land stage of the n-th lane to reach it begins.
func (w *ffWorld) atLand(f func(n int)) {
	n := 0
	w.atStage = func(_ Context, _ *Lane, s Stage) {
		if s == StageLand {
			n++
			f(n)
		}
	}
}

// peerHook has a second clone of the world's origin land body as its in-tree
// pre-commit hook, executable, and returns origin's new tip.
func (w *ffWorld) peerHook(body string) string {
	w.t.Helper()
	other := filepath.Join(w.t.TempDir(), "other")
	w.repo.Git("clone", "-q", w.bare, other)
	peer := gittest.OpenRepo(w.t, other)
	writeHook(w.t, peer, "pre-commit", body)
	peer.Commit("a reviewed hook change")
	peer.Git("push", "-q", "origin", "main")
	return peer.Git("rev-parse", "main")
}

// countHoldReads stands in for the hold read again after a boundary's
// fast-forward, counting each reading; at, when set, runs before each and may
// answer in its place.
func countHoldReads(t *testing.T, at func(n int) error) *int {
	t.Helper()
	was := boundaryHold
	t.Cleanup(func() { boundaryHold = was })
	n := 0
	boundaryHold = func(root string, held *remoteIdentity, st startTip, from string) (*remoteIdentity, error) {
		n++
		if at != nil {
			if err := at(n); err != nil {
				return nil, err
			}
		}
		return was(root, held, st, from)
	}
	return &n
}

// TestABoundaryTakesOriginsAnswerAndNeverATrackingRef: a tracking ref moved by
// hand, as the first lane lands, to a commit that changes a hook and that
// origin never held is not fast-forwarded to, and the hold is not read again
// for it; once origin itself moves, the next boundary takes origin's answer.
func TestABoundaryTakesOriginsAnswerAndNeverATrackingRef(t *testing.T) {
	w, o := newFFWorld(t)
	w.hooked(hookV1)
	first := w.repo.Git("rev-parse", "HEAD")
	reads := countHoldReads(t, nil)
	var planted, tip string
	w.atLand(func(n int) {
		switch n {
		case 1:
			other := filepath.Join(t.TempDir(), "planted")
			w.repo.Git("clone", "-q", w.bare, other)
			p := gittest.OpenRepo(t, other)
			writeHook(t, p, "pre-commit", hookV2)
			p.Commit("a hook origin never held")
			planted = p.Git("rev-parse", "HEAD")
			w.repo.Git("fetch", "-q", other, "main")
			w.repo.Git("update-ref", "refs/remotes/origin/main", planted)
		case 2:
			tip = w.land(map[string]string{"landed.txt": "a\n"})
		}
	})
	w.run(o)
	lanes := w.lanesSeen()
	if len(lanes) != 3 {
		t.Fatalf("three lanes ran: %v\n%s", lanes, w.said())
	}
	for _, h := range w.headsOf(lanes[1]) {
		if h != first {
			t.Fatalf("the checkout was moved to a ref origin never held: %v (planted %s)", w.headsOf(lanes[1]), planted[:12])
		}
	}
	headIs(t, w.repo, tip, "the checkout is at the tip origin answered")
	if *reads != 1 || w.count("fast-forwarded this checkout") != 1 {
		t.Fatalf("the hold is read again once, for origin's own tip, not %d times:\n%s", *reads, w.said())
	}
}

// TestALostNetworkAtABoundaryMakesNoFastForwardAndHoldsNothing: the ask of
// origin at a boundary that loses the network makes no fast-forward, says
// nothing and holds nothing: the next lane opens, and the boundary after it
// asks again and fast-forwards.
func TestALostNetworkAtABoundaryMakesNoFastForwardAndHoldsNothing(t *testing.T) {
	w, o := newFFWorld(t)
	first := w.repo.Git("rev-parse", "HEAD")
	lose := false
	was := remoteHeadTip
	t.Cleanup(func() { remoteHeadTip = was })
	remoteHeadTip = func(ctx context.Context, git func(context.Context, string, ...string) (string, error), root, remote string) (string, string, error) {
		if lose {
			lose = false
			return "", "", errors.New("fatal: unable to access 'https://origin.invalid/x.git/': Could not resolve host: origin.invalid")
		}
		return was(ctx, git, root, remote)
	}
	var tip string
	w.atLand(func(n int) {
		if n == 1 {
			tip = w.land(map[string]string{"landed.txt": "a\n"})
			lose = true
		}
	})
	w.run(o)
	if lose {
		t.Fatal("the boundary after the first lane did not ask origin")
	}
	lanes := w.lanesSeen()
	if len(lanes) != 3 {
		t.Fatalf("the next lane opens past a lost network: %v\n%s", lanes, w.said())
	}
	for _, h := range w.headsOf(lanes[1]) {
		if h != first {
			t.Fatalf("no fast-forward on a lost network: %v", w.headsOf(lanes[1]))
		}
	}
	for _, h := range w.headsOf(lanes[2]) {
		if h != tip {
			t.Fatalf("the next boundary asks again and fast-forwards: %v\n%s", w.headsOf(lanes[2]), w.said())
		}
	}
	if w.count("not fast-forwarded") != 0 {
		t.Fatalf("a lost network says nothing:\n%s", w.said())
	}
}

// TestOriginMovingAgainAfterTheFastForwardDoesNotEndTheDrive: a pull request
// merged on origin between a boundary's fast-forward and the hold's new
// reading, one that changes a hook, does not end the drive: the hold is
// proved against the tip the boundary fast-forwarded to, and the next
// boundary takes the newer one.
func TestOriginMovingAgainAfterTheFastForwardDoesNotEndTheDrive(t *testing.T) {
	w, o := newFFWorld(t)
	w.hooked(hookV1)
	var tip, later string
	w.once(StageBrief, func() { tip = w.land(map[string]string{"landed.txt": "a\n"}) })
	w.onSay = func(s string) {
		if later == "" && strings.HasPrefix(s, "fast-forwarded this checkout") {
			later = w.peerHook(hookV2)
		}
	}
	w.run(o)
	lanes := w.lanesSeen()
	if len(lanes) != 3 || later == "" {
		t.Fatalf("the drive goes on past origin's move: %v\n%s", lanes, w.said())
	}
	for _, h := range w.headsOf(lanes[1]) {
		if h != tip {
			t.Fatalf("the first boundary took the tip it was answered: %v", w.headsOf(lanes[1]))
		}
	}
	headIs(t, w.repo, later, "the next boundary takes origin's newer tip")
	if w.count(movedLine(tip, 1)) != 1 || w.count(movedLine(later, 1)) != 1 {
		t.Fatalf("each fast-forward is said once:\n%s", w.said())
	}
}

// boundaryTerminal is a drive's terminal on repo as its loop stands at a
// boundary: the start's hold read and registered with gitutil as the loop
// registers it, with nothing in hand.
func boundaryTerminal(t *testing.T, repo *gittest.Repo) (*terminal, *[]string) {
	t.Helper()
	said := &[]string{}
	tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Say: sayInto(said)})
	id, err := tm.startHold()
	if err != nil {
		t.Fatal(err)
	}
	tm.setHold(id)
	unset, err := gitutil.SetBeforeHookedGitAt(tm.holdCheck)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unset)
	return tm, said
}

// runOnDisk writes a run of issue whose one lane is lane, as another session
// or a lane the drive set aside leaves it, and returns its id.
func runOnDisk(t *testing.T, repo *gittest.Repo, issue string, lane Lane) string {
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
	st.Key, st.Lanes, st.Pending = issue, []Lane{lane}, nil
	if err := writeState(root, st); err != nil {
		t.Fatal(err)
	}
	return st.RunID
}

// TestALaneParkedOnItsPullRequestDoesNotHoldTheBoundaryBack: a run whose lane
// is parked on its pull request leaves the boundary's fast-forward to go on;
// a run of another session with a lane in progress declines it, said once on
// one line naming the run, at the boundary and the next.
func TestALaneParkedOnItsPullRequestDoesNotHoldTheBoundaryBack(t *testing.T) {
	const issue = "iss-2611290000000001"
	t.Run("parked", func(t *testing.T) {
		repo, bare, _ := hookedOrigin(t)
		tm, said := boundaryTerminal(t, repo)
		runOnDisk(t, repo, issue, Lane{ID: "lane-1", Stage: StageLand, PR: 7, Landing: &Landing{Merge: "queue", Armed: true, Pushed: strings.Repeat("a", 40)}})
		tip := peerPushes(t, repo, bare)
		if ended, err := tm.boundaryFastForward(context.Background()); err != nil || ended != "" {
			t.Fatalf("the boundary goes on: %q %v", ended, err)
		}
		headIs(t, repo, tip, "a parked lane does not hold the fast-forward back")
		if !slices.Contains(*said, movedLine(tip, 1)) {
			t.Fatalf("the fast-forward is said: %q", *said)
		}
	})
	t.Run("another session's", func(t *testing.T) {
		repo, bare, first := hookedOrigin(t)
		tm, said := boundaryTerminal(t, repo)
		runID := runOnDisk(t, repo, issue, Lane{ID: "lane-1", Stage: StageImplement})
		peerPushes(t, repo, bare)
		for range 2 {
			if ended, err := tm.boundaryFastForward(context.Background()); err != nil || ended != "" {
				t.Fatalf("a declined fast-forward holds nothing: %q %v", ended, err)
			}
		}
		headIs(t, repo, first, "a lane in progress declines the fast-forward")
		lines := strings.Join(*said, "\n")
		if strings.Count(lines, "was not fast-forwarded") != 1 || !strings.Contains(lines, "a lane of run "+runID+" is in progress") {
			t.Fatalf("the decline is said once, naming the run: %q", *said)
		}
	})
}

// TestARunNoDriverHasMovedForDaysDoesNotHoldTheBoundaryBack
// (iss-2612022203551074): a run whose driver is gone and whose state has not
// moved for days is judged at a boundary as the start judges it. One the
// start let go stays let go and is named no more, and one first met at a
// boundary is let go there on one line; either way the boundary brings the
// checkout up to origin's new tip. A reserved run let go stays no one's work:
// the start's take-up of what an interrupt left neither reserves it again nor
// steps it, and the drive's own renewal, made at its waits and agent calls,
// neither revives a hold of it nor dates it as moved, whether its hold had
// lapsed in this copy, is now another copy's, or is one of members of which
// one is released. Watched failing: the boundary listed every lane in
// progress, so the run the start had just let go declined each boundary's
// fast-forward; then the renewal revived the lapsed hold and dated the run
// now; then the start's take-up read the lapse note as a hold to work again,
// reserving and stepping the run, and the renewal still logged a hold found
// another copy's, or revived a lead beside a released member, dating the run.
func TestARunNoDriverHasMovedForDaysDoesNotHoldTheBoundaryBack(t *testing.T) {
	const member = "iss-2612020000000002"
	for _, tc := range []struct {
		name    string
		atStart bool
		// hold is the reservation the run records: "" for none, "lapsed" for
		// this copy's lapsed hold, "another copy's" for that hold taken since
		// by another copy, "member released" for a lapsed lead beside a
		// released member.
		hold string
	}{
		{name: "let go at the start", atStart: true},
		{name: "first met at a boundary"},
		{name: "reserved, let go at the start and renewed", atStart: true, hold: "lapsed"},
		{name: "reserved, its hold now another copy's", atStart: true, hold: "another copy's"},
		{name: "reserved with members, one released", atStart: true, hold: "member released"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, bare, _ := hookedOrigin(t)
			procsAre(t, terminalProcs(time.Now()))
			dead := &LiveDriver{PID: 4242, StartUnix: time.Now().Add(-100 * time.Hour).Unix()}
			if !tc.atStart {
				tm, said := boundaryTerminal(t, repo)
				ffAtBoundary(t, tm, said, repo, bare, staleLane(t, repo, dead))
				return
			}
			// The checkout starts behind origin, so the start judges the
			// runs and lets the dead one go as it fast-forwards.
			tip := peerPushes(t, repo, bare)
			runID := staleLane(t, repo, dead)
			claimed := time.Now().Add(-73 * time.Hour)
			switch tc.hold {
			case "lapsed":
				reserveStale(t, repo, runID, claimed)
			case "another copy's":
				reserveStale(t, repo, runID, claimed)
				q := otherCopy(t, bare, quinnEmail)
				if _, err := claim.Reserve(q, claim.Request{Record: staleIssue, Footprint: []string{"AGENTS.md"}}, as(t, q, claim.Options{})); err != nil {
					t.Fatalf("another copy reserves the lapsed issue: %v", err)
				}
				if _, err := claim.Fetch(repo.Root(), claim.Options{}); err != nil {
					t.Fatal(err)
				}
			case "member released":
				reserveStale(t, repo, runID, claimed)
				releasedMember(t, repo, runID, member, claimed)
			}
			tm, said := boundaryTerminal(t, repo)
			headIs(t, repo, tip, "the start fast-forwards past the dead run")
			if tc.hold != "" {
				takesNothingUp(t, tm, repo, runID, tc.hold == "lapsed")
				// The drive's first wait renews what it holds.
				tm.renewHeld()
			}
			ffAtBoundary(t, tm, said, repo, bare, runID)
		})
	}
}

// TestADrainsLaneLetGoAtTheStartIsTakenUpByThatDrive: the fast-forward's
// let-go frees the checkout and no more, so a run whose lane the drain lists
// is the drive's own work: the let-go line says the drive takes it up again,
// the start's take-up of what an interrupt left leaves it to the drain, and
// the drive's own step of the lane reserves it once and steps it once.
// Watched failing: the line said nothing of whose the run was.
func TestADrainsLaneLetGoAtTheStartIsTakenUpByThatDrive(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	procsAre(t, terminalProcs(time.Now()))
	peerPushes(t, repo, bare)
	runID := staleLane(t, repo, &LiveDriver{PID: 4242, StartUnix: time.Now().Add(-100 * time.Hour).Unix()})
	reserveStale(t, repo, runID, time.Now().Add(-73*time.Hour))
	opened := time.Now().Add(-73 * time.Hour).UTC()
	if err := writeDrain(repo.Root(), DrainState{SchemaVersion: DrainSchemaVersion, StartedAt: opened, UpdatedAt: opened,
		Lanes: []DrainLane{{Issue: staleIssue, RunID: runID, OpenedAt: opened, Outcome: DrainLaneInProgress}}}); err != nil {
		t.Fatal(err)
	}
	tm, said := boundaryTerminal(t, repo)
	if !slices.ContainsFunc(*said, func(l string) bool {
		return strings.Contains(l, "run "+runID) && strings.Contains(l, "the drain has its lane in progress, so this drive takes it up again")
	}) {
		t.Fatalf("the let-go line says the drive takes the drain's lane up again: %q", *said)
	}
	ref := claim.RefPrefix + staleIssue
	before := gitIn(t, bare, "rev-list", "--count", ref)
	ctx, steps := stubStages(t, tm)
	if ended, err := tm.takeEarlier(ctx); err != nil || ended != "" || *steps != 0 {
		t.Fatalf("the start leaves the drain's lane to the drain: %q %v, %d steps", ended, err, *steps)
	}
	if _, err := tm.driveLane(ctx, runID); err != nil {
		t.Fatalf("the drive takes its lane up: %v\n%s", err, strings.Join(*said, "\n"))
	}
	after := gitIn(t, bare, "rev-list", "--count", ref)
	if *steps != 1 {
		t.Fatalf("the lane is stepped once, not %d times:\n%s", *steps, strings.Join(*said, "\n"))
	}
	if b, err := strconv.Atoi(before); err != nil || after != strconv.Itoa(b+1) {
		t.Fatalf("the take-up reserves the run once: %s reservation commits then %s", before, after)
	}
}

// TestATakenOverDrainLaneLetGoStaysLetGo: a run whose lane the drain lists
// but no longer has in progress, one a person took over, is not handed out by
// the drain again, so its let-go line names the person's acts, as for a run
// no drain lists, and the start's take-up of what an interrupt left leaves it
// as it stands. Watched failing: the line said the drive takes it up again.
func TestATakenOverDrainLaneLetGoStaysLetGo(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	procsAre(t, terminalProcs(time.Now()))
	peerPushes(t, repo, bare)
	runID := staleLane(t, repo, &LiveDriver{PID: 4242, StartUnix: time.Now().Add(-100 * time.Hour).Unix()})
	reserveStale(t, repo, runID, time.Now().Add(-73*time.Hour))
	opened := time.Now().Add(-73 * time.Hour).UTC()
	if err := writeDrain(repo.Root(), DrainState{SchemaVersion: DrainSchemaVersion, StartedAt: opened, UpdatedAt: opened,
		Lanes: []DrainLane{{Issue: staleIssue, RunID: runID, OpenedAt: opened, Outcome: DrainLaneTakenOver}}}); err != nil {
		t.Fatal(err)
	}
	tm, said := boundaryTerminal(t, repo)
	if !slices.ContainsFunc(*said, func(l string) bool {
		return strings.Contains(l, "run "+runID) && strings.Contains(l, "no drive takes it up again until a person takes it over")
	}) {
		t.Fatalf("the let-go line names the person's acts for a lane the drain no longer has in progress: %q", *said)
	}
	takesNothingUp(t, tm, repo, runID, true)
}

// TestTheLetGoLinePromisesOnlyWhatTheDrivesPathsDo (dcn-2612031056281133):
// the sentence that ends a let-go line (ffWhoseNext), over every input it
// reads: the drain's state (readDrain: its read error, whether the file
// stands, whether the drain is live, and its lanes) live and listing the
// run's lane, live and not listing it, ended (stopped) and listing it,
// absent, or unreadable; the lane's outcome; whether this drive passed the lane over; whether a
// stop's mark stands on the run, with the person's stop still set or lifted;
// and whether the run is an issue's or an intent's. Each row names what the
// drive's own paths do with that same input, and the sentence must say that
// and no more:
//   - an unreadable drain: the start's take-up (takeEarlier) takes nothing
//     and the first move refuses on the same read, so this drive takes
//     nothing up;
//   - an ended drain hands nothing out: the first move begins a new drain
//     with no lanes, so a lane the ended drain lists is read as unlisted,
//     which the next start takes up only where a stop's mark stands;
//   - a lane listed as anything but in progress or halted: takeEarlier skips
//     it as the drain's and the drain hands out only lanes in progress, so it
//     waits on a person, whatever its mark;
//   - an issue's run with a stop's mark, unlisted or whose lane is halted or
//     in progress: takeEarlier takes it over (stopOver, mayTake, TakeRun), or
//     readmits a halted lane, or the hand-out's take-up (takeUp) takes it
//     over, once no stop of the person's holds over it, in this drive or the
//     next, whether this drive passed it over or not;
//   - an unmarked lane in progress: handed out and taken up by this drive, or,
//     where this drive passed it over (an in-memory list), by the next;
//   - any other run (unmarked and unlisted, an unmarked halted lane, an
//     intent's build): no path takes it up while the let-go mark stands.
//
// The drain opens lanes for issues only, so no row lists an intent's run.
// Watched failing: a marked lane this drive passed over was told it waits on
// a person, an unmarked one that no drive takes it up, and a marked run under
// an unreadable drain that a drive takes it over.
func TestTheLetGoLinePromisesOnlyWhatTheDrivesPathsDo(t *testing.T) {
	const runID = "run-2612030000000001"
	const (
		unknown = "the drain's state could not be read, so this drive takes nothing up"
		stopped = "it carries a stop's mark, so a drive takes it over as soon as no stop of the person's holds over it"
		drain   = "the drain has its lane in progress, so this drive takes it up again as the lane comes to hand"
		next    = "this drive passed its lane over, so the next drive takes it up again as the lane comes to hand"
		person  = "no drive takes it up again until a person takes it over (`abcd implement resume --take " + runID + "`)"
	)
	type row struct {
		drain   string // "listed", "ended", "unlisted", "absent" or "unreadable"
		outcome string
		passed  bool
		stop    string // "set", "lifted" or "none"
		intent  bool
		want    string
	}
	var rows []row
	for _, stop := range []string{"set", "lifted", "none"} {
		marked := stop != "none"
		for _, intent := range []bool{false, true} {
			rows = append(rows, row{drain: "unreadable", stop: stop, intent: intent, want: unknown})
			want := person
			if marked && !intent {
				want = stopped
			}
			rows = append(rows, row{drain: "unlisted", stop: stop, intent: intent, want: want},
				row{drain: "absent", stop: stop, intent: intent, want: want})
		}
		for _, passed := range []bool{false, true} {
			for _, outcome := range []string{DrainLaneInProgress, DrainLaneHalted, DrainLaneTakenOver, DrainLaneHandedBack} {
				want := person
				if marked {
					want = stopped
				}
				rows = append(rows, row{drain: "ended", outcome: outcome, passed: passed, stop: stop, want: want})
			}
		}
		for _, passed := range []bool{false, true} {
			for _, outcome := range []string{DrainLaneInProgress, DrainLaneHalted, DrainLaneTakenOver, DrainLaneHandedBack} {
				want := person
				switch {
				case outcome != DrainLaneInProgress && outcome != DrainLaneHalted:
				case marked:
					want = stopped
				case outcome == DrainLaneInProgress && passed:
					want = next
				case outcome == DrainLaneInProgress:
					want = drain
				}
				rows = append(rows, row{drain: "listed", outcome: outcome, passed: passed, stop: stop, want: want})
			}
		}
	}
	for _, r := range rows {
		name := fmt.Sprintf("%s/%s/passed=%v/stop=%s/intent=%v", r.drain, r.outcome, r.passed, r.stop, r.intent)
		t.Run(name, func(t *testing.T) {
			repo := gittest.NewRepo(t)
			rel := filepath.Join(repo.Root(), filepath.FromSlash(DrainStateRel))
			if err := os.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
				t.Fatal(err)
			}
			switch r.drain {
			case "unreadable":
				if err := os.WriteFile(rel, []byte("{not the drain's state"), 0o644); err != nil {
					t.Fatal(err)
				}
			case "listed", "ended", "unlisted":
				now := time.Now().UTC()
				st := DrainState{SchemaVersion: DrainSchemaVersion, StartedAt: now, UpdatedAt: now,
					Lanes: []DrainLane{{Issue: staleIssue, RunID: runID, OpenedAt: now, Outcome: r.outcome}}}
				switch r.drain {
				case "ended":
					st.Stopped, st.EndedAt = "outage", &now
				case "unlisted":
					st.Lanes = []DrainLane{{Issue: "iss-2612020000000009", RunID: "run-2612030000000009", OpenedAt: now, Outcome: DrainLaneInProgress}}
				}
				if err := writeDrain(repo.Root(), st); err != nil {
					t.Fatal(err)
				}
			}
			tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages()})
			if r.passed {
				tm.o.Drain.PassedLanes = []string{runID}
			}
			key := staleIssue
			if r.intent {
				key = "itd-10"
			}
			got := tm.ffWhoseNext(ffRun{run: State{RunID: runID, Key: key}, gone: true, stop: r.stop != "none"})
			if !strings.HasPrefix(got, r.want) {
				t.Fatalf("the let-go line ends %q; want it to begin %q", got, r.want)
			}
			// A drive line names only acts a person may take: never a host
			// session's verb (hostOnlyVerbs), whatever the row.
			for _, v := range hostOnlyVerbs {
				if strings.Contains(got, v) {
					t.Fatalf("the let-go line names %q: %q", v, got)
				}
			}
		})
	}
}

// TestAStopMarkedRunLetGoAtTheStartIsTakenOver: a run a person's stop halted
// days ago, the stop since lifted, is let go for the fast-forward and then
// taken over by the same start, as the stop's own rule says: the let-go line
// says so, and the take-over is said. Watched failing: the start passed over
// every run it had let go, so the lifted stop's run stayed halted.
func TestAStopMarkedRunLetGoAtTheStartIsTakenOver(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	procsAre(t, terminalProcs(time.Now()))
	asPat(t, repo)
	// The run's issue is open in the ledger, so the take-over can reserve it.
	if _, err := capture.Capture(capture.CaptureRequest{RepoRoot: repo.Root(), Text: "The page misses a flag (" + staleIssue + ")",
		Severity: capture.SeverityMinor, Category: capture.Category("tech-debt"), Source: "manual-test", Slug: "flag",
		FoundDuring: "the loop's tests", FoundAt: "AGENTS.md", ForceID: staleIssue, Remedy: "Name the flag on the page."}); err != nil {
		t.Fatal(err)
	}
	repo.Commit("file " + staleIssue)
	repo.Git("push", "-q", "origin", "main")
	peerPushes(t, repo, bare)
	runID := staleLane(t, repo, nil)
	days := time.Now().Add(-72 * time.Hour).UTC()
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	c, err := readControl(root, runID)
	if err != nil {
		t.Fatal(err)
	}
	c.Stop = &RunStop{SetBy: "Pat Example", SetAt: days, NotedAt: days, HaltedAt: &days, Released: "released", FromFile: true}
	if err := writeControl(root, runID, c); err != nil {
		t.Fatal(err)
	}
	root.Close()
	tm, said := boundaryTerminal(t, repo)
	tm.o.Options.stopHome = t.TempDir()
	ctx, _ := stubStages(t, tm)
	if _, err := tm.takeEarlier(ctx); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(*said, "took over "+staleIssue+", run "+runID+": its reservation is held again") {
		t.Fatalf("the start takes the lifted stop's run over:\n%s", strings.Join(*said, "\n"))
	}
	if !slices.ContainsFunc(*said, func(l string) bool {
		return strings.Contains(l, "run "+runID) && strings.Contains(l, "it carries a stop's mark, so a drive takes it over")
	}) {
		t.Fatalf("the let-go line says a drive's start takes the run over: %q", *said)
	}
}

// TestAFailedLetGoSaveLeavesNoLapseNote: where the run's let-go mark cannot be
// saved, no hold of the run is left to lapse, so the run carries no note
// without the mark that keeps every take-up off it, and the line says the
// let-go was not written. Watched failing: the note was written before the
// mark, and the mark's failed save was dropped in silence.
func TestAFailedLetGoSaveLeavesNoLapseNote(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	procsAre(t, terminalProcs(time.Now()))
	peerPushes(t, repo, bare)
	runID := staleLane(t, repo, &LiveDriver{PID: 4242, StartUnix: time.Now().Add(-100 * time.Hour).Unix()})
	reserveStale(t, repo, runID, time.Now().Add(-73*time.Hour))
	dir := filepath.Join(repo.Root(), RunRelDir, runID)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	_, said := boundaryTerminal(t, repo)
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	snap, err := claim.View(repo.Root(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if h, ok := snap.Lookup(staleIssue); !ok || claim.LeftToLapse(repo.Root(), staleIssue, h.Commit) {
		t.Fatalf("no lapse note stands without the mark: %+v %v", h, ok)
	}
	if !slices.ContainsFunc(*said, func(l string) bool {
		return strings.Contains(l, "run "+runID) && strings.Contains(l, "the let-go could not be written to the run's record")
	}) {
		t.Fatalf("the line says the let-go was not written: %q", *said)
	}
	if stages, _ := stagesOf(t, repo, runID); slices.Contains(stages, StageFFLetGo) {
		t.Fatalf("no mark was written: %q", stages)
	}
}

// stubStages has every stage of tm count its call and end the returned
// context, so a step of a lane stops after one stage; it returns that context
// and the count.
func stubStages(t *testing.T, tm *terminal) (context.Context, *int) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	n := 0
	for i := range tm.o.Stages {
		tm.o.Stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
			n++
			cancel()
			return Outcome{}, errors.New("a stage ran")
		}
	}
	return ctx, &n
}

// releasedMember adds member to runID's run as a member reserved at claimed,
// its reservation released on origin a minute later and fetched here.
func releasedMember(t *testing.T, repo *gittest.Repo, runID, member string, claimed time.Time) {
	t.Helper()
	for i, req := range []claim.Request{{Record: member, Footprint: []string{"notes"}}, {Record: member, Release: true}} {
		at := claimed.Add(time.Duration(i) * time.Minute)
		if _, err := claim.Reserve(repo.Root(), req, claim.Options{Now: func() time.Time { return at }}); err != nil {
			t.Fatal(err)
		}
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
	st.Bundle = append(st.Bundle, Member{Issue: member, Footprint: []string{"notes"}, ReservedAt: &at})
	if err := writeState(root, st); err != nil {
		t.Fatal(err)
	}
}

// takesNothingUp runs the start's take-up of what an interrupt left
// (takeEarlier) once the start has let runID go, and fails the test unless no
// reservation on origin moved, nothing was written to the run, no stage of it
// ran, and, where noted, the note leaving its hold to lapse still stands.
func takesNothingUp(t *testing.T, tm *terminal, repo *gittest.Repo, runID string, noted bool) {
	t.Helper()
	refs := reservationRefs(t, repo)
	before, _ := stagesOf(t, repo, runID)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ran := false
	stub := func(c Context, l *Lane) (Outcome, error) {
		ran = true
		cancel()
		return Outcome{}, errors.New("a stage of the run let go ran")
	}
	for i := range tm.o.Stages {
		tm.o.Stages[i].Run = stub
	}
	if ended, err := tm.takeEarlier(ctx); err != nil || ended != "" {
		t.Fatalf("the take-up goes on: %q %v", ended, err)
	}
	if got := reservationRefs(t, repo); got != refs {
		t.Fatalf("no reservation is pushed for the run let go:\n%s\nthen\n%s", refs, got)
	}
	if after, _ := stagesOf(t, repo, runID); ran || !slices.Equal(after, before) {
		t.Fatalf("the run let go is neither stepped nor written: ran %v, %q then %q", ran, before, after)
	}
	if !noted {
		return
	}
	snap, err := claim.View(repo.Root(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if h, ok := snap.Lookup(staleIssue); !ok || !claim.LeftToLapse(repo.Root(), staleIssue, h.Commit) {
		t.Fatalf("the note leaving the hold to lapse still stands: %+v %v", h, ok)
	}
}

// ffAtBoundary has origin move, runs two boundaries, and fails the test unless
// the checkout came up to origin's tip, no decline was said, and runID was
// said let go on exactly one line.
func ffAtBoundary(t *testing.T, tm *terminal, said *[]string, repo *gittest.Repo, bare, runID string) {
	t.Helper()
	tip := peerPushes(t, repo, bare)
	for range 2 {
		if ended, err := tm.boundaryFastForward(context.Background()); err != nil || ended != "" {
			t.Fatalf("the boundary goes on: %q %v\n%s", ended, err, strings.Join(*said, "\n"))
		}
	}
	headIs(t, repo, tip, "a run no driver has moved for days does not hold the boundary back")
	lines := strings.Join(*said, "\n")
	if strings.Contains(lines, "was not fast-forwarded") || strings.Contains(lines, "is in progress") {
		t.Fatalf("no decline is said over the run let go: %q", *said)
	}
	n := 0
	for _, l := range *said {
		if strings.Contains(l, "run "+runID) && strings.Contains(l, "lets it go") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("the run is said let go on one line, not %d: %q", n, *said)
	}
	if !slices.Contains(*said, movedLine(tip, 1)) {
		t.Fatalf("the boundary's fast-forward is said: %q", *said)
	}
}

// TestALaneSetAsideDeclinesTheBoundaryFastForward: a lane the drive set aside
// is a lane in progress, so once origin moves the boundaries after it decline
// the fast-forward, said once, naming its run, while the other lanes land.
func TestALaneSetAsideDeclinesTheBoundaryFastForward(t *testing.T) {
	w, o := newFFWorld(t)
	setAsideMinutes(t, w.terminalWorld, 30)
	recordGoneAtLand(t, w.terminalWorld, eligibleIssue)
	o.Stages = w.stages
	var at string
	w.onSay = func(s string) {
		if at == "" && strings.HasPrefix(s, "set aside ") {
			at = w.repo.Git("rev-parse", "HEAD")
			w.land(map[string]string{"landed.txt": "a\n"})
		}
	}
	res := w.run(o)
	if at == "" {
		t.Fatalf("no lane was set aside:\n%s", w.said())
	}
	s := setAsideOf(t, w.terminalWorld, res, drainRunOf(t, w.repo.Root(), eligibleIssue))
	headIs(t, w.repo, at, "a lane set aside declines the fast-forward")
	if w.count("was not fast-forwarded") != 1 || w.count("a lane of run "+s.Run+" is in progress") != 1 {
		t.Fatalf("the decline is said once, naming the run set aside:\n%s", w.said())
	}
}

// TestADirtyPathDeclinesTheBoundaryUntilThePersonCommitsIt: a file of the
// person's, dirty on a path origin's new commit changes, declines the
// boundary's fast-forward, said once, and the next lane opens; once the
// person has committed it and landed it, the next boundary fast-forwards.
func TestADirtyPathDeclinesTheBoundaryUntilThePersonCommitsIt(t *testing.T) {
	w, o := newFFWorld(t)
	w.repo.Write("notes.txt", "one\ntwo\nthree\nfour\nfive\nsix\n")
	w.repo.Commit("notes")
	w.repo.Git("push", "-q", "origin", "main")
	w.repo.Git("fetch", "-q", "origin")
	first := w.repo.Git("rev-parse", "HEAD")
	var tip string
	w.atLand(func(n int) {
		switch n {
		case 1:
			w.land(map[string]string{"notes.txt": "ONE\ntwo\nthree\nfour\nfive\nsix\n"})
			w.repo.Write("notes.txt", "one\ntwo\nthree\nfour\nfive\nSIX\n")
		case 2:
			w.repo.Git("commit", "-qam", "the person's notes")
			w.repo.Git("pull", "-q", "--rebase", "origin", "main")
			w.repo.Git("push", "-q", "origin", "main")
			tip = w.land(map[string]string{"landed.txt": "a\n"})
		}
	})
	w.run(o)
	lanes := w.lanesSeen()
	if len(lanes) != 3 {
		t.Fatalf("the next lane opens past a declined fast-forward: %v\n%s", lanes, w.said())
	}
	for _, h := range w.headsOf(lanes[1])[:1] {
		if h != first {
			t.Fatalf("a dirty path in the way declines the fast-forward: %v", w.headsOf(lanes[1]))
		}
	}
	if w.count("was not fast-forwarded") != 1 || w.count("notes.txt") != 1 {
		t.Fatalf("the decline is said once, naming the path:\n%s", w.said())
	}
	headIs(t, w.repo, tip, "once the person committed their file the next boundary fast-forwards")
	if got := ffRead(t, filepath.Join(w.repo.Root(), "notes.txt")); got != "ONE\ntwo\nthree\nfour\nfive\nSIX\n" {
		t.Fatalf("the person's change stands: %q", got)
	}
}

// TestABoundaryOverAChangeTheHoldReadsTakesTheNewHold (decision 3): over a
// commit of the default branch that changes a file in the in-tree hooks
// directory, or the in-tree attributes file the hold reads, the checkout
// moves, the hold is read again, and the next lane's hooked git runs under
// the new reading with no refusal: the new hook itself runs.
func TestABoundaryOverAChangeTheHoldReadsTakesTheNewHold(t *testing.T) {
	t.Run("a hook", func(t *testing.T) {
		w, o := newFFWorld(t)
		w.hooked(hookV1)
		mark := filepath.Join(t.TempDir(), "hook-v2-ran")
		var tip string
		var ran error
		lanes := 0
		w.atStage = func(c Context, _ *Lane, s Stage) {
			switch {
			case s == StageBrief && tip == "":
				tip = w.peerHook("#!/bin/sh\necho ran > '" + mark + "'\n")
			case s == StageValidate:
				if lanes++; lanes == 2 {
					_, ran = gitutil.LocalGit(w.repo.Root(), "hook", "run", "pre-commit")
				}
			}
		}
		w.run(o)
		if ran != nil {
			t.Fatalf("the next lane's hooked git runs with no refusal: %v", ran)
		}
		if _, err := os.Stat(mark); err != nil {
			t.Fatalf("the next lane's git ran the new hook: %v\n%s", err, w.said())
		}
		headIs(t, w.repo, tip, "the checkout moved over the hook's change")
	})
	t.Run("the attributes file", func(t *testing.T) {
		w, o := newFFWorld(t)
		w.repo.Write("held.attributes", "*.txt text\n")
		w.repo.Commit("attributes")
		w.repo.Git("config", "core.attributesFile", "held.attributes")
		w.repo.Git("push", "-q", "origin", "main")
		w.repo.Git("fetch", "-q", "origin")
		reads := countHoldReads(t, nil)
		var tip string
		var ran error
		lanes := 0
		w.atStage = func(c Context, _ *Lane, s Stage) {
			switch {
			case s == StageBrief && tip == "":
				tip = w.land(map[string]string{"held.attributes": "*.md text\n"})
			case s == StageValidate:
				if lanes++; lanes == 2 {
					_, ran = gitutil.LocalGit(w.repo.Root(), "rev-parse", "HEAD")
				}
			}
		}
		w.run(o)
		if ran != nil || *reads != 1 {
			t.Fatalf("the hold is read again once and the next lane's git runs: %d %v\n%s", *reads, ran, w.said())
		}
		headIs(t, w.repo, tip, "the checkout moved over the attributes file's change")
	})
}

// TestASettingChangedBeforeABoundaryKeepsTheDriveWaitingAtTheComparison: a
// setting of git's own configuration changed after a boundary that
// fast-forwarded stops the drive at the comparison that opens the next pass:
// it waits there, naming the setting, until its own end, and the
// fast-forward to the tip origin moved to since is never made
// (iss-2612131638030281; before it, the drive ended there refused).
func TestASettingChangedBeforeABoundaryKeepsTheDriveWaitingAtTheComparison(t *testing.T) {
	w, o := newFFWorld(t)
	var tip, later string
	reads := countHoldReads(t, nil)
	w.atLand(func(n int) {
		switch n {
		case 1:
			tip = w.land(map[string]string{"landed.txt": "a\n"})
		case 2:
			later = w.land(map[string]string{"later.txt": "b\n"})
			w.repo.Git("config", "filter.x.clean", "cat")
		}
	})
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if said := w.said(); err != nil || res.Ended != TerminalWaited || !strings.Contains(said, "what the drive holds changed since it started (filter.x.clean") {
		t.Fatalf("the drive waits at the comparison, naming the setting: %+v %v\n%s", res, err, said)
	}
	headIs(t, w.repo, tip, "the first boundary fast-forwarded and no later one did")
	if *reads != 1 || w.count(movedLine(later, 1)) != 0 {
		t.Fatalf("no fast-forward is made past the changed setting: %d\n%s", *reads, w.said())
	}
}

// TestAHookOutsideTheTreeThatDiffersAtTheNewReadingKeepsTheDriveWaiting: a
// hook outside the tree, which no commit of the default branch changes, that
// differs when the hold is read again is not taken: the drive keeps its old
// hold, says the checkout was fast-forwarded and what changed, and waits,
// opening no lane, until its own end (iss-2612131638030281; before it, the
// drive ended with the refusal of a held value that changed).
func TestAHookOutsideTheTreeThatDiffersAtTheNewReadingKeepsTheDriveWaiting(t *testing.T) {
	w, o := newFFWorld(t)
	outside := filepath.Join(t.TempDir(), "hooks")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	writeMode(t, filepath.Join(outside, "pre-commit"), hookV1, 0o755)
	w.repo.Git("config", "core.hooksPath", outside)
	var tip string
	w.once(StageBrief, func() { tip = w.land(map[string]string{"landed.txt": "a\n"}) })
	w.onSay = func(s string) {
		if strings.HasPrefix(s, "fast-forwarded this checkout") {
			writeMode(t, filepath.Join(outside, "pre-commit"), hookV2, 0o755)
		}
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	w.heldChangedAfterMove(res, err, tip, "pre-commit")
}

// heldChangedAfterMove fails the test unless the drive, once the boundary
// fast-forwarded the checkout to tip and found a held value changed beyond
// the move, kept its old hold and waited on the change, naming want, until
// its own end, with no refusal and no lane opened after it
// (iss-2612131638030281: a held change no longer ends the drive).
func (w *ffWorld) heldChangedAfterMove(res TerminalResult, err error, tip, want string) {
	w.t.Helper()
	said := w.said()
	if err != nil || res.Ended != TerminalWaited {
		w.t.Fatalf("the drive waits on the change until its own end: %+v %v\n%s", res, err, said)
	}
	for _, s := range []string{"once it fast-forwarded the checkout to " + tip[:12], "what the drive holds changed since it started", want, "the drive waits and looks again"} {
		if !strings.Contains(said, s) {
			w.t.Fatalf("the drive says %q:\n%s", s, said)
		}
	}
	if len(w.lanesSeen()) != 1 {
		w.t.Fatalf("no lane opens while the drive waits on the change: %v", w.lanesSeen())
	}
}

// TestAPathTheRangeExcusedStandsAsTheTipHoldsIt: a held file the range
// changed is taken into the new reading only with the tip's bytes there, so
// a write made to it between the merge and the new reading ends the drive
// with the refusal of a held value that changed: the in-tree attributes
// file the hold reads. Watched failing first: the drive ran its three lanes.
func TestAPathTheRangeExcusedStandsAsTheTipHoldsIt(t *testing.T) {
	t.Run("the in-tree attributes file", func(t *testing.T) {
		w, o := newFFWorld(t)
		w.repo.Write("held.attributes", "*.txt text\n")
		w.repo.Commit("attributes")
		w.repo.Git("config", "core.attributesFile", "held.attributes")
		w.repo.Git("push", "-q", "origin", "main")
		w.repo.Git("fetch", "-q", "origin")
		var tip string
		w.once(StageBrief, func() { tip = w.land(map[string]string{"held.attributes": "*.md text\n"}) })
		w.onSay = func(s string) {
			if strings.HasPrefix(s, "fast-forwarded this checkout") {
				w.repo.Write("held.attributes", "* text eol=crlf\n")
			}
		}
		res, err := RunTerminal(context.Background(), w.repo.Root(), o)
		w.heldChangedAfterMove(res, err, tip, "held.attributes")
	})
}

// TestALinkTheRangePointsElsewhereIsTakenOnlyWithWhereItPoints: a held
// attributes file that is a tracked link, which a commit of the default
// branch points at a file the repository does not track, ends the drive
// with the refusal of a held value that changed, naming that file: the range
// accounts for the link, not for what it now names. Watched failing first:
// the drive ran its three lanes.
func TestALinkTheRangePointsElsewhereIsTakenOnlyWithWhereItPoints(t *testing.T) {
	w, o := newFFWorld(t)
	w.repo.Write("tools/a.attrs", "*.txt text\n")
	if err := os.Symlink("a.attrs", filepath.Join(w.repo.Root(), "tools", "current.attrs")); err != nil {
		t.Fatal(err)
	}
	ignore, _ := os.ReadFile(filepath.Join(w.repo.Root(), ".gitignore"))
	w.repo.Write(".gitignore", string(ignore)+".cache/\n")
	w.repo.Commit("attributes behind a link")
	w.repo.Git("config", "core.attributesFile", "tools/current.attrs")
	w.repo.Git("push", "-q", "origin", "main")
	w.repo.Git("fetch", "-q", "origin")
	w.repo.Write(".cache/x.attrs", "* text eol=crlf\n")
	var tip string
	w.once(StageBrief, func() {
		other := filepath.Join(t.TempDir(), "other")
		w.repo.Git("clone", "-q", w.bare, other)
		peer := gittest.OpenRepo(t, other)
		link := filepath.Join(other, "tools", "current.attrs")
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("../.cache/x.attrs", link); err != nil {
			t.Fatal(err)
		}
		peer.Commit("the link points elsewhere")
		peer.Git("push", "-q", "origin", "main")
		tip = peer.Git("rev-parse", "main")
	})
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	w.heldChangedAfterMove(res, err, tip, ".cache/x.attrs")
}

// boundaryRefused fails the test unless err is the refusal of the hold read
// again once the boundary fast-forwarded the checkout to tip, naming each of
// want, with the checkout left there.
func boundaryRefused(t *testing.T, repo *gittest.Repo, ended string, err error, tip string, want ...string) {
	t.Helper()
	r := mustRefusal(t, err)
	for _, s := range append([]string{"once it fast-forwarded the checkout to " + tip[:12]}, want...) {
		if !strings.Contains(r.Reason, s) {
			t.Fatalf("the refusal names %q: %+v (ended %q)", s, r, ended)
		}
	}
	headIs(t, repo, tip, "the checkout stays fast-forwarded")
}

// TestAHookOutsideTheTreeIsNeverAccountedForByTheRange: an entry of a hooks
// directory outside the checkout that differs at the new reading ends the
// drive, though what it resolves to is a tracked file the range changed: one
// that links to such a file, and one pointed, between the merge and the new
// reading, at another such file the tip holds as it stands. Watched failing
// first: each boundary took the new reading.
func TestAHookOutsideTheTreeIsNeverAccountedForByTheRange(t *testing.T) {
	outsideHook := func(t *testing.T) (*gittest.Repo, string, string) {
		t.Helper()
		repo, bare, _ := hookedOrigin(t)
		for _, name := range []string{"a.sh", "b.sh"} {
			repo.Write("tools/"+name, hookV1)
			chmod(t, filepath.Join(repo.Root(), "tools", name), 0o755)
		}
		repo.Commit("the hooks' bodies")
		repo.Git("push", "-q", "origin", "main")
		outside := filepath.Join(t.TempDir(), "hooks")
		if err := os.MkdirAll(outside, 0o755); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(outside, "pre-commit")
		if err := os.Symlink(filepath.Join(repo.Root(), "tools", "a.sh"), link); err != nil {
			t.Fatal(err)
		}
		repo.Git("config", "core.hooksPath", outside)
		return repo, bare, link
	}
	t.Run("linked to a file the range changed", func(t *testing.T) {
		repo, bare, _ := outsideHook(t)
		tm, _ := boundaryTerminal(t, repo)
		tip := peerLands(t, repo, bare, map[string]string{"tools/a.sh": hookV2})
		ended, err := tm.boundaryFastForward(context.Background())
		boundaryRefused(t, repo, ended, err, tip, "what the drive holds changed since it started", "pre-commit")
	})
	t.Run("pointed at another file the range changed", func(t *testing.T) {
		repo, bare, link := outsideHook(t)
		tm, _ := boundaryTerminal(t, repo)
		countHoldReads(t, func(int) error {
			if err := os.Remove(link); err != nil {
				return err
			}
			return os.Symlink(filepath.Join(repo.Root(), "tools", "b.sh"), link)
		})
		tip := peerLands(t, repo, bare, map[string]string{"tools/b.sh": hookV2})
		ended, err := tm.boundaryFastForward(context.Background())
		boundaryRefused(t, repo, ended, err, tip, "what the drive holds changed since it started", "pre-commit")
	})
}

// attrsWorld is a repository whose held attributes file is the link at
// link, written inside the tree, pointing at tools/a.attrs; tools/a.attrs
// and tools/b.attrs are tracked.
func attrsWorld(t *testing.T, link string, tracked bool) (*gittest.Repo, string) {
	t.Helper()
	repo, bare, _ := hookedOrigin(t)
	repo.Write("tools/a.attrs", "*.txt text\n")
	repo.Write("tools/b.attrs", "*.md text\n")
	if !tracked {
		ignore, _ := os.ReadFile(filepath.Join(repo.Root(), ".gitignore"))
		repo.Write(".gitignore", string(ignore)+path.Dir(link)+"/\n")
	}
	at := filepath.Join(repo.Root(), filepath.FromSlash(link))
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	target, err := filepath.Rel(filepath.Dir(at), filepath.Join(repo.Root(), "tools", "a.attrs"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, at); err != nil {
		t.Fatal(err)
	}
	repo.Commit("attributes behind a link")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("config", "core.attributesFile", link)
	return repo, bare
}

// TestALinkTheRangeDoesNotChangeIsTakenOnlyAsTheTipHoldsIt: an in-tree link
// the hold reads, which the range does not change, pointed between the merge
// and the new reading at another file the range changed, ends the drive,
// tracked or not. Watched failing first: each boundary took the new reading.
func TestALinkTheRangeDoesNotChangeIsTakenOnlyAsTheTipHoldsIt(t *testing.T) {
	for _, c := range []struct {
		name, link string
		tracked    bool
	}{
		{"tracked", "tools/current.attrs", true},
		{"untracked, in an ignored directory", ".cache/current.attrs", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo, bare := attrsWorld(t, c.link, c.tracked)
			tm, _ := boundaryTerminal(t, repo)
			at := filepath.Join(repo.Root(), filepath.FromSlash(c.link))
			countHoldReads(t, func(int) error {
				target, err := filepath.Rel(filepath.Dir(at), filepath.Join(repo.Root(), "tools", "b.attrs"))
				if err != nil {
					return err
				}
				if err := os.Remove(at); err != nil {
					return err
				}
				return os.Symlink(target, at)
			})
			tip := peerLands(t, repo, bare, map[string]string{"tools/a.attrs": "*.txt -text\n", "tools/b.attrs": "*.md -text\n"})
			ended, err := tm.boundaryFastForward(context.Background())
			boundaryRefused(t, repo, ended, err, tip, "what the drive holds changed since it started", c.link)
		})
	}
}

// TestTheNewReadingIsComparedByTheBytesItHashed: other bytes standing at a
// held file the range changed while the hold is read again, and the tip's
// bytes back there before anything else looks, end the drive: the reading's
// own record is what is compared with the tip's. Watched failing with that
// comparison taken out; no run fails first on the status read it replaced,
// whose window lay inside git's own read (dcn-2611292224309185).
func TestTheNewReadingIsComparedByTheBytesItHashed(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	repo.Write("held.attributes", "*.txt text\n")
	repo.Commit("an attributes file in the tree")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("config", "core.attributesFile", "held.attributes")
	tm, _ := boundaryTerminal(t, repo)
	const tips = "*.md text\n"
	file := filepath.Join(repo.Root(), "held.attributes")
	was := heldReadAgain
	t.Cleanup(func() { heldReadAgain = was })
	heldReadAgain = func(root, salt string) (*remoteIdentity, error) {
		if err := os.WriteFile(file, []byte("* text eol=crlf\n"), 0o644); err != nil {
			return nil, err
		}
		id, err := was(root, salt)
		if werr := os.WriteFile(file, []byte(tips), 0o644); werr != nil {
			return nil, werr
		}
		return id, err
	}
	tip := peerLands(t, repo, bare, map[string]string{"held.attributes": tips})
	ended, err := tm.boundaryFastForward(context.Background())
	boundaryRefused(t, repo, ended, err, tip, "what the drive holds changed since it started", "held.attributes")
}

// TestAParkedRunRecordsOnlyWhatTheTipHolds: other bytes standing at an
// in-tree hook file the range changed while a parked run's configuration is
// read again, and the tip's bytes back there afterwards, are not what the
// run records: once they stand there again, its next step is refused over
// that file. Watched failing first: the run's next step passed.
func TestAParkedRunRecordsOnlyWhatTheTipHolds(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	runID := runOnDisk(t, repo, "iss-2611290000000001", parkedLane())
	for i := range 2 {
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the tripwire before the boundary, call %d: %v", i, err)
		}
	}
	tm, said := boundaryTerminal(t, repo)
	const tips, planted = "shared=2\n", "planted=1\n"
	file := filepath.Join(repo.Root(), ".githooks", "lib", "common.sh")
	was := parkedFingerprint
	t.Cleanup(func() { parkedFingerprint = was })
	parkedFingerprint = func(root string, lanes []laneDir, salt string, now time.Time) (configFingerprint, error) {
		if err := os.WriteFile(file, []byte(planted), 0o644); err != nil {
			return configFingerprint{}, err
		}
		fp, err := was(root, lanes, salt, now)
		if werr := os.WriteFile(file, []byte(tips), 0o644); werr != nil {
			return configFingerprint{}, werr
		}
		return fp, err
	}
	tip := peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": tips})
	if ended, err := tm.boundaryFastForward(context.Background()); err != nil || ended != "" {
		t.Fatalf("the boundary: %q %v", ended, err)
	}
	headIs(t, repo, tip, "moved")
	if err := os.WriteFile(file, []byte(planted), 0o644); err != nil {
		t.Fatal(err)
	}
	r := mustRefusal(t, configTripwire(repo.Root(), runID))
	if !strings.Contains(r.Reason, "common.sh") {
		t.Fatalf("the parked run's next step is refused over the hook file: %+v\n%s", r, strings.Join(*said, "\n"))
	}
}

// TestEachParkedRunIsBroughtUpOnItsOwn: of two runs parked on their pull
// requests, one whose recorded configuration cannot be read is named on the
// line the drive says, and the other is still brought up to the boundary's
// fast-forward. Watched failing first: the second run's next step was
// refused over the hook file.
func TestEachParkedRunIsBroughtUpOnItsOwn(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	for _, issue := range []string{"iss-2611290000000003", "iss-2611290000000004"} {
		id := runOnDisk(t, repo, issue, parkedLane())
		for range 2 {
			if err := configTripwire(repo.Root(), id); err != nil {
				t.Fatal(err)
			}
		}
	}
	runs, err := Runs(repo.Root())
	if err != nil || len(runs) != 2 {
		t.Fatalf("two runs: %d %v", len(runs), err)
	}
	first, second := runs[0].RunID, runs[1].RunID
	if err := os.WriteFile(filepath.Join(repo.Root(), filepath.FromSlash(fingerprintRel(first))), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	tm, said := boundaryTerminal(t, repo)
	peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": "shared=2\n"})
	if ended, err := tm.boundaryFastForward(context.Background()); err != nil || ended != "" {
		t.Fatalf("the boundary: %q %v", ended, err)
	}
	if err := configTripwire(repo.Root(), second); err != nil {
		t.Fatalf("the second parked run's next step: %v\n%s", err, strings.Join(*said, "\n"))
	}
	if !slices.ContainsFunc(*said, func(l string) bool { return strings.Contains(l, "was not brought up") && strings.Contains(l, first) }) {
		t.Fatalf("the run that could not be brought up is named:\n%s", strings.Join(*said, "\n"))
	}
}

// TestAParkedRunIsNotBroughtUpOverBytesTheTipDoesNotHold: rebaseParked,
// called once the boundary's hold is taken, with other bytes at the hook
// file the range changed, records nothing for that file and names it, and
// the run's next step is still refused over it.
func TestAParkedRunIsNotBroughtUpOverBytesTheTipDoesNotHold(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	runID := runOnDisk(t, repo, "iss-2611290000000001", parkedLane())
	for i := range 2 {
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the tripwire before the boundary, call %d: %v", i, err)
		}
	}
	from := repo.Git("rev-parse", "HEAD")
	tip := peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": "shared=2\n"})
	repo.Git("fetch", "-q", "origin")
	repo.Git("merge", "-q", "--ff-only", tip)
	if err := os.WriteFile(filepath.Join(repo.Root(), ".githooks", "lib", "common.sh"), []byte("planted=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := rebaseParked(repo.Root(), startTip{branch: "main", tip: tip, origin: true}, from)
	if err == nil || !strings.Contains(err.Error(), "common.sh") || !strings.Contains(err.Error(), runID) {
		t.Fatalf("the file is named, with the run: %v", err)
	}
	r := mustRefusal(t, configTripwire(repo.Root(), runID))
	if !strings.Contains(r.Reason, "common.sh") {
		t.Fatalf("the run's next step is refused over the file: %+v", r)
	}
}

// TestAParkedRunKeepsAnEntryTheTipHoldsNothingAtWhileAFileStandsThere:
// rebaseParked, called once a fast-forward removed an in-tree hook file the
// run recorded, with other bytes written back at that path, records nothing
// for it and names it, and the run's next step is refused over it as a file
// that changed, never as one added. Watched failing first: the entry was
// dropped, nothing was named, and the next step called the file added.
func TestAParkedRunKeepsAnEntryTheTipHoldsNothingAtWhileAFileStandsThere(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	repo.Write(".githooks/lib/old.sh", "old=1\n")
	repo.Commit("a hook file the default branch later removes")
	repo.Git("push", "-q", "origin", "main")
	runID := runOnDisk(t, repo, "iss-2611290000000001", parkedLane())
	for i := range 2 {
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the tripwire before the boundary, call %d: %v", i, err)
		}
	}
	from := repo.Git("rev-parse", "HEAD")
	other := filepath.Join(t.TempDir(), "other")
	repo.Git("clone", "-q", bare, other)
	peer := gittest.OpenRepo(t, other)
	peer.Git("rm", "-q", ".githooks/lib/old.sh")
	peer.Git("commit", "-q", "-m", "remove a hook file")
	peer.Git("push", "-q", "origin", "main")
	tip := peer.Git("rev-parse", "main")
	repo.Git("fetch", "-q", "origin")
	repo.Git("merge", "-q", "--ff-only", tip)
	old := filepath.Join(repo.Root(), ".githooks", "lib", "old.sh")
	if err := os.WriteFile(old, []byte("planted=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := rebaseParked(repo.Root(), startTip{branch: "main", tip: tip, origin: true}, from)
	if err == nil || !strings.Contains(err.Error(), "old.sh (not the tip's)") || !strings.Contains(err.Error(), runID) {
		t.Fatalf("the file is named, with the run: %v", err)
	}
	r := mustRefusal(t, configTripwire(repo.Root(), runID))
	if !strings.Contains(r.Reason, "old.sh") || strings.Contains(r.Reason, "old.sh (added)") {
		t.Fatalf("the run's next step is refused over the file as one that changed: %+v", r)
	}
}

// TestOnlyARunParkedOnItsPullRequestIsBroughtUp: rebaseParked leaves the
// configuration a run not parked on its pull request recorded as it was, so
// that run's next step is still refused over the hook file the range
// changed. Watched failing with the confinement to parked runs taken out:
// the run in progress was brought up and its next step passed.
func TestOnlyARunParkedOnItsPullRequestIsBroughtUp(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	runID := runOnDisk(t, repo, "iss-2611290000000001", Lane{ID: "lane-1", Stage: StageImplement})
	for i := range 2 {
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the tripwire before the fast-forward, call %d: %v", i, err)
		}
	}
	from := repo.Git("rev-parse", "HEAD")
	tip := peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": "shared=2\n"})
	repo.Git("fetch", "-q", "origin")
	repo.Git("merge", "-q", "--ff-only", tip)
	if err := rebaseParked(repo.Root(), startTip{branch: "main", tip: tip, origin: true}, from); err != nil {
		t.Fatalf("no parked run, nothing to name: %v", err)
	}
	r := mustRefusal(t, configTripwire(repo.Root(), runID))
	if !strings.Contains(r.Reason, "common.sh") {
		t.Fatalf("the run in progress is refused over the hook file: %+v", r)
	}
}

// linkedDirOrigin is hookedOrigin with the tracked file shared/x.sh reached
// from the hooks directory through the tracked link .githooks/shared, which
// points at the tracked directory shared/.
func linkedDirOrigin(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	repo, bare, _ := hookedOrigin(t)
	repo.Write("shared/x.sh", "x=1\n")
	if err := os.Symlink("../shared", filepath.Join(repo.Root(), ".githooks", "shared")); err != nil {
		t.Fatal(err)
	}
	repo.Commit("a hooks link to a tracked directory")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
	return repo, bare
}

// TestAHooksEntryUnderALinkToATrackedDirectoryIsTakenAsTheTipHoldsIt: an
// entry of the hooks directory recorded under a tracked link to a tracked
// directory, whose file the range changed, is proved through that link as
// the tip holds it: the boundary takes the new reading and the drive's hold
// holds after it, a run parked on its pull request is brought up to the
// start's fast-forward and its next step passes, and other bytes at the file
// still end the drive. Watched failing first: the boundary ended the drive
// naming .githooks/shared/x.sh as not the tip's, and the parked run's next
// step was refused over it as an added file.
func TestAHooksEntryUnderALinkToATrackedDirectoryIsTakenAsTheTipHoldsIt(t *testing.T) {
	t.Run("at a boundary", func(t *testing.T) {
		repo, bare := linkedDirOrigin(t)
		tm, said := boundaryTerminal(t, repo)
		tip := peerLands(t, repo, bare, map[string]string{"shared/x.sh": "x=2\n"})
		if ended, err := tm.boundaryFastForward(context.Background()); err != nil || ended != "" {
			t.Fatalf("the boundary takes the new reading: %q %v\n%s", ended, err, strings.Join(*said, "\n"))
		}
		headIs(t, repo, tip, "moved")
		if err := heldBeforeGit(repo.Root(), tm.o.Options.remote); err != nil {
			t.Fatalf("the drive's hold after the boundary: %v", err)
		}
	})
	t.Run("other bytes there at a boundary", func(t *testing.T) {
		repo, bare := linkedDirOrigin(t)
		tm, _ := boundaryTerminal(t, repo)
		countHoldReads(t, func(int) error {
			return os.WriteFile(filepath.Join(repo.Root(), "shared", "x.sh"), []byte("planted=1\n"), 0o644)
		})
		tip := peerLands(t, repo, bare, map[string]string{"shared/x.sh": "x=2\n"})
		ended, err := tm.boundaryFastForward(context.Background())
		boundaryRefused(t, repo, ended, err, tip, "what the drive holds changed since it started", "x.sh")
	})
	t.Run("a parked run at the start", func(t *testing.T) {
		repo, bare := linkedDirOrigin(t)
		runID := runOnDisk(t, repo, "iss-2611290000000001", parkedLane())
		for i := range 2 {
			if err := configTripwire(repo.Root(), runID); err != nil {
				t.Fatalf("the tripwire before the start, call %d: %v", i, err)
			}
		}
		tip := peerLands(t, repo, bare, map[string]string{"shared/x.sh": "x=2\n"})
		said := &[]string{}
		tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Say: sayInto(said)})
		if _, err := tm.startHold(); err != nil {
			t.Fatal(err)
		}
		headIs(t, repo, tip, "the start moved")
		if slices.ContainsFunc(*said, func(l string) bool { return strings.Contains(l, "was not brought up") }) {
			t.Fatalf("the parked run is brought up:\n%s", strings.Join(*said, "\n"))
		}
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the parked run's next step: %v\n%s", err, strings.Join(*said, "\n"))
		}
	})
}

// TestAnIndexEntryStatusPassesOverIsNotTheTips: a held file the range
// changed whose index entry is marked, after the merge, so that git status
// passes over it, with other bytes written there, is not taken as the tip's.
// Watched failing first: the boundary took the new reading.
func TestAnIndexEntryStatusPassesOverIsNotTheTips(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	repo.Write("held.attributes", "*.txt text\n")
	repo.Commit("an attributes file in the tree")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("config", "core.attributesFile", "held.attributes")
	tm, _ := boundaryTerminal(t, repo)
	countHoldReads(t, func(int) error {
		repo.Git("update-index", "--assume-unchanged", "held.attributes")
		return os.WriteFile(filepath.Join(repo.Root(), "held.attributes"), []byte("* text eol=crlf\n"), 0o644)
	})
	tip := peerLands(t, repo, bare, map[string]string{"held.attributes": "*.md text\n"})
	ended, err := tm.boundaryFastForward(context.Background())
	boundaryRefused(t, repo, ended, err, tip, "what the drive holds changed since it started", "held.attributes")
}

// TestAHookFileTheRangeChangedIsTakenOnlyAsTheTipHoldsIt: other bytes at an
// in-tree hook file the range changed, written before the new reading, end
// the drive.
func TestAHookFileTheRangeChangedIsTakenOnlyAsTheTipHoldsIt(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	tm, _ := boundaryTerminal(t, repo)
	countHoldReads(t, func(int) error {
		return os.WriteFile(filepath.Join(repo.Root(), ".githooks", "lib", "common.sh"), []byte("planted=1\n"), 0o644)
	})
	tip := peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": "shared=2\n"})
	ended, err := tm.boundaryFastForward(context.Background())
	boundaryRefused(t, repo, ended, err, tip, "common.sh")
}

// TestTheNewReadingProvesTheCheckoutsHooksAgainstTheTip: an in-tree hook
// file the range changed, put back between the merge and the new reading to
// the bytes it held before the merge, reads equal to the hold, so nothing
// differs and nothing is excused for provedAsTip to prove; it still ends the
// drive, since the in-tree hooks are proved against the tip's tree
// (proveCheckoutHooks). Watched failing with that proof left out of the new
// reading: the boundary took the stale hook.
func TestTheNewReadingProvesTheCheckoutsHooksAgainstTheTip(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	tm, _ := boundaryTerminal(t, repo)
	countHoldReads(t, func(int) error {
		return os.WriteFile(filepath.Join(repo.Root(), ".githooks", "lib", "common.sh"), []byte("shared=1\n"), 0o644)
	})
	tip := peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": "shared=2\n"})
	ended, err := tm.boundaryFastForward(context.Background())
	boundaryRefused(t, repo, ended, err, tip, "common.sh")
}

// TestASettingSetBeforeTheNewReadingEndsTheDrive: a held setting set between
// the merge and the new reading is no change the range accounts for, and
// ends the drive. Watched failing with the settings left out of the new
// reading's comparison.
func TestASettingSetBeforeTheNewReadingEndsTheDrive(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	tm, _ := boundaryTerminal(t, repo)
	countHoldReads(t, func(int) error {
		repo.Git("config", "filter.x.clean", "cat")
		return nil
	})
	tip := peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": "shared=2\n"})
	ended, err := tm.boundaryFastForward(context.Background())
	boundaryRefused(t, repo, ended, err, tip, "what the drive holds changed since it started", "filter.x.clean")
}

// TestAHookLinkedToAFileTheRangeChangedIsTakenIn: a hook that links to
// another hook file the range changed differs at the new reading by what it
// resolves to, which the range accounts for: the boundary takes the new
// reading and the drive's hold holds after it.
func TestAHookLinkedToAFileTheRangeChangedIsTakenIn(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	tm, said := boundaryTerminal(t, repo)
	other := filepath.Join(t.TempDir(), "other")
	repo.Git("clone", "-q", bare, other)
	peer := gittest.OpenRepo(t, other)
	writeMode(t, filepath.Join(other, ".githooks", "pre-commit"), hookV2, 0o755)
	peer.Commit("the hook a link names")
	peer.Git("push", "-q", "origin", "main")
	tip := peer.Git("rev-parse", "main")
	if ended, err := tm.boundaryFastForward(context.Background()); err != nil || ended != "" {
		t.Fatalf("the boundary takes the new reading: %q %v\n%s", ended, err, strings.Join(*said, "\n"))
	}
	headIs(t, repo, tip, "moved")
	if err := heldBeforeGit(repo.Root(), tm.o.Options.remote); err != nil {
		t.Fatalf("the drive's hold after the boundary: %v", err)
	}
}

// parkedLane is a lane parked on its pull request, its merge armed.
func parkedLane() Lane {
	return Lane{ID: "lane-1", Stage: StageLand, PR: 7, Landing: &Landing{Merge: "queue", Armed: true, Pushed: strings.Repeat("a", 40)}}
}

// TestARunParkedOnItsPullRequestKeepsItsTripwireOverTheBoundary: a boundary's
// fast-forward over a change to an in-tree hook file brings the configuration
// a run parked on its pull request recorded up to the files the range
// changed, so its next step is not refused over them, and the start's
// fast-forward does the same; anything else that changed since it recorded
// is still refused. Watched failing first: the parked run's next step was
// refused over the hook file.
func TestARunParkedOnItsPullRequestKeepsItsTripwireOverTheBoundary(t *testing.T) {
	const issue = "iss-2611290000000001"
	parked := func(t *testing.T) (*gittest.Repo, string, string) {
		t.Helper()
		repo, bare, _ := hookedOrigin(t)
		runID := runOnDisk(t, repo, issue, parkedLane())
		for i := range 2 {
			if err := configTripwire(repo.Root(), runID); err != nil {
				t.Fatalf("the tripwire before the boundary, call %d: %v", i, err)
			}
		}
		return repo, bare, runID
	}
	boundary := func(t *testing.T, repo *gittest.Repo, bare string) {
		t.Helper()
		tm, said := boundaryTerminal(t, repo)
		tip := peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": "shared=2\n"})
		if ended, err := tm.boundaryFastForward(context.Background()); err != nil || ended != "" {
			t.Fatalf("the boundary: %q %v", ended, err)
		}
		headIs(t, repo, tip, "moved")
		if slices.ContainsFunc(*said, func(l string) bool { return strings.Contains(l, "was not brought up") }) {
			t.Fatalf("the parked run's configuration is brought up to the fast-forward:\n%s", strings.Join(*said, "\n"))
		}
	}
	t.Run("the files the range changed", func(t *testing.T) {
		repo, bare, runID := parked(t)
		boundary(t, repo, bare)
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the parked run's next step: %v", err)
		}
	})
	t.Run("at the start's fast-forward", func(t *testing.T) {
		repo, bare, runID := parked(t)
		tip := peerLands(t, repo, bare, map[string]string{".githooks/lib/common.sh": "shared=2\n"})
		said := &[]string{}
		tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Say: sayInto(said)})
		if _, err := tm.startHold(); err != nil {
			t.Fatal(err)
		}
		headIs(t, repo, tip, "the start moved")
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the parked run's next step: %v\n%s", err, strings.Join(*said, "\n"))
		}
	})
	t.Run("nor info/attributes, which no range changes", func(t *testing.T) {
		repo, bare, runID := parked(t)
		info := filepath.Join(repo.Root(), ".git", "info")
		if err := os.MkdirAll(info, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(info, "attributes"), []byte("* text\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		boundary(t, repo, bare)
		r := mustRefusal(t, configTripwire(repo.Root(), runID))
		if !strings.Contains(r.Reason, "attributes") || strings.Contains(r.Reason, "common.sh") {
			t.Fatalf("the parked run's next step is refused over info/attributes alone: %+v", r)
		}
	})
	// A hook file the range does not change, put back as the tip holds it
	// before the drive starts, is brought up by the start itself, which
	// brings every run it holds up to the tip it proved (rebaseHeld,
	// iss-2612131638030281), so the run is not refused over it.
	t.Run("a hook file the range does not change, as the start proved it", func(t *testing.T) {
		repo, bare, _ := hookedOrigin(t)
		hook := filepath.Join(repo.Root(), ".githooks", "pre-commit")
		writeMode(t, hook, "#!/bin/sh\n# as the run recorded it\nexit 0\n", 0o755)
		runID := runOnDisk(t, repo, issue, parkedLane())
		for i := range 2 {
			if err := configTripwire(repo.Root(), runID); err != nil {
				t.Fatalf("the tripwire before the boundary, call %d: %v", i, err)
			}
		}
		repo.Git("checkout", "--", ".githooks/pre-commit")
		boundary(t, repo, bare)
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the parked run's next step: %v", err)
		}
	})
	t.Run("and nothing else", func(t *testing.T) {
		repo, bare, runID := parked(t)
		repo.Git("config", "core.editor", "true")
		boundary(t, repo, bare)
		r := mustRefusal(t, configTripwire(repo.Root(), runID))
		if !strings.Contains(r.Reason, "core.editor") || strings.Contains(r.Reason, "common.sh") {
			t.Fatalf("the parked run's next step is refused over the setting alone: %+v", r)
		}
	})
}

// TestAHoldThatCannotBeReadAgain: a reading that waits waits as the start's
// does and is made again, and the drive goes on; one that refuses ends the
// drive, saying the checkout was fast-forwarded.
func TestAHoldThatCannotBeReadAgain(t *testing.T) {
	t.Run("waits", func(t *testing.T) {
		w, o := newFFWorld(t)
		reads := countHoldReads(t, func(n int) error {
			if n == 1 {
				return contend(string(StageConfig), "", "", "a read the hold depends on is busy", "wait")
			}
			return nil
		})
		var tip string
		w.once(StageBrief, func() { tip = w.land(map[string]string{"landed.txt": "a\n"}) })
		w.run(o)
		if *reads != 2 || !slices.Contains(w.sleeps, TerminalWaitFloor) {
			t.Fatalf("the reading waits at the floor and is made again: %d %v\n%s", *reads, w.sleeps, w.said())
		}
		if len(w.lanesSeen()) != 3 {
			t.Fatalf("the drive goes on: %v\n%s", w.lanesSeen(), w.said())
		}
		headIs(t, w.repo, tip, "the checkout moved")
	})
	t.Run("refuses", func(t *testing.T) {
		w, o := newFFWorld(t)
		w.hooked(hookV1)
		many := map[string]string{}
		for i := range maxHookEntries + 1 {
			many[fmt.Sprintf(".githooks/many/h%04d", i)] = "x\n"
		}
		var tip string
		w.once(StageBrief, func() { tip = w.land(many) })
		_, err := RunTerminal(context.Background(), w.repo.Root(), o)
		r := mustRefusal(t, err)
		if !strings.Contains(r.Reason, "hooks directory holds more than") || !strings.Contains(r.Remedy, "the drive had fast-forwarded the checkout to "+tip[:12]) || strings.Contains(r.Remedy, "nothing was made") {
			t.Fatalf("the refusal ends the drive, saying the checkout moved: %+v\n%s", r, w.said())
		}
	})
}

// TestAnAskWhileTheHoldWaitsToBeReadAgainEndsTheDrive: with the stop after the
// lane asked and no lane in hand, a hold read that would wait is not made again
// with no wait between the readings: the drive ends after its lane.
func TestAnAskWhileTheHoldWaitsToBeReadAgainEndsTheDrive(t *testing.T) {
	w, o := newFFWorld(t)
	ask := NewAfterLane()
	o.AfterLane = ask
	reads := countHoldReads(t, func(n int) error {
		if n == 1 {
			if _, _, err := ask.Ask(AfterLaneKeys, w.clock.now()); err != nil {
				t.Error(err)
			}
		}
		if n < 8 { // ends a drive that goes on reading, so the test fails rather than hangs
			return contend(string(StageConfig), "", "", "a read the hold depends on is busy", "wait")
		}
		return nil
	})
	w.once(StageBrief, func() { w.land(map[string]string{"landed.txt": "a\n"}) })

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalAfterLane || *reads != 1 || len(w.lanesSeen()) != 1 {
		t.Fatalf("the drive ends after its one lane, reading once: ended %q, %d reads, lanes %v\n%s",
			res.Ended, *reads, w.lanesSeen(), w.said())
	}
}

// TestNoAgentStartsBetweenTheComparisonAndTheNewReading: the agents started
// when the boundary asks origin, after the pass's comparison, are those
// started when the hold is read again after the fast-forward.
func TestNoAgentStartsBetweenTheComparisonAndTheNewReading(t *testing.T) {
	w, o := newFFWorld(t)
	asked, askedThen := -1, -1
	was := remoteHeadTip
	t.Cleanup(func() { remoteHeadTip = was })
	landed := false
	remoteHeadTip = func(ctx context.Context, git func(context.Context, string, ...string) (string, error), root, remote string) (string, string, error) {
		if landed {
			asked = w.launches(t)
		}
		return was(ctx, git, root, remote)
	}
	read := -1
	reads := countHoldReads(t, func(int) error {
		read, askedThen = w.launches(t), asked
		return nil
	})
	w.atLand(func(n int) {
		if n == 1 {
			w.land(map[string]string{"landed.txt": "a\n"})
			landed = true
		}
	})
	w.run(o)
	if *reads != 1 || askedThen < 0 || askedThen != read {
		t.Fatalf("no agent starts between the ask and the new reading: %d asked at %d launches, read at %d", *reads, askedThen, read)
	}
}

// TestADriveWhoseHandBacksWriteNothingFastForwardsAtTheBoundary: with the
// drive's records kept outside the checkout (step 3), an issue handed back
// leaves nothing in the checkout's way, so the boundary after it, origin
// having moved, fast-forwards with nothing declined: the lab's F-19 undone.
func TestADriveWhoseHandBacksWriteNothingFastForwardsAtTheBoundary(t *testing.T) {
	w, o := newFFWorld(t, "yes")
	o.Drain.RecordsOutside = true
	status := func() string {
		var keep []string
		for _, l := range strings.Split(w.repo.Git("status", "--porcelain", "--untracked-files=all"), "\n") {
			if l != "" && !strings.Contains(l, ".abcd/.work.local") {
				keep = append(keep, l)
			}
		}
		return strings.Join(keep, "\n")
	}
	before := status()
	var tips []string
	w.onSay = func(s string) {
		if strings.HasPrefix(s, "handed back: ") {
			tips = append(tips, w.land(map[string]string{fmt.Sprintf("landed-%d.txt", len(tips)): "a\n"}))
		}
	}
	w.run(o)
	if len(tips) != 1 || len(w.lanesSeen()) != 2 {
		t.Fatalf("one issue is handed back and two lanes run: %d %v\n%s", len(tips), w.lanesSeen(), w.said())
	}
	if w.count("was not fast-forwarded") != 0 || w.count(movedLine(tips[0], 1)) != 1 {
		t.Fatalf("the boundary after the hand-back fast-forwards to origin's tip, nothing in its way:\n%s", w.said())
	}
	headIs(t, w.repo, tips[0], "the checkout ends at origin's tip")
	if got := status(); got != before {
		t.Fatalf("the hand-backs wrote nothing in the checkout: %q, was %q", got, before)
	}
}

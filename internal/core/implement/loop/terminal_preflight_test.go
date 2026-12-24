//go:build unix

package loop

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
)

// oneLane is a world held to one issue's lane.
func oneLane(t *testing.T, w *terminalWorld) TerminalOptions {
	t.Helper()
	o := w.options(t)
	o.MaxLanes = 1
	o.Drain.Skip, o.Drain.SkipReason = []string{secondIssue, thirdIssue}, "the one lane's alone"
	w.guardSleeps(t, &o)
	return o
}

// TestAFailingPreflightGoesToTheStuckCheck: a preflight that fails is the lane's
// refusal, not an outage: it reaches the stuck check within minutes, and the
// ledger goes on.
func TestAFailingPreflightGoesToTheStuckCheck(t *testing.T) {
	w := newTerminalWorld(t)
	w.noReceipt = true
	w.preflight = errors.New("exit status 2")
	o := oneLane(t, w)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if res.Ended == TerminalOutage {
		t.Fatalf("a failing preflight is no outage: %+v", res)
	}
	st, _, _ := readDrain(w.repo.Root())
	if len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck {
		t.Fatalf("the lane is handed back as stuck: %+v\n%s", st.HandBacks, strings.Join(w.lines, "\n"))
	}
	if got := slept(w.sleeps); got > 5*time.Minute {
		t.Fatalf("the ledger waits %v on one failing preflight", got)
	}
}

// standInLanding is a drive of one lane whose land stage stands in for the
// real one: a records commit made at once, a wait for the receipt until a
// failure is noted, and the fix round taken as done once one is. The
// preflight writes said to its output and ends with perr. It returns the
// failure noted, if any, and the drive's world.
func standInLanding(t *testing.T, said string, perr func() error) (*PreflightFailure, *terminalWorld) {
	t.Helper()
	w := newTerminalWorld(t)
	// The landing reads the lane's branch at its head, as the worktree stage
	// of a real run leaves it.
	w.repo.Git("branch", "build/lane-1", w.head)
	o := oneLane(t, w)
	o.Preflight = func(_ context.Context, checkout, _ string, log io.Writer) error {
		w.preflights = append(w.preflights, checkout)
		if _, err := io.WriteString(log, said+"\n"); err != nil {
			return err
		}
		return perr()
	}
	var noted *PreflightFailure
	stages := slices.Clone(o.Stages)
	for i := range stages {
		if stages[i].Name != StageLand {
			continue
		}
		stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
			switch {
			case l.Landing == nil:
				l.Landing = &Landing{RecordsDone: true, Records: l.HeadSHA}
				return Outcome{Stay: true, Note: "records committed"}, nil
			case l.Landing.PreflightFailed != nil:
				f := *l.Landing.PreflightFailed
				noted = &f
				return Outcome{Note: "the fix round stands in as done"}, nil
			}
			r := contend(string(StageLand), "", l.ID, "no preflight receipt names the lane's head", "run the preflight")
			r.checkWait = c.Now
			return Outcome{}, r
		}
	}
	o.Stages = stages
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	return noted, w
}

// makeFailed is the error a started preflight's program returns when make's
// own recipe failed: a real exit of make with its failure status, 2, which the
// drive's preflight hands on as a PreflightRunFailed.
func makeFailed(t *testing.T) error {
	t.Helper()
	err := exec.Command("make", "-s", "-f", os.DevNull, "no-such-target").Run()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 2 {
		t.Fatalf("premise: make exits 2 on a missing target: %v", err)
	}
	return err
}

// TestAFailingPreflightAtTheLandingHeadIsNotedForAFixRound is
// iss-2612090850190295 on a drive: its own preflight failing at a landing head
// whose records commit is made is noted with the preflight's output, and the
// lane is stepped again at once, so the landing opens its fix round, rather
// than the failure counting toward the stuck check.
func TestAFailingPreflightAtTheLandingHeadIsNotedForAFixRound(t *testing.T) {
	const said = "--- FAIL: TestTheIntentIsPlanned"
	failed := &PreflightRunFailed{Err: makeFailed(t)}
	noted, w := standInLanding(t, said, func() error { return failed })
	if noted == nil || noted.Head != w.head || len(w.preflights) != 1 {
		t.Fatalf("the failure at the landing head is noted once, for the next step: %+v %q\n%s", noted, w.preflights, strings.Join(w.lines, "\n"))
	}
	got, err := os.ReadFile(filepath.Join(w.repo.Root(), filepath.FromSlash(noted.Log)))
	if err != nil || !strings.Contains(string(got), said) {
		t.Fatalf("the preflight's own output is kept for the fix round: %q %v", got, err)
	}
	st, _, _ := readDrain(w.repo.Root())
	if len(st.HandBacks) != 0 {
		t.Fatalf("a failure the landing can fix hands nothing back: %+v", st.HandBacks)
	}
}

// TestAPreflightErrorThatIsNoFailedRunIsNotNoted: an error that is not the
// started preflight's own failing exit (a changed tool or pin, a module check,
// the load gate giving up with its exit 1) says nothing of the landing head's
// content, so it opens no fix round and goes to the stuck check as before.
func TestAPreflightErrorThatIsNoFailedRunIsNotNoted(t *testing.T) {
	gaveUp := exec.Command("false").Run()
	for name, perr := range map[string]error{
		"a changed pin":     errors.New("the pinned binary changed since the drive pinned it"),
		"the gate gave up":  gaveUp,
		"a wrapped refusal": fmt.Errorf("checking the tools: %w", errors.New("a tool changed")),
	} {
		t.Run(name, func(t *testing.T) {
			noted, w := standInLanding(t, "LOAD GATE TIMED OUT", func() error { return perr })
			if noted != nil {
				t.Fatalf("an error that is no failed run opens no fix round: %+v", noted)
			}
			st, _, _ := readDrain(w.repo.Root())
			if len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck {
				t.Fatalf("it goes to the stuck check as before: %+v\n%s", st.HandBacks, strings.Join(w.lines, "\n"))
			}
		})
	}
}

// TestAStopReachesAPreflight: one queued at the gate as much as one running ends
// when a stop is asked for, and the run ends on the stop.
func TestAStopReachesAPreflight(t *testing.T) {
	w := newTerminalWorld(t)
	w.needsPreflight = true
	o := oneLane(t, w)
	ended := make(chan bool, 1)
	o.Preflight = func(ctx context.Context, _, _ string, _ io.Writer) error {
		close(w.stop)
		select {
		case <-ctx.Done():
			ended <- true
			return ctx.Err()
		case <-time.After(10 * time.Second):
			ended <- false
			return errors.New("not stopped")
		}
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if !<-ended {
		t.Fatal("the stop did not reach the preflight")
	}
	if res.Ended != TerminalStopped {
		t.Fatalf("the run ends on the stop: %+v", res)
	}
}

// TestAPreflightTheHookRefusesNeverRuns: a lane the drive's check refuses is
// handed back at once with the reason, and its preflight does not run.
func TestAPreflightTheHookRefusesNeverRuns(t *testing.T) {
	w := newTerminalWorld(t)
	w.needsPreflight = true
	o := oneLane(t, w)
	o.PreflightAllowed = func(string, string, string) error {
		return &PreflightRefused{Reason: "the lane changes what its gates run"}
	}
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatal(err)
	}
	if len(w.preflights) != 0 {
		t.Fatalf("the preflight ran: %q", w.preflights)
	}
	st, _, _ := readDrain(w.repo.Root())
	if len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck {
		t.Fatalf("the lane is handed back: %+v\n%s", st.HandBacks, strings.Join(w.lines, "\n"))
	}
}

// TestTheWallsAreCheckedBeforeAPreflight: a difference found as the preflight
// falls due stops the run, and the preflight does not run.
func TestTheWallsAreCheckedBeforeAPreflight(t *testing.T) {
	w := newTerminalWorld(t)
	w.needsPreflight = true
	o := oneLane(t, w)
	land := false
	for i := range w.stages {
		if w.stages[i].Name == StageLand {
			run := w.stages[i].Run
			w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
				land = true
				return run(c, l)
			}
		}
	}
	checks := 0
	o.BeforeStage = func() error {
		if land {
			if checks++; checks > 0 {
				return errors.New("the walled directory's settings differ")
			}
		}
		return nil
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalWall || len(w.preflights) != 0 {
		t.Fatalf("the run stops before the preflight: %+v, %q", res, w.preflights)
	}
}

// TestACheckThatFailsAfterARefusedPreflightKeepsTheLaneAtItsLanding: a
// preflight refused, then a check before the next step that fails, ends the run
// with the lane at its landing, nothing handed back and no other lane opened.
func TestACheckThatFailsAfterARefusedPreflightKeepsTheLaneAtItsLanding(t *testing.T) {
	w := newTerminalWorld(t)
	w.noReceipt = true
	w.preflight = errors.New("a program the preflight runs changed")
	o := w.options(t)
	w.guardSleeps(t, &o)
	o.BeforeStage = func() error {
		if len(w.preflights) > 0 {
			return errors.New("the drive ends here")
		}
		return nil
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalWall || len(w.preflights) != 1 {
		t.Fatalf("the run ends at the check after the one preflight: %+v, %q", res, w.preflights)
	}
	st, _, _ := readDrain(w.repo.Root())
	if len(st.HandBacks) != 0 || len(st.Lanes) != 1 {
		t.Fatalf("one lane, nothing handed back: %+v %+v", st.HandBacks, st.Lanes)
	}
	if l := currentLane(t, w.repo, st.Lanes[0].RunID); l.Stage != StageLand || l.HandBack != nil {
		t.Fatalf("the lane does not stand at its landing: %+v", l)
	}
}

// TestARefusalNothingLogsHasADeadline: a step refused the same way for ever, as a
// wait by design is, ends the run at the deadline.
func TestARefusalNothingLogsHasADeadline(t *testing.T) {
	w := newTerminalWorld(t)
	for i := range w.stages {
		if w.stages[i].Name == StageBrief {
			w.stages[i].Run = func(_ Context, l *Lane) (Outcome, error) {
				r := refuse(string(StageBrief), "", l.ID, "origin could not be read", "wait")
				r.originUnread = true
				return Outcome{}, r
			}
		}
	}
	o := oneLane(t, w)
	// Each wait moves the clock on, so the deadline comes within a few moves.
	sleep := o.Sleep
	o.Sleep = func(ctx context.Context, d time.Duration) {
		sleep(ctx, d)
		w.clock.t = w.clock.t.Add(30 * time.Minute)
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalWaited {
		t.Fatalf("the run ends at the deadline: %+v", res)
	}
}

// TestARunnerFailureIsNoUnansweredJudgement: a judge whose runner fails is an
// outage, so a run of them ends the run as one and holds nothing back.
func TestARunnerFailureIsNoUnansweredJudgement(t *testing.T) {
	w := newTerminalWorld(t, repeated("none", 80)...)
	o := w.options(t)
	o.MaxLanes = 1
	w.guardSleeps(t, &o)
	// The outage runs to its eight hours either way; an hour a look gets there with
	// each issue's judge still asked more often than an unanswered judgement allows.
	w.waitFloor(terminalRenewEvery)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalOutage || len(res.HeldBack) != 0 {
		t.Fatalf("an outage, nothing held back: %+v\n%s", res.HeldBack, strings.Join(w.lines, "\n"))
	}
}

// TestALimitedJudgeWaitsOutTheLimit: a judge that meets the account's limit is the
// limit's to wait for.
func TestALimitedJudgeWaitsOutTheLimit(t *testing.T) {
	w := newTerminalWorld(t, repeated("limited", 80)...)
	o := w.options(t)
	o.MaxLanes = 1
	w.guardSleeps(t, &o)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalLimited || len(res.HeldBack) != 0 {
		t.Fatalf("the limit ends the run, nothing held back: %+v %v\n%s", res.Ended, res.HeldBack, strings.Join(w.lines, "\n"))
	}
}

// TestAHeldBackIssueIsNamedAndKept: only a judge that ran and answered nothing
// holds an issue back; the result names it, a file outlasts the drain's skip list,
// and no claim on it stays.
func TestAHeldBackIssueIsNamedAndKept(t *testing.T) {
	w := newTerminalWorld(t, "noshape", "noshape", "noshape")
	o := w.options(t)
	o.MaxLanes = 1
	w.guardSleeps(t, &o)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if len(res.HeldBack) != 1 {
		t.Fatalf("one issue held back: %+v\n%s", res.HeldBack, strings.Join(w.lines, "\n"))
	}
	id := res.HeldBack[0]
	raw, err := os.ReadFile(filepath.Join(w.repo.Root(), filepath.FromSlash(HeldBackRel)))
	if err != nil || !strings.Contains(string(raw), id) {
		t.Fatalf("the fact is kept: %q %v", raw, err)
	}
	if r, ok := claimOf(t, w, id); ok && r.State == claim.StateLive {
		t.Fatalf("the issue held back keeps its claim: %+v", r)
	}
}

// claimOf reads an issue's reservation, if any.
func claimOf(t *testing.T, w *terminalWorld, id string) (claim.Reservation, bool) {
	t.Helper()
	snap, err := claim.View(w.repo.Root(), w.clock.t)
	if err != nil {
		t.Fatal(err)
	}
	return snap.Lookup(id)
}

// TestAStagesLineCannotRewriteTheRunState: what the driver wrote is compared after
// each stage, and a difference stops the run.
func TestAStagesLineCannotRewriteTheRunState(t *testing.T) {
	w := newTerminalWorld(t, "shape", "tamper")
	matches := func() string {
		st, _, err := readDrain(w.repo.Root())
		if err != nil || len(st.Lanes) == 0 {
			return ""
		}
		return filepath.Join(w.repo.Root(), filepath.FromSlash(StateRelPath(st.Lanes[0].RunID)))
	}
	o := oneLane(t, w)
	for i := range w.stages {
		if w.stages[i].Name == StageBrief {
			run := w.stages[i].Run
			w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
				t.Setenv(terminalTamperEnv, matches())
				return run(c, l)
			}
		}
	}
	o.Options.RunStateWatch = true
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalWall {
		t.Fatalf("the run stops on the difference: %+v\n%s", res.Ended, strings.Join(w.lines, "\n"))
	}
}

// TestTheGateCheckRunsWhateverReceiptExists: a lane at its landing is checked even
// when no preflight is due.
func TestTheGateCheckRunsWhateverReceiptExists(t *testing.T) {
	w := newTerminalWorld(t)
	o := oneLane(t, w)
	o.PreflightAllowed = func(string, string, string) error {
		return &PreflightRefused{Reason: "the lane changes what its gates run"}
	}
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatal(err)
	}
	st, _, _ := readDrain(w.repo.Root())
	if len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck || len(lanesDone(t, w.repo)) != 0 {
		t.Fatalf("the lane is handed back, not landed: %+v\n%s", st.HandBacks, strings.Join(w.lines, "\n"))
	}
}

// TestAnIssueTheDriveWouldRefuseIsPassedOver: one whose own path is a gate file is
// not opened, so no run is spent on it.
func TestAnIssueTheDriveWouldRefuseIsPassedOver(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 1
	seen := []string{}
	o.Drain.PassOver = func(id, _ string) string {
		seen = append(seen, id)
		return "it needs a person's own session, since it changes a gate file"
	}
	w.guardSleeps(t, &o)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != DrainStoppedEmpty || w.launches(t) != 0 || len(seen) == 0 {
		t.Fatalf("nothing opened: %+v, %d launches, %q", res.Ended, w.launches(t), seen)
	}
}

// TestABaseThatMovesBetweenStepsStopsTheRun: what a lane was cut from is held from
// the first read, so a rewrite of it does not change what judges the lane.
func TestABaseThatMovesBetweenStepsStopsTheRun(t *testing.T) {
	w := newTerminalWorld(t)
	o := oneLane(t, w)
	calls := 0
	o.BeforeStage = func() error {
		st, _, err := readDrain(w.repo.Root())
		if err != nil || len(st.Lanes) == 0 {
			return nil
		}
		if calls++; calls == 3 {
			path := filepath.Join(w.repo.Root(), filepath.FromSlash(StateRelPath(st.Lanes[0].RunID)))
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), driveBase) {
				t.Fatalf("the state holds no base to move:\n%s", raw)
			}
			moved := strings.ReplaceAll(string(raw), driveBase, strings.Repeat("e", len(driveBase)))
			if err := os.WriteFile(path, []byte(moved), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalWall {
		t.Fatalf("the run stops on the moved base: %+v\n%s", res.Ended, strings.Join(w.lines, "\n"))
	}
}

package loop

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/runstop"
)

// How one place is judged for a build and a drain alike, what a place out with
// codex is, and who a receipt names (spc-2612300146386688 step 2).

// codexDrain is a drain whose one lane's reviews are codex's, both waiting on
// the plan's allowance until a reset three days on, with nothing else to do.
func codexDrain(t *testing.T) (c *codexRun, now *time.Time, reset time.Time) {
	t.Helper()
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	madeUpPrices(t, 1)
	c = codexOn(t, repo, testHome(t), bare, RoleRuthless, RoleSecurity)
	now = c.clock()
	reset = now.Add(72 * time.Hour).Truncate(time.Minute)
	codextest.Failed(t, c.fake, limitUntil(reset))
	cfg := c.config()
	c.o.Runners, c.o.Codex = cfg, c.pass(cfg).Codex
	res := drainToLane(t, repo, c.o, DrainOptions{Max: 1})
	if res.Start == nil {
		t.Fatalf("premise: the move opens a lane: %s", res.Next)
	}
	c.id = res.Start.RunID
	issueAtValidate(t, repo, c.id)
	c.step()
	c.step()
	c.otherWork()
	return c, now, reset.Add(time.Minute)
}

// move is one more `abcd drain`, on the settings as they stand.
func (c *codexRun) move() DrainResult {
	c.t.Helper()
	o := c.o
	o.Runners = c.config()
	res, err := Drain(c.repo.Root(), o, DrainOptions{})
	if err != nil {
		c.t.Fatal(err)
	}
	return res
}

// A drain reads every standing place of a run and follows a changed setting on
// any of them: the move names the lane, and the long time stored for the wait
// is dropped.
func TestADrainMoveFollowsASettingChangedDuringAWait(t *testing.T) {
	c, now, reset := codexDrain(t)
	res := c.move()
	if res.WaitingUntil == nil || !res.WaitingUntil.Equal(reset) || !strings.Contains(res.Next, codexWaitEnds) {
		t.Fatalf("premise: the drain waits for the reset: %v %s", res.WaitingUntil, res.Next)
	}
	// Only the security review, the second place of the run, goes back to the host.
	c.routed = []string{RoleRuthless}
	c.configure()
	res = c.move()
	if res.WaitingUntil == nil || res.WaitingUntil.After(now.Add(drainWaitMinutes*time.Minute)) {
		t.Fatalf("the move keeps the stored time %v: %s", res.WaitingUntil, res.Next)
	}
	if !strings.Contains(res.Next, "your settings now say otherwise") || strings.Contains(res.Next, reset.Format(time.RFC3339)) {
		t.Fatalf("the move's text = %s", res.Next)
	}
	if len(res.Connected) != 1 || res.Lane == nil || res.Lane.RunID != c.id {
		t.Fatalf("the move names no lane due: %+v %+v", res.Connected, res.Lane)
	}
}

// keep writes the signed outcome k for role's place and marks that place out
// with the request that signed it.
func (c *codexRun) keep(role string, at time.Time, k *codexKept) {
	c.t.Helper()
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		c.t.Fatal(err)
	}
	key := hex.EncodeToString(public)
	if k != nil {
		k.Head = c.head()
		q := &placeCall{root: c.repo.Root(), at: connectedAt{ret: c.place(role, 0).Return}}
		if _, _, err := q.writeReply(*k, key, private); err != nil {
			c.t.Fatal(err)
		}
	}
	c.onPlace(role, func(v *ValidatorRun) {
		v.Connected.Status, v.Connected.SentAt, v.Connected.ReplyKey = ConnectedSent, &at, key
		v.Connected.Profile, v.Connected.NotBefore = "reviewer", nil
	})
}

// A place out with codex is work in hand: its lane keeps its place in work and
// is named at every move, in words of its own, and a kept answer is said to be
// there to record.
func TestADrainCountsALaneOutWithCodexAsInWork(t *testing.T) {
	c, now, _ := codexDrain(t)
	sent := *now
	c.keep(RoleRuthless, sent, nil)
	then := sent.Add(codexStale(c.config(), RoleRuthless)).Format(time.RFC3339)
	says := func(what, text, want string) {
		t.Helper()
		if !strings.Contains(text, want) {
			t.Fatalf("%s lacks %q: %s", what, want, text)
		}
		for _, never := range []string{"starts codex again", codexWaitEnds} {
			if strings.Contains(text, never) {
				t.Fatalf("%s says %q of a place out with codex: %s", what, never, text)
			}
		}
	}
	for range 2 {
		res := c.move()
		if len(res.Connected) != 0 || res.WaitingUntil != nil || res.InWork.Count != 1 {
			t.Fatalf("the lane is not in work: %+v %v %+v (%s)", res.Connected, res.WaitingUntil, res.InWork, res.Next)
		}
		says("the move", res.Next, "gives the review to the host at or after "+then)
	}
	says("the status", ConnectedLine(stateOnDisk(t, c.repo.Root(), c.id), currentLane(t, c.repo, c.id), c.config()),
		"gives the review to the host at or after "+then)
	c.keep(RoleRuthless, sent, &codexKept{Waits: true, Why: "the step was stopped before codex was started"})
	res := c.move()
	says("the move", res.Next, "has its answer kept")
}

// A launch queued behind another that met the limit sends nothing, though that
// one has kept its outcome and not yet recorded it.
func TestAQueuedCodexLaunchReadsAnOutcomeNotYetRecorded(t *testing.T) {
	c := newCodexRun(t, RoleRuthless, RoleSecurity)
	now := c.clock()
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	c.step()
	c.otherWork()
	*now = now.Add(codexRetry)
	later := now.Add(time.Hour)
	underSlot(t, func() { c.keep(RoleSecurity, *now, &codexKept{Waits: true, Until: &later}) })
	c.step()
	if n := c.launches(); n != 1 {
		t.Fatalf("codex was started %d times\n%s", n, c.record())
	}
	if v := c.place(RoleRuthless, 0); v.Connected.Status != ConnectedWaiting || v.Connected.NotBefore == nil || !v.Connected.NotBefore.Equal(later) {
		t.Fatalf("%+v, want it waiting until %v\n%s", v.Connected, later, c.record())
	}
}

// Marking a place never clears a time to look again stored after the place was
// read: not as codex is about to be started, and not by a try that names none.
func TestMarkingACodexPlaceKeepsALaterTime(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	now := c.clock()
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	c.step()
	*now = now.Add(codexRetry)
	st := stateOnDisk(t, c.repo.Root(), c.id)
	at := openConnectedPlaces(st)[0]
	li, vi, _ := at.find(&st)
	lane := st.Lanes[li]
	round := lane.Validation[len(lane.Validation)-1]
	later := now.Add(time.Hour)
	c.onPlace(RoleRuthless, func(v *ValidatorRun) { v.Connected.NotBefore = &later })
	p := &placeCall{ctx: context.Background(), root: c.repo.Root(), runID: c.id, at: at, o: c.o, cr: c.pass(c.config())}
	got, err := p.sendCodex(&ConnectedResult{Status: ConnectedWaiting, Codex: true}, st, lane, round, vi)
	if err != nil {
		t.Fatal(err)
	}
	if n := c.launches(); n != 1 || got == nil || got.WaitingUntil == nil || !got.WaitingUntil.Equal(later) {
		t.Fatalf("codex was started %d times; %+v", n, got)
	}
	if _, err := p.codexWaits(&ConnectedResult{Status: ConnectedWaiting, Codex: true}, ConnectedWaiting, "the step was stopped before codex was started", nil); err != nil {
		t.Fatal(err)
	}
	if v := c.place(RoleRuthless, 0); v.Connected.NotBefore == nil || !v.Connected.NotBefore.Equal(later) {
		t.Fatalf("the later time is gone: %+v", v.Connected)
	}
}

// A setting that cannot be read just now is not a changed setting: the wait
// stands, nothing is sent and the step says what it could not read.
func TestAnUnreadableSettingEndsNoWait(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	c.clock()
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	c.step()
	c.otherWork()
	connectedRepoConfig(t, c.connectedRun, `{"oracle":{"review":17}}`)
	res := c.step()
	v := c.place(RoleRuthless, 0)
	if v.Connected.Status != ConnectedWaiting || v.Connected.NotBefore == nil || c.launches() != 1 || res.WaitingUntil == nil {
		t.Fatalf("%+v, %d starts, %v (%s)\n%s", v.Connected, c.launches(), res.WaitingUntil, res.Next, c.record())
	}
	if res.Connected == nil || !strings.Contains(res.Connected.Why, "could not be read") {
		t.Fatalf("the step says %+v", res.Connected)
	}
}

// drivesReview is a lane whose code review a drive handed to its own reviewer,
// that reviewer's return standing and not yet handed in, with no step or runner
// holding it.
func drivesReview(t *testing.T) (c *codexRun, receipt string) {
	t.Helper()
	c = codexSetUp(t, RoleRuthless)
	c.claude = true
	c.configure()
	start, err := c.begin()
	if err != nil {
		t.Fatal(err)
	}
	c.start, c.id = start, start.RunID
	implemented(t, c.repo, c.id, DefaultStages(), "built.txt")
	newDriveEnv(t, "notloggedin", "claude")
	walled := c.walled()
	o := c.o
	o.driverIsSelf = true
	if _, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), o,
		Runners{Config: walled, Transcripts: &memTranscripts{}}); err != nil {
		t.Fatal(err)
	}
	if fbs := c.fallbacks(); len(fbs) != 1 || fbs[0].Ran != runner.Claude {
		t.Fatalf("premise: the hand-out names the drive's reviewer: %+v\n%s", fbs, c.record())
	}
	receipt = c.fallbacks()[0].Place
	body := briefReturnIn("`Reviewed head: "+c.head()+"`", reviewReturn)
	if err := os.WriteFile(filepath.Join(c.repo.Root(), filepath.FromSlash(receipt)), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return c, receipt
}

// atWork sets what the run holds of the runner on the await at receipt.
func (c *codexRun) atWork(receipt string, claim *RunnerClaim) {
	c.t.Helper()
	if err := mutate(c.repo.Root(), c.id, func(_ *os.Root, st *State) (bool, error) {
		for i := range st.Lanes {
			for k := range st.Lanes[i].Awaits {
				if a := &st.Lanes[i].Awaits[k]; a.Receipt == receipt {
					a.Paused, a.Running = nil, claim
				}
			}
		}
		return true, nil
	}); err != nil {
		c.t.Fatal(err)
	}
}

func (c *codexRun) wantMadeByClaude() {
	c.t.Helper()
	if v := c.place(RoleRuthless, 0); v.Verdict == "" {
		c.t.Fatalf("premise: the return was collected: %+v\n%s", v, c.record())
	}
	if fbs := c.fallbacks(); len(fbs) != 1 || fbs[0].Ran != runner.Claude || strings.Contains(c.record(), "was made by host") {
		c.t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
	}
}

// Nobody guesses who made a review: a drive's finished review collected by a
// stop keeps the name from the hand-out, and one collected by a take-over takes
// the runner the run holds as at work.
func TestACollectedReviewIsNotCalledTheHosts(t *testing.T) {
	t.Run("a stop", func(t *testing.T) {
		c, receipt := drivesReview(t)
		c.atWork(receipt, nil)
		home, _ := stopWorld(t, true)
		if _, err := runstop.Set(home, time.Now()); err != nil {
			t.Fatal(err)
		}
		o := c.o
		o.stopHome = home
		_, err := advance(c.repo.Root(), c.id, DefaultStages(), o)
		wantStopRefusal(t, err)
		c.wantMadeByClaude()
	})
	t.Run("a take-over", func(t *testing.T) {
		c, receipt := drivesReview(t)
		c.atWork(receipt, &RunnerClaim{Runner: runner.Claude, Session: "a-killed-drive", Until: time.Now().Add(-time.Hour)})
		if err := mutate(c.repo.Root(), c.id, func(_ *os.Root, st *State) (bool, error) {
			st.Fallbacks[0].Ran = runner.Host
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := TakeRun(c.repo.Root(), c.id, c.o); err != nil {
			t.Fatal(err)
		}
		c.wantMadeByClaude()
	})
}

// A reviewer paused on another runner whose route the person then changes to
// codex goes to the host, with its one receipt and a line that says so.
func TestAPausedReviewRoutedToCodexIsNamed(t *testing.T) {
	c := codexSetUp(t)
	start, err := c.begin()
	if err != nil {
		t.Fatal(err)
	}
	c.start, c.id = start, start.RunID
	implemented(t, c.repo, c.id, DefaultStages(), "built.txt")
	newDriveEnv(t, "notloggedin", "claude")
	claude := runnerConfig(t, `{"runner":{"claude":{}},"roles":{"ruthless-reviewer":{"runner":"claude"}}}`, "")
	if _, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o,
		Runners{Config: claude, Transcripts: &memTranscripts{}}); err != nil {
		t.Fatal(err)
	}
	c.routed = []string{RoleRuthless}
	c.configure()
	var named StepResult
	for range 4 {
		res, err := c.try(context.Background())
		if _, ok := AsRefusal(err); err != nil && !ok {
			t.Fatal(err)
		}
		if res.Fallback != nil {
			named = res
			break
		}
	}
	fbs := c.fallbacks()
	if len(fbs) != 1 || fbs[0].Asked != runner.Codex || fbs[0].Ran != runner.Host || fbs[0].Role != RoleRuthless || named.Fallback == nil {
		t.Fatalf("fallbacks = %+v (%s)\n%s", fbs, named.Next, c.record())
	}
	if said := c.record(); !strings.Contains(said, "is routed to codex now") || strings.Contains(said, "not a fallback") {
		t.Fatalf("the record says:\n%s", said)
	}
}

// The step that hands a review to the reviewer route at once carries the
// fallback of the review codex was not asked for.
func TestAReviewTheRouteTakesAtOnceStillSaysCodexWasNotAsked(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	asTrial(t, c.repo.Root(), c.id)
	cfg := c.config()
	res, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o, Runners{Config: cfg})
	if err != nil {
		t.Fatal(err)
	}
	rr := &ReviewRoute{Name: "rp", Reviewer: answering(briefReturnIn("`Reviewed head: "+c.head()+"`", reviewReturn)),
		AgentPrompt: c.pass(cfg).AgentPrompt}
	if res, err = DriveReview(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, rr); err != nil {
		t.Fatal(err)
	}
	res.sayUnmade()
	if fb := res.Fallback; fb == nil || fb.Asked != runner.Codex || fb.Ran != "rp" {
		t.Fatalf("the step says %+v (%s)\n%s", res.Fallback, res.Next, c.record())
	}
}

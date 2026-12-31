package loop

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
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
	return codexDrainFor(t, 72*time.Hour)
}

// codexDrainFor is codexDrain with codex's allowance back wait from now.
func codexDrainFor(t *testing.T, wait time.Duration) (c *codexRun, now *time.Time, reset time.Time) {
	t.Helper()
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	madeUpPrices(t, 1)
	c = codexOn(t, repo, testHome(t), bare, RoleRuthless, RoleSecurity)
	now = c.clock()
	reset = now.Add(wait).Truncate(time.Minute)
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
	if res.WaitingUntil == nil || !res.WaitingUntil.Equal(now.Add(heldLookAgain)) ||
		!strings.Contains(res.Next, reset.Format(time.RFC3339)) || !strings.Contains(res.Next, codexWaitEnds) {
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

// codexFallbacks are the run's receipts of reviews codex did not make; a
// runner that fails leaves a receipt of its own beside them.
func (c *codexRun) codexFallbacks() []runner.FallbackReceipt {
	c.t.Helper()
	return slices.DeleteFunc(slices.Clone(c.fallbacks()), func(f runner.FallbackReceipt) bool { return f.Asked != runner.Codex })
}

// drivesHandOut is a lane whose code review a drive handed to its own reviewer,
// which wrote no return, with the drive's configuration.
func drivesHandOut(t *testing.T) (c *codexRun, receipt string, walled *runner.Config) {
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
	walled = c.walled()
	c.drive(walled)
	fbs := c.codexFallbacks()
	if len(fbs) != 1 || fbs[0].Ran != runner.Claude {
		t.Fatalf("premise: the hand-out names the drive's reviewer: %+v\n%s", fbs, c.record())
	}
	return c, fbs[0].Place, walled
}

// drive is one step of a drive on walled.
func (c *codexRun) drive(walled *runner.Config) error {
	c.t.Helper()
	return c.driveStoring(walled, &memTranscripts{})
}

// driveStoring is drive with the store its launch's transcript goes to.
func (c *codexRun) driveStoring(walled *runner.Config, store runner.TranscriptStore) error {
	c.t.Helper()
	o := c.o
	o.driverIsSelf = true
	_, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), o,
		Runners{Config: walled, Transcripts: store})
	if _, ok := AsRefusal(err); err != nil && !ok {
		c.t.Fatal(err)
	}
	return err
}

// writeReview writes the return of the review at receipt.
func (c *codexRun) writeReview(receipt string) {
	c.t.Helper()
	body := briefReturnIn("`Reviewed head: "+c.head()+"`", reviewReturn)
	if err := os.WriteFile(filepath.Join(c.repo.Root(), filepath.FromSlash(receipt)), []byte(body), 0o600); err != nil {
		c.t.Fatal(err)
	}
}

// handInByHand hands in the return at receipt, as `abcd implement receipt` does.
func (c *codexRun) handInByHand(receipt string) {
	c.t.Helper()
	if _, err := Receipt(c.repo.Root(), c.id, receipt, DefaultStages(), c.o); err != nil {
		c.t.Fatal(err)
	}
}

// drivesReview is drivesHandOut with that reviewer's return standing and not
// yet handed in.
func drivesReview(t *testing.T) (c *codexRun, receipt string) {
	t.Helper()
	c, receipt, _ = drivesHandOut(t)
	c.writeReview(receipt)
	return c, receipt
}

// killedDrive is the claim a drive killed some time ago left, lapsed since.
func killedDrive() *RunnerClaim {
	return &RunnerClaim{Runner: runner.Claude, Session: "a-killed-drive", Until: time.Now().Add(-time.Hour)}
}

// wantNamed demands the one receipt of the review codex did not make names who.
func (c *codexRun) wantNamed(who string) {
	c.t.Helper()
	if fbs := c.codexFallbacks(); len(fbs) != 1 || fbs[0].Ran != who {
		c.t.Fatalf("fallbacks = %+v, want %s\n%s", fbs, who, c.record())
	}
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
	c.wantNamed(runner.Claude)
	if strings.Contains(c.record(), "was made by host") {
		c.t.Fatalf("the record says the host made it\n%s", c.record())
	}
}

// Nobody guesses who made a review: a drive's finished review collected by a
// stop or a take-over, or handed in by hand, keeps the name from the hand-out.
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
		c.atWork(receipt, killedDrive())
		if _, err := TakeRun(c.repo.Root(), c.id, c.o); err != nil {
			t.Fatal(err)
		}
		c.wantMadeByClaude()
	})
	t.Run("by hand", func(t *testing.T) {
		c, receipt := drivesReview(t)
		c.atWork(receipt, killedDrive())
		c.handInByHand(receipt)
		c.wantMadeByClaude()
	})
}

// awaitAt is the await whose return goes to receipt.
func (c *codexRun) awaitAt(receipt string) Await {
	c.t.Helper()
	for _, l := range stateOnDisk(c.t, c.repo.Root(), c.id).Lanes {
		for _, a := range l.Awaits {
			if a.Receipt == receipt {
				return a
			}
		}
	}
	c.t.Fatalf("no await at %s\n%s", receipt, c.record())
	return Await{}
}

// A claim that has lapsed names nobody. A drive is killed, and a plain step in
// a session, with no take-over, leaves its review with the host: that step drops
// the claim and names the host, and the review the host makes is the host's. A
// claim that is still alive stays, and so does its name.
func TestALapsedClaimNamesNobody(t *testing.T) {
	for name, claim := range map[string]*RunnerClaim{"a lapsed claim": killedDrive(), "no claim yet": nil} {
		t.Run(name, func(t *testing.T) {
			c, receipt, _ := drivesHandOut(t)
			c.atWork(receipt, claim)
			c.step()
			c.wantNamed(runner.Host)
			if a := c.awaitAt(receipt); a.Running != nil {
				t.Fatalf("the lapsed claim stands: %+v", a.Running)
			}
			c.writeReview(receipt)
			c.handInByHand(receipt)
			c.wantNamed(runner.Host)
		})
	}
	t.Run("a live claim", func(t *testing.T) {
		c, receipt, _ := drivesHandOut(t)
		c.atWork(receipt, &RunnerClaim{Runner: runner.Claude, Session: "a-live-drive", Until: time.Now().Add(time.Hour)})
		c.step()
		c.wantNamed(runner.Claude)
		if a := c.awaitAt(receipt); a.Running == nil {
			t.Fatalf("the live claim is gone\n%s", c.record())
		}
	})
}

// A hand-in by hand answers with what is still out, so the same write names the
// host on a review a killed drive never made.
func TestAHandInByHandNamesTheHostOnWhatIsStillOut(t *testing.T) {
	c, receipt, walled := drivesHandOut(t)
	c.drive(walled) // the security review, to the drive's reviewer
	other := c.place(RoleSecurity, 0).Return
	c.atWork(receipt, killedDrive())
	c.atWork(other, killedDrive())
	body := briefReturnIn("`Reviewed head: "+c.head()+"`", strings.Replace(reviewReturn, "SHIP", "APPROVE", 1))
	if err := os.WriteFile(filepath.Join(c.repo.Root(), filepath.FromSlash(other)), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	c.handInByHand(other)
	c.wantNamed(runner.Host)
	c.writeReview(receipt)
	c.handInByHand(receipt)
	c.wantNamed(runner.Host)
}

// A drain's drive takes a waiting place from codex and passes the lane to a
// session over the other one, still out: the session's step hands the first to
// the host, and that write names the host on its receipt.
func TestAPlaceCodexGaveBackIsNamedAtItsHandOut(t *testing.T) {
	c := newCodexRun(t, RoleRuthless, RoleSecurity)
	now := c.clock()
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	c.step()
	c.step()
	c.keep(RoleSecurity, *now, nil)
	c.claude = true
	c.configure()
	walled := c.walled()
	term := &terminal{repoRoot: c.repo.Root(), o: TerminalOptions{Options: Options{Now: c.o.Now, Runners: walled},
		Runners: Runners{Config: walled}, Stages: DefaultStages()}}
	_, why, err := term.leftToSession(context.Background(), c.id)
	if err != nil || !strings.Contains(why, "is out") {
		t.Fatalf("premise: the lane goes to a session over the place still out: %q, %v", why, err)
	}
	c.wantNamed(runner.Claude)
	c.step()
	c.wantNamed(runner.Host)
	receipt := c.place(RoleRuthless, 0).Return
	c.writeReview(receipt)
	c.handInByHand(receipt)
	c.wantNamed(runner.Host)
}

// A review a drive's reviewer did not finish is handed out again: the write
// that does it names the host, and the review the host then makes is the host's.
func TestAReviewHandedOutAgainNamesWhoHoldsIt(t *testing.T) {
	kept := func(c *codexRun, receipt, why string) {
		c.t.Helper()
		if err := mutate(c.repo.Root(), c.id, func(_ *os.Root, st *State) (bool, error) {
			for i := range st.Lanes {
				for k := range st.Lanes[i].Awaits {
					if a := &st.Lanes[i].Awaits[k]; a.Receipt == receipt {
						a.Paused, a.Running, a.Kept = nil, nil, why
					}
				}
			}
			return true, nil
		}); err != nil {
			c.t.Fatal(err)
		}
	}
	for name, again := range map[string]func(c *codexRun, receipt string){
		"a take-over": func(c *codexRun, receipt string) {
			c.atWork(receipt, killedDrive())
			if _, err := TakeRun(c.repo.Root(), c.id, c.o); err != nil {
				c.t.Fatal(err)
			}
		},
		"a restart": func(c *codexRun, receipt string) {
			kept(c, receipt, whyDriverGone)
			if _, err := restartLane(c.repo.Root(), c.id, currentLane(c.t, c.repo, c.id).ID, "", c.o); err != nil {
				c.t.Fatal(err)
			}
		},
		"a limit's release": func(c *codexRun, receipt string) {
			kept(c, receipt, limitKept)
			(&terminal{repoRoot: c.repo.Root(), o: TerminalOptions{Options: c.o}}).retellLimit(c.id)
		},
	} {
		t.Run(name, func(t *testing.T) {
			c, receipt, _ := drivesHandOut(t)
			again(c, receipt)
			c.wantNamed(runner.Host)
			c.writeReview(receipt)
			c.handInByHand(receipt)
			c.wantNamed(runner.Host)
		})
	}
}

// noTranscripts is a store that takes no transcript.
type noTranscripts struct{}

func (noTranscripts) Store(string, runner.Request, runner.Answer, []byte) error {
	return errors.New("the store takes nothing")
}

// A runner started on a place handed out again is named as its claim is taken.
// One whose launch starts nothing gives the name back; one that ran keeps it,
// whatever came of the launch.
func TestARunnersClaimNamesItOnTheReceipt(t *testing.T) {
	handedAgain := func(t *testing.T) (*codexRun, string, *runner.Config) {
		t.Helper()
		c, receipt, walled := drivesHandOut(t)
		c.atWork(receipt, killedDrive())
		if _, err := TakeRun(c.repo.Root(), c.id, c.o); err != nil {
			t.Fatal(err)
		}
		c.wantNamed(runner.Host)
		return c, receipt, walled
	}
	// A run holds two agents out, so the drive's first step hands the security
	// review out and its second retries the code review, the longer held.
	t.Run("a runner that is started", func(t *testing.T) {
		c, _, walled := handedAgain(t)
		c.drive(walled)
		c.drive(walled)
		c.wantNamed(runner.Claude)
	})
	t.Run("a launch that starts nothing", func(t *testing.T) {
		c, _, walled := handedAgain(t)
		// Without the class map's routes the review set's model is refused
		// before anything is launched.
		unrouted := walled.WithClassRoutes(nil)
		c.drive(unrouted)
		if err := c.drive(unrouted); err == nil {
			t.Fatalf("premise: the launch is refused\n%s", c.record())
		}
		if !strings.Contains(c.record(), "is now with claude") {
			t.Fatalf("the claim named nobody\n%s", c.record())
		}
		c.wantNamed(runner.Host)
	})
	t.Run("a launch that ran", func(t *testing.T) {
		c, _, walled := handedAgain(t)
		c.drive(walled)
		if err := c.driveStoring(walled, noTranscripts{}); err == nil || !strings.Contains(err.Error(), "was not stored") {
			t.Fatalf("premise: the launch runs and its transcript is not stored: %v\n%s", err, c.record())
		}
		c.wantNamed(runner.Claude)
	})
}

// A drain cleans the text of a setting it cannot read, as a step does, and says
// the wait stands only while its time is ahead.
func TestADrainCleansASettingItCannotRead(t *testing.T) {
	c, now, reset := codexDrain(t)
	connectedRepoConfig(t, c.connectedRun, `{"oracle":{"review":"/home/madeupperson/notes"}}`)
	says := func() string {
		t.Helper()
		res := c.move()
		if len(res.Connected) != 1 || !strings.Contains(res.Connected[0].Why, "could not be read") {
			t.Fatalf("premise: the drain names the setting it cannot read: %+v (%s)", res.Connected, res.Next)
		}
		if why := res.Connected[0].Why; strings.Contains(why, "madeupperson") || strings.Contains(res.Next, "madeupperson") {
			t.Fatalf("the setting's text is shown uncleaned: %s / %s", why, res.Next)
		}
		return res.Connected[0].Why
	}
	if why := says(); !strings.Contains(why, "the wait stands") {
		t.Fatalf("while the time is ahead = %s", why)
	}
	*now = reset
	if why := says(); strings.Contains(why, "the wait stands") {
		t.Fatalf("once the time is over = %s", why)
	}
}

// An address that cannot be read once codex's profile is held is not said to be
// a changed list of repositories.
func TestAnAddressThatCannotBeReadSaysNoListChanged(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	bad := filepath.Join(t.TempDir(), "gitconfig")
	writeUnder(t, filepath.Dir(bad), map[string]string{"gitconfig": "[unclosed\n"})
	underSlot(t, func() { t.Setenv("GIT_CONFIG_GLOBAL", bad) })
	_, err := c.try(context.Background())
	if _, ok := AsRefusal(err); err != nil && !ok {
		t.Fatal(err)
	}
	v := c.place(RoleRuthless, 0)
	if c.launches() != 0 || v.Connected == nil || !strings.Contains(v.Connected.Why, "addresses could not be read") ||
		strings.Contains(v.Connected.Why, "changed") {
		t.Fatalf("%+v, %d starts\n%s", v.Connected, c.launches(), c.record())
	}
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
	// The review set asks for a model, which the claude runner is admitted to
	// through its provider.
	claude := runnerConfig(t, `{`+bundledClassProvider+`,"runner":{"claude":{}},"roles":{"ruthless-reviewer":{"runner":"claude"}}}`, "")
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
	fbs := c.codexFallbacks()
	if len(fbs) != 1 || fbs[0].Ran != runner.Host || fbs[0].Role != RoleRuthless || named.Fallback == nil {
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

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
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The terminal loop (spc-2610230813348813 step 2), against a stand-in harness
// on PATH and a scratch ledger on a scratch remote.

const (
	terminalFakeMode  = "terminal"
	terminalScriptEnv = "ABCD_LOOP_FAKE_SCRIPT"
	terminalResetEnv  = "ABCD_LOOP_FAKE_RESET"
	terminalTamperEnv = "ABCD_LOOP_FAKE_TAMPER"
	// terminalSlowStartEnv holds the stand-in that long, as any role but the judge,
	// before it takes its line of the script: a slow start a test controls, without
	// loading the machine.
	terminalSlowStartEnv = "ABCD_LOOP_FAKE_SLOW_START"
	thirdIssue           = "iss-2609230000000003"
	// terminalRoutes is every role a lane starts, on the claude runner.
	terminalRoutes = `{"roles":{"drain-judge":{"runner":"claude"},"implementer":{"runner":"claude"}},"runner":{"claude":{}}}`
)

// terminalFakeTurn takes the next line of the launch's script, one behaviour
// per launch, and answers the fake harness's mode for it: shape (the default
// past the script's end) answers as the role's contract asks; noshape writes a
// receipt no verifier takes; late does not finish; none exits with no answer;
// limited meets the account's rate limit; dies is killed in its call; yes is a judge answering that the issue needs a
// decision.
func terminalFakeTurn(role string) string {
	if d, err := time.ParseDuration(os.Getenv(terminalSlowStartEnv)); err == nil && !strings.HasPrefix(role, RoleDrainJudge) {
		time.Sleep(d)
	}
	path := os.Getenv(terminalScriptEnv)
	raw, _ := os.ReadFile(path)
	lines := strings.Fields(string(raw))
	count, _ := os.ReadFile(path + ".n")
	n, _ := strconv.Atoi(strings.TrimSpace(string(count)))
	// Atomic, since a hang limit can kill this process anywhere: a count truncated
	// and not yet written would read as zero, and send the next launch to the
	// script's first line (iss-2611061914290330). Killed before the rename, the next
	// launch repeats this line.
	_ = fsutil.WriteFileAtomic(path+".n", []byte(strconv.Itoa(n+1)), 0o600)
	turn := "shape"
	if n < len(lines) {
		turn = lines[n]
	}
	switch turn {
	case "noshape":
		return "noshape"
	case "late":
		return "hang"
	case "none":
		return "notloggedin"
	case "limited":
		return "ratelimit"
	case "crashes":
		return "startedcrash"
	case "spends":
		return "spentcrash"
	case "retries":
		return "retrycrash"
	case "apifails":
		return "apicrash"
	case "accountfails":
		return "accountzero"
	case "authfails":
		return "authcrash"
	case "tamper":
		// A stage's line rewriting the driver's own run state.
		if p := os.Getenv(terminalTamperEnv); p != "" {
			if raw, err := os.ReadFile(p); err == nil {
				_ = os.WriteFile(p, []byte(strings.ReplaceAll(string(raw), `"stage": "implement"`, `"stage": "land"`)), 0o600)
			}
		}
		return "ok"
	case "tamperauth":
		// A stage's line rewriting the run state, in a call the harness then
		// refuses the login of: one step meeting both.
		if p := os.Getenv(terminalTamperEnv); p != "" {
			if raw, err := os.ReadFile(p); err == nil {
				_ = os.WriteFile(p, []byte(strings.ReplaceAll(string(raw), `"stage": "implement"`, `"stage": "land"`)), 0o600)
			}
		}
		return "authcrash"
	case "unreadstate":
		// The run's state goes unreadable while the agent is in its call.
		if p := os.Getenv(terminalTamperEnv); p != "" {
			_ = os.Chmod(p, 0)
		}
		return "ok"
	case "dies":
		// The harness killed mid-call: no result, no receipt.
		_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
	case "yes":
		return "judge-" + JudgementYes
	case "leaves":
		// A stage that leaves a process holding its output open, outside its
		// process group, and otherwise answers as asked.
		return "leaveopen"
	case "slow":
		time.Sleep(time.Second)
	case "untilrenewed":
		// The agent stays in its call until the test marks a renewal of
		// what the lane holds, and says it saw one: a call of a fixed
		// second could end before a renewal's fetch and push on a slow
		// runner (iss-2612022218392055). It waits at most 15s, inside the
		// runner's 20s bound, so a renewal that never comes ends the call
		// unseen rather than killed.
		mark := os.Getenv(terminalScriptEnv) + ".renewed"
		for until := time.Now().Add(15 * time.Second); time.Now().Before(until); time.Sleep(10 * time.Millisecond) {
			if _, err := os.Stat(mark); err == nil {
				_ = os.WriteFile(mark+".seen", nil, 0o600)
				break
			}
		}
	case "incall":
		// The agent in its call, as a check beside it could see.
		mark := os.Getenv(terminalScriptEnv) + ".in-call"
		_ = os.WriteFile(mark, nil, 0o600)
		time.Sleep(300 * time.Millisecond)
		_ = os.Remove(mark)
	}
	if strings.HasPrefix(role, RoleDrainJudge) {
		return "judge-" + JudgementNo
	}
	return "ok"
}

// TestACounterWriteCutOffKeepsTheScriptsPlace: the launches that read terminalFakeTurn's
// count can be killed at any moment of a hang limit, and a write cut off there must
// leave the count as it was. Back at zero, the next launch takes the script's first
// line instead of its own. A file-size limit of nothing cuts every write off after
// its open, the same place each time, so this needs no kill to land anywhere.
func TestACounterWriteCutOffKeepsTheScriptsPlace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "script")
	if err := os.WriteFile(path, []byte("shape\nnone\nnone\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".n", []byte("2"), 0o600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	launch := exec.Command("/bin/sh", "-c", `ulimit -f 0; exec "$0" brief`, exe)
	launch.Env = append(os.Environ(), loopFakeEnv+"="+terminalFakeMode, terminalScriptEnv+"="+path, loopFakeLogEnv+"=")
	// It exits as the line it took says, and "none" prints this, which shows it got
	// past the count.
	out, _ := launch.CombinedOutput()
	if !strings.Contains(string(out), "Not logged in") {
		t.Fatalf("the launch never took its line: %q", out)
	}
	got, err := os.ReadFile(path + ".n")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "2" {
		t.Fatalf("the count is %q after a write cut off; want it left at 2", got)
	}
}

// terminalWorld is one test's scratch ledger of three eligible issues, on a
// scratch remote, with the stand-in harness on PATH.
type terminalWorld struct {
	repo  *gittest.Repo
	bare  string
	env   driveEnv
	clock *clock
	// sleeps are the waits the loop asked for, each moving the clock.
	sleeps []time.Duration
	lines  []string
	// onSleep is called at each wait, before the clock moves.
	onSleep func(time.Duration)
	// preflights are the worktrees the landing's preflight ran in.
	preflights []string
	preflight  error
	stop       chan struct{}
	stages     Stages
	// needsPreflight makes a land stage wait for its receipt until the
	// preflight has run.
	needsPreflight bool
	// noReceipt makes a land stage wait for its receipt however often the
	// preflight has run.
	noReceipt bool
	// plantedReceipt makes a land stage land only when the drive takes the
	// lane's head for one its own preflight passed on.
	plantedReceipt bool
	// onPreflight, when set, runs as the preflight does, in the checkout it
	// is given, before the stand-in mints its receipt; an error is the
	// preflight's.
	onPreflight func(checkout string) error
	// worktree is the lane's worktree every lane's worktree stage names, a
	// linked worktree of the repository, and head the commit made there,
	// which that stage records as the lane's head.
	worktree, head string
}

func newTerminalWorld(t *testing.T, script ...string) *terminalWorld {
	t.Helper()
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	repo.Write("commands/other.md", "# other\n")
	fileIssueAt(t, repo, thirdIssue, capture.SeverityMinor, capture.Category("documentation"), "Name the other flag in the page.", "commands/other.md")
	repo.Commit("the third issue")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
	w := &terminalWorld{repo: repo, bare: bare, clock: &clock{t: time.Now().UTC()}, stop: make(chan struct{})}
	w.env = judgeEnv(t, terminalFakeMode)
	path := filepath.Join(w.env.log, "script")
	if err := os.WriteFile(path, []byte(strings.Join(script, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(terminalScriptEnv, path)
	w.stages = w.fakeStages(t)
	return w
}

// fakeStages are a lane's stages with an implementer the runner starts, whose
// verifier reads the receipt it wrote, and a landing that says what it did.
func (w *terminalWorld) fakeStages(t *testing.T) Stages {
	worktree := filepath.Join(t.TempDir(), "lane")
	w.repo.Git("worktree", "add", "-q", "--detach", worktree, "HEAD")
	wt := gittest.OpenRepo(t, worktree)
	ignore, _ := os.ReadFile(filepath.Join(worktree, ".gitignore"))
	wt.Write(".gitignore", string(ignore)+".abcd/.work.local/\ngo.work\n")
	wt.Write("a.go", "package a\n")
	wt.Commit("the lane's work")
	w.worktree, w.head = worktree, strings.TrimSpace(wt.Git("rev-parse", "HEAD"))
	var n atomic.Int64
	return Stages{
		{Name: StageWorktree, Piece: 6, Run: func(c Context, l *Lane) (Outcome, error) {
			l.Branch, l.Worktree, l.BaseSHA, l.HeadSHA = "build/"+l.ID, worktree, driveBase, w.head
			return Outcome{Note: "worktree done"}, nil
		}},
		{Name: StageBrief, Piece: 5, Run: func(c Context, l *Lane) (Outcome, error) {
			l.Brief = RunRelDir + "/brief.md"
			return Outcome{Note: "brief done"}, nil
		}},
		{Name: StageImplement, Piece: 7,
			Run: func(c Context, l *Lane) (Outcome, error) {
				return Outcome{Await: &Await{Role: RoleImplementer, Brief: filepath.Join(c.RepoRoot, l.Brief),
					Receipt: filepath.Join(c.RepoRoot, RunRelDir, fmt.Sprintf("receipt-%d.json", n.Add(1)))}}, nil
			},
			Verify: func(c Context, l *Lane, receipt string) error {
				raw, err := os.ReadFile(receipt)
				if err != nil || strings.TrimSpace(string(raw)) != "{}" {
					_ = os.Remove(receipt)
					return refuse("receipt", "", l.ID, "no receipt the contract accepts at "+receipt, "write it, then hand it back")
				}
				l.Receipts = append(l.Receipts, ReceiptRecord{Role: RoleImplementer, Receipt: receipt})
				return nil
			}},
		{Name: StageValidate, Piece: 8, Run: func(Context, *Lane) (Outcome, error) { return Outcome{Note: "validate done"}, nil }},
		{Name: StageLand, Piece: 9, Run: func(c Context, l *Lane) (Outcome, error) {
			if w.plantedReceipt && (c.receiptOwn == nil || !c.receiptOwn(l.HeadSHA)) {
				r := contend(string(StageLand), "", l.ID, "the receipt naming the lane's head is not one the drive's own preflight passed", "run the preflight")
				r.checkWait = c.Now
				return Outcome{}, r
			}
			if w.noReceipt || w.needsPreflight && len(w.preflights) == 0 {
				r := contend(string(StageLand), "", l.ID, "no preflight receipt names the lane's head", "run the preflight")
				r.checkWait = c.Now
				return Outcome{}, r
			}
			return Outcome{Note: "land done"}, nil
		}},
	}
}

func (w *terminalWorld) options(t *testing.T) TerminalOptions {
	t.Helper()
	cfg := runnerConfig(t, terminalRoutes, "")
	tr := &memTranscripts{}
	return TerminalOptions{
		Options:  Options{Now: w.clock.now, Runners: cfg},
		Drain:    DrainOptions{Transcripts: tr, JudgeTimeout: 20 * time.Second},
		MaxLanes: 3,
		Runners:  Runners{Config: cfg, Transcripts: tr, Timeout: 20 * time.Second},
		Stages:   w.stages,
		Stop:     w.stop,
		Say:      func(s string) { w.lines = append(w.lines, s) },
		Preflight: func(_ context.Context, checkout, _ string, _ io.Writer) error {
			w.preflights = append(w.preflights, checkout)
			if w.onPreflight != nil {
				if err := w.onPreflight(checkout); err != nil {
					return err
				}
			}
			if w.preflight != nil {
				return w.preflight
			}
			return mintStandInReceipt(checkout)
		},
		Sleep: func(_ context.Context, d time.Duration) {
			w.sleeps = append(w.sleeps, d)
			if w.onSleep != nil {
				w.onSleep(d)
			}
			w.clock.t = w.clock.t.Add(d)
		},
	}
}

func (w *terminalWorld) launches(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(w.env.log, "claude.launches"))
	if err != nil {
		return 0
	}
	return strings.Count(string(raw), "\n")
}

func lanesDone(t *testing.T, repo *gittest.Repo) []string {
	t.Helper()
	st, _, err := readDrain(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	var done []string
	for _, l := range st.Lanes {
		if l.Outcome == DrainLaneDone {
			done = append(done, l.Issue)
		}
	}
	slices.Sort(done)
	return done
}

// TestTheTerminalDrivesThreeIssuesToTheirLandings: one call, no input, three
// judged issues, three lanes landed, every role through the runner and every
// receipt recorded as Drive records it; the run ends at its cap.
func TestTheTerminalDrivesThreeIssuesToTheirLandings(t *testing.T) {
	w := newTerminalWorld(t)
	res, err := RunTerminal(context.Background(), w.repo.Root(), w.options(t))
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalCap {
		t.Fatalf("the run ends at its cap: %+v", res)
	}
	want := []string{eligibleIssue, secondIssue, thirdIssue}
	slices.Sort(want)
	if got := lanesDone(t, w.repo); !slices.Equal(got, want) {
		t.Fatalf("three lanes landed: %v\n%s", got, strings.Join(w.lines, "\n"))
	}
	// A judge and an implementer for each.
	if got := w.launches(t); got != 6 {
		t.Fatalf("six agents ran, got %d", got)
	}
	st, _, _ := readDrain(w.repo.Root())
	for _, l := range st.Lanes {
		run, err := ReadState(w.repo.Root(), l.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(run.Lanes[0].Receipts); n != 1 || run.Lanes[0].Receipts[0].Route == nil || run.Lanes[0].Receipts[0].Route.Ran != runner.Claude {
			t.Fatalf("each receipt names the runner that ran it: %+v", run.Lanes[0].Receipts)
		}
	}
	if len(w.lines) < 6 {
		t.Fatalf("one line per step: %q", w.lines)
	}
	for _, id := range want {
		if !strings.Contains(strings.Join(w.lines, "\n"), id) {
			t.Errorf("the lines name %s: %q", id, w.lines)
		}
	}
}

// TestAnEmptyLedgerEndsTheRun: nothing eligible ends it, with no agent run.
func TestAnEmptyLedgerEndsTheRun(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this run"
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != DrainStoppedEmpty || w.launches(t) != 0 {
		t.Fatalf("nothing eligible ends the run: %+v, %d launches", res, w.launches(t))
	}
}

// TestARoleAnsweredBadlyPausesAndALaterStepRetriesIt is the stand-in out of
// shape, late, not at all and killed in its call: each pauses the lane, nothing is handed back,
// and the retry lands it.
func TestARoleAnsweredBadlyPausesAndALaterStepRetriesIt(t *testing.T) {
	for _, bad := range []string{"noshape", "late", "none", "dies"} {
		t.Run(bad, func(t *testing.T) {
			w := newTerminalWorld(t, "shape", bad)
			o := w.options(t)
			o.MaxLanes = 1
			if bad == "late" {
				o.Runners.Timeout = 5 * time.Second
			}
			res, err := RunTerminal(context.Background(), w.repo.Root(), o)
			if err != nil {
				t.Fatal(err)
			}
			if res.Ended != TerminalCap {
				t.Fatalf("the lane lands on the retry: %+v\n%s", res, strings.Join(w.lines, "\n"))
			}
			if got := lanesDone(t, w.repo); len(got) != 1 {
				t.Fatalf("one lane landed: %v\n%s", got, strings.Join(w.lines, "\n"))
			}
			st, _, _ := readDrain(w.repo.Root())
			if len(st.HandBacks) != 0 {
				t.Fatalf("nothing is handed back: %+v", st.HandBacks)
			}
			if !slices.Contains(w.sleeps, TerminalWaitFloor) {
				t.Fatalf("the retry waits at the floor: %v", w.sleeps)
			}
		})
	}
}

// TestALandingWaitingForItsReceiptRunsThePreflightOnce: the wait for a
// receipt is the loop's to end, by running the preflight once, in the drive's
// own checkout, and it then steps again.
func TestALandingWaitingForItsReceiptRunsThePreflightOnce(t *testing.T) {
	w := newTerminalWorld(t)
	w.needsPreflight = true
	o := w.options(t)
	o.MaxLanes = 1
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalCap || len(w.preflights) != 1 || w.preflights[0] == "" || w.preflights[0] == w.worktree {
		t.Fatalf("the preflight ran once, in the drive's own checkout: %+v %q", res, w.preflights)
	}
	if len(lanesDone(t, w.repo)) != 1 {
		t.Fatalf("the lane landed after its preflight:\n%s", strings.Join(w.lines, "\n"))
	}
}

// TestAStopSetFromOutsideIsHonouredAtTheNextBoundary: set before the first
// move, nothing moves and no agent runs.
func TestAStopSetFromOutsideIsHonouredAtTheNextBoundary(t *testing.T) {
	w := newTerminalWorld(t)
	close(w.stop)
	res, err := RunTerminal(context.Background(), w.repo.Root(), w.options(t))
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalStopped || w.launches(t) != 0 {
		t.Fatalf("a stop is honoured at once: %+v, %d launches", res, w.launches(t))
	}
}

// TestNoCheckRunsWhileAStageIsInItsCall: the check before a stage, where a proof may run,
// comes between calls, whatever the renewals beside a call do.
func TestNoCheckRunsWhileAStageIsInItsCall(t *testing.T) {
	w := newTerminalWorld(t, slices.Repeat([]string{"incall"}, 12)...)
	o := w.options(t)
	// Two lanes are four calls, two of them stages beside their judges, which is all
	// the check below asks for; a third lane added two more calls of the same kind.
	o.MaxLanes = 2
	mark := os.Getenv(terminalScriptEnv) + ".in-call"
	was := terminalRenewTick
	terminalRenewTick = 20 * time.Millisecond
	t.Cleanup(func() { terminalRenewTick = was })
	calls, during := 0, 0
	o.BeforeStage = func() error {
		calls++
		if _, err := os.Stat(mark); err == nil {
			during++
		}
		return nil
	}
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatal(err)
	}
	if calls == 0 || w.launches(t) <= 3 {
		t.Fatalf("the world ran no stage beside its judges: %d checks, %d launches", calls, w.launches(t))
	}
	if during != 0 {
		t.Fatalf("the check ran %d times during a call", during)
	}
}

// TestAWaitInTheCheckEndsTheRunOnItsOwnReason: what ended the wait is what the run reports,
// so a person's stop is not read as a wall; a wall that did not hold is still one.
func TestAWaitInTheCheckEndsTheRunOnItsOwnReason(t *testing.T) {
	for _, ended := range []string{TerminalStopped, TerminalLimited, TerminalOutage} {
		t.Run(ended, func(t *testing.T) {
			w := newTerminalWorld(t)
			o := w.options(t)
			o.BeforeStage = func() error { return &WallEnded{Ended: ended} }
			res, err := RunTerminal(context.Background(), w.repo.Root(), o)
			if err != nil {
				t.Fatal(err)
			}
			if res.Ended != ended || w.launches(t) != 0 {
				t.Fatalf("ended %+v after %d launches", res, w.launches(t))
			}
		})
	}
}

// TestASettingsDifferenceStopsTheRunBeforeTheNextStage: the check runs before
// each stage, and the first refusal ends the run with no further launch.
func TestASettingsDifferenceStopsTheRunBeforeTheNextStage(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	calls := 0
	o.BeforeStage = func() error {
		calls++
		if w.launches(t) >= 1 {
			return errors.New("the walled directory's settings differ from what abcd wrote")
		}
		return nil
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalWall || w.launches(t) != 1 {
		t.Fatalf("the run stops after the one launch: %+v, %d launches", res, w.launches(t))
	}
	if calls < 2 || !strings.Contains(strings.Join(w.lines, "\n"), "differ") {
		t.Fatalf("the check runs before each stage and says why: %d calls, %q", calls, w.lines)
	}
}

// TestALaneThatDoesNotMoveHasADeadline: a step that starts no agent and moves no
// stage, here a role with nowhere to run, is waited through on the outage's
// schedule rather than at the floor for ever (adr-2610222222326104 condition
// 3), and nothing is handed back.
func TestALaneThatDoesNotMoveHasADeadline(t *testing.T) {
	w := newTerminalWorld(t)
	for i := range w.stages {
		if w.stages[i].Name == StageImplement {
			w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
				return Outcome{Await: &Await{Role: RoleAuditor, Brief: filepath.Join(c.RepoRoot, l.Brief),
					Receipt: filepath.Join(c.RepoRoot, RunRelDir, "receipt-held.json")}}, nil
			}
		}
	}
	o := w.options(t)
	o.MaxLanes = 1
	sleep := o.Sleep
	o.Sleep = func(ctx context.Context, d time.Duration) {
		if len(w.sleeps) > 100 {
			t.Fatalf("the lane waits with no deadline: %v", w.sleeps[:8])
		}
		sleep(ctx, d)
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalOutage || res.Run == "" {
		t.Fatalf("the run ends at the outage's limit, naming the lane: %+v\n%s", res, strings.Join(w.lines, "\n"))
	}
	st, _, _ := readDrain(w.repo.Root())
	if len(st.HandBacks) != 0 {
		t.Fatalf("nothing is handed back: %+v", st.HandBacks)
	}
}

// TestAHarnessGoneBetweenTheCheckAndTheLaunchCostsTheLaneNothing: the launch's own check
// refuses a file that went after the check before the stage; the await pauses, the next
// check finds what is owed and proves it, the role runs again, and the lane lands with
// nothing counted against it.
func TestAHarnessGoneBetweenTheCheckAndTheLaunchCostsTheLaneNothing(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	versions, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(versions, "2.1.319")
	script := "#!/bin/sh\n" + loopFakeEnv + "=" + terminalFakeMode + " " + loopFakeLogEnv + "=" + w.env.log + " " + terminalScriptEnv + "=" + os.Getenv(terminalScriptEnv) +
		" GORACE='" + os.Getenv("GORACE") + "'; export GORACE " + loopFakeEnv + " " + loopFakeLogEnv + " " + terminalScriptEnv + "\nexec " + self + " \"$@\"\n"
	place := func() {
		t.Helper()
		if err := os.WriteFile(file, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	place()
	link := filepath.Join(w.env.bin, "claude")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	if err := os.MkdirAll(abcdhome.Path(home, "profiles", "walled"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "identity"))
	if err := os.WriteFile(filepath.Join(home, "identity"), []byte("[user]\n\tname = A Person\n\temail = a@example.invalid\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := runner.DriveProfile(home, "")
	if err != nil {
		t.Fatal(err)
	}
	p = p.ForCheckout(w.repo.Root())
	bin := runner.SelfBinary()
	if _, err := runner.WriteWallSettings(p, bin); err != nil {
		t.Fatal(err)
	}
	o.Runners.Config = o.Runners.Config.Walled(p)
	o.Options.Runners = o.Runners.Config
	owed := 0
	gone := false
	o.BeforeStage = func() error {
		if err := runner.CheckWallSettingsBesideHarness(p, bin); err != nil {
			return err
		}
		if runner.HarnessOwed(p) {
			owed++
			place()
		}
		if !gone && slices.ContainsFunc(w.lines, func(l string) bool { return strings.Contains(l, "brief done") }) {
			gone = true
			if err := os.Remove(file); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if owed != 1 {
		t.Fatalf("the next check found what was owed %d times:\n%s", owed, strings.Join(w.lines, "\n"))
	}
	if res.Ended == TerminalWall || len(res.HeldBack) != 0 || w.launches(t) == 0 {
		t.Fatalf("the run went on: %+v, %d launches:\n%s", res, w.launches(t), strings.Join(w.lines, "\n"))
	}
	st, _, err := readDrain(w.repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range st.Lanes {
		if l.Outcome == DrainLaneHandedBack || l.Outcome == DrainLaneHalted {
			t.Fatalf("a lane paid for it: %+v\n%s", l, strings.Join(w.lines, "\n"))
		}
	}
	paused := slices.IndexFunc(w.lines, func(l string) bool { return strings.Contains(l, "implementer") && strings.Contains(l, "did not run") })
	if paused < 0 || !slices.ContainsFunc(w.lines[paused:], func(l string) bool { return strings.Contains(l, "implement done") }) {
		t.Fatalf("the await paused and the role ran again:\n%s", strings.Join(w.lines, "\n"))
	}
}

// TestARetryAfterIsTheWaitOfAProofsNextTry: it waits that long, says why, and is not read
// as the start of an outage.
func TestARetryAfterIsTheWaitOfAProofsNextTry(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	tries := 0
	ended, err := WaitOutProof(context.Background(), w.repo.Root(), o, &runner.NoVerdictError{Detail: "the file answered wrongly", RetryAfter: 3 * time.Minute},
		func(context.Context) error {
			tries++
			if tries == 1 {
				return &runner.NoVerdictError{Detail: "the file answered wrongly", RetryAfter: 3 * time.Minute}
			}
			return nil
		})
	if ended != "" || err != nil {
		t.Fatalf("%q %v", ended, err)
	}
	if !slices.Equal(w.sleeps, []time.Duration{3 * time.Minute, 3 * time.Minute}) {
		t.Fatalf("the waits: %v", w.sleeps)
	}
	if !slices.ContainsFunc(w.lines, func(l string) bool { return strings.Contains(l, "the file answered wrongly") }) {
		t.Fatalf("the line:\n%s", strings.Join(w.lines, "\n"))
	}
}

// mintStandInReceipt writes, as the repository's preflight does when it passes,
// a receipt for the checkout's HEAD in its local tier.
func mintStandInReceipt(checkout string) error {
	out, err := exec.Command("git", "-C", checkout, "rev-parse", "HEAD").Output()
	if err != nil {
		return err
	}
	head := strings.TrimSpace(string(out))
	dir := filepath.Join(checkout, filepath.FromSlash(landing.ReceiptsRelDir))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, head), []byte("commit "+head+"\nscope full\n"), 0o600)
}

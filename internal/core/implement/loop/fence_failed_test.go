package loop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	fencing "github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// startingFence stands in for a fence that passed its check and goes up: it
// hands the command back, with what the fake harness is steered by.
type startingFence struct{ env []string }

func (startingFence) Check(context.Context, fencing.Admit, fencing.Policy) (fencing.Evidence, error) {
	return fencing.Evidence{}, nil
}

func (f startingFence) Wrap(_ fencing.Policy, argv, env []string) (fencing.Command, error) {
	return fencing.Command{Argv: argv, Env: append(env, f.env...), Up: func() bool { return true }}, nil
}

func (startingFence) Refusals(_, _ []byte) []fencing.Refusal { return nil }

const fencedJudgeConfig = `{"roles":{"drain-judge":{"runner":"claude"}},"runner":{"claude":{},"sandbox":{"off":false}}}`

// fencedJudgeRun is a fenced run whose judge is the stand-in harness in mode,
// behind a stand-in fence, with the environment that starts it.
func fencedJudgeRun(t *testing.T, mode string) (driveEnv, startingFence, *runner.Config) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("abcd derives a fence's policy for macOS alone")
	}
	e := judgeEnv(t, mode)
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	t.Setenv("CODEX_HOME", "")
	stand := startingFence{env: []string{loopFakeEnv + "=" + mode, loopFakeLogEnv + "=" + e.log, "GORACE=" + os.Getenv("GORACE")}}
	return e, stand, runnerConfig(t, fencedJudgeConfig, "").WithFence(stand, fencing.Evidence{Version: "test"})
}

// realRoot is repo's root as git gives a checkout's, through no link.
func realRoot(t *testing.T, repo *gittest.Repo) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func judgeLaunches(t *testing.T, e driveEnv) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(e.log, "claude.launches"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return strings.Count(string(data), "\n")
}

// fencedMove is one fenced drain that the fence's stage must refuse.
func fencedMove(t *testing.T, root string, o Options, d DrainOptions) *Refusal {
	t.Helper()
	d.Transcripts = &memTranscripts{}
	res, err := Drain(root, o, d)
	var r *Refusal
	if !errors.As(err, &r) || r.Stage != "fence" {
		t.Fatalf("want the move ended for the fence, got %+v %v", res, err)
	}
	return r
}

func awaited(t *testing.T, root string) *DrainJudging {
	t.Helper()
	st, _, err := readDrain(root)
	if err != nil {
		t.Fatal(err)
	}
	return st.Judging
}

func noFile(t *testing.T, root, rel string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s is still there: %v", rel, err)
	}
}

func passedIDs(res DrainResult) []string {
	var ids []string
	for _, p := range res.Passed {
		if p.Check == CheckNeedsPerson {
			ids = append(ids, p.ID)
		}
	}
	return ids
}

// TestAFencedDrainJudgeThatFailsHandsNothingOn: where the run is fenced, a
// judge that was started and gave no judgement ends the move, the request is
// not handed to the host's session, and the second such failure passes the
// issue over.
func TestAFencedDrainJudgeThatFailsHandsNothingOn(t *testing.T) {
	for name, mode := range map[string]string{"its launch fails": "spentcrash", "it writes no answer": "silent"} {
		t.Run(name, func(t *testing.T) {
			repo := issueRepo(t)
			root := realRoot(t, repo)
			e, _, cfg := fencedJudgeRun(t, mode)
			fenced := Options{Runners: cfg}
			// A drain already under way, with its request awaited: a first move
			// that is refused saves no state at all.
			if _, err := Drain(root, Options{}, DrainOptions{}); err != nil {
				t.Fatal(err)
			}
			r := fencedMove(t, root, fenced, DrainOptions{})
			if !strings.Contains(r.Reason, "goes to no one") || !strings.Contains(r.Remedy, "abcd drain --skip "+eligibleIssue) {
				t.Errorf("the refusal: %s / %s", r.Reason, r.Remedy)
			}
			st, _, err := readDrain(root)
			if err != nil {
				t.Fatal(err)
			}
			for _, fb := range st.JudgeFallbacks {
				if fb.Ran == runner.Host {
					t.Errorf("the receipt says the host ran the judge: %+v", fb)
				}
			}

			// The request waits in the drain's state, and is the judge's still.
			if st.Judging == nil || st.Judging.Issue != eligibleIssue || !st.Judging.FencedEnd {
				t.Fatalf("the awaited request is not marked: %+v", st.Judging)
			}
			if l := listDrain(root, st); strings.Contains(l.Next, "--judgement") || !strings.Contains(l.Next, "run `abcd drain`") {
				t.Errorf("the listing says %q", l.Next)
			}
			answer := fmt.Sprintf(`{"schema_version":1,"issue":%q,"remedy_sha256":%q,"answer":"yes","kind":"user-visible","reason":"r"}`,
				st.Judging.Issue, st.Judging.RemedySHA256)
			if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(DrainJudgementAnswerRel)), []byte(answer), 0o600); err != nil {
				t.Fatal(err)
			}
			if r := fencedMove(t, root, fenced, DrainOptions{Judgement: DrainJudgementAnswerRel}); strings.Contains(r.Remedy, "--skip") {
				t.Errorf("the refused answer's remedy names more than the drain: %s", r.Remedy)
			}

			res, err := Drain(root, fenced, DrainOptions{Transcripts: &memTranscripts{}})
			if err != nil {
				t.Fatalf("the second failure ends the move in a refusal: %v", err)
			}
			if n := judgeLaunches(t, e); n != 2 {
				t.Errorf("the judge was started %d times", n)
			}
			if res.Judged != nil || res.Judging != nil || !slices.Equal(passedIDs(res), []string{eligibleIssue}) {
				t.Errorf("want the issue passed over: judged %+v, judging %+v, passed %+v", res.Judged, res.Judging, res.Passed)
			}
			noFile(t, root, drainFencedJudgeRel)
		})
	}
}

// TestAFencedDrainWithNoStateDoesNotStopAtOneIssue: a first move that is
// refused saves no state, and the failures are counted all the same, so the
// drain passes on to the next issue.
func TestAFencedDrainWithNoStateDoesNotStopAtOneIssue(t *testing.T) {
	repo := drainRepo(t)
	root := realRoot(t, repo)
	e, _, cfg := fencedJudgeRun(t, "silent")
	fenced := Options{Runners: cfg}
	if r := fencedMove(t, root, fenced, DrainOptions{}); !strings.Contains(r.Reason, secondIssue) {
		t.Fatalf("the first move: %s", r.Reason)
	}
	if r := fencedMove(t, root, fenced, DrainOptions{}); !strings.Contains(r.Reason, eligibleIssue) {
		t.Fatalf("the second move stays at one issue: %s", r.Reason)
	}
	res, err := Drain(root, fenced, DrainOptions{Transcripts: &memTranscripts{}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Complete || !slices.Equal(passedIDs(res), []string{secondIssue, eligibleIssue}) {
		t.Errorf("want both passed over and the drain ended: %+v %+v", res.Complete, res.Passed)
	}
	if n := judgeLaunches(t, e); n != 4 {
		t.Errorf("each issue's judge is started twice, not %d launches", n)
	}
	noFile(t, root, drainJudgeFailedRel)
}

// TestAFailureApartFromTheJudgePassesNothingOver: a usage limit is no failure
// of the judge's own: each move ends, names no --skip, and counts nothing.
func TestAFailureApartFromTheJudgePassesNothingOver(t *testing.T) {
	repo := issueRepo(t)
	root := realRoot(t, repo)
	_, _, cfg := fencedJudgeRun(t, "ratelimit")
	for move := 1; move <= 3; move++ {
		if r := fencedMove(t, root, Options{Runners: cfg}, DrainOptions{}); strings.Contains(r.Remedy, "--skip") {
			t.Errorf("move %d: %s", move, r.Remedy)
		}
	}
	noFile(t, root, drainJudgeFailedRel)
}

// TestAFencedJudgesRequestStaysItsOwn: the mark is on disk before the judge
// starts, and a later judge that cannot be started leaves it standing.
func TestAFencedJudgesRequestStaysItsOwn(t *testing.T) {
	repo := issueRepo(t)
	root := realRoot(t, repo)
	e, _, cfg := fencedJudgeRun(t, "silent")
	if _, err := Drain(root, Options{}, DrainOptions{}); err != nil {
		t.Fatal(err)
	}
	var atStart []byte
	fencedMove(t, root, Options{Runners: cfg, JudgeStarting: func(string) {
		atStart, _ = os.ReadFile(filepath.Join(root, filepath.FromSlash(drainFencedJudgeRel)))
	}}, DrainOptions{})
	if !strings.HasPrefix(string(atStart), eligibleIssue+" ") {
		t.Errorf("the mark when the judge started: %q", atStart)
	}
	if err := os.Remove(filepath.Join(e.bin, "claude")); err != nil {
		t.Fatal(err)
	}
	if r := fencedMove(t, root, Options{Runners: cfg}, DrainOptions{}); !strings.Contains(r.Reason, "was not started") {
		t.Errorf("the second move says %s", r.Reason)
	}
	if j := awaited(t, root); j == nil || !j.FencedEnd {
		t.Errorf("the mark is gone: %+v", j)
	}
}

// TestAMarkedRequestIsNeverLeftWithNoWayOn: a plain `abcd drain` moves a
// marked request on, with an origin and without, whether the judge has since
// been routed to the host or the request was asked before.
func TestAMarkedRequestIsNeverLeftWithNoWayOn(t *testing.T) {
	for name, origin := range map[string]bool{"no origin": false, "an origin": true} {
		judged := func(t *testing.T) *gittest.Repo {
			if origin {
				repo, _ := reservingDrainRepo(t, "commands/drain.md")
				return repo
			}
			return issueRepo(t)
		}
		t.Run(name+" with the judge routed to the host", func(t *testing.T) {
			repo := judged(t)
			root := realRoot(t, repo)
			_, stand, cfg := fencedJudgeRun(t, "silent")
			if _, err := Drain(root, Options{}, DrainOptions{}); err != nil {
				t.Fatal(err)
			}
			fencedMove(t, root, Options{Runners: cfg}, DrainOptions{})
			host := Options{Runners: runnerConfig(t, `{"runner":{"sandbox":{"off":false}}}`, "").
				WithFence(stand, fencing.Evidence{Version: "test"})}
			res, err := Drain(root, host, DrainOptions{Transcripts: &memTranscripts{}})
			if err != nil {
				t.Fatal(err)
			}
			if res.Judging == nil || res.Judging.FencedEnd || !strings.Contains(res.Next, "abcd drain --judgement") {
				t.Fatalf("want the request the host's: %+v %s", res.Judging, res.Next)
			}
			if res := judge(t, repo, host, res, JudgementNo, "", "r"); res.Judged == nil {
				t.Errorf("the host's answer was not taken: %+v", res)
			}
		})
		t.Run(name+" with a request asked before", func(t *testing.T) {
			repo := judged(t)
			root := realRoot(t, repo)
			e, _, cfg := fencedJudgeRun(t, "silent")
			// Asked unfenced and not answered, then again by a drive, fenced.
			if _, err := Drain(root, Options{Runners: runnerConfig(t, judgeRoutedConfig, "")},
				DrainOptions{Transcripts: &memTranscripts{}}); err != nil {
				t.Fatal(err)
			}
			fencedMove(t, root, Options{Runners: cfg}, DrainOptions{AskJudgeAgain: true})
			before := judgeLaunches(t, e)
			// This move's outcome turns on how many issues there are; that it
			// asks the judge does not.
			_, err := Drain(root, Options{Runners: cfg}, DrainOptions{Transcripts: &memTranscripts{}})
			var r *Refusal
			if err != nil && !errors.As(err, &r) {
				t.Fatal(err)
			}
			if n := judgeLaunches(t, e); n <= before {
				t.Errorf("a plain drain did not ask the judge: %d launches, %d before", n, before)
			}
		})
	}
}

// TestASkippedMarkedRequestIsLetGoShortOfTheQueue: a move that ends at its
// limit on lanes in work, before it walks the queue, still lets go of a marked
// request over an issue the skip list holds back.
func TestASkippedMarkedRequestIsLetGoShortOfTheQueue(t *testing.T) {
	repo, _ := reservingDrainRepo(t, "commands/drain.md")
	ceilingOnOrigin(t, repo, `{"drain": {"in_work_max": 2}}`)
	if first := drainToLane(t, repo, Options{}, DrainOptions{}); first.Start == nil {
		t.Fatalf("no lane opened: %+v", first)
	}
	res, err := Drain(repo.Root(), Options{}, DrainOptions{})
	if err != nil || res.Judging == nil || res.Judging.Issue != eligibleIssue {
		t.Fatalf("want the next issue's judgement awaited: %+v %v", res.Judging, err)
	}
	// The limit is brought to the one lane already in work, and the request
	// made a fenced judge's.
	st, _, err := readDrain(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	limit := bundledInWorkMax()
	st.InWorkMax, st.Judging.FencedEnd = &limit, true
	if err := writeDrain(repo.Root(), st); err != nil {
		t.Fatal(err)
	}
	cfg := runnerConfig(t, fencedJudgeConfig, "")
	if _, err := Drain(repo.Root(), Options{Runners: cfg},
		DrainOptions{Skip: []string{eligibleIssue}, SkipReason: "its judge fails"}); err != nil {
		t.Fatal(err)
	}
	if j := awaited(t, repo.Root()); j != nil {
		t.Errorf("a request is still awaited over the issue left out: %+v", j)
	}
	if liveOnOrigin(t, repo.Root(), eligibleIssue) {
		t.Error("its hold is still live")
	}
}

// TestARefusedJudgeAnswerIsNotQuoted: an answer that does not parse or does not
// fit is said so, with none of its words.
func TestARefusedJudgeAnswerIsNotQuoted(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for body, want := range map[string]string{
		`{"XYZZY":1}`: "does not parse",
		`{"schema_version":1,"issue":"XYZZY","answer":"XYZZY","reason":"r"}`: "does not fit",
	} {
		if err := root.WriteFile(drainJudgeAnswerName, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := readRoutedAnswer(root, DrainJudging{Issue: eligibleIssue}, capture.DrainPlan{}, time.Now())
		if err == nil || strings.Contains(err.Error(), "XYZZY") || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", body, err)
		}
	}
}

// TestAFencedDrainJudgeThatNeverStartedIsTheHosts: a judge that was never
// started has read nothing, so its request is the host's in a fenced run too.
func TestAFencedDrainJudgeThatNeverStartedIsTheHosts(t *testing.T) {
	repo := issueRepo(t)
	root := realRoot(t, repo)
	e, _, cfg := fencedJudgeRun(t, "judge-no")
	// No harness on PATH, which holds this directory alone.
	if err := os.Remove(filepath.Join(e.bin, "claude")); err != nil {
		t.Fatal(err)
	}
	res, err := Drain(root, Options{Runners: cfg}, DrainOptions{Transcripts: &memTranscripts{}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Judging == nil || res.Judging.FencedEnd || !strings.Contains(res.Next, "abcd drain --judgement") {
		t.Errorf("want the request left to the host: %+v %s", res.Judging, res.Next)
	}
	noFile(t, root, drainFencedJudgeRel)
}

// TestARefusalForTheFenceClaimsNoMoreThanItKnows: a launch refused for the
// fence may have been ended as it started, so the refusal does not say that
// nothing was started.
func TestARefusalForTheFenceClaimsNoMoreThanItKnows(t *testing.T) {
	r := fencedRefusal("", "the drain judge", &runner.Failure{
		Detail: "claude was ended as it started, since abcd could not write the mark that says its fence is up"})
	for _, said := range []string{r.Reason, r.Remedy} {
		if strings.Contains(said, "was not started") || strings.Contains(said, "nothing was started") {
			t.Errorf("it says %q", said)
		}
	}
}

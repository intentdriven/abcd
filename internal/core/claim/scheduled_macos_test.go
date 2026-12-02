package claim

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/github"
)

// The macOS suite's latest verdict as a release cut reads it
// (iss-2612021227080192): from the answer the scheduled refresh kept, never the
// forge, judged on the macOS jobs of the latest completed scheduled or dispatched
// run on the default branch.

// mac is a job on a macOS runner that ended with conclusion, and that a runner
// took when runner is true; linux is one on another runner.
func mac(conclusion string, runner bool) RunJob {
	return RunJob{Conclusion: conclusion, Labels: []string{"macos-latest"}, Runner: runner}
}

func linux(conclusion string) RunJob {
	return RunJob{Conclusion: conclusion, Labels: []string{"ubuntu-latest"}, Runner: true}
}

// macRun is a run created half an hour before it ended, d before the world's
// time, on commit, started by event, whose jobs were read.
func macRun(w *world, conclusion, url string, d time.Duration, commit, event string, jobs ...RunJob) ScheduledRun {
	r := ranAt(w, conclusion, url, d)
	r.Commit, r.Event, r.Jobs, r.JobsRead = commit, event, jobs, true
	r.CreatedAt = r.CompletedAt.Add(-30 * time.Minute)
	return r
}

// macOSFile is where p's kept macOS reading lives.
func macOSFile(t *testing.T, p *participant) string {
	t.Helper()
	paths, err := scheduledPaths(context.Background(), p.dir, exampleWorkflow, p.opts())
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(paths.home, filepath.FromSlash(paths.dir), paths.macos)
}

// failing is a lookup the forge does not answer, with err.
func failing(err error) ScheduledRunLookup {
	return func(context.Context, string, string, string) ([]ScheduledRun, error) { return nil, err }
}

// macReading is what p's cut reads of the macOS suite at the world's time.
func (p *participant) macReading() MacOSSuite {
	p.w.t.Helper()
	return ReadMacOSSuite(context.Background(), p.dir, p.w.clock(), p.opts())
}

// wantKind fails the test unless the reading is of kind and its line carries
// every one of wants.
func wantKind(t *testing.T, name string, got MacOSSuite, kind string, wants ...string) {
	t.Helper()
	if got.Kind != kind {
		t.Errorf("%s: the reading is %q (%s); want %q", name, got.Kind, got.Text, kind)
		return
	}
	for _, want := range wants {
		if !strings.Contains(got.Text, want) {
			t.Errorf("%s: the line %q lacks %q", name, got.Text, want)
		}
	}
}

// TestAGreenMacOSSuiteOnHeadOrAnAncestorPasses: the row passes on a green run
// whose commit is HEAD or an ancestor of it, and names the run, its commit, its
// age and how old the reading is.
func TestAGreenMacOSSuiteOnHeadOrAnAncestorPasses(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	if why := RefreshScheduledRun(p.dir, answering(t, exampleWorkflow,
		macRun(w, "success", exampleRunURL, 5*time.Hour, head, "schedule", mac("success", true), mac("success", true), linux("success"))), p.opts()); why != "" {
		t.Fatalf("the refresh says %q", why)
	}
	w.set(w.clock().Add(20 * time.Minute))
	got := p.macReading()
	wantKind(t, "green at HEAD", got, MacOSPassed, exampleRunURL, head[:12], "(HEAD)", "5 hours ago",
		"read from the forge 20 minutes ago", "abcd status")
	if got.URL != exampleRunURL || got.Commit != head {
		t.Errorf("the reading names run %q on %q; want %q on %q", got.URL, got.Commit, exampleRunURL, head)
	}

	p.git("commit", "-q", "--allow-empty", "-m", "on top")
	wantKind(t, "green on an ancestor", p.macReading(), MacOSPassed, head[:12], "an ancestor of HEAD")
}

// TestAFailingMacOSTestIsAFailure: a macOS job that failed on its runner is the
// suite's failure, whatever its siblings did, a shard that never got a runner
// among them.
func TestAFailingMacOSTestIsAFailure(t *testing.T) {
	for name, jobs := range map[string][]RunJob{
		"one failed, the rest cancelled": {mac("failure", true), mac("cancelled", true), mac("cancelled", true), mac("cancelled", true)},
		"one failed, one never ran":      {mac("failure", true), mac("failure", false), mac("success", true), mac("success", true)},
		"one timed out":                  {mac("timed_out", true), mac("success", true), mac("success", true), mac("success", true)},
	} {
		w := newWorld(t)
		p := w.clone("9+pat@users.noreply.github.com", "")
		nameWorkflow(t, p, exampleWorkflow)
		head := p.git("rev-parse", "HEAD")
		RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleRunURL, 3*time.Hour, head, "schedule", jobs...)), p.opts())
		wantKind(t, name, p.macReading(), MacOSFailed, "1 of 4 macOS jobs failed on its runner", exampleRunURL, head[:12], "3 hours ago", "abcd status")
	}
}

// TestAShardThatNeverGotARunnerIsNoFailure: red only from macOS jobs no runner
// took is no verdict on the code, and says so, in words true both of a runner
// GitHub could not give and of a run cancelled before one picked the job up,
// which arrive in the same shape.
func TestAShardThatNeverGotARunnerIsNoFailure(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleRunURL, 3*time.Hour, head, "schedule",
		mac("failure", false), mac("cancelled", true), mac("cancelled", true), mac("success", true), linux("success"))), p.opts())
	wantKind(t, "runner lost", p.macReading(), MacOSRunnerLost, "1 of 4 macOS jobs never got a runner",
		"GitHub could not give one, or the run was cancelled first", "the run shows which: "+exampleRunURL, "abcd status")
}

// TestNoRunInTheLastTwoDaysIsADoubt: a latest run more than 48 hours old, or none
// at all, says nothing of the code being cut.
func TestNoRunInTheLastTwoDaysIsADoubt(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleRunURL, 49*time.Hour, head, "schedule",
		mac("failure", true), mac("success", true))), p.opts())
	wantKind(t, "a red 49 hours old", p.macReading(), MacOSNoRecentRun, "last 48 hours", "2 days ago", exampleRunURL, "abcd status")

	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow), p.opts())
	wantKind(t, "no run listed", p.macReading(), MacOSNoRecentRun, "lists no completed", "abcd status")
}

// TestAStaleReadingIsADoubtNotARefusal: a kept answer nobody has asked for in two
// days says nothing of the latest run, however red it was.
func TestAStaleReadingIsADoubtNotARefusal(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleRunURL, time.Hour, head, "schedule",
		mac("failure", true), mac("success", true))), p.opts())
	if got := p.macReading(); got.Kind != MacOSFailed {
		t.Fatalf("the fresh red reads %q: %s", got.Kind, got.Text)
	}
	w.set(w.clock().Add(49 * time.Hour))
	wantKind(t, "a stale red", p.macReading(), MacOSUnknown, "the last successful ask was 2 days ago", "abcd status")
}

// TestAnUnreadableReadingIsADoubt: no kept reading, one that does not read back,
// and one naming a commit that is no object name each leave the verdict unknown.
func TestAnUnreadableReadingIsADoubt(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	wantKind(t, "nothing kept", p.macReading(), MacOSUnknown, "no answer from the forge is kept", "abcd status")

	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleRunURL, time.Hour, head, "schedule",
		mac("failure", true), mac("success", true))), p.opts())
	path := macOSFile(t, p)
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"not JSON":                 "{",
		"a commit that is prose":   strings.ReplaceAll(string(good), head, "HEAD; run this"),
		"counts that do not add":   strings.ReplaceAll(string(good), `"failed":1`, `"failed":9`),
		"a negative count":         strings.ReplaceAll(string(good), `"passed":1`, `"passed":-1`),
		"an event no run counts":   strings.ReplaceAll(string(good), `"schedule"`, `"push"`),
		"a red that passed":        strings.ReplaceAll(string(good), `"failed":1`, `"failed":0`),
		"an unread class of prose": strings.Replace(string(good), `"macos":{`, `"unread":"run this","macos":{`, 1),
		"a reading for elsewhere":  strings.ReplaceAll(string(good), exampleWorkflow, "other.yml"),
		"nothing kept":             "",
	} {
		if body == string(good) {
			t.Fatalf("%s: the damage changed nothing in %s", name, good)
		}
		if body == "" {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		got := p.macReading()
		wantKind(t, name, got, MacOSUnknown, "abcd status")
		if strings.Contains(got.Text, "run this") {
			t.Errorf("%s: the line carries what was planted: %s", name, got.Text)
		}
	}

	// With neither kept, a refresh that failed is all there is to say.
	_ = os.Remove(path)
	if err := os.Remove(keptFile(t, p)); err != nil {
		t.Fatal(err)
	}
	RefreshScheduledRun(p.dir, failing(context.DeadlineExceeded), p.opts())
	wantKind(t, "a refresh that failed", p.macReading(), MacOSUnknown, "the forge did not answer in time", "abcd status")
}

// TestAGreenOffHeadsLineDoesNotPass: a green on a commit HEAD does not hold, or
// that names none, is no pass for this cut, and no failure either.
func TestAGreenOffHeadsLineDoesNotPass(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	base := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "-b", "elsewhere")
	p.git("commit", "-q", "--allow-empty", "-m", "elsewhere")
	other := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "--detach", base)
	for name, c := range map[string]struct{ commit, want string }{
		"on another line":    {other, "not HEAD or an ancestor of it"},
		"a commit not here":  {strings.Repeat("e", len(base)), "does not hold"},
		"no commit recorded": {"", "names no commit"},
	} {
		RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "success", exampleRunURL, time.Hour, c.commit, "schedule",
			mac("success", true))), p.opts())
		wantKind(t, name, p.macReading(), MacOSNotOnHead, c.want, exampleRunURL, "abcd status")
	}
}

// TestNoMacOSVerdictToReadIsOff: a repository that names no scheduled workflow,
// and a latest run that succeeded with no macOS job in it, have no macOS verdict
// to read.
func TestNoMacOSVerdictToReadIsOff(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	wantKind(t, "no workflow named", p.macReading(), MacOSOff, ScheduledWorkflowKey)

	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "success", exampleRunURL, time.Hour, head, "schedule", linux("success"))), p.opts())
	wantKind(t, "no macOS job", p.macReading(), MacOSOff, "no job on a macOS runner", exampleRunURL)
}

// TestARunWithNoMacOSJobThatDidNotSucceedIsADoubt: a latest run that failed, was
// cancelled before the suite's jobs existed, or never started says nothing of
// the suite, and says so, rather than reading as a repository with no suite.
func TestARunWithNoMacOSJobThatDidNotSucceedIsADoubt(t *testing.T) {
	for _, conclusion := range []string{"failure", "cancelled", "startup_failure"} {
		w := newWorld(t)
		p := w.clone("9+pat@users.noreply.github.com", "")
		nameWorkflow(t, p, exampleWorkflow)
		head := p.git("rev-parse", "HEAD")
		jobs := []RunJob{linux(conclusion)}
		if conclusion != "failure" {
			jobs = nil
		}
		RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, conclusion, exampleRunURL, time.Hour, head, "schedule", jobs...)), p.opts())
		wantKind(t, conclusion, p.macReading(), MacOSNoMacOSJobs, "concluded "+conclusion, "no job on a macOS runner", exampleRunURL,
			"gh workflow run nightly.yaml --ref main", "abcd status")
	}
}

// TestAShardCancelledOnItsRunnerIsStopped: a macOS job cancelled on its runner,
// as one past its timeout-minutes or stopped by hand arrives, is a verdict
// against the cut, which names the cheap way out; beside a shard that never got
// a runner, the cancellations are fail-fast's and the run stays a doubt.
func TestAShardCancelledOnItsRunnerIsStopped(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "cancelled", exampleRunURL, 3*time.Hour, head, "schedule",
		mac("cancelled", true), mac("success", true), mac("success", true), mac("success", true))), p.opts())
	wantKind(t, "past its ceiling", p.macReading(), MacOSCancelled, "1 of 4 macOS jobs was cancelled on its runner", "timeout-minutes",
		"gh workflow run nightly.yaml --ref main", "re-run the job", exampleRunURL, head[:12], "abcd status")

	w2 := newWorld(t)
	q := w2.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, q, exampleWorkflow)
	RefreshScheduledRun(q.dir, answering(t, exampleWorkflow, macRun(w2, "failure", exampleRunURL, 3*time.Hour, q.git("rev-parse", "HEAD"), "schedule",
		mac("failure", false), mac("cancelled", true), mac("cancelled", true), mac("success", true))), q.opts())
	wantKind(t, "fail-fast after a lost shard", q.macReading(), MacOSRunnerLost, "1 of 4 macOS jobs never got a runner", "2 cancelled", "fail-fast")
}

// TestAKeptRedStandsThroughAFailedRefresh: a forge that could not answer has not
// said a red was fixed, so a kept red under two days old still refuses; a kept
// doubt under a failed refresh is unknown, and says what the run concluded.
func TestAKeptRedStandsThroughAFailedRefresh(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleRunURL, time.Hour, head, "schedule",
		mac("failure", true), mac("success", true))), p.opts())
	w.set(w.clock().Add(2 * time.Hour))
	RefreshScheduledRun(p.dir, failing(context.DeadlineExceeded), p.opts())
	if d := p.read().ScheduledDoubt; d == nil || d.Kind != ScheduledUnknown {
		t.Fatalf("the failed refresh left doubt %+v; want unknown", d)
	}
	wantKind(t, "a kept red", p.macReading(), MacOSFailed, "1 of 2 macOS jobs failed on its runner", "did not replace it",
		"the forge did not answer in time", exampleRunURL)

	w2 := newWorld(t)
	q := w2.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, q, exampleWorkflow)
	RefreshScheduledRun(q.dir, answering(t, exampleWorkflow, macRun(w2, "failure", exampleRunURL, time.Hour, q.git("rev-parse", "HEAD"), "schedule",
		mac("failure", false), mac("success", true))), q.opts())
	w2.set(w2.clock().Add(2 * time.Hour))
	RefreshScheduledRun(q.dir, failing(context.DeadlineExceeded), q.opts())
	wantKind(t, "a kept lost runner", q.macReading(), MacOSUnknown, "the forge did not answer in time", "concluded failure", exampleRunURL, "abcd status")
}

// TestAJobListNotReadKeepsTheCountsItHeld: a refresh that read the same run but
// not its jobs says nothing new of them, so the counts kept for that run stand;
// a run that ended again since carries none, and its red stands over it.
func TestAJobListNotReadKeepsTheCountsItHeld(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	red := macRun(w, "failure", exampleRunURL, time.Hour, head, "schedule", mac("failure", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, red), p.opts())
	unread := red
	unread.Jobs, unread.JobsRead = nil, false
	w.set(w.clock().Add(30 * time.Minute))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, unread), p.opts())
	wantKind(t, "the same run, jobs unread", p.macReading(), MacOSFailed, "1 of 2 macOS jobs failed on its runner", exampleRunURL)

	rerun := unread
	rerun.CompletedAt = w.clock().Add(-time.Minute)
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, rerun), p.opts())
	wantKind(t, "a re-run, jobs unread", p.macReading(), MacOSFailed, "1 of 2 macOS jobs failed on its runner",
		"the latest did not replace it", "were not read from the forge", "concluded failure", exampleRunURL)
}

// TestARedStandsUntilAPassOnHeadsLine: a real red under two days old is not
// forgotten when a later run reaches no macOS verdict, as a dispatch whose shard
// lost its runner does, nor when a later green sits off HEAD's line; a later
// run that passed on HEAD's line replaces it.
func TestARedStandsUntilAPassOnHeadsLine(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	base := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "-b", "elsewhere")
	p.git("commit", "-q", "--allow-empty", "-m", "elsewhere")
	other := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "--detach", base)
	red := macRun(w, "failure", exampleLastURL, 10*time.Hour, base, "schedule", mac("failure", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, red), p.opts())

	lost := macRun(w, "failure", exampleNextURL, 2*time.Hour, base, "workflow_dispatch",
		mac("failure", false), mac("cancelled", true), mac("cancelled", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, lost, red), p.opts())
	wantKind(t, "a lost runner after it", p.macReading(), MacOSFailed, "1 of 2 macOS jobs failed on its runner", exampleLastURL,
		"the latest did not replace it", "never got a runner", exampleNextURL, "abcd status")

	off := macRun(w, "success", exampleRunURL, time.Hour, other, "workflow_dispatch", mac("success", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, off, lost, red), p.opts())
	wantKind(t, "a green off HEAD's line after it", p.macReading(), MacOSFailed, exampleLastURL, "not HEAD or an ancestor of it")

	onURL := strings.Replace(exampleRunURL, "/101", "/104", 1)
	on := macRun(w, "success", onURL, 30*time.Minute, base, "workflow_dispatch", mac("success", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, on, off, lost, red), p.opts())
	wantKind(t, "a green on HEAD after it", p.macReading(), MacOSPassed, onURL, "(HEAD)")

	// A green on HEAD's line answered the red; a later green on a commit this
	// checkout's HEAD does not hold says nothing of the cut, and must not bring
	// the answered red back.
	laterURL := strings.Replace(exampleRunURL, "/101", "/105", 1)
	later := macRun(w, "success", laterURL, 10*time.Minute, other, "schedule", mac("success", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, later, on, off, lost, red), p.opts())
	wantKind(t, "a green off HEAD's line after one on it", p.macReading(), MacOSNotOnHead, laterURL, "not HEAD or an ancestor of it")
}

// TestAKeptGreenSurvivesARefreshThatDoesNotReadItAgain: the walk back stops at
// the first verdict, so a later refresh lists a green's run without reading its
// jobs again; the green kept on HEAD's line still answers the red, under a
// later green off that line and under a later run that lost its runner.
func TestAKeptGreenSurvivesARefreshThatDoesNotReadItAgain(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	base := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "-b", "elsewhere")
	p.git("commit", "-q", "--allow-empty", "-m", "elsewhere")
	other := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "--detach", base)
	red := macRun(w, "failure", exampleLastURL, 10*time.Hour, base, "schedule", mac("failure", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, red), p.opts())
	on := macRun(w, "success", exampleNextURL, 6*time.Hour, base, "workflow_dispatch", mac("success", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, on), p.opts())
	wantKind(t, "a green on HEAD after the red", p.macReading(), MacOSPassed, exampleNextURL)

	unread := func(r ScheduledRun) ScheduledRun {
		r.Jobs, r.JobsRead = nil, false
		return r
	}
	off := macRun(w, "success", exampleRunURL, 2*time.Hour, other, "schedule", mac("success", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, off, unread(on), unread(red)), p.opts())
	wantKind(t, "a green off HEAD's line, the one on it not read again", p.macReading(), MacOSNotOnHead, exampleRunURL)

	lostURL := strings.Replace(exampleRunURL, "/101", "/104", 1)
	lost := macRun(w, "failure", lostURL, time.Hour, base, "schedule", mac("cancelled", false), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, lost, unread(off), unread(on), unread(red)), p.opts())
	wantKind(t, "a lost runner, the greens not read again", p.macReading(), MacOSRunnerLost, lostURL)
}

// TestAnEarlierRunWhoseJobsWereNotReadIsSaid: when the walk back past a latest
// run with no macOS verdict could not read an earlier run's jobs (the jobs
// question's budget spent), `abcd status` and the cut both say a red behind the
// latest is not known, naming that run, rather than reading as a lost runner
// alone.
func TestAnEarlierRunWhoseJobsWereNotReadIsSaid(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	lost := macRun(w, "failure", exampleRunURL, time.Hour, head, "schedule", mac("cancelled", false), mac("success", true))
	behind := ranAt(w, "failure", exampleLastURL, 20*time.Hour)
	behind.CreatedAt, behind.Commit, behind.Event, behind.JobsErr = behind.CompletedAt.Add(-30*time.Minute), head, "schedule", context.DeadlineExceeded
	why := RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, lost, behind), p.opts())
	if !strings.Contains(why, "the jobs of an earlier "+exampleWorkflow+" run") || !strings.Contains(why, exampleLastURL) ||
		!strings.Contains(why, "is not known") {
		t.Errorf("the refresh says %q; want it to name the earlier run whose jobs were not read", why)
	}
	wantKind(t, "a lost runner over an unread run", p.macReading(), MacOSRunnerLost, exampleRunURL,
		"the jobs of an earlier run", "were not read", exampleLastURL)
}

// TestTheKeptGreensAreTheOldestWhateverOrderTheyArrive: greens after a red that
// arrive newest first, more of them than a reading keeps, leave the oldest by
// when each was created, oldest first; so the red's own run, re-run and ended
// green on HEAD's line after later greens off that line, is kept over them, as
// created before them all, and answers the red.
func TestTheKeptGreensAreTheOldestWhateverOrderTheyArrive(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	base := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "-b", "elsewhere")
	p.git("commit", "-q", "--allow-empty", "-m", "elsewhere")
	other := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "--detach", base)
	red := macRun(w, "failure", exampleLastURL, 10*time.Hour, base, "schedule", mac("failure", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, red), p.opts())
	runURL := func(i int) string {
		return "https://github.com/example-org/example-app/actions/runs/" + strconv.Itoa(200+i)
	}
	greens := make([]ScheduledRun, maxKeptGreens+1)
	for i := range greens {
		greens[i] = macRun(w, "success", runURL(i), time.Duration(2+i)*time.Hour, other, "schedule", mac("success", true), mac("success", true))
		RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, greens[i]), p.opts())
	}
	kept := func(name string, want []string) {
		t.Helper()
		paths, err := scheduledPaths(context.Background(), p.dir, exampleWorkflow, p.opts())
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		if mr := loadMacOSReading(paths, exampleWorkflow); mr != nil {
			for _, g := range mr.Greens {
				got = append(got, g.URL)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: the greens kept are %q; want the oldest by when each was created, oldest first: %q", name, got, want)
		}
	}
	var oldest []string
	for i := maxKeptGreens; i >= 1; i-- {
		oldest = append(oldest, runURL(i))
	}
	kept("greens arriving newest first", oldest)

	rerun := macRun(w, "success", exampleLastURL, time.Hour, base, "schedule", mac("success", true), mac("success", true))
	rerun.CreatedAt = red.CreatedAt
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, greens[0], rerun), p.opts())
	kept("the red's own run re-run to green", append([]string{exampleLastURL}, oldest[:maxKeptGreens-1]...))
	wantKind(t, "a re-run green on HEAD's line under later greens off it", p.macReading(), MacOSNotOnHead, runURL(0), "not HEAD or an ancestor of it")
}

// TestAKeptRedOutlastsManyGreensOffHeadsLine: green after green off HEAD's line,
// one a refresh, never grows the kept reading past what its reader takes, so
// the red they did not answer still refuses after sixteen of them.
func TestAKeptRedOutlastsManyGreensOffHeadsLine(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	base := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "-b", "elsewhere")
	p.git("commit", "-q", "--allow-empty", "-m", "elsewhere")
	other := p.git("rev-parse", "HEAD")
	p.git("checkout", "-q", "--detach", base)
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleLastURL, 40*time.Hour, base, "schedule",
		mac("failure", true), mac("success", true))), p.opts())
	for i := range 16 {
		url := "https://github.com/example-org/example-app/actions/runs/" + strconv.Itoa(200+i)
		if why := RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "success", url, time.Duration(34-2*i)*time.Hour, other, "schedule",
			mac("success", true), mac("success", true))), p.opts()); why != "" {
			t.Fatalf("green %d: the refresh says %q", i, why)
		}
	}
	wantKind(t, "a red after sixteen greens off HEAD's line", p.macReading(), MacOSFailed, exampleLastURL, "1 of 2 macOS jobs failed on its runner",
		"not HEAD or an ancestor of it")
	if data, err := os.ReadFile(macOSFile(t, p)); err != nil || len(data) > maxScheduledAnswer {
		t.Errorf("the kept reading is %d bytes (%v); want at most %d", len(data), err, maxScheduledAnswer)
	}
}

// TestAReadingThatWouldNotReadBackIsNotKept: a refresh whose reading its reader
// would refuse (here one past the size a kept file may be, from a run whose URL
// no forge answer could carry) keeps the reading it found, and says so, rather
// than writing one that reads as none and losing the red it held.
func TestAReadingThatWouldNotReadBackIsNotKept(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleLastURL, 3*time.Hour, head, "schedule",
		mac("failure", true), mac("success", true))), p.opts())
	huge := "https://github.com/" + strings.Repeat("o", 5000) + "/example-app/actions/runs/300"
	why := RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "success", huge, time.Hour, head, "schedule",
		mac("cancelled", false), mac("success", true))), p.opts())
	if !strings.Contains(why, "could not be kept") || !strings.Contains(why, "the reading kept before stands") {
		t.Errorf("the refresh says %q; want it to say the reading kept before stands", why)
	}
	wantKind(t, "the reading kept before", p.macReading(), MacOSFailed, exampleLastURL, "1 of 2 macOS jobs failed on its runner")
}

// TestTheMacOSReadingAtItsCapFits: a reading holding every run it may, each
// field at the longest it can arrive (a run's URL at github.ValidRunURL's
// bound, a conclusion at the forge's, a SHA-256 commit, times to the
// nanosecond, counts of four digits, the longest workflow and branch names),
// encodes within what its reader takes; one more green would not.
func TestTheMacOSReadingAtItsCapFits(t *testing.T) {
	at := time.Date(2026, 12, 2, 12, 34, 56, 123456789, time.UTC)
	run := func() *keptMacOSRun {
		return &keptMacOSRun{
			keptRun: keptRun{Conclusion: strings.Repeat("c", 32), URL: strings.Repeat("u", github.MaxRunURL), CompletedAt: at,
				Event: "workflow_dispatch", Commit: strings.Repeat("f", 64)},
			CreatedAt: at, MacOS: &keptMacOS{Jobs: 1000, Passed: 1000, Failed: 1000, Cancelled: 1000, Lost: 1000}, Unread: failedOffForge,
		}
	}
	mr := keptMacOSReading{Workflow: strings.Repeat("w", maxWorkflowName), Branch: strings.Repeat("b", 64), CheckedAt: at,
		Newest: run(), Red: run(), Running: &keptRunning{URL: strings.Repeat("u", github.MaxRunURL), Event: "workflow_dispatch",
			Commit: strings.Repeat("f", 64), CreatedAt: at, Status: "in_progress"}, NotRead: strings.Repeat("u", github.MaxRunURL)}
	for range maxKeptGreens {
		mr.Greens = append(mr.Greens, run())
	}
	data, err := json.Marshal(mr)
	if err != nil || len(data) > maxScheduledAnswer {
		t.Fatalf("a reading at its cap is %d bytes (%v); want at most %d", len(data), err, maxScheduledAnswer)
	}
	mr.Greens = append(mr.Greens, run())
	if data, _ := json.Marshal(mr); len(data) <= maxScheduledAnswer {
		t.Errorf("a reading one green past its cap is %d bytes, within %d: the cap is lower than it need be", len(data), maxScheduledAnswer)
	}
}

// TestTheMacOSReadingAtItsCapReadsBack: a refresh offered more greens after a
// red than a reading keeps, with URLs, commits, times and the workflow's name
// at their longest and a newer run still going, keeps the oldest maxKeptGreens
// of them in a reading its reader takes, so the cut still refuses on the red.
func TestTheMacOSReadingAtItsCapReadsBack(t *testing.T) {
	w := newWorld(t)
	w.set(w.clock().Truncate(time.Second).Add(123456789))
	p := w.clone("9+pat@users.noreply.github.com", "")
	workflow := strings.Repeat("w", maxWorkflowName-len(".yaml")) + ".yaml"
	nameWorkflow(t, p, workflow)
	long := func(id int) string {
		prefix, suffix := "https://github.com/", "/r/actions/runs/"+strconv.Itoa(id)+"/attempts/1"
		return prefix + strings.Repeat("o", github.MaxRunURL-len(prefix)-len(suffix)) + suffix
	}
	sha := func(c string) string { return strings.Repeat(c, 64) }
	many := make([]RunJob, 1000)
	for i := range many {
		many[i] = mac("success", true)
	}
	listed := []ScheduledRun{going(w, long(900), 10*time.Minute, sha("e"), "workflow_dispatch", "in_progress")}
	for i := range maxKeptGreens + 2 {
		listed = append(listed, macRun(w, "success", long(800-i), time.Duration(1+i)*time.Hour, sha("d"), "workflow_dispatch", many...))
	}
	listed = append(listed, macRun(w, "failure", long(100), 30*time.Hour, sha("c"), "workflow_dispatch", mac("failure", true), mac("success", true)))
	if why := RefreshScheduledRun(p.dir, answering(t, workflow, listed...), p.opts()); why != "" {
		t.Fatalf("the refresh says %q", why)
	}
	paths, err := scheduledPaths(context.Background(), p.dir, workflow, p.opts())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(paths.home, filepath.FromSlash(paths.dir), paths.macos))
	if err != nil || len(data) > maxScheduledAnswer {
		t.Fatalf("the kept reading is %d bytes (%v); want at most %d", len(data), err, maxScheduledAnswer)
	}
	mr := loadMacOSReading(paths, workflow)
	if mr == nil || mr.Red == nil || mr.Running == nil || len(mr.Greens) != maxKeptGreens {
		t.Fatalf("the kept reading does not read back with its red, its run still going and %d greens:\n%s", maxKeptGreens, data)
	}
	for i, g := range mr.Greens {
		if want := long(800 - (maxKeptGreens + 1) + i); g.URL != want {
			t.Errorf("green %d is %s; want the oldest kept first, %s", i, g.URL, want)
		}
	}
	wantKind(t, "the red at the cap", p.macReading(), MacOSFailed, long(100))
}

// TestARedBehindALaterRunWithNoVerdictIsRead: a machine that first asks after a
// red was followed by a run that reached no macOS verdict (a shard that lost its
// runner) reads the red's jobs too, and refuses on it; a red read only behind a
// green that came after it does not.
func TestARedBehindALaterRunWithNoVerdictIsRead(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	red := macRun(w, "failure", exampleLastURL, 30*time.Hour, head, "schedule", mac("failure", true), mac("cancelled", true))
	lost := macRun(w, "failure", exampleRunURL, 6*time.Hour, head, "schedule", mac("cancelled", false), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, lost, red), p.opts())
	wantKind(t, "a red behind a lost runner", p.macReading(), MacOSFailed, exampleLastURL, "1 of 2 macOS jobs failed on its runner",
		"the latest did not replace it", "never got a runner", exampleRunURL)

	w2 := newWorld(t)
	q := w2.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, q, exampleWorkflow)
	qhead := q.git("rev-parse", "HEAD")
	green := macRun(w2, "success", exampleNextURL, 2*time.Hour, qhead, "schedule", mac("success", true), mac("success", true))
	RefreshScheduledRun(q.dir, answering(t, exampleWorkflow, green,
		macRun(w2, "failure", exampleLastURL, 30*time.Hour, qhead, "schedule", mac("failure", true), mac("success", true))), q.opts())
	wantKind(t, "a red behind a green on HEAD", q.macReading(), MacOSPassed, exampleNextURL, "(HEAD)")
}

// TestAKeptRedSurvivesAReadingDatedAhead: `abcd status` reads its clock before
// it asks the forge, so a refresh that ended meanwhile leaves a reading dated
// after status's clock; status carries that reading's red forward, never
// dropping it as a reading from the future.
func TestAKeptRedSurvivesAReadingDatedAhead(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	start := w.clock()
	w.set(start.Add(5 * time.Second))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "failure", exampleLastURL, 3*time.Hour, head, "schedule",
		mac("failure", true), mac("success", true))), p.opts())
	w.set(start)
	lost := macRun(w, "failure", exampleRunURL, time.Hour, head, "schedule", mac("cancelled", false), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, lost), p.opts())
	w.set(start.Add(time.Minute))
	wantKind(t, "a red kept by a refresh dated ahead", p.macReading(), MacOSFailed, exampleLastURL, "1 of 2 macOS jobs failed on its runner",
		"never got a runner", exampleRunURL)
}

// TestASkippedMacOSJobIsNoVerdict: a skipped macOS job has no runner, as a lost
// one has none, but GitHub failed to give it nothing: it reached no verdict, so
// the run says so rather than naming a lost runner, and a job cancelled on its
// runner beside it still refuses.
func TestASkippedMacOSJobIsNoVerdict(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "success", exampleRunURL, time.Hour, head, "schedule",
		mac("skipped", false), mac("success", true))), p.opts())
	wantKind(t, "a skipped job", p.macReading(), MacOSNoVerdict, "1 of 2 macOS jobs ended without one (skipped or neutral)", exampleRunURL)
	if got := p.macReading(); strings.Contains(got.Text, "runner") {
		t.Errorf("the line %q names a runner for a skipped job", got.Text)
	}

	w2 := newWorld(t)
	q := w2.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, q, exampleWorkflow)
	RefreshScheduledRun(q.dir, answering(t, exampleWorkflow, macRun(w2, "cancelled", exampleRunURL, time.Hour, q.git("rev-parse", "HEAD"), "schedule",
		mac("skipped", false), mac("cancelled", true))), q.opts())
	wantKind(t, "a cancelled job beside a skipped one", q.macReading(), MacOSCancelled, "1 of 2 macOS jobs was cancelled on its runner")
}

// TestReadRunJobsReadsBackToAVerdict: the jobs of the newest run that ended are
// read, then each older one's under two days old until one reaches a macOS
// verdict; a run still going is passed over, a question that fails ends the
// reading on its run, and no more than maxJobsAsked are asked.
func TestReadRunJobsReadsBackToAVerdict(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	run := func(status string, ago time.Duration) ScheduledRun {
		return ScheduledRun{Status: status, Conclusion: "failure", CompletedAt: now.Add(-ago)}
	}
	lost := []RunJob{mac("cancelled", false), mac("success", true)}
	red := []RunJob{mac("failure", true)}
	errAsk := context.DeadlineExceeded
	for name, c := range map[string]struct {
		runs  []ScheduledRun
		jobs  map[int][]RunJob
		fail  int
		asked []int
	}{
		"back past a lost runner to a red": {[]ScheduledRun{run("in_progress", 0), run("completed", time.Hour), run("completed", 2*time.Hour),
			run("completed", 3*time.Hour)}, map[int][]RunJob{1: lost, 2: red, 3: red}, -1, []int{1, 2}},
		"the newest reaches a verdict": {[]ScheduledRun{run("completed", time.Hour), run("completed", 2*time.Hour)},
			map[int][]RunJob{0: red, 1: lost}, -1, []int{0}},
		"no older than two days": {[]ScheduledRun{run("completed", time.Hour), run("completed", 49*time.Hour)},
			map[int][]RunJob{0: lost, 1: red}, -1, []int{0}},
		"a question that fails": {[]ScheduledRun{run("completed", time.Hour), run("completed", 2*time.Hour), run("completed", 3*time.Hour)},
			map[int][]RunJob{0: lost, 2: red}, 1, []int{0, 1}},
		"at most four": {[]ScheduledRun{run("", time.Hour), run("", 2*time.Hour), run("", 3*time.Hour), run("", 4*time.Hour), run("", 5*time.Hour)},
			map[int][]RunJob{0: lost, 1: lost, 2: lost, 3: lost, 4: red}, -1, []int{0, 1, 2, 3}},
	} {
		var asked []int
		ReadRunJobs(context.Background(), c.runs, now, func(_ context.Context, i int) ([]RunJob, error) {
			asked = append(asked, i)
			if i == c.fail {
				return nil, errAsk
			}
			return c.jobs[i], nil
		})
		if !slices.Equal(asked, c.asked) {
			t.Errorf("%s: asked the jobs of %v; want %v", name, asked, c.asked)
		}
		for i, r := range c.runs {
			if want := slices.Contains(c.asked, i) && i != c.fail; r.JobsRead != want {
				t.Errorf("%s: run %d read %v; want %v", name, i, r.JobsRead, want)
			}
			if (i == c.fail) != (r.JobsErr != nil) {
				t.Errorf("%s: run %d's error is %v", name, i, r.JobsErr)
			}
		}
	}
}

// going is a run created d before the world's time on commit, started by
// event, still going under status: one queued, running, or pulled back into
// progress by a re-run of its jobs.
func going(w *world, url string, d time.Duration, commit, event, status string) ScheduledRun {
	return ScheduledRun{Status: status, URL: url, CreatedAt: w.clock().Add(-d), Commit: commit, Event: event}
}

// TestANewerRunStillGoingHoldsBackAPass: a run created after the newest that
// ended and still going, as one whose jobs are re-run is (it leaves the
// completed runs until it ends), means the verdict waits for it, so an older
// green on HEAD's line is a warning, not a pass; a red still refuses, and says
// the run is going; a run still going that is older than the newest that ended
// changes nothing.
func TestANewerRunStillGoingHoldsBackAPass(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	green := macRun(w, "success", exampleRunURL, 20*time.Hour, head, "schedule", mac("success", true), mac("success", true))
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, going(w, exampleNextURL, time.Hour, head, "schedule", "in_progress"), green), p.opts())
	wantKind(t, "a newer run in progress", p.macReading(), MacOSRunning, exampleNextURL, "still in progress", "the verdict waits for it",
		"passed", exampleRunURL, "abcd status")
	if d := p.read().ScheduledDoubt; d != nil {
		t.Errorf("status reads a run still going as %+v; want the ended runs' verdict alone", *d)
	}

	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, going(w, exampleNextURL, time.Hour, head, "workflow_dispatch", "queued"),
		macRun(w, "failure", exampleRunURL, 3*time.Hour, head, "schedule", mac("failure", true), mac("success", true))), p.opts())
	wantKind(t, "a red under a newer run queued", p.macReading(), MacOSFailed, exampleRunURL, "still queued", exampleNextURL)

	w2 := newWorld(t)
	q := w2.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, q, exampleWorkflow)
	qhead := q.git("rev-parse", "HEAD")
	newer := macRun(w2, "success", exampleRunURL, time.Hour, qhead, "schedule", mac("success", true))
	RefreshScheduledRun(q.dir, answering(t, exampleWorkflow, newer, going(w2, exampleLastURL, 30*time.Hour, qhead, "schedule", "in_progress")), q.opts())
	wantKind(t, "an older run in progress", q.macReading(), MacOSPassed, exampleRunURL)
}

// TestAPassAskedLongAgoIsNoPass: an ask of the forge more than six hours before
// the cut can hold last night's green while tonight's nightly has failed since,
// so it is no pass, and says what asks again.
func TestAPassAskedLongAgoIsNoPass(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, "success", exampleRunURL, time.Hour, head, "schedule",
		mac("success", true), mac("success", true))), p.opts())
	w.set(w.clock().Add(5 * time.Hour))
	wantKind(t, "asked five hours ago", p.macReading(), MacOSPassed, exampleRunURL)
	w.set(w.clock().Add(2 * time.Hour))
	wantKind(t, "asked seven hours ago", p.macReading(), MacOSAskedLongAgo, exampleRunURL, "over six hours ago",
		"read from the forge 7 hours ago", "abcd status")
}

// TestAnOlderReleaseRewritingTheAnswerKeepsTheMacOSReading: the installed
// release's prompt hook rewrites the runs' answer in the shape it knows, with no
// macOS counts, commits or dispatched runs; the macOS reading lives in a file of
// its own, so the cut still reads it.
func TestAnOlderReleaseRewritingTheAnswerKeepsTheMacOSReading(t *testing.T) {
	for _, c := range []struct {
		conclusion string
		jobs       []RunJob
		kind       string
	}{
		{"failure", []RunJob{mac("failure", true), mac("success", true)}, MacOSFailed},
		{"success", []RunJob{mac("success", true), mac("success", true)}, MacOSPassed},
	} {
		w := newWorld(t)
		p := w.clone("9+pat@users.noreply.github.com", "")
		nameWorkflow(t, p, exampleWorkflow)
		head := p.git("rev-parse", "HEAD")
		RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, macRun(w, c.conclusion, exampleRunURL, 2*time.Hour, head, "schedule", c.jobs...)), p.opts())
		w.set(w.clock().Add(10 * time.Minute))
		run := map[string]any{"conclusion": c.conclusion, "url": exampleRunURL, "completed_at": w.clock().Add(-130 * time.Minute)}
		older, err := json.Marshal(map[string]any{"workflow": exampleWorkflow, "branch": "main", "checked_at": w.clock(),
			"verdict": run, "newest": run, "listed": 1, "overdue_seconds": 259200})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(keptFile(t, p), older, 0o600); err != nil {
			t.Fatal(err)
		}
		wantKind(t, c.conclusion+" under an older answer", p.macReading(), c.kind, exampleRunURL, head[:12])
	}
}

// TestADispatchedGreenDoesNotHideALapsedSchedule: a green a person dispatched
// before each cut is a verdict, but the overdue line is measured from the
// schedule's own last run, so a schedule that stopped is still said.
func TestADispatchedGreenDoesNotHideALapsedSchedule(t *testing.T) {
	const day = 24 * time.Hour
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	dispatched := ranAt(w, "success", exampleRunURL, time.Hour)
	dispatched.Event = "workflow_dispatch"
	nightly := func(url string, d time.Duration) ScheduledRun {
		r := ranAt(w, "success", url, d)
		r.Event = "schedule"
		return r
	}
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, dispatched,
		nightly(exampleNextURL, 4*day), nightly(exampleLastURL, 5*day), nightly(exampleLastURL, 6*day)), p.opts())
	d := p.read().ScheduledDoubt
	if d == nil || d.Kind != ScheduledNoVerdict || !strings.Contains(d.Text, "the last scheduled run ended 4 days ago") ||
		!strings.Contains(d.Text, "a dispatched run that passed 60 minutes ago") {
		t.Fatalf("a lapsed schedule under a fresh dispatched green: doubt %+v; want it overdue", d)
	}
}

// TestAnUnreadJobListIsADoubt: when the forge listed the run but not its jobs,
// its macOS verdict is not known.
func TestAnUnreadJobListIsADoubt(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	run := ranAt(w, "failure", exampleRunURL, time.Hour)
	run.Commit, run.Event = p.git("rev-parse", "HEAD"), "schedule"
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow, run), p.opts())
	wantKind(t, "jobs not read", p.macReading(), MacOSJobsUnread, "jobs", "concluded failure", exampleRunURL, "abcd status")
}

// TestADispatchedRunCounts: a run started by hand on the default branch is the
// same full run, and is named as dispatched, at the cut and at status alike.
func TestADispatchedRunCounts(t *testing.T) {
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	head := p.git("rev-parse", "HEAD")
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow,
		macRun(w, "failure", exampleRunURL, time.Hour, head, "workflow_dispatch", mac("failure", true), mac("success", true)),
		macRun(w, "success", exampleNextURL, 20*time.Hour, head, "schedule", mac("success", true), mac("success", true))), p.opts())
	wantKind(t, "a dispatched red", p.macReading(), MacOSFailed, "dispatched", exampleRunURL)
	f := p.read().ScheduledFailure
	if f == nil {
		t.Fatal("status names no failure for the dispatched red")
	}
	want := "the forge's latest dispatched nightly.yaml run on the default branch failed 60 minutes ago: " + exampleRunURL
	if got := f.Line(w.clock()); got != want {
		t.Fatalf("status's line = %q; want %q", got, want)
	}
}

// TestADispatchedRunKeepsNoCycle: runs a person started close together say
// nothing of how often the schedule runs, so they never make a weekly green
// overdue at status.
func TestADispatchedRunKeepsNoCycle(t *testing.T) {
	const day = 24 * time.Hour
	w := newWorld(t)
	p := w.clone("9+pat@users.noreply.github.com", "")
	nameWorkflow(t, p, exampleWorkflow)
	dispatched := func(d time.Duration) ScheduledRun {
		r := ranAt(w, "success", exampleRunURL, d)
		r.Event = "workflow_dispatch"
		return r
	}
	scheduled := func(url string, d time.Duration) ScheduledRun {
		r := ranAt(w, "success", url, d)
		r.Event = "schedule"
		return r
	}
	RefreshScheduledRun(p.dir, answering(t, exampleWorkflow,
		dispatched(6*day), dispatched(6*day+time.Hour), dispatched(6*day+2*time.Hour), dispatched(6*day+3*time.Hour),
		scheduled(exampleNextURL, 8*day), scheduled(exampleLastURL, 15*day), scheduled(exampleLastURL, 22*day)), p.opts())
	if d := p.read().ScheduledDoubt; d != nil {
		t.Fatalf("a weekly schedule's green six days ago, dispatched by hand: doubt %+v; want nothing", *d)
	}
}

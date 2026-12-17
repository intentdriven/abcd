package cli

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// A resume is refused where the start is: an agent's session (under any program
// name, by the environment alone), a call with no terminal, a call outside a
// checkout; and with no run at all it says so.
func TestExperimentResumeRefusesWhoeverCannotStartOne(t *testing.T) {
	_, repo := labCheckout(t)
	commitCheck(t, repo)
	streamsAre(t, true)
	for _, k := range append([]string{"ABCD_STAGE_ANYTHING"}, occupancy.AgentSessionMarkers...) {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, "1")
			exit, out, errOut := runLab(t, "experiment", "resume")
			if exit != 2 || out != "" || !strings.Contains(errOut, "experiment/agent-session") || !strings.Contains(errOut, k) {
				t.Errorf("with %s set: exit %d, %q %q; want the agent's refusal naming it", k, exit, out, errOut)
			}
		})
	}
	streamsAre(t, false)
	if exit, _, errOut := runLab(t, "experiment", "resume"); exit != 2 || !strings.Contains(errOut, "experiment/outside-a-terminal") {
		t.Errorf("no terminal: exit %d, %q; want experiment/outside-a-terminal", exit, errOut)
	}
	streamsAre(t, true)
	t.Chdir(t.TempDir())
	if exit, _, errOut := runLab(t, "experiment", "resume"); exit != 2 || !strings.Contains(errOut, "experiment/outside-checkout") {
		t.Errorf("outside a checkout: exit %d, %q; want experiment/outside-checkout", exit, errOut)
	}
}

// A run stopped in the middle of a try names the command that comes back; that
// command shows what is left and starts nothing on any key but y (ESC, Ctrl-C
// and any letter among them), and on y goes on to the end, every try present
// once.
func TestResumingAStoppedRunAsksForTheYAndGoesOn(t *testing.T) {
	w := newExperimentWorld(t)
	w.holdAfter(t, 1)
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	pids := w.held(t, s)
	s.pty.Type(t, typeCtrlC)
	s.exitsWith(130)
	out := s.pty.Output()
	_, runs := w.labs(t)
	if len(runs) != 1 {
		t.Fatalf("the runs are %v; want the one that was stopped", runs)
	}
	run := filepath.Base(runs[0])
	if !strings.Contains(out, "stopped; 1 of 2 tries are kept") || !strings.Contains(out, "abcd experiment resume "+run) {
		t.Errorf("the stop does not name the way back (%s): %q", run, out)
	}
	for _, pid := range pids {
		gone(t, pid)
	}
	if err := os.Remove(filepath.Join(w.bin, "hold")); err != nil {
		t.Fatal(err)
	}
	triesBefore := builderStarts(t, w)

	for name, keys := range map[string][]string{"ESC": {typeEsc}, "Ctrl-C": {typeCtrlC}, "n": {"n"}} {
		t.Run(name, func(t *testing.T) {
			r := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
			r.at = r.pty.WaitFor(t, r.at, "Resume the experiment?", experimentWait)
			r.pty.Settled(t, 200*time.Millisecond)
			r.presses(keys...)
			if name == "n" {
				r.pty.Settled(t, 300*time.Millisecond)
				r.pty.Type(t, typeCtrlC)
			}
			r.says("status")
			if got := builderStarts(t, w); got != triesBefore {
				t.Errorf("%s started %d more tries", name, got-triesBefore)
			}
		})
	}

	r := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
	r.at = r.pty.WaitFor(t, r.at, "Resume the experiment?", experimentWait)
	for _, want := range []string{"1 left of 2", "Cost", "Check"} {
		if screen := strings.Join(r.screen().Rows(), "\n"); !strings.Contains(screen, want) {
			t.Errorf("the plan does not say %q:\n%s", want, screen)
		}
	}
	r.pty.Settled(t, 200*time.Millisecond)
	r.presses("y")
	r.exitsWith(0)
	if out := r.pty.Output(); !strings.Contains(out, "Resumed") || !strings.Contains(out, "Finished") {
		t.Errorf("the return does not say it resumed and finished: %q", out)
	}
	if got := trialsPassed(t, runs[0]); got != 2 {
		t.Errorf("%d tries are present, want 2", got)
	}
}

// builderStarts is how many times the stand-in builder was started.
func builderStarts(t *testing.T, w experimentWorld) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(w.bin, "tries"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(raw), "\n")
}

// stopped runs a start in w to its second try, stops it with Ctrl-C and gives
// the run it left, its stand-in held no more.
func stopped(t *testing.T, w experimentWorld) (run string) {
	t.Helper()
	w.holdAfter(t, 1)
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	pids := w.held(t, s)
	s.pty.Type(t, typeCtrlC)
	s.exitsWith(130)
	for _, pid := range pids {
		gone(t, pid)
	}
	if err := os.Remove(filepath.Join(w.bin, "hold")); err != nil {
		t.Fatal(err)
	}
	_, runs := w.labs(t)
	if len(runs) != 1 {
		t.Fatalf("the runs are %v; want the one that was stopped", runs)
	}
	return filepath.Base(runs[0])
}

// A resume beside a start that is at work, which holds the run's launch, is
// refused with exit 3 and starts nothing; and so, as it is the same lock, is a
// second resume beside a first.
func TestAResumeBesideARunningLaunchIsRefusedWithExit3(t *testing.T) {
	w := newExperimentWorld(t)
	w.holdAfter(t, 1)
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	pids := w.held(t, s)
	before := builderStarts(t, w)
	r := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
	r.exitsWith(3)
	if out := r.pty.Output(); !strings.Contains(out, "holds it") || strings.Contains(out, "Resume the experiment?") {
		t.Errorf("the refusal does not say the run is held, or a plan was drawn: %q", out)
	}
	if got := builderStarts(t, w); got != before {
		t.Errorf("the refused resume started %d tries", got-before)
	}
	s.pty.Type(t, typeCtrlC)
	s.exitsWith(130)
	for _, pid := range pids {
		gone(t, pid)
	}
}

// The end of the terminal's input, at the plan, starts nothing.
func TestEndOfInputAtTheResumePlanStartsNothing(t *testing.T) {
	w := newExperimentWorld(t)
	stopped(t, w)
	before := builderStarts(t, w)
	r := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
	r.at = r.pty.WaitFor(t, r.at, "Resume the experiment?", experimentWait)
	r.pty.Settled(t, 200*time.Millisecond)
	r.closed()
	if got := builderStarts(t, w); got != before {
		t.Errorf("the end of input started %d tries", got-before)
	}
}

// A lab pinned at another commit than the run's plan was approved at gives a
// plan whose commit differs: it is refused at the command, naming the commit.
func TestAChangedCommitIsRefusedAtTheCommandNamingIt(t *testing.T) {
	w := newExperimentWorld(t)
	run := stopped(t, w)
	pin := strings.TrimSpace(gitOut(t, w.repo, "rev-parse", "HEAD"))
	writeRel(t, w.repo, "later.txt", "a later commit\n")
	w.commit(t, "a later commit")
	next := strings.TrimSpace(gitOut(t, w.repo, "rev-parse", "HEAD"))
	index, err := filepath.Glob(filepath.Join(abcdhome.Path(w.home, "lab"), "*", "index.jsonl"))
	if err != nil || len(index) != 1 {
		t.Fatalf("the lab index is %v (%v)", index, err)
	}
	raw, err := os.ReadFile(index[0])
	if err != nil {
		t.Fatal(err)
	}
	// Only the pin moves: the lab's root commit, which the first commit also is,
	// stays.
	was := `"pin":"` + pin + `"`
	if !strings.Contains(string(raw), was) {
		t.Fatalf("the lab index does not hold the run's commit as its pin: %s", raw)
	}
	if err := os.WriteFile(index[0], []byte(strings.ReplaceAll(string(raw), was, `"pin":"`+next+`"`)), 0o600); err != nil {
		t.Fatal(err)
	}
	before := builderStarts(t, w)
	r := w.startArgs(t, underAShell, []string{"experiment", "resume", run}, 80, 40)
	r.exitsWith(2)
	out := r.pty.Output()
	if !strings.Contains(out, "experiment/not-started") || !strings.Contains(out, "commit") || strings.Contains(out, "Resume the experiment?") {
		t.Errorf("the refusal does not name the commit, or a plan was drawn: %q", out)
	}
	if got := builderStarts(t, w); got != before {
		t.Errorf("the refused resume started %d tries", got-before)
	}
}

// A run that is finished says so at the command, with exit 2.
func TestAFinishedRunSaysSoAtTheResumeCommand(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	s.exitsWith(0)
	before := builderStarts(t, w)
	r := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
	r.exitsWith(2)
	if out := r.pty.Output(); !strings.Contains(out, "experiment/not-started") || !strings.Contains(out, "finished") {
		t.Errorf("the refusal does not say the run is finished: %q", out)
	}
	if got := builderStarts(t, w); got != before {
		t.Errorf("the refused resume started %d tries", got-before)
	}
}

// snapshotNames is the path of every file and folder under dir, with its size,
// to compare what a command wrote.
func snapshotNames(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out = append(out, fmt.Sprintf("%s %d", p, info.Size()))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A resume refused after the y because a process group the run recorded still
// lives is refused by name, exit 2, with nothing read, packed or written and no
// try started: the person is not told the run is "recorded and none of it was
// launched".
func TestAResumeRefusedAfterTheYByALiveGroupNamesItAndWritesNothing(t *testing.T) {
	w := newExperimentWorld(t)
	run := stopped(t, w)
	_, runs := w.labs(t)
	// A process this test starts, in a group of its own, is the leader the run
	// is made to have recorded; the test ends it by the handle it holds.
	started := time.Now().UTC().Add(-time.Second)
	live := exec.Command("sleep", "120")
	live.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := live.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = live.Process.Kill(); _ = live.Wait() })
	leader := live.Process.Pid
	record := fmt.Sprintf(`{"schema_version":1,"run":%q,"leader":%d,"started_at":%q}`, run, leader, started.Format(time.RFC3339Nano))
	dir := filepath.Join(runs[0], "groups", "copies", "a")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "0123456789abcdef.began.json"), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
	labs, _ := w.labs(t)
	before, tries := snapshotNames(t, labs[0]), builderStarts(t, w)

	r := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
	r.asks("Resume the experiment?")
	r.presses("y")
	r.exitsWith(2)
	out := r.pty.Output()
	if !strings.Contains(out, "experiment/not-started") || !strings.Contains(out, fmt.Sprintf("process %d", leader)) || strings.Contains(out, "none of it was launched") {
		t.Errorf("the refusal does not name the live group, or says the run was recorded and not launched: %q", out)
	}
	if got := builderStarts(t, w); got != tries {
		t.Errorf("the refused resume started %d tries", got-tries)
	}
	if after := snapshotNames(t, labs[0]); !slices.Equal(before, after) {
		t.Errorf("the refused resume wrote to the lab:\nbefore %v\nafter  %v", before, after)
	}
}

// Two resumes that both reach the y: the second finds the run held, and is
// refused with exit 3, naming it, with nothing started.
func TestASecondResumeThatPressesYBesideARunningOneIsRefusedWithExit3(t *testing.T) {
	w := newExperimentWorld(t)
	stopped(t, w)
	tries := builderStarts(t, w)
	first := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
	first.asks("Resume the experiment?")
	second := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
	second.asks("Resume the experiment?")
	// The first's try never ends, so it holds the run while the second answers.
	w.holdAfter(t, 2)
	if err := os.Remove(filepath.Join(w.bin, "pids")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	first.presses("y")
	pids := w.held(t, first)
	second.presses("y")
	second.exitsWith(3)
	if out := second.pty.Output(); !strings.Contains(out, "holds it") {
		t.Errorf("the refusal does not say the run is held: %q", out)
	}
	if got := builderStarts(t, w); got != tries+1 {
		t.Errorf("%d tries were started beside the one held, want 1", got-tries)
	}
	first.pty.Type(t, typeCtrlC)
	first.exitsWith(130)
	for _, pid := range pids {
		gone(t, pid)
	}
}

// A run stopped while abcd runs the declared check on a copy whose runner had
// finished and been paid for: coming back shows the copy as unscored, never as
// one made again, scores it first, and starts only the try that never began.
func TestAResumeNeverMakesAgainACopyWhoseCheckDidNotEnd(t *testing.T) {
	w := newExperimentWorld(t)
	writeRel(t, w.repo, "Makefile", strings.ReplaceAll("test:\n\t@if [ -e BIN/holdcheck ]; then echo $$$$ >> BIN/checkpids; exec sleep 600; fi; test -f made.txt\n", "BIN", w.bin))
	w.commit(t, "a check that can be held")
	if err := os.WriteFile(filepath.Join(w.bin, "holdcheck"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	var pids []int
	for deadline := time.Now().Add(experimentWait); len(pids) == 0; time.Sleep(20 * time.Millisecond) {
		raw, _ := os.ReadFile(filepath.Join(w.bin, "checkpids"))
		for _, f := range strings.Fields(string(raw)) {
			n, err := strconv.Atoi(f)
			if err != nil {
				t.Fatal(err)
			}
			pids = append(pids, n)
		}
		if len(pids) == 0 && time.Now().After(deadline) {
			t.Fatalf("no check is held; the terminal shows:\n%q", s.pty.Output())
		}
	}
	s.pty.Type(t, typeCtrlC)
	s.exitsWith(130)
	for _, pid := range pids {
		gone(t, pid)
	}
	if err := os.Remove(filepath.Join(w.bin, "holdcheck")); err != nil {
		t.Fatal(err)
	}
	_, runs := w.labs(t)
	if len(runs) != 1 || builderStarts(t, w) != 1 {
		t.Fatalf("the runs are %v after %d starts; want one run, its first try started once", runs, builderStarts(t, w))
	}

	r := w.startArgs(t, underAShell, []string{"experiment", "resume"}, 80, 40)
	r.asks("Resume the experiment?")
	screen := strings.Join(r.screen().Rows(), "\n")
	if !strings.Contains(screen, "Unscored") || strings.Contains(screen, "Again") || !strings.Contains(screen, "1 left of 2") {
		t.Errorf("the plan does not show the copy as unscored and one try left, or shows one made again:\n%s", screen)
	}
	r.presses("y")
	r.exitsWith(0)
	if got := builderStarts(t, w); got != 2 {
		t.Errorf("the runner was started %d times in all; want 2, the copy whose check did not end never made again", got)
	}
	if got := trialsPassed(t, runs[0]); got != 2 {
		t.Errorf("%d tries are recorded as passed, want 2", got)
	}
	if again, _ := filepath.Glob(filepath.Join(runs[0], "copies", "*", "*", "*.again*.json")); len(again) != 0 {
		t.Errorf("a copy was made again: %v", again)
	}
}

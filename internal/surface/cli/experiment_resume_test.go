package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

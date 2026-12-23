package cli

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/term/ptytest"
)

// streamsAre makes every stream read as a terminal, or as none.
func streamsAre(t *testing.T, is bool) {
	t.Helper()
	old := connectIsTerminal
	connectIsTerminal = func(any) bool { return is }
	t.Cleanup(func() { connectIsTerminal = old })
}

// commitCheck commits a configuration that sets experiment.check.
func commitCheck(t *testing.T, repo string) {
	t.Helper()
	writeRel(t, repo, ".abcd/config.json", `{"experiment":{"check":["make","check"]}}`)
	gitCmd(t, repo, "add", "-A")
	gitCommit(t, repo, "commit", "-q", "-m", "set the check")
}

// `abcd experiment report` prints a run by its id and, with none, the latest,
// from whichever lab holds it: the kind of check each task used, then the lab's
// own report.
func TestExperimentReportPrintsARunByIDAndTheLatest(t *testing.T) {
	home, id, run, copies := startHostSizingRun(t)
	transcript := filepath.Join(t.TempDir(), "transcript.txt")
	if err := os.WriteFile(transcript, []byte("edited README.md\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runLab(t, "lab", "matrix", "copy", id, run, copies[0].key(), "--receipt", hostReceipt(t, 4), "--transcript", transcript); code != 0 {
		t.Fatalf("handing back a copy (exit %d): %s%s", code, out, errOut)
	}
	_, own, _ := runLab(t, "lab", "matrix", "report", id, run)
	for _, c := range []struct {
		args []string
		head string
	}{
		{[]string{"experiment", "report", run}, "abcd experiment report — " + run + "\n"},
		{[]string{"experiment", "report"}, "abcd experiment report — " + run + ", the latest run\n"},
	} {
		code, out, errOut := runLab(t, c.args...)
		if code != 0 || out != c.head+"  check for feature-a: hidden tests\n\n"+own {
			t.Errorf("%v (exit %d):\n%s%s\nwant its checks, then the lab's own report:\n%s", c.args, code, out, errOut, own)
		}
		if strings.Contains(out+errOut, home) {
			t.Errorf("%v carries the home path", c.args)
		}
	}
	code, out, _ := runLab(t, "experiment", "report", "--json")
	var rep struct {
		Latest bool
		Checks []struct{ Task, Check string }
		Run    struct{ Run, Lab string }
	}
	if code != 0 || json.Unmarshal([]byte(out), &rep) != nil || !rep.Latest || rep.Run.Run != run || rep.Run.Lab != id ||
		len(rep.Checks) != 1 || rep.Checks[0].Task != "feature-a" || rep.Checks[0].Check != "hidden tests" {
		t.Errorf("report --json (exit %d): %s", code, out)
	}
}

// An id no lab records, text that is no id and a repository with no run are
// exit 2, and the text given is not repeated.
func TestExperimentReportRefusesARunNoLabHolds(t *testing.T) {
	labCheckout(t)
	if code, _, errOut := runLab(t, "experiment", "report"); code != 2 || !strings.Contains(errOut, "no run is recorded") {
		t.Errorf("the latest of none: exit %d, %s; want 2", code, errOut)
	}
	for _, id := range []string{"mx-261023012949-ffff", "no-such-run", ""} {
		code, out, errOut := runLab(t, "experiment", "report", id)
		if code != 2 || !strings.Contains(errOut, "experiment/unknown-run") || id != "" && strings.Contains(out+errOut, id) {
			t.Errorf("report %q: exit %d, %s%s; want 2, the text not repeated", id, code, out, errOut)
		}
	}
	if _, err := os.Lstat(abcdhome.Path(os.Getenv("HOME"), "lab")); err == nil {
		t.Error("the refusals made a lab store")
	}
}

// The bare command refuses in order: an agent's session or a run's stage, no
// terminal, no checkout, no check to score by, naming experiment.check; and
// past them all it asks nothing where it can read no keys.
func TestExperimentRefusesWhoeverCannotStartOne(t *testing.T) {
	_, repo := labCheckout(t)
	refusal := func(code string, says ...string) {
		t.Helper()
		exit, out, errOut := runLab(t, "experiment")
		if exit != 2 || out != "" || !strings.Contains(errOut, "experiment/"+code) {
			t.Errorf("exit %d, %q %q; want exit 2 with experiment/%s", exit, out, errOut, code)
		}
		for _, s := range says {
			if !strings.Contains(errOut, s) {
				t.Errorf("experiment/%s does not say %q: %s", code, s, errOut)
			}
		}
	}
	streamsAre(t, true)
	for _, k := range append([]string{"ABCD_STAGE_ANYTHING"}, occupancy.AgentSessionMarkers...) {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, "1")
			exit, _, errOut := runLab(t, "experiment")
			if exit != 2 || !strings.Contains(errOut, "experiment/agent-session") || !strings.Contains(errOut, k) {
				t.Errorf("with %s set: exit %d, %s; want the agent's refusal naming it", k, exit, errOut)
			}
		})
	}
	refusal("no-check", "experiment.check")
	commitCheck(t, repo)
	refusal("not-started", "key mode", "nothing was started")
	writeRel(t, repo, ".abcd/config.json", `{"experiment":{"check":"make check"}}`)
	gitCmd(t, repo, "add", "-A")
	gitCommit(t, repo, "commit", "-q", "-m", "set the check to a line")
	refusal("not-started", "experiment.check cannot be used", "it is not a list of words", "nothing was started")
	streamsAre(t, false)
	refusal("outside-a-terminal", "your own terminal")
	streamsAre(t, true)
	t.Chdir(t.TempDir())
	refusal("outside-checkout")
	if _, err := os.Lstat(abcdhome.Path(os.Getenv("HOME"), "lab")); err == nil {
		t.Error("the refusals made a lab store")
	}
}

// A repository with no commit holds no configuration to score by and no run, so
// the bare command refuses it as any other without a check, and starts nothing,
// and the report as any other without a run.
func TestExperimentRefusesARepositoryWithNoCommit(t *testing.T) {
	labCheckout(t)
	repo := t.TempDir()
	gitInitAt(t, repo)
	writeRel(t, repo, ".abcd/config.json", `{"experiment":{"check":["make","check"]}}`)
	t.Chdir(repo)
	streamsAre(t, true)
	exit, out, errOut := runLab(t, "experiment")
	if exit != 2 || out != "" || !strings.Contains(errOut, "experiment/no-check") || !strings.Contains(errOut, "nothing was started") {
		t.Errorf("exit %d, %q %q; want exit 2 with experiment/no-check", exit, out, errOut)
	}
	if exit, _, errOut := runLab(t, "experiment", "report"); exit != 2 || !strings.Contains(errOut, "experiment/unknown-run") {
		t.Errorf("report: exit %d, %q; want exit 2 with experiment/unknown-run", exit, errOut)
	}
	if _, err := os.Lstat(abcdhome.Path(os.Getenv("HOME"), "lab")); err == nil {
		t.Error("the refusal made a lab store")
	}
}

// With a session marker set and a pseudo-terminal given, the start refuses
// before it asks anything, run through `go run`, from a renamed build and from a
// wrapper script alike, and a typed y reaches nothing: the program name is never
// read. The same calls without the marker ask their first question, so the marker
// is what refused them.
func TestAnAgentsStartIsRefusedUnderAnyProgramName(t *testing.T) {
	built := builtAbcd.Path(t)
	module, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	// go run is told where the caller's caches are and the flags it builds with,
	// asked before the fixture's git moves HOME; each program then runs under the fixture's home.
	caches := []string{"GOPATH", "GOMODCACHE", "GOCACHE", "GOFLAGS"}
	found, err := exec.Command("go", append([]string{"env"}, caches...)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	base := []string{"TERM=xterm", "NO_COLOR=1"}
	for i, v := range strings.Split(strings.TrimSpace(string(found)), "\n") {
		base = append(base, caches[i]+"="+v)
	}
	home := filepath.Join(t.TempDir(), "xq9zhome")
	repo := filepath.Join(home, "repo")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	gitInitAt(t, repo)
	commitCheck(t, repo)
	dir := t.TempDir()
	renamed := filepath.Join(dir, "renamed")
	if err := os.Link(built, renamed); err != nil {
		t.Fatal(err)
	}
	wrapper := filepath.Join(dir, "wrapper.sh")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\nexec '"+renamed+"' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	// `go run` answers 1 whatever the program it ran exited with, and says the
	// status it read. Its -C runs the program in this checkout, not the fixture.
	// It names no build flag of its own: the flags are the caller's GOFLAGS
	// (passed in base), as they were for the build above (builtAbcd), so go run
	// finds that build's compiled packages in the cache and only links. A
	// -trimpath given here where the caller's GOFLAGS has none (the macOS suite
	// sets none) is another build of every package, the standard library
	// included, and on a loaded runner it outlasted the two minutes the program
	// is given to end.
	gorun := filepath.Join(dir, "gorun.sh")
	if err := os.WriteFile(gorun, []byte("#!/bin/sh\nexec go run -C '"+module+"' ./cmd/abcd \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "HOME=") {
			base = append(base, kv)
		}
	}
	base = append(base, "HOME="+home)
	// go run compiles before it starts the program. Where GOFLAGS carries no
	// -trimpath (the macOS suite, a reusable workflow, does not inherit ci.yml's),
	// builtAbcd's build above shares none of go run's cache, and the compile
	// outlasts the deadline below. The same build, untimed, leaves the link. It
	// stamps no version control, as go run does not: the stamp runs git under
	// the fixture's HOME, which refuses a checkout another account owns.
	warm := exec.Command("go", "build", "-C", module, "-trimpath", "-buildvcs=false", "-o", filepath.Join(dir, "warm"), "./cmd/abcd")
	warm.Env = base
	if out, err := warm.CombinedOutput(); err != nil {
		t.Fatalf("building ./cmd/abcd for go run: %v\n%s", err, out)
	}
	start := func(t *testing.T, argv []string, asked string, env ...string) (int, string) {
		t.Helper()
		p := ptytest.Open(t, 80, 24)
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = repo
		cmd.Env = append(append([]string{}, base...), env...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = p.Terminal, p.Terminal, p.Terminal
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
		p.Type(t, "y\n")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		ended := make(chan struct{})
		go func() { _ = cmd.Wait(); close(ended) }()
		if asked != "" {
			p.WaitFor(t, 0, asked, experimentWait)
		}
		// Leave a question that is asked: what is typed before it takes keys is
		// dropped, so ESC is typed until the program ends.
		for deadline := time.Now().Add(2 * experimentWait); ; {
			select {
			case <-ended:
			case <-time.After(200 * time.Millisecond):
				// The program can end, and close its terminal, between the
				// timer and this write; a write the closed terminal refuses
				// then means the program is ending, so wait for it to end.
				if _, err := io.WriteString(p.Master, "\x1b"); err != nil {
					select {
					case <-ended:
					case <-time.After(experimentWait):
						_ = cmd.Process.Kill()
						<-ended
						t.Fatalf("typing ESC: %v, and the program did not end; the terminal shows:\n%q", err, p.Output())
					}
					break
				}
				if time.Now().After(deadline) {
					_ = cmd.Process.Kill()
					<-ended
					t.Fatalf("the program did not end; the terminal shows:\n%q", p.Output())
				}
				continue
			}
			break
		}
		return cmd.ProcessState.ExitCode(), strings.Join(strings.Fields(p.Settled(t, ptySettle)), " ")
	}
	for _, c := range []struct {
		name    string
		program string
		exit    int
	}{
		// go run starts in this checkout, where what refuses it, if anything
		// does, is this repository's own configuration.
		{"go run", gorun, 1},
		{"a renamed build", renamed, 2},
		{"a wrapper script", wrapper, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			argv := []string{c.program, "experiment"}
			for _, marker := range []string{"CLAUDECODE", "ABCD_STAGE_ANYTHING"} {
				exit, out := start(t, argv, "", marker+"=1")
				if exit != c.exit || !strings.Contains(out, "experiment/agent-session") || !strings.Contains(out, marker) || strings.Contains(out, "?") {
					t.Errorf("with %s set: exit %d, %s; want exit %d, the agent's refusal and no question", marker, exit, out, c.exit)
				}
				if c.exit == 1 && !strings.Contains(out, "exit status 2") {
					t.Errorf("go run does not say its program exited 2: %s", out)
				}
			}
			if c.program == gorun {
				if _, out := start(t, argv, ""); strings.Contains(out, "experiment/agent-session") || !strings.Contains(out, "experiment") {
					t.Errorf("with no marker: %s; want it past the agent's refusal", out)
				}
				return
			}
			if exit, out := start(t, argv, asksBuild); exit != 0 || !strings.Contains(out, "nothing was started") || strings.Contains(out, "experiment/") {
				t.Errorf("with no marker: exit %d, %s; want its first question, left with ESC", exit, out)
			}
		})
	}
	if _, err := os.Lstat(abcdhome.Path(home, "lab")); err == nil {
		t.Error("a refused start made a lab")
	}
}

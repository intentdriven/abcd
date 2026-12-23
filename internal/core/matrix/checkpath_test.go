package matrix

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
)

// venvBin is the bin folder of a virtual environment made at dir, holding an
// executable program that leaves mark, where given, when it runs.
func venvBin(t *testing.T, dir, program, mark string) string {
	t.Helper()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pyvenv.cfg"), []byte("home = /usr/bin\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := "#!/bin/sh\n"
	if mark != "" {
		body += "touch '" + mark + "'\n"
	}
	if err := os.WriteFile(filepath.Join(bin, program), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

// A check found only in the checkout's own virtual environment would test the
// checkout and not the try, so it is refused, with the ways out.
func TestACheckFoundOnlyInAVirtualEnvironmentIsRefused(t *testing.T) {
	r := experimentCheckRepo(t, `{"experiment":{"check":["abcd-venv-check"]}}`)
	bin := venvBin(t, filepath.Join(r.Root(), ".venv"), "abcd-venv-check", "")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err := ExperimentCheck(r.Root(), r.Git("rev-parse", "HEAD"))
	if !errors.Is(err, ErrCheckSetting) || !strings.Contains(err.Error(), "virtual environment") || !strings.Contains(err.Error(), "uv run pytest") {
		t.Errorf("a check found only in the checkout's .venv = %v; want it refused, saying why and naming a way out", err)
	}
}

// The path a scoring run is given names no virtual environment's bin folder and
// nothing inside the checkout, and a program is looked up on that path.
func TestAScoringRunsPathNamesNoVirtualEnvironmentNorTheCheckout(t *testing.T) {
	ran := filepath.Join(t.TempDir(), "ran")
	venv := venvBin(t, filepath.Join(t.TempDir(), "env"), "abcd-venv-check", ran)
	hr := newHiddenRun(t, nil)
	inside := filepath.Join(hr.src.Root(), "node_modules", ".bin")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", strings.Join([]string{venv, inside, os.Getenv("PATH")}, string(os.PathListSeparator)))
	where := filepath.Join(t.TempDir(), "path")
	hr.in.Command = sh(`printf '%s' "$PATH" > "$1"`, where)
	if _, err := runHiddenTests(context.Background(), hr.in); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(where)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range filepath.SplitList(string(got)) {
		if d == venv || d == inside {
			t.Errorf("the scoring run's PATH holds %s", d)
		}
	}
	hr.in.Command = []string{"abcd-venv-check"}
	out, err := runHiddenTests(context.Background(), hr.in)
	if out.Status == StatusPassed || err == nil || !strings.Contains(err.Error(), "could not be run") {
		t.Errorf("a program only a virtual environment holds = %+v, %v; want it not run", out, err)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Errorf("the virtual environment's program ran")
	}
}

// A hidden task's test_command is looked up when the run is planned, on the path
// its runs are given: one only a virtual environment holds, or one named by a
// whole path into it, ends no run after a copy is paid for.
func TestAPlanRefusesATestCommandFoundOnlyInAVirtualEnvironment(t *testing.T) {
	r := experimentMachine(t)
	bin := venvBin(t, filepath.Join(r.Root(), ".venv"), "abcd-venv-check", "")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	m, err := lab.Mint(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.Preflight(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	for _, program := range []string{"abcd-venv-check", filepath.Join(bin, "abcd-venv-check")} {
		// The lab's own plan of one code task with hidden tests.
		hidden := strings.Replace(experimentDecl, `,"experiment":{"limit_minutes":60,"metrics":[]}`, "", 1)
		hidden = strings.Replace(hidden, `"intent":"itd-2610161733316518"}`,
			`"intent":"itd-2610161733316518","hidden_tests":"/work/hidden","test_command":[`+strconv.Quote(program)+`]}`, 1)
		_, _, err := PlanForLab(r.Root(), m.ID, []byte(hidden), 16)
		if err == nil || !strings.Contains(err.Error(), "virtual environment") {
			t.Errorf("a plan whose test_command is %s = %v; want it refused", program, err)
		}
	}
}

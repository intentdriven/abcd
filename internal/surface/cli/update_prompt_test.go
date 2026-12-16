package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/update"
)

// iss-2611101258315374: a bare `abcd update` at a terminal compares the
// installed binary with the resolved release before it asks anything. A binary
// already at that release is reported up to date with no question; a question
// is put only when a swap would happen, and it names both versions.

// checkingUpdater stands in for the release client on the prompt path: Check
// answers with check (settled or not), and Apply records that it ran.
type checkingUpdater struct {
	latest  string
	check   update.Report
	settled bool
	applied bool
}

func (f *checkingUpdater) ResolveTag(requested string) (string, error) {
	if requested != "" {
		return requested, nil
	}
	return f.latest, nil
}

func (f *checkingUpdater) Check(_, tag string) (update.Report, bool, error) {
	rep := f.check
	rep.Tag = tag
	return rep, f.settled, nil
}

func (f *checkingUpdater) Apply(_, tag string, _ io.Writer) (update.Report, error) {
	f.applied = true
	return swappedReceipt(tag), nil
}

// runUpdateAtTerminal drives a bare `abcd update` as a person at a terminal
// would: stdin and stderr pass the terminal check, and stdin carries answer.
// It returns stdout, stderr and the exit code.
func runUpdateAtTerminal(t *testing.T, fake *checkingUpdater, answer string) (string, string, int) {
	t.Helper()
	updateAtTerminal(t, fake)
	var stdout, stderr bytes.Buffer
	code := run([]string{"update"}, strings.NewReader(answer), &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

// updateAtTerminal is runUpdateAtTerminal's machine: an installed binary, the
// release client fake stands in for, and every stream passing the terminal
// check.
func updateAtTerminal(t *testing.T, fake *checkingUpdater) {
	t.Helper()
	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "abcd"), []byte("\x7fELFfake"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	t.Setenv("ABCD_BIN_TARGET", "")
	t.Setenv("PATH", binDir)
	prevTTY := isTTY
	isTTY = func(*os.File) bool { return true }
	t.Cleanup(func() { isTTY = prevTTY })
	orig := newUpdater
	newUpdater = func() updater { return fake }
	t.Cleanup(func() { newUpdater = orig })
}

// TestUpdateAlreadyCurrentAsksNothing: with the installed binary already the
// resolved release's verified build, no question is written, nothing is
// applied, and the run exits 0 saying the binary is up to date.
func TestUpdateAlreadyCurrentAsksNothing(t *testing.T) {
	fake := &checkingUpdater{latest: "v0.18.1", settled: true, check: update.Report{
		Action:     update.ActionCurrent,
		TargetPath: "~/.local/bin/abcd",
		OldVersion: "v0.18.1",
		NewVersion: "v0.18.1",
		Digest:     strings.Repeat("cd", 32),
		Ownership:  update.OwnedByManifest,
	}}
	stdout, stderr, code := runUpdateAtTerminal(t, fake, "y\n")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout %q stderr %q", code, stdout, stderr)
	}
	if strings.Contains(stderr, "[y/N]") || strings.Contains(stdout, "[y/N]") {
		t.Errorf("a question was put for a binary already current:\nstdout %q\nstderr %q", stdout, stderr)
	}
	if fake.applied {
		t.Error("an already-current binary went down the swap path")
	}
	if !strings.Contains(stdout, "Current v0.18.1\n") || !strings.Contains(stdout, "Up to date: v0.18.1") {
		t.Errorf("stdout does not name the version installed and say it is up to date:\n%s", stdout)
	}
}

// TestUpdateNewerReleaseAsksNamingBothVersions: a release newer than the
// installed binary is still asked about, and the question names the version
// installed and the version offered; a no swaps nothing.
func TestUpdateNewerReleaseAsksNamingBothVersions(t *testing.T) {
	fake := &checkingUpdater{latest: "v0.18.1", check: update.Report{
		TargetPath: "~/.local/bin/abcd",
		OldVersion: "v0.18.0",
		Ownership:  update.OwnedByManifest,
	}}
	stdout, stderr, code := runUpdateAtTerminal(t, fake, "n\n")
	if code != 0 {
		t.Fatalf("exit = %d, want 0 for a declined update; stdout %q stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "Update v0.18.0 to v0.18.1? [y/N]") {
		t.Errorf("the question does not name both versions:\n%s", stderr)
	}
	if !strings.Contains(stdout, "Current v0.18.0\n") {
		t.Errorf("stdout does not name the version installed:\n%s", stdout)
	}
	if fake.applied {
		t.Error("a declined update was applied")
	}
}

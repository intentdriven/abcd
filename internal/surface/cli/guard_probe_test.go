package cli

// The guard's probe verb. A line that must be refused here deletes nothing even
// where it is run, `echo` with a delete's name, and the wall in its place
// confines nothing it would start. The test that starts lines in the true
// sandbox is named TestRealWall, so preflight runs it outside its own.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	shellprobe "github.com/intentdriven/abcd/internal/core/probe"
	"github.com/intentdriven/abcd/internal/core/writewall"
)

// deadWall counts what it is asked and starts nothing but /usr/bin/false.
type deadWall struct{ asked int }

func (w *deadWall) Wrap(context.Context, writewall.Protection, []string) ([]string, error) {
	return nil, errors.New("not used")
}

func (w *deadWall) Confine(context.Context, writewall.Confinement, []string) ([]string, error) {
	w.asked++
	return []string{"/usr/bin/false"}, nil
}

// probeFixture is a repository to stand in, a stand-in home, and wall as this
// system's.
func probeFixture(t *testing.T, wall writewall.Wall) {
	t.Helper()
	f := newGuardFixture(t)
	t.Chdir(f.root)
	home := t.TempDir()
	t.Setenv("HOME", home)
	prevWall, prevHomes := probeWall, probeHomes
	probeWall = func() writewall.Wall { return wall }
	probeHomes = func() ([]string, error) { return []string{home}, nil }
	t.Cleanup(func() { probeWall, probeHomes = prevWall, prevHomes })
}

func TestGuardProbeRefusesALineAndStartsNothing(t *testing.T) {
	wall := &deadWall{}
	probeFixture(t, wall)
	out, err := runCLIStdinErr(t, "echo a\necho rm\n", "guard", "probe", "-")
	if exitCodeOf(err) != 1 || wall.asked != 0 {
		t.Fatalf("exit %d after %d asks of the wall (%v), want a refusal that starts nothing", exitCodeOf(err), wall.asked, err)
	}
	for _, want := range []string{"nothing was run", "line 2", "delete"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the answer lacks %q:\n%s", want, out)
		}
	}
}

func TestGuardProbeRunsNothingWithoutASandbox(t *testing.T) {
	probeFixture(t, nil)
	t.Setenv("TMPDIR", t.TempDir())
	_, err := runCLIStdinErr(t, "echo a\n", "guard", "probe", "-")
	if exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "nothing was run") || !strings.Contains(err.Error(), "sandbox") {
		t.Fatalf("exit %d, %v, want exit 2 saying no sandbox and nothing run", exitCodeOf(err), err)
	}
}

func TestGuardProbeRefusesAnInputItCannotTake(t *testing.T) {
	probeFixture(t, &deadWall{})
	for name, args := range map[string][]string{
		"an empty input":   {"guard", "probe", "-"},
		"a file not there": {"guard", "probe", filepath.Join(t.TempDir(), "none")},
		"a folder":         {"guard", "probe", t.TempDir()},
	} {
		if _, err := runCLIStdinErr(t, "", args...); exitCodeOf(err) != 2 {
			t.Errorf("%s: exit %d, %v, want 2", name, exitCodeOf(err), err)
		}
	}
}

// A merge command is judged as the person's to approve, whatever the
// repository's mode, so judging a line reads no remote.
func TestGuardProbeJudgesAMergeWithoutTheRemote(t *testing.T) {
	wall := &deadWall{}
	probeFixture(t, wall)
	out, err := runCLIStdinErr(t, "gh pr merge 5 --auto\n", "guard", "probe", "-")
	if exitCodeOf(err) != 1 || wall.asked != 0 {
		t.Fatalf("exit %d after %d asks of the wall (%v), want the line refused", exitCodeOf(err), wall.asked, err)
	}
	if !strings.Contains(string(out), "a probe judges a merge command") {
		t.Errorf("the reason is not the probe's own:\n%s", out)
	}
}

// The running line's group is not the terminal's: each signal that stops abcd
// ends the context the line runs under.
func TestGuardProbeHearsTheSignalsThatStopAbcd(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		ctx, stop := probeContext(context.Background())
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
			t.Errorf("%v did not end the context", sig)
		}
		stop()
	}
}

func TestRealWallGuardProbeShowsWhatLinesDo(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("abcd has no sandbox on " + runtime.GOOS)
	}
	_, err := writewall.Here().Wrap(context.Background(), writewall.Protection{}, []string{"/usr/bin/true"})
	var cannot *writewall.CannotError
	if errors.As(err, &cannot) {
		if os.Getenv("ABCD_REQUIRE_REAL_WALL") == "1" {
			t.Fatalf("this run requires the real wall and cannot start one: %v", err)
		}
		t.Skipf("no wall can be started here: %v", err)
	}
	wall := writewall.Here()
	probeFixture(t, wall)
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", tmp)
	t.Setenv("ABCD_PROBE_TEST_SECRET", "secret-value")
	beside := filepath.Join(tmp, "beside")
	lines := "echo in > made\n" +
		"cat made; echo \"$HOME\"; echo \"[${ABCD_PROBE_TEST_SECRET}]\"\n" +
		"touch '" + beside + "'\n" +
		"ulimit -f\n"
	out, err := runCLIStdinErr(t, lines, "--json", "guard", "probe", "-")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got shellprobe.Result
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(got.Lines) != 4 || got.Lines[0].Exit != 0 || got.Lines[2].Exit == 0 {
		t.Fatalf("lines = %+v", got.Lines)
	}
	want := "in\n" + filepath.Join(got.Folder, "home") + "\n[]\n"
	if got.Lines[1].Stdout != want {
		t.Errorf("line 2 printed %q, want %q", got.Lines[1].Stdout, want)
	}
	// The file-size limit, as bash counts it: 64 MiB in blocks of 1024 bytes.
	if got.Lines[3].Stdout != "65536\n" {
		t.Errorf("line 4 printed %q, want the file-size limit", got.Lines[3].Stdout)
	}
	if _, err := os.Lstat(beside); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a line wrote beside its folder: %v", err)
	}
	if raw, err := os.ReadFile(filepath.Join(got.Folder, "work", "made")); err != nil || string(raw) != "in\n" {
		t.Errorf("the folder does not hold what a line made: %q, %v", raw, err)
	}
}

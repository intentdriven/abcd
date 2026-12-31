package cli

// The guard's probe verb. A line that must be refused here deletes nothing even
// where it is run, `echo` with a delete's name, and the wall in its place
// confines nothing it would start. The test that starts lines in the true
// sandbox is named TestRealWall, so preflight runs it outside its own.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/guard"
	shellprobe "github.com/intentdriven/abcd/internal/core/probe"
	"github.com/intentdriven/abcd/internal/core/writewall"
	"github.com/intentdriven/abcd/internal/procgroup"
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

// A probe refuses what the registry refuses under either facilitator.mode: a
// change to a GitHub setting is refused while the mode is auto, so it is here
// too, and the answer says why. The lines that only read are asked of the
// judging itself, and pass.
func TestGuardProbeRefusesWhatEitherModeRefuses(t *testing.T) {
	wall := &deadWall{}
	probeFixture(t, wall)
	out, err := runCLIStdinErr(t, "gh repo edit --visibility public\n", "guard", "probe", "-")
	if exitCodeOf(err) != 1 || wall.asked != 0 {
		t.Fatalf("exit %d after %d asks of the wall (%v), want the line refused", exitCodeOf(err), wall.asked, err)
	}
	for _, want := range []string{"github-settings-person", "a probe refuses what either facilitator.mode refuses"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the answer lacks %q:\n%s", want, out)
		}
	}

	check, err := probeCheck(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]guard.Verdict{
		"gh api -X PATCH repos/o/r -f default_branch=other": guard.VerdictBlock,
		"gh api repos/o/r/rulesets":                         guard.VerdictAllow,
		"gh pr view 5":                                      guard.VerdictAllow,
	} {
		if d, err := check(line); err != nil || d.Verdict != want {
			t.Errorf("%q: %q via %q (%v), want %q", line, d.Verdict, d.EntryID, err, want)
		}
	}
}

// askedProver proves every delete safe and counts what it is asked, so a judging
// that hands it a delete lets the line through.
type askedProver struct{ asked int }

func (p *askedProver) ProveDelete(guard.DeleteTarget) guard.DeleteProof {
	p.asked++
	return guard.DeleteProof{Safe: true}
}

// Judging a line asks nothing outside: no delete prover is attached, so the
// registry refuses a branch delete in the short form unasked. The judging is
// asked itself, since the probe's word check refuses the line before it. The
// line is only read, and names a remote and a branch the fixture does not have.
func TestGuardProbeJudgesABranchDeleteWithoutAProver(t *testing.T) {
	probeFixture(t, &deadWall{})
	prover := &askedProver{}
	withProver(t, prover)
	check, err := probeCheck(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	d, err := check("git push -d no-such-remote no-such-branch")
	if err != nil || d.Verdict != guard.VerdictBlock || prover.asked != 0 {
		t.Fatalf("verdict %q after %d asks of the prover (%v), want the line blocked unasked", d.Verdict, prover.asked, err)
	}
}

// provingWall passes the proof with no sandbox: the proof's own harmless tries
// that must succeed run as they are, and those that must be refused are answered
// with the system's words. A line is put behind /usr/bin/false, which reads no
// argument, so no line starts.
type provingWall struct{ connects int }

func (w *provingWall) Wrap(context.Context, writewall.Protection, []string) ([]string, error) {
	return nil, errors.New("not used")
}

func (w *provingWall) Confine(_ context.Context, c writewall.Confinement, argv []string) ([]string, error) {
	if len(argv) == 0 {
		return []string{"/usr/bin/false"}, nil
	}
	allowed := strings.HasPrefix(argv[len(argv)-1], c.Folder)
	if argv[0] == "/usr/bin/nc" {
		w.connects++
		allowed = w.connects == 1
	}
	if allowed {
		return argv, nil
	}
	return []string{"/bin/sh", "-c", "echo 'Operation not permitted' >&2; exit 1"}, nil
}

// A line no supervisor could be started for is reported as not run, and the
// command does not exit 0.
func TestGuardProbeWithNoSupervisorSaysNotRunAndFails(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the proof's tries are macOS's programs")
	}
	probeFixture(t, &provingWall{})
	t.Setenv("TMPDIR", t.TempDir())
	t.Cleanup(procgroup.NoBackstopForTest(filepath.Join(t.TempDir(), "none")))
	out, err := runCLIStdinErr(t, "echo a\n", "guard", "probe", "-")
	if exitCodeOf(err) != 1 {
		t.Errorf("exit %d (%v), want 1", exitCodeOf(err), err)
	}
	if !strings.Contains(string(out), "not run: no supervisor") {
		t.Errorf("the answer does not say the line was not run:\n%s", out)
	}
}

// stoppedWall sends abcd the signal that stops it while its sandbox is being
// tried.
type stoppedWall struct{ deadWall }

func (w *stoppedWall) Confine(ctx context.Context, c writewall.Confinement, argv []string) ([]string, error) {
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
	}
	return w.deadWall.Confine(ctx, c, argv)
}

// A signal during the proof is a stopped run, exit 1, and not a sandbox that
// could not be proven.
func TestGuardProbeStoppedDuringTheProofExitsOne(t *testing.T) {
	probeFixture(t, &stoppedWall{})
	t.Setenv("TMPDIR", t.TempDir())
	out, err := runCLIStdinErr(t, "echo a\n", "guard", "probe", "-")
	if exitCodeOf(err) != 1 {
		t.Fatalf("exit %d (%v), want 1", exitCodeOf(err), err)
	}
	if !strings.Contains(string(out), "stopped before any line started") {
		t.Errorf("the answer does not say the run was stopped:\n%s", out)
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

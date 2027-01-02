package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestImplementStepPreflightFailedIsWired: `implement step --preflight-failed`
// is refused beside another decision, over a path that is no regular file,
// over an empty output, and over a lane with no landing head to note it at,
// and --lane is refused blank, alone or naming no such lane; none of these
// refusals leaves a note in the run's state.
func TestImplementStepPreflightFailedIsWired(t *testing.T) {
	repo := buildRepo(t)
	var res struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "build", "itd-10", "--json")), &res); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(repo.Root(), filepath.FromSlash(res.State))
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.log")
	failed := filepath.Join(dir, "preflight.log")
	if err := os.WriteFile(empty, []byte(" \n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(failed, []byte("--- FAIL: TestX\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--preflight-failed", failed, "--release", "lane-1"}, "name another decision"},
		{[]string{"--preflight-failed", dir}, "is not a regular file"},
		{[]string{"--preflight-failed", empty}, "is empty"},
		{[]string{"--preflight-failed", failed}, "no lane of the run is at a landing whose records commit is made and not yet pushed: the current lane, lane-1, is at "},
		{[]string{"--preflight-failed", failed, "--lane", "lane-1"}, "lane-1 is at "},
		{[]string{"--preflight-failed", failed, "--lane", "lane-9"}, `the run has no lane "lane-9"`},
		{[]string{"--preflight-failed", failed, "--lane", ""}, "--lane is blank"},
		{[]string{"--lane", "lane-1"}, "goes with --preflight-failed"},
	} {
		args := append([]string{"implement", "step"}, append(c.args, "--json")...)
		ref := refusalDocs(t, 2, args...)
		if !strings.Contains(ref["reason"].(string), c.want) {
			t.Fatalf("%v is refused saying %q: %v", c.args, c.want, ref)
		}
		if after, err := os.ReadFile(statePath); err != nil || bytes.Contains(after, []byte("preflight_failed")) {
			t.Fatalf("a refused %v leaves no note in the state: %v\n%s", c.args, err, after)
		}
	}
}

// TestAStepRefusedOnItsFlagsClaimsNothing: a step refused for what its flags
// say does not first take the run over from a driver that has gone, so the
// run's state and control record stay as they were.
func TestAStepRefusedOnItsFlagsClaimsNothing(t *testing.T) {
	repo := buildRepo(t)
	var start struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "build", "itd-10", "--json")), &start); err != nil {
		t.Fatal(err)
	}
	mustStep(t, "implement", "step", "--json") // the step's claim writes the control record
	statePath := filepath.Join(repo.Root(), filepath.FromSlash(start.State))
	ctl := filepath.Join(filepath.Dir(statePath), loop.ControlFileName)
	failed := filepath.Join(t.TempDir(), "preflight.log")
	if err := os.WriteFile(failed, []byte("--- FAIL: TestX\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var c map[string]any
	if err := json.Unmarshal(read(ctl), &c); err != nil {
		t.Fatal(err)
	}
	c["driver"] = map[string]any{"pid": 2147483646, "start_unix": 1, "at": "2026-01-01T00:00:00Z"}
	gone, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--lane", "lane-1"},
		{"--preflight-failed", failed, "--lane", " "},
		{"--yielded", "NETWORK: fetch"},
		{"--restart", "lane-1", "--yielded", " "},
		{"--restart", "lane-1", "--release", "lane-1"},
		{"--preflight-failed", failed, "--release", "lane-1"},
		{"--release", "lane-1", "--discard", "lane-1"},
	} {
		if err := os.WriteFile(ctl, gone, 0o600); err != nil {
			t.Fatal(err)
		}
		state := read(statePath)
		refusalDocs(t, 2, append([]string{"implement", "step"}, append(args, "--json")...)...)
		if !bytes.Equal(read(statePath), state) || !bytes.Equal(read(ctl), gone) {
			t.Errorf("%v was refused after the run was claimed:\n%s", args, read(ctl))
		}
	}
}

// TestAPreflightLogIsReadFromItsTail:a preflight's output over the kept size
// is read from its end, where the failure is, and never past the size.
func TestAPreflightLogIsReadFromItsTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preflight.log")
	head := strings.Repeat("ok  a line of a passing package\n", int(loop.MaxPreflightLog)/16)
	const tail = "--- FAIL: TestTheLastOne\n"
	if err := os.WriteFile(path, []byte(head+tail), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readPreflightLog(path)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(got)) > loop.MaxPreflightLog || !bytes.HasSuffix(got, []byte(tail)) {
		t.Fatalf("the read keeps at most %d bytes, ending with the failure: %d bytes, ends %q", loop.MaxPreflightLog, len(got), got[max(0, len(got)-40):])
	}
}

// TestOnlyMakesFailureExitIsAFailedPreflightRun: the drive hands a preflight's
// error to the loop as a run that failed only when make itself exited with
// its failure status and the drive did not end it; the load gate giving up
// (exit 1), a kill, and any other error stay plain.
func TestOnlyMakesFailureExitIsAFailedPreflightRun(t *testing.T) {
	exit := func(want int, name string, args ...string) error {
		t.Helper()
		err := exec.Command(name, args...).Run()
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != want {
			t.Fatalf("premise: %s exits %d: %v", name, want, err)
		}
		return err
	}
	makeFailed := func() error { return exit(2, "make", "-s", "-f", os.DevNull, "no-such-target") }
	var ran *loop.PreflightRunFailed
	if err := preflightRunError(context.Background(), makeFailed(), []byte("--- FAIL: TestX\n    a test quoting "+loadGateTimedOutMark+"\nmake: *** [preflight] Error 1\n")); !errors.As(err, &ran) {
		t.Fatalf("make's failure exit is a failed run: %v", err)
	}
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	for name, c := range map[string]struct {
		ctx context.Context
		err error
	}{
		"the load gate gave up": {context.Background(), exit(1, "false")},
		"ended by the drive":    {ended, makeFailed()},
		"a plain error":         {context.Background(), errors.New("a tool changed")},
	} {
		if err := preflightRunError(c.ctx, c.err, nil); errors.As(err, &ran) || err != c.err {
			t.Fatalf("%s is no failed run, its error kept: %v", name, err)
		}
	}
}

// TestAGateThatGaveUpInsideThePreflightIsNoFailedRun: make's failure exit
// over a recipe whose load or race gate gave up, its closing line among the
// output's last, goes to the stuck check rather than to a fix round, with the
// one reason a gate that gave up is given, whichever words it printed.
func TestAGateThatGaveUpInsideThePreflightIsNoFailedRun(t *testing.T) {
	err := exec.Command("make", "-s", "-f", os.DevNull, "no-such-target").Run()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != preflightMakeFailed {
		t.Fatalf("premise: make exits %d: %v", preflightMakeFailed, err)
	}
	for _, line := range []string{
		timedOutLine(implement.WaitResult{WaitedS: 7200}),
		gaveUpLine(implement.WaitResult{WaitedS: 60, GaveUp: "the checkout changed"}),
	} {
		tail := &preflightTail{max: 256}
		for range 40 {
			if _, werr := tail.Write([]byte("ok  some/package 1.0s\n")); werr != nil {
				t.Fatal(werr)
			}
		}
		if _, werr := tail.Write([]byte(line + "\nmake: *** [preflight] Error 1\n")); werr != nil {
			t.Fatal(werr)
		}
		got := preflightRunError(context.Background(), err, tail.bytes())
		var ran *loop.PreflightRunFailed
		if errors.As(got, &ran) || !errors.Is(got, err) || !strings.HasPrefix(got.Error(), gateGaveUpReason) {
			t.Fatalf("a gate that gave up inside the recipe is no failed run: %v", got)
		}
	}
}

// TestAGateThatGaveUpGivesTheSameReasonEveryRun: the error a gate's route
// returns becomes the lane's refusal reason, which the stuck check counts only
// when it repeats; a real gate line differs every run (its load, pids and
// seconds), and the branch chooses which gate words it prints, so the error
// names neither the line nor the words: every gate that gave up gives one
// reason.
func TestAGateThatGaveUpGivesTheSameReasonEveryRun(t *testing.T) {
	err := exec.Command("make", "-s", "-f", os.DevNull, "no-such-target").Run()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != preflightMakeFailed {
		t.Fatalf("premise: make exits %d: %v", preflightMakeFailed, err)
	}
	reason := func(res implement.WaitResult) string {
		t.Helper()
		line := timedOutLine(res)
		return preflightRunError(context.Background(), err, []byte(line+"\nmake: *** [preflight] Error 1\n")).Error()
	}
	first := reason(implement.WaitResult{WaitedS: 7200, Still: []string{implement.WaitOnLoad}, Load: 41.5, WaitLoad: 32, Cores: 16})
	second := reason(implement.WaitResult{WaitedS: 7201, Still: []string{implement.WaitOnLoad}, Load: 77.2, WaitLoad: 32, Cores: 16})
	if first != second || strings.Contains(first, "41.5") {
		t.Fatalf("two runs whose gate lines differ give one reason, naming no figure of the line:\n%s\n%s", first, second)
	}
	// The branch prints the words, so a reason that told the two apart would
	// let it reset the count by alternating them: both give one reason.
	gave := preflightRunError(context.Background(), err, []byte(gaveUpLine(implement.WaitResult{WaitedS: 60, GaveUp: "the checkout changed"})+"\n")).Error()
	if gave != first {
		t.Fatalf("the two gate words give one reason:\n%s\n%s", first, gave)
	}
}

// TestAPreflightTailOpensOnAWholeLine: the drive's kept tail of a preflight's
// output opens on a whole line, so a cut never makes a line of an indented one.
func TestAPreflightTailOpensOnAWholeLine(t *testing.T) {
	tail := &preflightTail{max: 16}
	for range 20 {
		if _, err := tail.Write([]byte("    indented " + loadGateTimedOutMark + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tail.Write([]byte("last\n")); err != nil {
		t.Fatal(err)
	}
	if got := string(tail.bytes()); got != "last\n" {
		t.Fatalf("the tail opens on a whole line: %q", got)
	}
	frag := &preflightTail{max: 16}
	if _, err := frag.Write([]byte("x\n" + strings.Repeat("y", 40) + loadGateTimedOutMark)); err != nil {
		t.Fatal(err)
	}
	if got := frag.bytes(); len(got) != 0 {
		t.Fatalf("a window with no line's end keeps nothing: %q", got)
	}
}

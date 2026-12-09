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

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestImplementStepPreflightFailedIsWired: `implement step --preflight-failed`
// is refused beside another decision, over a path that is no regular file,
// over an empty output, and over a lane with no landing head to note it at,
// and none of these refusals leaves a note in the run's state.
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
		{[]string{"--preflight-failed", failed}, "not at a landing whose records commit is made"},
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

// TestAPreflightLogIsReadFromItsTail: a preflight's output over the kept size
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
	if err := preflightRunError(context.Background(), makeFailed()); !errors.As(err, &ran) {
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
		if err := preflightRunError(c.ctx, c.err); errors.As(err, &ran) || err != c.err {
			t.Fatalf("%s is no failed run, its error kept: %v", name, err)
		}
	}
}

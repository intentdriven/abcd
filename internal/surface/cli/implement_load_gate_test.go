package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// --gate is in help, and takes no other flag and no command.
func TestImplementLoadGateFlag(t *testing.T) {
	code, out, errOut := implementCLI(t, "implement", "load", "--help")
	if code != 0 || !strings.Contains(out, "--gate <dir>") {
		t.Fatalf("exit %d, help lacks --gate:\n%s%s", code, out, errOut)
	}
	for _, args := range [][]string{{"--wait"}, {"--race-gate"}, {"--timeout", "1m"}, {"--", "true"}} {
		code, out, errOut := implementCLI(t, append([]string{"implement", "load", "--gate", t.TempDir()}, args...)...)
		want := "--gate serves one request"
		if args[0] == "--" {
			want = "a command to run is given only with --wait"
		}
		if code != 2 || !strings.Contains(out+errOut, want) {
			t.Errorf("--gate with %q: exit %d\n%s%s", args, code, out, errOut)
		}
	}
}

// A waiter named a gate directory asks through it, reads nothing of the
// machine, takes no hold of its own, runs its command and says it has ended.
func TestImplementLoadWaitAsksThroughANamedGateDirectory(t *testing.T) {
	waitFixture(t, machine(1, 1, 1))
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "ask"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(runner.GateDirEnv, dir)
	loadReader = func() (machineload.Snapshot, error) {
		t.Error("the asking waiter read the machine")
		return machineload.Snapshot{}, machineload.ErrUnsupported
	}
	loadSleep = func(time.Duration) {
		names, _ := filepath.Glob(filepath.Join(dir, "ask", "*.request"))
		if len(names) != 1 {
			t.Fatalf("requests = %q", names)
		}
		id := strings.TrimSuffix(filepath.Base(names[0]), ".request")
		orderDir := filepath.Dir(runner.GateAnswerPath(dir, id))
		if err := os.MkdirAll(orderDir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := runner.WriteGateAnswer(orderDir, runner.GateAnswer{Result: []byte(`{"status":"open","gate":"tests"}`)}); err != nil {
			t.Fatal(err)
		}
	}
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--unprotected", "--", "true")
	if code != 0 || !strings.Contains(errOut, "asking the gate outside the fence") {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if done, _ := filepath.Glob(filepath.Join(dir, "ask", "*.done")); len(done) != 1 {
		t.Errorf("done markers = %q", done)
	}
	home, _ := os.UserHomeDir()
	if _, err := os.Stat(abcdhome.Path(home, implement.WaitHoldFileName)); err == nil {
		t.Error("the asking waiter wrote a hold")
	}
}

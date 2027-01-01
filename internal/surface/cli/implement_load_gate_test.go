package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// --gate is in help, in the command's page and in the reference, and takes the
// flags of the gate it serves and no other.
func TestImplementLoadGateFlag(t *testing.T) {
	code, out, errOut := implementCLI(t, "implement", "load", "--help")
	if code != 0 || !strings.Contains(out, "--gate <dir>") {
		t.Fatalf("exit %d, help lacks --gate:\n%s%s", code, out, errOut)
	}
	for _, page := range []string{"../../../commands/implement.md", "../../../docs/reference/cli/commands.md"} {
		raw, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "--gate") {
			t.Errorf("%s does not name --gate", page)
		}
		for _, flag := range []string{"--asking", "--ask-id", "--for-asker", "--for-race-run"} {
			if strings.Contains(string(raw), flag) {
				t.Errorf("%s names %s, which nobody types", page, flag)
			}
		}
	}
	for _, args := range [][]string{{"--timeout", "1m"}, {"--site", "preflight"}, {"--wait", "--", "true"}} {
		code, out, errOut := implementCLI(t, append([]string{"implement", "load", "--gate", t.TempDir()}, args...)...)
		if code != 2 || !strings.Contains(out+errOut, "--gate serves one request") {
			t.Errorf("--gate with %q: exit %d\n%s%s", args, code, out, errOut)
		}
	}
	// The asking spelling is refused outside a launch that names a directory.
	t.Setenv(runner.GateDirEnv, "")
	code, out, errOut = implementCLI(t, "implement", "load", "--asking=wait")
	if code != 2 || !strings.Contains(out+errOut, "is not typed") {
		t.Errorf("--asking with no gate directory: exit %d\n%s%s", code, out, errOut)
	}
	code, out, errOut = implementCLI(t, "implement", "load", "--wait", "--for-asker=42")
	if code != 2 || !strings.Contains(out+errOut, "is not typed") {
		t.Errorf("--for-asker with no --gate: exit %d\n%s%s", code, out, errOut)
	}
	code, out, errOut = implementCLI(t, "implement", "load", "--wait", "--for-race-run")
	if code != 2 || !strings.Contains(out+errOut, "is not typed") {
		t.Errorf("--for-race-run with no --gate: exit %d\n%s%s", code, out, errOut)
	}
	code, out, errOut = implementCLI(t, "implement", "load", "--wait", "--ask-id=0123456789abcdef")
	if code != 2 || !strings.Contains(out+errOut, "is not typed") {
		t.Errorf("--ask-id on a waiter that is not asking: exit %d\n%s%s", code, out, errOut)
	}
}

// servedOrderDir is the directory of one request's order, as abcd lays a gate
// directory out, and servedAnswer where its waiter answers.
func servedOrderDir(t *testing.T) string {
	t.Helper()
	gate, release, err := runner.NewGateFolderForTest(t.TempDir(), os.Getppid())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(release)
	dir := filepath.Join(gate, fence.GateOrders, "00112233aabbccdd")
	for _, d := range []string{dir, filepath.Dir(servedAnswer(dir))} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func servedAnswer(orderDir string) string {
	return runner.GateAnswerPath(filepath.Dir(filepath.Dir(orderDir)), filepath.Base(orderDir))
}

// --gate, with the flags of its gate, serves the order in its directory, holds
// until its standard input closes, and leaves no hold.
func TestImplementLoadGateServesAnOrder(t *testing.T) {
	waitFixture(t, machine(1, 1, 1))
	dir := servedOrderDir(t)
	order := runner.GateOrder{SchemaVersion: 1, Gate: implement.GateTests, TimeoutS: 60, HasCommand: true, Dir: t.TempDir(),
		Launch: runner.GateLaunch{PID: 999999, StartUnix: 1}}
	raw, err := json.Marshal(order)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "order.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	stdin, release := io.Pipe()
	var out, errOut bytes.Buffer
	exit := make(chan int, 1)
	go func() {
		exit <- run([]string{"implement", "load", "--wait", "--gate", dir}, stdin, &out, &errOut)
	}()
	var answer []byte
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if answer, err = os.ReadFile(servedAnswer(dir)); err == nil {
			break
		}
		select {
		case code := <-exit:
			t.Fatalf("it left with no answer: exit %d\n%s%s", code, out.String(), errOut.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("no answer")
		}
	}
	if !strings.Contains(string(answer), `"status":"open"`) {
		t.Fatalf("answer = %s", answer)
	}
	home, _ := os.UserHomeDir()
	if _, err := os.Stat(abcdhome.Path(home, implement.WaitHoldFileName)); err != nil {
		t.Errorf("it holds nothing while open: %v", err)
	}
	_ = release.Close()
	if code := <-exit; code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(abcdhome.Path(home, implement.WaitHoldFileName)); err == nil {
		t.Error("the hold stayed")
	}
}

// A waiter named a gate directory first takes itself out of the queue, then
// asks through the directory, reads nothing of the machine, takes no hold of
// its own, runs its command and says it has ended.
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
	reexec := reexecFixture(t)
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--unprotected", "--", "true")
	if code == 0 || len(*reexec) == 0 {
		t.Fatalf("exit %d, re-executed with %q\n%s%s", code, *reexec, out, errOut)
	}
	if id := machineload.AskID((*reexec)[1:]); !runner.IsGateID(id) {
		t.Errorf("re-executed without naming its request: %q", *reexec)
	}
	const id = "0123456789abcdef"
	argv := askingArgv([]string{"abcd", "implement", "load", "--wait=true", "--narrow", "--", "go", "test", "--wait"}, false, id)
	if !slices.Equal(argv, []string{"abcd", "implement", "load", "--narrow", "--asking=wait", "--ask-id=" + id, "--", "go", "test", "--wait"}) {
		t.Errorf("askingArgv = %q", argv)
	}
	// A run that falls back to a whole one asks again under a request of its own.
	argv = withoutNarrow(argv)
	if !slices.Equal(argv, []string{"abcd", "implement", "load", "--asking=wait", "--", "go", "test", "--wait"}) {
		t.Errorf("withoutNarrow = %q", argv)
	}
	argv = askingArgv(argv, false, "fedcba9876543210")
	if !slices.Equal(argv, []string{"abcd", "implement", "load", "--asking=wait", "--ask-id=fedcba9876543210", "--", "go", "test", "--wait"}) {
		t.Errorf("askingArgv again = %q", argv)
	}
	argv = askingArgv([]string{"abcd", "implement", "load", "--race-gate", "--timeout", "1h"}, true, id)
	if !slices.Equal(argv, []string{"abcd", "implement", "load", "--timeout", "1h", "--asking=race", "--ask-id=" + id}) {
		t.Errorf("askingArgv = %q", argv)
	}
	if machineload.IsLoadWaiter(argv[1:]) {
		t.Errorf("an asking waiter reads as a queued one: %q", argv)
	}
	code, out, errOut = implementCLI(t, "implement", "load", "--asking=wait", "--ask-id="+id, "--unprotected", "--", "true")
	if code != 0 || !strings.Contains(errOut, "asking the gate outside the fence") {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if done, _ := filepath.Glob(filepath.Join(dir, "ask", "*.done")); len(done) != 1 || filepath.Base(done[0]) != id+".done" {
		t.Errorf("done markers = %q", done)
	}
	home, _ := os.UserHomeDir()
	if _, err := os.Stat(abcdhome.Path(home, implement.WaitHoldFileName)); err == nil {
		t.Error("the asking waiter wrote a hold")
	}
}

// The waiter outside marks itself where the account abcd runs as is cutting a
// release, at the gate of whole runs and at the race gate, takes its own
// re-executed spelling, and takes the mark off with no timeout typed once the
// release is gone. A narrow and a nested request's waiter mark nothing.
func TestImplementLoadGateMarksAReleaseRun(t *testing.T) {
	own := t.TempDir()
	for name, c := range map[string]struct {
		gate            string
		under           int
		marked, dropped bool
		want            string
	}{
		"tests":   {gate: implement.GateTests, want: "--release-run=v0.16.0"},
		"race":    {gate: implement.GateRace, want: "--release-run=v0.16.0"},
		"narrow":  {gate: implement.GateNarrow},
		"nested":  {gate: implement.GateTests, under: 999998},
		"dropped": {gate: implement.GateTests, marked: true, dropped: true},
	} {
		t.Run(name, func(t *testing.T) {
			waitFixture(t, machine(1, 1, 1))
			dir := servedOrderDir(t)
			order := runner.GateOrder{SchemaVersion: 1, Gate: c.gate, TimeoutS: 60, Dir: t.TempDir(), Own: own,
				Under: c.under, Launch: runner.GateLaunch{PID: 999999, StartUnix: 1}}
			if c.gate == implement.GateNarrow {
				order.Command, order.HasCommand = []string{"go", "test", "./a"}, true
			}
			raw, err := json.Marshal(order)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "order.json"), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			words := []string{"implement", "load", "--wait", "--gate", dir}
			switch {
			case c.gate == implement.GateRace:
				words[2] = "--race-gate"
			case c.gate == implement.GateNarrow:
				words = []string{"implement", "load", "--wait", "--narrow", "--gate", dir, "--", "go", "test", "./a"}
			}
			spelt := words
			if c.marked {
				spelt = append(slices.Clone(words), "--release-run=v0.16.0")
			}
			prevArgv, prevRead, prevReexec := loadArgv, loadReleases, loadReexec
			t.Cleanup(func() { loadArgv, loadReleases, loadReexec = prevArgv, prevRead, prevReexec })
			loadArgv = func() []string { return append([]string{"abcd"}, spelt...) }
			var mu sync.Mutex
			var asked []string
			var replaced [][]string
			loadReleases = func(root string, _ time.Time) ([]implement.ReleaseCut, error) {
				mu.Lock()
				defer mu.Unlock()
				asked = append(asked, root)
				if c.dropped && len(asked) > 1 {
					return nil, nil
				}
				return []implement.ReleaseCut{{Release: "v0.16.0", Own: true}}, nil
			}
			loadReexec = func(argv []string) error {
				mu.Lock()
				defer mu.Unlock()
				replaced = append(replaced, argv)
				return errors.New("recorded")
			}
			stdin, release := io.Pipe()
			var out, errOut bytes.Buffer
			exit := make(chan int, 1)
			go func() { exit <- run(spelt, stdin, &out, &errOut) }()
			for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
				if _, err := os.Stat(servedAnswer(dir)); err == nil {
					break
				}
				select {
				case code := <-exit:
					t.Fatalf("it left with no answer: exit %d\n%s%s", code, out.String(), errOut.String())
				default:
				}
				if time.Now().After(deadline) {
					t.Fatal("no answer")
				}
			}
			_ = release.Close()
			if code := <-exit; code != 0 {
				t.Fatalf("exit %d\n%s%s", code, out.String(), errOut.String())
			}
			for _, root := range asked {
				if root != own {
					t.Errorf("releases read in %q, want abcd's own checkout", root)
				}
			}
			var want [][]string
			if c.want != "" {
				want = [][]string{append(append([]string{"abcd"}, words...), c.want)}
			}
			if c.dropped {
				want = [][]string{append([]string{"abcd"}, words...)}
			}
			if !slices.EqualFunc(replaced, want, slices.Equal[[]string]) {
				t.Errorf("the waiter replaced itself with %q, want %q", replaced, want)
			}
		})
	}
}

// An asking waiter's closing line gives what it saw when its own limit passed.
func TestImplementLoadAskTimedOutLineSaysWhatWasSeen(t *testing.T) {
	seen := "the waiter outside the fence started and had not opened its gate"
	res := implement.WaitResult{Status: implement.WaitTimedOut, Asked: true, WaitedS: 10, Reason: seen}
	if line := timedOutLine(res); !strings.HasSuffix(line, seen) {
		t.Errorf("line = %q", line)
	}
}

// The waiter outside says on its standard error that the releases cannot be
// read, once, at the race gate too.
func TestImplementLoadGateSaysReleasesItCannotRead(t *testing.T) {
	for name, gate := range map[string]string{"tests": implement.GateTests, "race": implement.GateRace} {
		t.Run(name, func(t *testing.T) {
			waitFixture(t, machine(1, 1, 1))
			dir := servedOrderDir(t)
			raw, err := json.Marshal(runner.GateOrder{SchemaVersion: 1, Gate: gate, TimeoutS: 60, Dir: t.TempDir(), Own: t.TempDir(),
				Launch: runner.GateLaunch{PID: 999999, StartUnix: 1}})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "order.json"), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			words := []string{"implement", "load", "--wait", "--gate", dir}
			if gate == implement.GateRace {
				words[2] = "--race-gate"
			}
			prevArgv, prevRead := loadArgv, loadReleases
			t.Cleanup(func() { loadArgv, loadReleases = prevArgv, prevRead })
			loadArgv = func() []string { return append([]string{"abcd"}, words...) }
			loadReleases = func(string, time.Time) ([]implement.ReleaseCut, error) {
				return nil, errors.New("the fetch failed\nwith a second line")
			}
			stdin, release := io.Pipe()
			var out, errOut bytes.Buffer
			exit := make(chan int, 1)
			go func() { exit <- run(words, stdin, &out, &errOut) }()
			for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
				if _, err := os.Stat(servedAnswer(dir)); err == nil {
					break
				}
				select {
				case code := <-exit:
					t.Fatalf("it left with no answer: exit %d\n%s%s", code, out.String(), errOut.String())
				default:
				}
				if time.Now().After(deadline) {
					t.Fatal("no answer")
				}
			}
			_ = release.Close()
			if code := <-exit; code != 0 {
				t.Fatalf("exit %d\n%s%s", code, out.String(), errOut.String())
			}
			var said []string
			for _, line := range strings.Split(errOut.String(), "\n") {
				if strings.HasPrefix(line, "abcd") && strings.Contains(line, "releases being cut") {
					said = append(said, line)
				}
			}
			if len(said) != 1 || !strings.Contains(said[0], "with a second line") || !strings.Contains(said[0], "while they cannot be read") {
				t.Errorf("said %q of\n%s", said, errOut.String())
			}
		})
	}
}

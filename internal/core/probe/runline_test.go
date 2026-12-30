package probe

// How one line's command is bounded, tried outside any sandbox with programs
// that sleep, print or say what they were started under.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/procgroup"
)

func TestRunOneStopsAtItsLimitAndSaysSo(t *testing.T) {
	got := runOne(context.Background(), []string{"/bin/sleep", "30"}, t.TempDir(), nil, 200*time.Millisecond)
	if !got.TimedOut || got.Stopped || got.Exit == 0 {
		t.Errorf("got %+v, want a line stopped at its limit", got)
	}
}

func TestRunOneKeepsWhatWasPrintedAndTheExit(t *testing.T) {
	got := runOne(context.Background(), []string{"/bin/echo", "a"}, t.TempDir(), nil, 10*time.Second)
	if got.TimedOut || got.Exit != 0 || got.Stdout != "a\n" || got.Truncated {
		t.Errorf("got %+v", got)
	}
}

// The signal that stops abcd ends the context; the running line goes with it.
func TestRunOneEndsTheLineWhenTheRunIsStopped(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(filepath.Join(dir, "started")); err == nil {
				cancel()
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	got := runOne(ctx, []string{"/bin/sh", "-c", ": > started; /bin/sleep 30"}, dir, nil, 20*time.Second)
	if !got.Stopped || got.TimedOut || got.Exit != -1 {
		t.Errorf("got %+v, want a line stopped with the run", got)
	}
}

// A line's command runs in the group abcd's supervisor leads, which the
// supervisor ends once abcd is gone (procgroup's own tests).
func TestRunOneRunsInASupervisedGroup(t *testing.T) {
	leader := 0
	ctx := procgroup.OnGroup(context.Background(), func(pid int, _ time.Time) (func(), error) {
		leader = pid
		return nil, nil
	})
	got := runOne(ctx, []string{"/bin/sh", "-c", "/bin/ps -o pgid= -p $$"}, t.TempDir(), nil, 10*time.Second)
	if group := strings.TrimSpace(got.Stdout); leader == 0 || group != strconv.Itoa(leader) {
		t.Errorf("the line's group is %q and the supervisor's %d: %+v", group, leader, got)
	}
}

func TestRunOneEndsWhatTheLineLeftInItsGroup(t *testing.T) {
	got := runOne(context.Background(), []string{"/bin/sh", "-c", "/bin/sleep 30 >/dev/null 2>&1 & echo $!"},
		t.TempDir(), nil, 10*time.Second)
	pid, err := strconv.Atoi(strings.TrimSpace(got.Stdout))
	if err != nil {
		t.Fatalf("the line did not say what it left: %+v", got)
	}
	for wait := 0; wait < 200; wait++ {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("what the line left behind outlived it")
}

// With no supervisor there is no group to end a line in, so it is not started.
func TestRunOneWithNoSupervisorDoesNotRunTheLine(t *testing.T) {
	t.Cleanup(procgroup.NoBackstopForTest(filepath.Join(t.TempDir(), "none")))
	got := runOne(context.Background(), []string{"/bin/echo", "a"}, t.TempDir(), nil, 10*time.Second)
	if !got.NotRun || got.Exit != -1 || got.Stdout != "" {
		t.Errorf("got %+v, want a line not run", got)
	}
}

// A line whose command cannot be started is not reported as if it had run.
func TestRunOneWithACommandThatCannotStartSaysNotRun(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "none")
	got := runOne(context.Background(), []string{missing}, t.TempDir(), nil, 10*time.Second)
	if !got.NotRun || got.Exit != -1 || got.Stderr != "" || !strings.HasPrefix(got.Why, "it could not be started: ") {
		t.Errorf("got %+v, want a line not run, with the reason in Why", got)
	}
}

// TestSayRunUnderALowerFileLimit is no test: it is the program the one below
// starts. It lowers its own fixed file-size limit, which only it then keeps.
func TestSayRunUnderALowerFileLimit(t *testing.T) {
	if os.Getenv("ABCD_TEST_LOWER_LIMIT") == "" {
		t.Skip("run as the program of the lower file limit's test")
	}
	lower := syscall.Rlimit{Cur: FileBytes - 1024, Max: FileBytes - 1024}
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &lower); err != nil {
		t.Fatal(err)
	}
	got := runOne(context.Background(), limited([]string{"/bin/echo", "a"}), t.TempDir(), nil, 10*time.Second)
	fmt.Printf("not run %v, exit %d, why %q\n", got.NotRun, got.Exit, got.Why)
}

// Where abcd's own limit is below the one a line runs under, the shell that
// sets it would end in the line's place, so the line is reported as not run.
func TestRunOneUnderALowerFileLimitOfAbcdsOwnSaysNotRun(t *testing.T) {
	got := runOne(context.Background(), []string{os.Args[0], "-test.run=^TestSayRunUnderALowerFileLimit$"},
		t.TempDir(), []string{"ABCD_TEST_LOWER_LIMIT=1"}, 10*time.Second)
	if want := `not run true, exit -1, why "abcd itself runs under`; !strings.Contains(got.Stdout, want) {
		t.Errorf("got %+v, want %q", got, want)
	}
}

// TestSayFileLimit is no test: it is the program the one below starts.
func TestSayFileLimit(t *testing.T) {
	if os.Getenv("ABCD_TEST_SAY_LIMIT") == "" {
		t.Skip("run as the program of the file limit's test")
	}
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	fmt.Printf("limit %d %d\n", limit.Cur, limit.Max)
}

func TestLimitedCapsTheSizeOfAFileForGood(t *testing.T) {
	got := runOne(context.Background(), limited([]string{os.Args[0], "-test.run=^TestSayFileLimit$"}),
		t.TempDir(), []string{"ABCD_TEST_SAY_LIMIT=1"}, 10*time.Second)
	if want := fmt.Sprintf("limit %d %d\n", FileBytes, FileBytes); !strings.Contains(got.Stdout, want) {
		t.Errorf("got %+v, want %q", got, want)
	}
}

package procgroup

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// superviseHelperEnv names the folder the helper process below writes its pids
// in; unset, that test does nothing.
const superviseHelperEnv = "ABCD_TEST_SUPERVISE_HELPER"

// work is a command that leaves a child in its group and works on, each
// writing its process id to a file in $1.
const work = `sleep 300 & echo $! > "$1/child"; echo $$ > "$1/command"; sleep 300`

func awaitPid(t *testing.T, p string) int {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && pid > 1 {
			return pid
		}
	}
	t.Fatalf("no process id was written at %s", p)
	return 0
}

// gone waits a bounded while for the process pid to end.
func gone(pid int) bool {
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return true
		}
	}
	return false
}

// startSupervised starts a supervisor and work in its group.
func startSupervised(ctx context.Context, dir string, backstop time.Duration) (*Supervisor, *exec.Cmd, error) {
	s, err := Supervise(ctx, backstop)
	if err != nil {
		return nil, nil, err
	}
	cmd := exec.Command("/bin/sh", "-c", work, "sh", dir)
	s.Take(cmd)
	if err := cmd.Start(); err != nil {
		s.End()
		return nil, nil, err
	}
	return s, cmd, nil
}

// TestSuperviseHelperProcess is the abcd the next test kills, not a test of its
// own: it starts a supervised command and waits for it.
func TestSuperviseHelperProcess(t *testing.T) {
	dir := os.Getenv(superviseHelperEnv)
	if dir == "" {
		return
	}
	s, cmd, err := startSupervised(context.Background(), dir, time.Hour)
	if err != nil {
		os.Exit(3)
	}
	_ = os.WriteFile(filepath.Join(dir, "leader"), []byte(strconv.Itoa(s.cmd.Process.Pid)), 0o600)
	_ = cmd.Wait()
	os.Exit(4)
}

// TestASupervisedGroupEndsWhenAbcdIsKilled: abcd killed with SIGKILL, which it
// cannot catch, leaves neither the command it supervised, nor the child that
// command started, nor the supervisor.
func TestASupervisedGroupEndsWhenAbcdIsKilled(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	abcd := exec.Command(self, "-test.run=^TestSuperviseHelperProcess$")
	abcd.Env = append(os.Environ(), superviseHelperEnv+"="+dir)
	if err := abcd.Start(); err != nil {
		t.Fatal(err)
	}
	leader := awaitPid(t, filepath.Join(dir, "leader"))
	t.Cleanup(func() { _ = syscall.Kill(-leader, syscall.SIGKILL) })
	command, child := awaitPid(t, filepath.Join(dir, "command")), awaitPid(t, filepath.Join(dir, "child"))
	for what, pid := range map[string]int{"the command": command, "its child": child} {
		if pgid, err := syscall.Getpgid(pid); err != nil || pgid != leader {
			t.Errorf("%s is in group %d (%v), want its supervisor's %d", what, pgid, err, leader)
		}
	}
	if err := abcd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = abcd.Wait()
	for what, pid := range map[string]int{"the command": command, "its child": child, "the supervisor": leader} {
		if !gone(pid) {
			t.Errorf("%s outlived abcd", what)
		}
	}
}

// TestASupervisedGroupEndsAtItsBackstop: once the backstop passes the group
// ends by itself, with no word from abcd, which reads the command as killed.
func TestASupervisedGroupEndsAtItsBackstop(t *testing.T) {
	dir := t.TempDir()
	s, cmd, err := startSupervised(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.End()
	child := awaitPid(t, filepath.Join(dir, "child"))
	err = cmd.Wait()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != -1 || !gone(child) {
		t.Fatalf("the group past its backstop: %v", err)
	}
}

// TestEndingASupervisorEndsItsGroupWhole: End kills the command, its child and
// the supervisor, and a command that ended by itself kept its own status, its
// own environment and no hold of abcd's pipe.
func TestEndingASupervisorEndsItsGroupWhole(t *testing.T) {
	dir := t.TempDir()
	s, cmd, err := startSupervised(context.Background(), dir, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	command, child := awaitPid(t, filepath.Join(dir, "command")), awaitPid(t, filepath.Join(dir, "child"))
	s.End()
	_ = cmd.Wait()
	if !gone(command) || !gone(child) || !gone(s.cmd.Process.Pid) {
		t.Fatal("something of the group outlived its end")
	}
	s.End()

	s, err = Supervise(context.Background(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer s.End()
	own := exec.Command("/usr/bin/env")
	own.Env = []string{"ONLY=this"}
	s.Take(own)
	out, err := own.Output()
	if err != nil || string(out) != "ONLY=this\n" {
		t.Errorf("the command was handed %q (%v), want its own environment alone", out, err)
	}
	status := exec.Command("/bin/sh", "-c", "(: <&3) 2>/dev/null && exit 9; exit 143")
	s.Take(status)
	var ee *exec.ExitError
	if err := status.Run(); !errors.As(err, &ee) || ee.ExitCode() != 143 {
		t.Errorf("the command's end = %v, want its own status 143", err)
	}
	missing := exec.Command(filepath.Join(dir, "nothing"))
	s.Take(missing)
	if err := missing.Start(); err == nil {
		t.Error("a program that is not there was started")
	}
}

// TestASupervisedGroupIsRecordedBeforeItsCommandRuns: whoever asked is told of
// the group's leader before any command is in the group and once it has ended,
// and a group that cannot be recorded is ended and refused.
func TestASupervisedGroupIsRecordedBeforeItsCommandRuns(t *testing.T) {
	began, ended := 0, 0
	ctx := OnGroup(context.Background(), func(leader int, _ time.Time) (func(), error) {
		began = leader
		return func() { ended++ }, nil
	})
	s, err := Supervise(ctx, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if began != s.cmd.Process.Pid || ended != 0 {
		t.Errorf("told of the leader %d and %d ends; want %d and none yet", began, ended, s.cmd.Process.Pid)
	}
	s.End()
	s.End()
	if ended != 1 {
		t.Errorf("told of the end %d times, want once", ended)
	}
	no := errors.New("nowhere to write")
	leader := 0
	if _, err := Supervise(OnGroup(context.Background(), func(l int, _ time.Time) (func(), error) { leader = l; return nil, no }), time.Hour); !errors.Is(err, no) || !gone(leader) {
		t.Errorf("a group that cannot be recorded = %v; want it refused and ended", err)
	}
}

// TestAGroupWithNoBackstopIsRefused: a system with no sleep program where abcd
// knows one refuses the supervisor by name, starting nothing.
func TestAGroupWithNoBackstopIsRefused(t *testing.T) {
	t.Cleanup(NoBackstopForTest(filepath.Join(t.TempDir(), "no-sleep")))
	if _, err := Supervise(context.Background(), time.Hour); !errors.Is(err, ErrNoBackstop) {
		t.Fatalf("Supervise = %v, want ErrNoBackstop", err)
	}
}

// superviseEscapeEnv names the folder the escaping helper below writes in;
// unset, that test does nothing.
const superviseEscapeEnv = "ABCD_TEST_SUPERVISE_ESCAPE"

// TestSuperviseEscapeHelperProcess is the command the next test supervises, not
// a test of its own: it starts a sleeping child in a process group of that
// child's own (Setpgid, a system call, so no shell and no job control is
// involved), writes the child's process id to $dir/left, and waits.
func TestSuperviseEscapeHelperProcess(t *testing.T) {
	dir := os.Getenv(superviseEscapeEnv)
	if dir == "" {
		return
	}
	child := exec.Command("/bin/sleep", "300")
	child.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := child.Start(); err != nil {
		os.Exit(3)
	}
	_ = os.WriteFile(filepath.Join(dir, "left"), []byte(strconv.Itoa(child.Process.Pid)), 0o600)
	_ = child.Wait()
	os.Exit(4)
}

// TestAProcessThatLeftTheGroupIsTheKnownLimit: a child that made a group of its
// own is out of the supervisor's reach and lives on past its end. No supervisor
// without a privilege of its own can do better, and this test says so rather
// than leaving it to be found. The child leaves by a system call in a helper
// process (this test binary run again), so the test does not depend on what a
// shell's job control does without a terminal.
func TestAProcessThatLeftTheGroupIsTheKnownLimit(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s, err := Supervise(context.Background(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer s.End()
	cmd := exec.Command(self, "-test.run=^TestSuperviseEscapeHelperProcess$")
	cmd.Env = append(os.Environ(), superviseEscapeEnv+"="+dir)
	s.Take(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	left := awaitPid(t, filepath.Join(dir, "left"))
	t.Cleanup(func() { _ = syscall.Kill(left, syscall.SIGKILL) })
	// The escape must have happened, or the assertion below proves nothing.
	leaderGroup, err := syscall.Getpgid(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if leftGroup, err := syscall.Getpgid(left); err != nil || leftGroup == leaderGroup {
		t.Fatalf("the child is in group %d (%v), want one other than the supervised command's %d: it did not leave", leftGroup, err, leaderGroup)
	}
	s.End()
	_ = cmd.Wait()
	if errors.Is(syscall.Kill(left, 0), syscall.ESRCH) {
		t.Fatal("a process that left the group was reached: the limit the documents name no longer holds, so change them")
	}
}

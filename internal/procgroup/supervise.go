package procgroup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// supervise.go is the one supervisor of a process group that must not outlive
// abcd. abcd's own kill of a group (Kill) needs abcd alive; a stop abcd cannot
// catch (SIGKILL, a crash) leaves the group to itself. So the group is led by
// superviseScript, which ends it from inside. A command either runs under the
// script, as its foreground (SuperviseArgs), or joins a group the script leads
// and nothing else is in yet (Supervise).
//
// A process that leaves the group, by setsid or setpgid, is out of every kill's
// reach. That is the known limit of a supervisor with no privilege of its own
// (dcn-2611251934117439).

// SuperviseShell runs the supervisor; it is the system's own shell on every
// system abcd targets.
const SuperviseShell = "/bin/sh"

// superviseScript leads a process group and is its backstop for a stop abcd
// cannot catch (SIGKILL, a crash of abcd alone). It starts two watchers in the
// group, in the background, that end the group whole with kill -9 0, which
// names the group the watcher is in and no other, so no number that could be
// reused is ever signalled: one once the backstop's seconds pass, timed by the
// system's own sleep named by its path, the other once abcd's end of the pipe on
// fd 3 closes, which happens when abcd is gone. Neither holds the output pipe or
// the command's input. With a command, it then runs it in its own foreground,
// never as a job: a shell without job control starts a job with interrupts and
// quits ignored, and the command keeps their default actions. It exits with the
// command's status as the shell reports it and raises no signal on itself, so a
// status the command chooses, a stop signal's among them, is never taken for
// one; a command a signal ended reads as 128 and its number, a failure either
// way. With none, it waits for its watchers, so it leads the group until one of
// them, or abcd, ends it. What is left in the group, the watchers among them,
// abcd then kills (KillLeft). The supervisor itself ending on a signal means the
// group was ended before abcd saw the command end. Why a shell supervisor rather
// than a CPU limit is dcn-2611280309537858.
const superviseScript = `s=$1; z=$2; shift 2
("$z" "$s"; kill -9 0) 3<&- </dev/null >/dev/null 2>&1 &
(read _ <&3; kill -9 0) </dev/null >/dev/null 2>&1 &
exec 3<&-
[ "$#" -gt 0 ] || { wait; exit; }
"$@" </dev/null
exit "$?"`

// backstopSleeps are where the backstop's timer is looked for, in order: the
// system's own sleep, never one found through the PATH the run carries.
var backstopSleeps = []string{"/bin/sleep", "/usr/bin/sleep"}

// NoBackstopForTest makes every supervisor find no sleep program, as on a
// system that has none, until the returned restore is called. Tests only.
func NoBackstopForTest(missing string) (restore func()) {
	saved := backstopSleeps
	backstopSleeps = []string{missing}
	return func() { backstopSleeps = saved }
}

// ErrNoBackstop is a command refused because its group's backstop cannot be
// set: abcd's own error, naming what is missing, never the command's.
var ErrNoBackstop = errors.New("the process group has no backstop")

// SuperviseArgs is SuperviseShell's arguments for a supervisor named name in the
// process table, its backstop at backstop rounded up to a second, with prog run
// with args under it; prog "" runs nothing. The caller hands the supervisor the
// read end of a pipe as fd 3, whose write end it holds for as long as it lives.
// It refuses a system with no sleep at a path it knows, since the group would
// have no backstop.
func SuperviseArgs(name, prog string, args []string, backstop time.Duration) ([]string, error) {
	sleep := ""
	for _, p := range backstopSleeps {
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0 {
			sleep = p
			break
		}
	}
	if sleep == "" {
		return nil, fmt.Errorf("%w: there is no sleep program at %s", ErrNoBackstop, strings.Join(backstopSleeps, " or "))
	}
	secs := int64((backstop + time.Second - 1) / time.Second)
	out := []string{"-c", superviseScript, name, strconv.FormatInt(max(secs, 1), 10), sleep}
	if prog != "" {
		out = append(append(out, prog), args...)
	}
	return out, nil
}

// groupKey is the context key OnGroup sets.
type groupKey struct{}

// OnGroup is ctx with started called for each supervised group made under it,
// with its leader's process id and a moment just before it started, so whoever
// runs the groups can keep a record of each while it lives that tells it from a
// later process given the same id. started is called before the command joins
// the group, or, for a command that runs under its supervisor, as soon as that
// has started; an error refuses the group, which is ended. The ended it returns
// is called once the group has been ended.
func OnGroup(ctx context.Context, started func(leader int, at time.Time) (ended func(), err error)) context.Context {
	return context.WithValue(ctx, groupKey{}, started)
}

// Record tells whoever ctx names (OnGroup) of the supervised group leader leads,
// started just after at, and answers what to call once the group has been ended.
func Record(ctx context.Context, leader int, at time.Time) (ended func(), err error) {
	f, ok := ctx.Value(groupKey{}).(func(int, time.Time) (func(), error))
	if !ok {
		return func() {}, nil
	}
	ended, err = f(leader, at)
	if ended == nil {
		ended = func() {}
	}
	return ended, err
}

// Supervisor leads a process group of its own for a command to join (Take), so
// the command stays abcd's own child, its start, its status and its environment
// untouched, and is ended with its group when abcd is gone.
type Supervisor struct {
	cmd *exec.Cmd
	// alive is abcd's end of the pipe the group's watcher reads.
	alive *os.File
	// forget ends the group's tracking (Track), ended its record (Record).
	forget, ended func()
	once          sync.Once
}

// Supervise starts a supervisor that ends its group once backstop passes or
// abcd is gone, and records it (OnGroup). It carries no environment, since what
// the command is handed is the command's alone, and works at the file system's
// root, so it holds no folder. The caller calls End however the command came
// out.
func Supervise(ctx context.Context, backstop time.Duration) (*Supervisor, error) {
	args, err := SuperviseArgs("abcd-supervisor", "", nil, backstop)
	if err != nil {
		return nil, err
	}
	// abcd holds alive for as long as it lives and never writes to it: the
	// supervisor reads its end, and its end of file is abcd gone.
	lr, alive, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	// #nosec G204 -- the system's own shell running a constant script.
	cmd := exec.Command(SuperviseShell, args...)
	cmd.Dir, cmd.Env, cmd.ExtraFiles = "/", []string{}, []*os.File{lr}
	Lead(cmd)
	at := time.Now()
	err = cmd.Start()
	_ = lr.Close()
	if err != nil {
		_ = alive.Close()
		return nil, err
	}
	s := &Supervisor{cmd: cmd, alive: alive, forget: Track(cmd.Process.Pid)}
	ended, err := Record(ctx, cmd.Process.Pid, at)
	if err != nil {
		s.End()
		return nil, err
	}
	s.ended = ended
	return s, nil
}

// Take makes cmd join the group as it starts. It is set before the command
// runs, so no moment passes in which the command is in no supervised group.
func (s *Supervisor) Take(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: s.cmd.Process.Pid}
}

// End kills the group whole, the supervisor with it, and returns once the
// supervisor is reaped; a later call does nothing. The leader is reaped here and
// nowhere else, so its number is the group's own when the group is killed.
func (s *Supervisor) End() {
	s.once.Do(func() {
		KillLeft(s.cmd)
		s.forget()
		_ = s.cmd.Wait()
		_ = s.alive.Close()
		if s.ended != nil {
			s.ended()
		}
	})
}

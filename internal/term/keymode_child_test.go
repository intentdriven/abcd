package term

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/intentdriven/abcd/internal/term/ptytest"
)

// keysChildEnv names the case a re-executed test binary runs, instead of
// running the tests (TestMain dispatches on it).
//
// Every case runs under a stand-in shell, so the terminal's signals, its
// foreground group and the stops of job control are the kernel's own. The
// test starts the shell as the leader of a new session whose controlling
// terminal is a fresh pseudo-terminal; the shell starts the case in a
// process group of its own, as a job, which is not orphaned and so can
// really be stopped. The shell, not the test, judges the terminal after the
// case ends: when a session leader exits, macOS revokes the terminal under
// every descriptor the test holds, and Linux resets a pseudo-terminal's
// attributes on the hang-up, so a check made from the test afterwards would
// fail on one and pass vacuously on the other.
const keysChildEnv = "ABCD_TERM_KEYS_CHILD"

// shellPrefix marks the stand-in shell's case: "shell-<case>".
const shellPrefix = "shell-"

// say writes one line to the terminal for the test to wait on.
func say(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// keysChild runs one case and returns its exit code: 0 when it held, 3 when
// it found a fault, which it names on a line starting ERROR.
func keysChild(c string) int {
	if inner, ok := strings.CutPrefix(c, shellPrefix); ok {
		return childShell(inner)
	}
	switch c {
	case "interrupt":
		return childInterrupt()
	case "resize":
		return childResize()
	case "suspend", "suspend-bg-fg":
		return childSuspend()
	case "suspend-hook":
		return childSuspendHook(false)
	case "suspend-hook-plain":
		return childSuspendHook(true)
	case "background-read":
		return childReadInBackground()
	case "quit":
		// The program hides the cursor, as the drive's board does; only
		// Leaving can show it again on the way out SIGQUIT takes.
		fmt.Fprint(os.Stderr, hiddenCursor)
		if _, err := StartKeys(os.Stdin, Hooks{Leaving: leavingInKeyMode()}); err != nil {
			say("ERROR %v", err)
			return 3
		}
		say("READY")
		time.Sleep(10 * time.Second)
		say("SURVIVED")
		return 0
	case "panic-in-hook":
		fmt.Fprint(os.Stderr, hiddenCursor)
		h := Hooks{Resized: func() { panic("forced inside a key hook") }, Leaving: leavingInKeyMode()}
		if _, err := StartKeys(os.Stdin, h); err != nil {
			say("ERROR %v", err)
			return 3
		}
		_ = syscall.Kill(os.Getpid(), syscall.SIGWINCH)
		time.Sleep(5 * time.Second)
		say("SURVIVED")
		return 0
	case "refused":
		// Refused on a pipe, the session leaves no registration: SIGTTIN
		// is not ignored, and a SIGQUIT takes the runtime's default action.
		r, w, err := os.Pipe()
		if err != nil {
			say("ERROR %v", err)
			return 3
		}
		defer r.Close()
		defer w.Close()
		if s, err := StartKeys(r, Hooks{}); err == nil {
			_ = s.Restore()
			say("ERROR key mode on a pipe was granted")
			return 3
		}
		if signal.Ignored(syscall.SIGTTIN) {
			say("ERROR a refused key mode left SIGTTIN ignored")
			return 3
		}
		_ = syscall.Kill(os.Getpid(), syscall.SIGQUIT)
		time.Sleep(2 * time.Second)
		say("SURVIVED")
		return 0
	case "not-foreground":
		before, _ := ptytest.Attrs(os.Stdin)
		s, err := StartKeys(os.Stdin, Hooks{})
		if err == nil {
			_ = s.Restore()
			say("ERROR key mode was granted to a background group")
			return 3
		}
		if !errors.Is(err, errNotForeground) {
			say("ERROR refused with %v, want errNotForeground", err)
			return 3
		}
		if after, _ := ptytest.Attrs(os.Stdin); !ptytest.Same(after, before) {
			say("ERROR a refused key mode changed the terminal")
			return 3
		}
		say("REFUSED")
		return 0
	}
	say("ERROR unknown case %s", c)
	return 3
}

// The cursor's controls the quit cases write: hidden by the program, shown
// again by its Leaving hook.
const (
	hiddenCursor = "\x1b[?25l"
	shownCursor  = "\x1b[?25h"
)

// leavingInKeyMode is a Leaving hook that finds the terminal still in key
// mode, so it ran before the restore, and then shows the cursor and says so.
func leavingInKeyMode() func() {
	orig, err := ptytest.Attrs(os.Stdin)
	return func() {
		if now, nerr := ptytest.Attrs(os.Stdin); err != nil || nerr != nil || ptytest.Same(now, orig) {
			say("ERROR Leaving found the terminal restored already, or could not read it")
		}
		fmt.Fprint(os.Stderr, shownCursor)
		say("LEFT IN KEY MODE")
	}
}

// childInterrupt: Ctrl-C reaches the program as SIGINT, not as a byte, and
// the session neither restores the terminal nor ends the process on it.
func childInterrupt() int {
	ints := make(chan os.Signal, 1)
	signal.Notify(ints, syscall.SIGINT)
	s, err := StartKeys(os.Stdin, Hooks{})
	if err != nil {
		say("ERROR %v", err)
		return 3
	}
	key, _ := ptytest.Attrs(os.Stdin)
	read := make(chan byte, 4)
	go func() {
		b := make([]byte, 1)
		for {
			n, err := os.Stdin.Read(b)
			if n > 0 {
				read <- b[0]
			}
			if err != nil {
				return
			}
		}
	}()
	say("READY")
	select {
	case <-ints:
	case b := <-read:
		say("ERROR the interrupt arrived as the byte %#x", b)
		return 3
	case <-time.After(10 * time.Second):
		say("ERROR no interrupt arrived")
		return 3
	}
	time.Sleep(200 * time.Millisecond)
	select {
	case b := <-read:
		say("ERROR the interrupt also arrived as the byte %#x", b)
		return 3
	default:
	}
	if now, _ := ptytest.Attrs(os.Stdin); !ptytest.Same(now, key) {
		say("ERROR the session changed the terminal on the interrupt")
		return 3
	}
	if err := s.Restore(); err != nil {
		say("ERROR %v", err)
		return 3
	}
	say("SURVIVED")
	return 0
}

// childResize: a window change calls Resized.
func childResize() int {
	resized := make(chan struct{}, 1)
	s, err := StartKeys(os.Stdin, Hooks{Resized: func() {
		select {
		case resized <- struct{}{}:
		default:
		}
	}})
	if err != nil {
		say("ERROR %v", err)
		return 3
	}
	defer s.Guard()
	say("READY")
	select {
	case <-resized:
		say("RESIZED")
		return 0
	case <-time.After(10 * time.Second):
		say("ERROR no resize reached the hook")
		return 3
	}
}

// childSuspend: Ctrl-Z restores the terminal and stops the process; on the
// continue key mode is entered again and Continued runs once.
func childSuspend() int {
	var n atomic.Int32
	cont := make(chan struct{}, 1)
	s, err := StartKeys(os.Stdin, Hooks{Continued: func() {
		n.Add(1)
		select {
		case cont <- struct{}{}:
		default:
		}
	}})
	if err != nil {
		say("ERROR %v", err)
		return 3
	}
	key, _ := ptytest.Attrs(os.Stdin)
	say("READY")
	select {
	case <-cont:
	case <-time.After(15 * time.Second):
		say("ERROR Continued did not run")
		return 3
	}
	time.Sleep(300 * time.Millisecond)
	if got := n.Load(); got != 1 {
		say("ERROR Continued ran %d times, want once", got)
		return 3
	}
	if now, _ := ptytest.Attrs(os.Stdin); !ptytest.Same(now, key) {
		say("ERROR key mode was not entered again after the continue")
		return 3
	}
	if err := s.Restore(); err != nil {
		say("ERROR %v", err)
		return 3
	}
	say("CONTINUED ONCE")
	return 0
}

// childSuspendHook holds the suspend hook (OnSuspend): it runs before the
// stop, and what it returns runs once the process continues, with a key
// session standing or, plain, with only the watcher (WatchStops) and the
// terminal left cooked. "Once the process continues" is checked against the
// shell, not taken on trust: the resume must find the byte the shell writes
// after its wait has collected the stop (stopCollected). A resume that runs
// before the stop has taken hold is the fault, not a timing to wait out.
func childSuspendHook(plain bool) int {
	var order []string
	done := make(chan struct{})
	OnSuspend(func() func() {
		order = append(order, "suspending")
		return func() {
			if stopCollected() {
				order = append(order, "resumed")
			} else {
				order = append(order, "resumed before the shell collected the stop")
			}
			close(done)
		}
	})
	defer OnSuspend(nil)
	if plain {
		WatchStops()
	} else {
		s, err := StartKeys(os.Stdin, Hooks{})
		if err != nil {
			say("ERROR %v", err)
			return 3
		}
		defer s.Restore()
	}
	say("READY")
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		say("ERROR the hook's resume did not run: %v", order)
		return 3
	}
	if strings.Join(order, ",") != "suspending,resumed" {
		say("ERROR the hook ran as %v", order)
		return 3
	}
	say("HOOK AROUND THE STOP")
	return 0
}

// stopCollected reports, without waiting, whether the stand-in shell has
// collected this job's stop: it writes one byte on descriptor 3 once its
// wait has reported the job stopped, before it continues the job.
func stopCollected() bool {
	if err := syscall.SetNonblock(3, true); err != nil {
		return false
	}
	n, err := syscall.Read(3, make([]byte, 1))
	return err == nil && n == 1
}

// childReadInBackground enters key mode in the foreground, waits until the
// shell has taken the foreground (descriptor 3 says so), then reads: the
// read is an error, not a stop, and ending the session from the background
// does not stop the process either; Restore says it could not write.
//
// The read alone cannot prove the session ignored SIGTTIN: the test binary's
// own sessions ignore it for good, and this child inherits that disposition
// whatever order the tests ran in. signal.Ignored answers only for an Ignore
// made in this process, so the case asserts it before and after StartKeys.
func childReadInBackground() int {
	gone := os.NewFile(3, "gone")
	if signal.Ignored(syscall.SIGTTIN) {
		say("ERROR SIGTTIN reads as ignored before the session")
		return 3
	}
	s, err := StartKeys(os.Stdin, Hooks{})
	if err != nil {
		say("ERROR %v", err)
		return 3
	}
	if !signal.Ignored(syscall.SIGTTIN) {
		say("ERROR the session did not ignore SIGTTIN")
		return 3
	}
	say("READY")
	if _, err := gone.Read(make([]byte, 1)); err != nil {
		say("ERROR %v", err)
		return 3
	}
	if _, err := os.Stdin.Read(make([]byte, 1)); err == nil {
		say("ERROR a read from the background succeeded")
		return 3
	}
	if err := s.Restore(); !errors.Is(err, ErrLeftInKeyMode) {
		say("ERROR Restore from the background answered %v, want ErrLeftInKeyMode", err)
		return 3
	}
	say("READ REFUSED")
	return 0
}

// childShell plays a shell for case inner: it starts it as a job in a
// process group of its own (in the foreground, unless inner is
// not-foreground), plays its part in the case, and once the job has ended
// says how it ended and whether the terminal's attributes are as found.
func childShell(inner string) int {
	orig, err := ptytest.Attrs(os.Stdin)
	if err != nil {
		say("ERROR %v", err)
		return 3
	}
	goneR, goneW, err := os.Pipe()
	if err != nil {
		say("ERROR %v", err)
		return 3
	}
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), keysChildEnv+"="+inner)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stderr, os.Stderr
	cmd.ExtraFiles = []*os.File{goneR}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Foreground: inner != "not-foreground", Ctty: 0}
	if err := cmd.Start(); err != nil {
		say("ERROR %v", err)
		return 3
	}
	goneR.Close()
	pid := cmd.Process.Pid
	kill := func() { _ = syscall.Kill(pid, syscall.SIGKILL); _, _ = syscall.Wait4(pid, nil, 0, nil) }
	// A job control shell takes the foreground back with SIGTTOU ignored.
	signal.Ignore(syscall.SIGTTOU)

	switch inner {
	case "background-read":
		// Wait for key mode, then take the foreground, as a shell does.
		if err := waitKeyMode(orig); err != nil {
			say("ERROR %v", err)
			kill()
			return 3
		}
		if err := setForeground(os.Stdin, syscall.Getpgrp()); err != nil {
			say("ERROR taking the foreground: %v", err)
			kill()
			return 3
		}
		_, _ = goneW.Write([]byte{1})
	case "suspend", "suspend-bg-fg", "suspend-hook", "suspend-hook-plain":
		var ws syscall.WaitStatus
		if _, err := syscall.Wait4(pid, &ws, syscall.WUNTRACED, nil); err != nil {
			say("ERROR %v", err)
			return 3
		}
		if !stopped(ws) {
			say("ERROR wait status %v, want stopped", ws)
			return 3
		}
		if now, _ := ptytest.Attrs(os.Stdin); !ptytest.Same(now, orig) {
			say("ERROR the terminal is not restored while the job is stopped")
			kill()
			return 3
		}
		say("STOPPED RESTORED")
		// Tell the job its stop was collected, before continuing it
		// (stopCollected).
		_, _ = goneW.Write([]byte{1})
		if inner != "suspend-bg-fg" {
			_ = syscall.Kill(pid, syscall.SIGCONT)
			break
		}
		// bg: take the terminal, then continue the job in the background.
		if err := setForeground(os.Stdin, syscall.Getpgrp()); err != nil {
			say("ERROR taking the foreground: %v", err)
			kill()
			return 3
		}
		_ = syscall.Kill(pid, syscall.SIGCONT)
		time.Sleep(500 * time.Millisecond)
		if got, _ := syscall.Wait4(pid, &ws, syscall.WNOHANG|syscall.WUNTRACED, nil); got != 0 {
			say("ERROR the job did not run on in the background: wait status %v", ws)
			kill()
			return 3
		}
		if now, _ := ptytest.Attrs(os.Stdin); !ptytest.Same(now, orig) {
			say("ERROR the job wrote the terminal from the background")
			kill()
			return 3
		}
		say("RUNNING IN BACKGROUND")
		// fg on a running job: the terminal is handed back with no signal,
		// as bash and zsh do.
		if err := setForeground(os.Stdin, pid); err != nil {
			say("ERROR handing the foreground back: %v", err)
			kill()
			return 3
		}
	}

	var ws syscall.WaitStatus
	if _, err := syscall.Wait4(pid, &ws, syscall.WUNTRACED, nil); err != nil {
		say("ERROR %v", err)
		return 3
	}
	if stopped(ws) {
		say("ERROR the job was stopped by signal %d", ws>>8&0xff)
		kill()
		return 3
	}
	if inner == "background-read" {
		// The job ended while the shell held the terminal, so it left the
		// attributes to the shell, which puts its own back.
		_ = ptytest.SetAttrs(os.Stdin, orig)
	} else if now, _ := ptytest.Attrs(os.Stdin); !ptytest.Same(now, orig) {
		say("ERROR the job left the terminal changed: %+v, want %+v", now, orig)
		return 3
	}
	say("TERMINAL AS FOUND")
	switch {
	case ws.Exited():
		say("ENDED exit %d", ws.ExitStatus())
	case ws.Signaled():
		say("ENDED signal %d", ws.Signal())
	}
	say("SHELL DONE")
	return 0
}

// stopped reports whether ws is a stop by any signal. WaitStatus.Stopped
// answers false on darwin for a stop by SIGSTOP, the one the session makes;
// the low byte 0x7f marks a stop on darwin and linux alike.
func stopped(ws syscall.WaitStatus) bool { return ws&0xff == 0x7f }

// waitKeyMode waits until the terminal has left orig's line buffering.
func waitKeyMode(orig syscall.Termios) error {
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if now, err := ptytest.Attrs(os.Stdin); err == nil && now.Lflag&syscall.ICANON == 0 && orig.Lflag&syscall.ICANON != 0 {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return errors.New("the job did not enter key mode")
}

// setForeground makes pgrp f's foreground process group, as tcsetpgrp(3).
func setForeground(f *os.File, pgrp int) error {
	g := int32(pgrp)
	return withFd(f, func(fd int) error {
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(syscall.TIOCSPGRP), uintptr(unsafe.Pointer(&g)))
		if errno != 0 {
			return errno
		}
		return nil
	})
}

// keysRun is one stand-in shell running a case on a pseudo-terminal of its
// own.
type keysRun struct {
	p    *ptytest.Pty
	cmd  *exec.Cmd
	done chan struct{}
}

// startKeysChild starts case c under a stand-in shell that leads a new
// session whose controlling terminal is a fresh pseudo-terminal.
func startKeysChild(t *testing.T, c string) *keysRun {
	t.Helper()
	p := ptytest.Open(t, 80, 24)
	r := &keysRun{p: p, done: make(chan struct{})}
	r.cmd = exec.Command(os.Args[0])
	r.cmd.Env = append(os.Environ(), keysChildEnv+"="+shellPrefix+c)
	r.cmd.Stdin, r.cmd.Stdout, r.cmd.Stderr = p.Terminal, p.Terminal, p.Terminal
	r.cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := r.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { _ = r.cmd.Wait(); close(r.done) }()
	return r
}

// ended waits for the shell, and fails the test unless it held: it exited 0,
// the terminal was as found when the job ended, the job ended as end says,
// and no line names a fault. It returns what the terminal showed.
func (r *keysRun) ended(t *testing.T, end string) string {
	t.Helper()
	select {
	case <-r.done:
	case <-time.After(40 * time.Second):
		_ = r.cmd.Process.Kill()
		<-r.done
		t.Fatalf("the shell did not exit; the terminal shows:\n%q", r.p.Output())
	}
	if ws := r.cmd.ProcessState.Sys().(syscall.WaitStatus); !ws.Exited() || ws.ExitStatus() != 0 {
		time.Sleep(200 * time.Millisecond) // let the drain read the last lines
		t.Fatalf("the shell's wait status %v, want exit 0; the terminal shows:\n%q", ws, r.p.Output())
	}
	r.p.WaitFor(t, 0, "SHELL DONE", 10*time.Second)
	out := r.p.Output()
	if strings.Contains(out, "ERROR") {
		t.Errorf("a fault was found; the terminal shows:\n%q", out)
	}
	if !strings.Contains(out, "TERMINAL AS FOUND") {
		t.Errorf("the terminal was not as found when the job ended; it shows:\n%q", out)
	}
	if end != "" && !strings.Contains(out, "ENDED "+end) {
		t.Errorf("the job did not end by %s; the terminal shows:\n%q", end, out)
	}
	return out
}

// TestKeyModeInterruptReachesTheProgram holds that Ctrl-C in key mode is
// SIGINT to the program, as it is today, and not a byte; the session
// neither restores the terminal nor ends the process on it.
func TestKeyModeInterruptReachesTheProgram(t *testing.T) {
	r := startKeysChild(t, "interrupt")
	r.p.WaitFor(t, 0, "READY", 20*time.Second)
	r.p.Type(t, "\x03")
	if out := r.ended(t, "exit 0"); !strings.Contains(out, "SURVIVED") {
		t.Errorf("the job did not survive the interrupt; the terminal shows:\n%q", out)
	}
}

// TestKeyModeResizeCallsResized holds that a window change reaches the
// Resized hook.
func TestKeyModeResizeCallsResized(t *testing.T) {
	r := startKeysChild(t, "resize")
	r.p.WaitFor(t, 0, "READY", 20*time.Second)
	if err := ptytest.SetSize(r.p.Terminal, 100, 30); err != nil {
		t.Fatal(err)
	}
	if out := r.ended(t, "exit 0"); !strings.Contains(out, "RESIZED") {
		t.Errorf("the resize did not reach the hook; the terminal shows:\n%q", out)
	}
}

// TestKeyModeSuspendRestoresAndEntersAgain holds Ctrl-Z: the terminal is
// restored before the process stops, and on the continue key mode is
// entered again and Continued runs once.
func TestKeyModeSuspendRestoresAndEntersAgain(t *testing.T) {
	r := startKeysChild(t, "suspend")
	r.p.WaitFor(t, 0, "READY", 20*time.Second)
	r.p.Type(t, "\x1a")
	out := r.ended(t, "exit 0")
	for _, want := range []string{"STOPPED RESTORED", "CONTINUED ONCE"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q; the terminal shows:\n%q", want, out)
		}
	}
}

// TestTheSuspendHookRunsAroundTheStop: a program's suspend hook runs before
// the stop Ctrl-Z makes and its resume once the process continues, with a key
// session standing and with none (iss-2612080850202953).
func TestTheSuspendHookRunsAroundTheStop(t *testing.T) {
	for _, c := range []string{"suspend-hook", "suspend-hook-plain"} {
		t.Run(c, func(t *testing.T) {
			r := startKeysChild(t, c)
			r.p.WaitFor(t, 0, "READY", 20*time.Second)
			r.p.Type(t, "\x1a")
			out := r.ended(t, "exit 0")
			for _, want := range []string{"STOPPED RESTORED", "HOOK AROUND THE STOP"} {
				if !strings.Contains(out, want) {
					t.Errorf("no %q; the terminal shows:\n%q", want, out)
				}
			}
		})
	}
}

// TestKeyModeForegroundRegainedWithoutASignal holds Ctrl-Z, bg, fg: the
// continue arrives while the shell holds the terminal, so nothing is
// written then; fg on a running job hands the terminal back with no signal,
// and the session must notice, enter key mode again and call Continued once.
func TestKeyModeForegroundRegainedWithoutASignal(t *testing.T) {
	r := startKeysChild(t, "suspend-bg-fg")
	r.p.WaitFor(t, 0, "READY", 20*time.Second)
	r.p.Type(t, "\x1a")
	out := r.ended(t, "exit 0")
	for _, want := range []string{"STOPPED RESTORED", "RUNNING IN BACKGROUND", "CONTINUED ONCE"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q; the terminal shows:\n%q", want, out)
		}
	}
}

// TestKeyModeRefusesABackgroundGroup holds that a process whose group is
// not the terminal's foreground group is refused key mode.
func TestKeyModeRefusesABackgroundGroup(t *testing.T) {
	r := startKeysChild(t, "not-foreground")
	if out := r.ended(t, "exit 0"); !strings.Contains(out, "REFUSED") {
		t.Errorf("the background group was not refused; the terminal shows:\n%q", out)
	}
}

// TestKeyModeBackgroundReadIsAnErrorNotAStop holds that a session moved to
// the background gets an error from its read, is not stopped, and ends
// without being stopped either.
func TestKeyModeBackgroundReadIsAnErrorNotAStop(t *testing.T) {
	r := startKeysChild(t, "background-read")
	if out := r.ended(t, "exit 0"); !strings.Contains(out, "READ REFUSED") {
		t.Errorf("the background read was not an error; the terminal shows:\n%q", out)
	}
}

// TestKeyModeQuitRestoresBeforeTheProcessEnds holds Ctrl-\: SIGQUIT is not
// a signal the program owns, so the session calls Leaving, which shows the
// cursor the program hid, restores the terminal and lets the signal end the
// process as it would have.
func TestKeyModeQuitRestoresBeforeTheProcessEnds(t *testing.T) {
	r := startKeysChild(t, "quit")
	r.p.WaitFor(t, 0, "READY", 20*time.Second)
	r.p.Type(t, "\x1c")
	out := r.ended(t, "")
	if strings.Contains(out, "SURVIVED") || strings.Contains(out, "ENDED exit 0") {
		t.Errorf("the quit did not end the process; the terminal shows:\n%q", out)
	}
	if !strings.Contains(out, "SIGQUIT") {
		t.Errorf("the process did not end by the runtime's SIGQUIT; the terminal shows:\n%q", out)
	}
	shownBeforeTheEnd(t, out)
}

// shownBeforeTheEnd fails the test unless the job's Leaving hook showed the
// cursor it hid, after it hid it and before the job ended.
func shownBeforeTheEnd(t *testing.T, out string) {
	t.Helper()
	hid := strings.Index(out, hiddenCursor)
	shown := strings.LastIndex(out, shownCursor+"LEFT IN KEY MODE")
	end := strings.Index(out, "ENDED ")
	if hid < 0 || shown < hid || end < shown {
		t.Errorf("the cursor was not shown again before the process ended (hid at %d, shown at %d, ended at %d); the terminal shows:\n%q", hid, shown, end, out)
	}
}

// TestKeyModeHookPanicRestores holds that a hook that panics on the
// session's signal goroutine calls Leaving and restores the terminal before
// the panic ends the process.
func TestKeyModeHookPanicRestores(t *testing.T) {
	r := startKeysChild(t, "panic-in-hook")
	out := r.ended(t, "exit 2")
	if !strings.Contains(out, "forced inside a key hook") {
		t.Errorf("the hook's panic is not shown; the terminal shows:\n%q", out)
	}
	shownBeforeTheEnd(t, out)
}

// TestStartKeysRefusedLeavesNoRegistration holds that a refused key mode
// registers nothing: SIGTTIN stays as it was, and a SIGQUIT afterwards ends
// the process by the runtime's default.
func TestStartKeysRefusedLeavesNoRegistration(t *testing.T) {
	r := startKeysChild(t, "refused")
	if out := r.ended(t, ""); strings.Contains(out, "SURVIVED") || strings.Contains(out, "ENDED exit 0") {
		t.Errorf("the child survived a SIGQUIT; the terminal shows:\n%q", out)
	}
}

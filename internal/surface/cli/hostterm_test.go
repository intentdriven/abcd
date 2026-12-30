//go:build darwin || linux

package cli

// The relay runs here as it runs for a person: a driver process, this test
// binary again, whose controlling terminal is a private pseudo-terminal of the
// test's own, runs a stand-in child, this binary a third time, through
// runHostTerm. The test is the person and the terminal window: it types into
// the controlling end and reads what reaches the window. No test touches the
// terminal the tests are run from, or a clipboard.

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/intentdriven/abcd/internal/term/ptytest"
	xterm "golang.org/x/term"
)

const (
	hostRoleEnv   = "ABCD_HOSTTERM_TEST_ROLE"
	hostModeEnv   = "ABCD_HOSTTERM_TEST_MODE"
	hostArgEnv    = "ABCD_HOSTTERM_TEST_ARG"
	hostFileEnv   = "ABCD_HOSTTERM_TEST_FILE"
	hostPersonEnv = "ABCD_HOSTTERM_TEST_PERSON"
	// hostQuery is what the relay asks the window once the child has ended;
	// hostReply is what the test's window answers.
	hostQuery = "\x1b[c"
	hostReply = "\x1b[?62;22c"
)

// The driver, the shell and the stand-in are this binary run again, taken up
// before any test by a variable's initializer: the package's tests have one
// init, and the plain-only guard scan (internal/core/lint) refuses a second.
var _ = hostTestRole()

// hostTestRole runs the part this process was started to play, and ends it; in
// the test run itself there is none.
func hostTestRole() bool {
	switch os.Getenv(hostRoleEnv) {
	case "shell":
		os.Exit(hostShell())
	case "driver":
		os.Exit(hostDriver())
	case "standin":
		os.Exit(hostStandIn())
	}
	return false
}

// hostShell stands where a person's shell stands: it leads the session on the
// person's terminal and runs the driver as its foreground job, so the terminal
// stays readable after the driver is killed. A leader's death takes it away.
func hostShell() int {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), hostRoleEnv+"=driver")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{os.NewFile(3, "report")}
	cmd.SysProcAttr = &syscall.SysProcAttr{Foreground: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		return 1
	}
	fmt.Printf("abcd=%d\n", cmd.Process.Pid)
	_ = cmd.Wait()
	time.Sleep(25 * time.Second)
	return 0
}

// hostReport is what the driver saw of one run.
type hostReport struct {
	Err        string
	Panic      string
	Code       int
	Signal     string // the signal the child ended by
	Ended      string // the signal from outside that ended the session
	AttrsSame  bool
	Leftover   string // bytes the person's terminal still held for the shell
	Goroutines int    // left behind by the run
	Child      int
	ChildGone  bool
	Late       int // signals sent to the child's group after its number was collected
	Unfinished bool
	Unanswered bool
}

// hostDriver stands where abcd stands: it runs the stand-in through
// runHostTerm on its own terminal and reports on descriptor 3.
func hostDriver() int {
	time.AfterFunc(45*time.Second, func() { os.Exit(97) })
	report := os.NewFile(3, "report")
	syscall.CloseOnExec(3)
	// Long bounds, so a loaded machine ends nothing early; short ones only
	// where the bound is what the test is about.
	hostTermGrace, hostTermAnswer = 20*time.Second, 20*time.Second
	hostTermAnswerMost = 40 * time.Second
	hostTermOutMost = time.Hour
	switch os.Getenv(hostModeEnv) {
	case "stubborn", "chatty":
		hostTermGrace = 600 * time.Millisecond
	case "mute":
		hostTermAnswer = 300 * time.Millisecond
	case "stuck-shared":
		hostOwnWindow = func(fd int) (int, bool) { return fd, false }
		fallthrough
	case "stuck":
		hostTermGrace, hostTermAnswer = 3*time.Second, 300*time.Millisecond
	case "held-bounded":
		hostTermOutMost = 2 * time.Second
		fallthrough
	case "held":
		// All the child writes is held for a window that takes none of it, and
		// the window's silence ends nothing.
		hostTermHeld = 4 << 20
		hostTermGrace, hostTermAnswer = time.Hour, 300*time.Millisecond
	}
	// A child not yet collected still answers to its number.
	var late atomic.Int32
	hostTermKill = func(pid int, s syscall.Signal) error {
		if errors.Is(syscall.Kill(-pid, 0), syscall.ESRCH) {
			late.Add(1)
		}
		return syscall.Kill(pid, s)
	}

	var r hostReport
	cmd := exec.Command(os.Args[0])
	var st syscall.Stat_t
	_ = syscall.Fstat(0, &st)
	cmd.Env = append(os.Environ(), hostRoleEnv+"=standin", fmt.Sprintf("%s=%d", hostPersonEnv, st.Rdev))
	if os.Getenv(hostArgEnv) == "panic" {
		hostTermTick = func(fromChild []byte) {
			if bytes.Contains(fromChild, []byte("PANIC-NOW")) {
				panic("forced inside the relay")
			}
		}
	}
	// A descriptor of the person's terminal that exec would hand on, as a
	// shell's `exec 9>/dev/tty` leaves one, on the first free number from 100.
	if _, _, errno := syscall.Syscall(syscall.SYS_FCNTL, 0, syscall.F_DUPFD, 100); errno != 0 {
		return 98
	}

	// The first registration starts os/signal's own loop, which stays.
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGUSR2)
	signal.Stop(ch)
	time.Sleep(50 * time.Millisecond)
	goroutines := runtime.NumGoroutine()
	before, _ := ptytest.Attrs(os.Stdin)

	var exit hostTermExit
	var err error
	func() {
		defer func() {
			if p := recover(); p != nil {
				r.Panic = fmt.Sprint(p)
			}
		}()
		exit, err = runHostTerm(cmd, os.Stdin, os.Stdout)
	}()

	after, _ := ptytest.Attrs(os.Stdin)
	r.Late, r.Unfinished, r.Unanswered = int(late.Load()), exit.Unfinished, exit.Unanswered
	r.AttrsSame = ptytest.Same(before, after)
	r.Leftover = hostLeftover(before)
	if err != nil {
		r.Err = err.Error()
	}
	if exit.Status.Signaled() {
		r.Signal = exit.Status.Signal().String()
	} else {
		r.Code = exit.Status.ExitStatus()
	}
	if exit.Signal != nil {
		r.Ended = exit.Signal.String()
	}
	for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		r.Goroutines = runtime.NumGoroutine() - goroutines
		if r.Goroutines <= 0 || time.Now().After(deadline) {
			break
		}
	}
	// Any child of this process still there, running or not reaped.
	var ws syscall.WaitStatus
	_, werr := syscall.Wait4(-1, &ws, syscall.WNOHANG, nil)
	r.ChildGone = errors.Is(werr, syscall.ECHILD)
	b, _ := json.Marshal(r)
	_, _ = report.Write(b)
	return 0
}

// hostLeftover reads what the person's terminal holds for the next reader, as
// a shell would get it, without waiting for a line.
func hostLeftover(was syscall.Termios) string {
	state, err := xterm.MakeRaw(0)
	if err != nil {
		return "unreadable: " + err.Error()
	}
	defer func() { _ = xterm.Restore(0, state); _ = ptytest.SetAttrs(os.Stdin, was) }()
	if err := syscall.SetNonblock(0, true); err != nil {
		return "unreadable: " + err.Error()
	}
	defer func() { _ = syscall.SetNonblock(0, false) }()
	var got []byte
	buf := make([]byte, 256)
	for deadline := time.Now().Add(300 * time.Millisecond); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if n, _ := syscall.Read(0, buf); n > 0 {
			got = append(got, buf[:n]...)
		}
	}
	return string(got)
}

// hostStandIn is the child abcd runs in place of the host.
func hostStandIn() int {
	time.AfterFunc(30*time.Second, func() { os.Exit(96) })
	arg := os.Getenv(hostArgEnv)
	file := os.Getenv(hostFileEnv)
	switch mode := os.Getenv(hostModeEnv); mode {
	case "facts":
		person, _ := strconv.ParseUint(os.Getenv(hostPersonEnv), 10, 64)
		leaks := 0
		for fd := range 256 {
			var st syscall.Stat_t
			if syscall.Fstat(fd, &st) == nil && uint64(st.Rdev) == person && st.Mode&syscall.S_IFMT == syscall.S_IFCHR {
				leaks++
			}
		}
		cols, rows, _ := xterm.GetSize(0)
		fmt.Printf("leaks=%d size=%dx%d echo=%v\n", leaks, cols, rows, xterm.IsTerminal(0) && xterm.IsTerminal(1) && xterm.IsTerminal(2))
		tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
		if err != nil {
			fmt.Println("devtty:", err)
			return 1
		}
		fmt.Fprint(tty, "devtty[\x1b]52;c;ZGV2dHR5\x07]\n")
		return 7

	case "selfkill":
		_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
		select {}

	case "signals":
		ch := make(chan os.Signal, 16)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGWINCH)
		fmt.Printf("ready pid=%d\n", os.Getpid())
		for s := range ch {
			cols, rows, _ := xterm.GetSize(0)
			fmt.Printf("sig=%v size=%dx%d.\n", s, cols, rows)
			if s != syscall.SIGINT && s != syscall.SIGWINCH {
				if file != "" {
					_ = os.WriteFile(file, []byte(s.String()), 0o600)
				}
				return map[os.Signal]int{syscall.SIGTERM: 3, syscall.SIGHUP: 4, syscall.SIGQUIT: 5}[s]
			}
		}

	case "stubborn":
		signal.Ignore(syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
		fmt.Printf("ready pid=%d\n", os.Getpid())
		time.Sleep(25 * time.Second)

	case "chatty", "stuck", "stuck-shared":
		// Turns modes on, will not end, and writes without a pause.
		signal.Ignore(syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
		fmt.Printf("\x1b[?1049h\x1b[?1000h\x1b[?2004h\x1b[?25lready pid=%d\n", os.Getpid())
		line := strings.Repeat("y", 1023) + "\n"
		for {
			if _, err := os.Stdout.WriteString(line); err != nil {
				return 1
			}
		}

	case "held", "held-bounded":
		// More than a window takes unread, and then the end.
		fmt.Printf("ready pid=%d\n", os.Getpid())
		line := strings.Repeat("y", 1023) + "\n"
		for range 256 {
			if _, err := os.Stdout.WriteString(line); err != nil {
				return 1
			}
		}
		fmt.Print("the last line\n")

	case "mute":
		fmt.Print("\x1b[c")

	case "asks":
		// Asks what the terminal is, and waits for the answer before it ends.
		state, err := xterm.MakeRaw(0)
		if err != nil {
			return 1
		}
		defer func() { _ = xterm.Restore(0, state) }()
		fmt.Print(hostQuery)
		var got []byte
		buf := make([]byte, 64)
		for !bytes.HasSuffix(got, []byte("c")) {
			n, err := os.Stdin.Read(buf)
			got = append(got, buf[:n]...)
			if err != nil {
				return 1
			}
		}
		fmt.Print("answered\r\n")

	case "keys":
		state, err := xterm.MakeRaw(0)
		if err != nil {
			return 1
		}
		defer func() { _ = xterm.Restore(0, state) }()
		fmt.Print("ready\r\n")
		want, _ := strconv.Atoi(arg)
		var got []byte
		buf := make([]byte, 4096)
		for len(got) < want {
			n, err := os.Stdin.Read(buf)
			got = append(got, buf[:n]...)
			if err != nil {
				break
			}
		}
		if len(got) <= 64 {
			fmt.Printf("got=%s.\r\n", hex.EncodeToString(got))
		} else {
			fmt.Printf("got %d bytes, %d of them z.\r\n", len(got), bytes.Count(got, []byte("z")))
		}

	case "emit":
		// Each part is one write, a pause apart.
		for _, part := range strings.Split(arg, ",") {
			b, _ := base64.StdEncoding.DecodeString(part)
			_, _ = os.Stdout.Write(b)
			time.Sleep(5 * time.Millisecond)
		}

	case "flood":
		// Output processing off, and the line ends written here: with it on,
		// macOS writes a second carriage return for some line ends when the
		// terminal's queue fills, with or without a relay, and every byte the
		// window gets is to be compared.
		if _, err := xterm.MakeRaw(1); err != nil {
			return 1
		}
		lines, _ := strconv.Atoi(arg)
		for i := range lines {
			_, _ = os.Stdout.WriteString(hostFloodLine(i))
		}
		_, _ = os.Stdout.WriteString("END-OF-FLOOD\r\n")

	case "panic":
		fmt.Printf("\x1b[?1049h\x1b[?1000hready pid=%d PANIC-NOW\n", os.Getpid())
		time.Sleep(25 * time.Second)

	case "stop":
		fmt.Println("before-stop")
		_ = syscall.Kill(os.Getpid(), syscall.SIGSTOP)
		fmt.Println("after-stop")

	case "family":
		// One program that stays in the child's group, two that leave it.
		var pids []string
		for _, m := range []string{"stays", "setsid", "setpgid"} {
			kid := exec.Command(os.Args[0])
			kid.Env = append(os.Environ(), hostModeEnv+"=kin", hostArgEnv+"="+m, hostFileEnv+"="+file+"."+m)
			kid.Stdin, kid.Stdout, kid.Stderr = os.Stdin, os.Stdout, os.Stderr
			switch m {
			case "setsid":
				kid.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			case "setpgid":
				kid.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			}
			if err := kid.Start(); err != nil {
				fmt.Println("start:", err)
				return 1
			}
			pids = append(pids, fmt.Sprintf("%s=%d", m, kid.Process.Pid))
		}
		for _, m := range []string{"stays", "setsid", "setpgid"} {
			for range 500 {
				if _, err := os.Stat(file + "." + m + ".ready"); err == nil {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
		fmt.Println(strings.Join(pids, " "), ".")

	case "kin":
		return hostKin(arg, file)

	case "orphan":
		// Holds on after the hang-up its terminal's loss sends it, and says
		// what the terminal then gives.
		ch := make(chan os.Signal, 4)
		signal.Notify(ch, syscall.SIGHUP)
		fmt.Printf("ready pid=%d\n", os.Getpid())
		b := make([]byte, 64)
		n, rerr := os.Stdin.Read(b)
		_, werr := os.Stdout.WriteString("after\n")
		hup := false
		select {
		case <-ch:
			hup = true
		case <-time.After(2 * time.Second):
		}
		_ = os.WriteFile(file, []byte(fmt.Sprintf("hup=%v read=%d,%v write=%v", hup, n, hostErrno(rerr), hostErrno(werr))), 0o600)
		time.Sleep(20 * time.Second)
	}
	return 0
}

// hostKin is a program the child started: "stays" sleeps in the child's group;
// "setsid" and "setpgid" wait for the terminal to close and record what is
// left to them.
func hostKin(how, file string) int {
	signal.Ignore(syscall.SIGHUP, syscall.SIGTTOU, syscall.SIGTTIN)
	name := hostTtyName()
	var mine syscall.Stat_t
	_ = syscall.Fstat(0, &mine)
	_ = os.WriteFile(file+".ready", nil, 0o600)
	if how == "stays" {
		time.Sleep(20 * time.Second)
		return 0
	}
	// Wait for the relay to close the terminal: until then a write succeeds.
	var werr error
	for range 1500 {
		if _, werr = syscall.Write(1, []byte{0}); werr != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	b := make([]byte, 64)
	n, rerr := syscall.Read(0, b)
	_, werr = syscall.Write(1, []byte("late\n"))
	// The system may meanwhile have given the old name to another terminal,
	// so nothing is written by it unless it is still the one held here.
	reopen := "opened"
	if fd, err := syscall.Open(name, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0); err != nil {
		reopen = err.Error()
	} else {
		var now syscall.Stat_t
		if syscall.Fstat(fd, &now) != nil || now.Dev != mine.Dev || now.Ino != mine.Ino {
			reopen = "another terminal has the name"
		} else if _, err := syscall.Write(fd, []byte("reopened\n")); err != nil {
			reopen = "opened, write " + err.Error()
		}
		_ = syscall.Close(fd)
	}
	devtty := "opened"
	if fd, err := syscall.Open("/dev/tty", syscall.O_RDWR|syscall.O_NONBLOCK, 0); err != nil {
		devtty = err.Error()
	} else {
		if _, err := syscall.Write(fd, []byte("by-devtty\n")); err != nil {
			devtty = "opened, write " + err.Error()
		}
		_ = syscall.Close(fd)
	}
	_ = os.WriteFile(file, []byte(fmt.Sprintf("read=%d,%v\nwrite=%v\nreopen=%s\ndevtty=%s\n",
		max(n, 0), hostErrno(rerr), hostErrno(werr), reopen, devtty)), 0o600)
	return 0
}

// hostErrno is err's system error alone, without the path a wrapper adds.
func hostErrno(err error) string {
	var e syscall.Errno
	switch {
	case err == nil:
		return "ok"
	case errors.As(err, &e):
		return e.Error()
	}
	return err.Error()
}

// hostTtyName is the path of the terminal on descriptor 0, found by device
// number.
func hostTtyName() string {
	var st syscall.Stat_t
	if syscall.Fstat(0, &st) != nil {
		return ""
	}
	for _, pat := range []string{"/dev/ttys*", "/dev/pts/*"} {
		names, _ := filepath.Glob(pat)
		for _, n := range names {
			var s syscall.Stat_t
			if syscall.Stat(n, &s) == nil && s.Rdev == st.Rdev {
				return n
			}
		}
	}
	return ""
}

// hostRig is one driver on a private pseudo-terminal.
type hostRig struct {
	t      *testing.T
	p      *ptytest.Pty
	cmd    *exec.Cmd
	report *os.File
	before syscall.Termios
	done   chan struct{}
	stop   chan struct{}
}

// startHost runs the driver with the stand-in in mode. answers says whether
// the test's window answers the relay's closing query by itself.
func startHost(t *testing.T, mode, arg, file string, answers bool) *hostRig {
	t.Helper()
	return startHostAs(t, "driver", mode, arg, file, answers)
}

// startHostAs is startHost with role as the session's leader: "driver", or
// "shell" with the driver as its job.
func startHostAs(t *testing.T, role, mode, arg, file string, answers bool) *hostRig {
	t.Helper()
	p := ptytest.Open(t, 80, 24)
	before, err := ptytest.Attrs(p.Terminal)
	if err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), hostRoleEnv+"="+role, hostModeEnv+"="+mode, hostArgEnv+"="+arg, hostFileEnv+"="+file,
		"LANG=en_US.UTF-8", "LC_ALL=", "LC_CTYPE=")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = p.Terminal, p.Terminal, p.Terminal
	cmd.ExtraFiles = []*os.File{w}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	w.Close()
	h := &hostRig{t: t, p: p, cmd: cmd, report: r, before: before, done: make(chan struct{}), stop: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(h.done) }()
	if answers {
		go func() {
			for {
				select {
				case <-h.stop:
					return
				case <-h.done:
					return
				case <-time.After(10 * time.Millisecond):
				}
				if strings.Contains(p.Output(), hostQuery) {
					_, _ = io.WriteString(p.Master, hostReply)
					return
				}
			}
		}()
	}
	t.Cleanup(func() {
		close(h.stop)
		_ = cmd.Process.Kill()
		<-h.done
		r.Close()
	})
	return h
}

// wait waits for the driver to end and returns its report.
func (h *hostRig) wait() hostReport {
	h.t.Helper()
	select {
	case <-h.done:
	case <-time.After(30 * time.Second):
		h.t.Fatalf("the driver did not end; the window shows:\n%q", tail(h.p.Output()))
	}
	b, err := io.ReadAll(h.report)
	if err != nil {
		h.t.Fatal(err)
	}
	var rep hostReport
	if err := json.Unmarshal(b, &rep); err != nil {
		h.t.Fatalf("no report (%v, %v); the window shows:\n%q", err, h.cmd.ProcessState, tail(h.p.Output()))
	}
	return rep
}

func tail(s string) string { return s[max(0, len(s)-2000):] }

// clean holds a run to what every way out owes: the person's terminal as it
// was, no child, no goroutine and nothing left for the shell.
func (h *hostRig) clean(r hostReport) {
	h.t.Helper()
	hostClean(h.t, r)
}

func hostClean(t *testing.T, r hostReport) {
	t.Helper()
	if r.Err != "" {
		t.Errorf("the relay failed: %s", r.Err)
	}
	if !r.AttrsSame {
		t.Error("the person's terminal was not left as it was")
	}
	if r.Leftover != "" {
		t.Errorf("the shell would read %q", r.Leftover)
	}
	if !r.ChildGone {
		t.Error("a child was left behind")
	}
	if r.Late > 0 {
		t.Errorf("%d signals went to the child's number after it was collected", r.Late)
	}
	if r.Goroutines > 0 {
		t.Errorf("%d goroutines were left behind", r.Goroutines)
	}
}

// pid waits for the stand-in to name itself and returns its process id.
func (h *hostRig) pid() int {
	h.t.Helper()
	re := regexp.MustCompile(`pid=(\d+)[ \r\n]`)
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if m := re.FindStringSubmatch(h.p.Output()); m != nil {
			n, _ := strconv.Atoi(m[1])
			return n
		}
	}
	h.t.Fatalf("the stand-in never said it was ready; the window shows:\n%q", tail(h.p.Output()))
	return 0
}

// hostGone waits for pid to be gone.
func hostGone(pid int) bool {
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return true
		}
	}
	return false
}

// hostRecord waits for a record a program left in file.
func hostRecord(t *testing.T, file string) string {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if b, err := os.ReadFile(file); err == nil && len(b) > 0 {
			time.Sleep(50 * time.Millisecond)
			b, _ = os.ReadFile(file)
			return string(b)
		}
	}
	t.Fatalf("nothing was recorded in %s", file)
	return ""
}

// TestHostTermGivesTheChildItsOwnTerminal: the child's three streams and its
// /dev/tty are a terminal of abcd's own, of the person's size, and no
// descriptor of the person's terminal reaches it.
func TestHostTermGivesTheChildItsOwnTerminal(t *testing.T) {
	h := startHost(t, "facts", "", "", true)
	r := h.wait()
	h.clean(r)
	out := h.p.Settled(t, 100*time.Millisecond)
	if !strings.Contains(out, "leaks=0 size=80x24 echo=true\r\n") {
		t.Errorf("the child's terminal is not a private one of the person's size: %q", tail(out))
	}
	// What the child writes by /dev/tty goes through the relay too.
	if !strings.Contains(out, "devtty[]") || strings.Contains(out, "]52;") {
		t.Errorf("/dev/tty in the child did not go through the relay: %q", tail(out))
	}
	if strings.Contains(out, hostNotAnswered) {
		t.Errorf("an answered terminal was reported otherwise: %q", tail(out))
	}
	if r.Code != 7 || r.Signal != "" || r.Ended != "" {
		t.Errorf("exit %d, signal %q, ended by %q; want exit 7", r.Code, r.Signal, r.Ended)
	}
}

// TestHostTermReturnsASignalledExit: a child killed by a signal is reported as
// that, and a child that stops itself is continued rather than left hanging.
func TestHostTermReturnsASignalledExit(t *testing.T) {
	h := startHost(t, "selfkill", "", "", true)
	r := h.wait()
	h.clean(r)
	if r.Signal != syscall.SIGKILL.String() {
		t.Errorf("exit %d, signal %q; want killed", r.Code, r.Signal)
	}
	h = startHost(t, "stop", "", "", true)
	r = h.wait()
	h.clean(r)
	if out := h.p.Settled(t, 100*time.Millisecond); !strings.Contains(out, "after-stop") || r.Code != 0 {
		t.Errorf("a child that stopped itself was not continued: exit %d, %q", r.Code, tail(out))
	}
}

// TestHostTermCarriesKeys: what the person types reaches the child byte for
// byte, control keys included, and a long paste whole.
func TestHostTermCarriesKeys(t *testing.T) {
	const keys = "a\x03\x1a\x04\x1c\x11\x13\r\x1b[A\x1bb\x7f é"
	h := startHost(t, "keys", strconv.Itoa(len(keys)), "", true)
	h.p.WaitFor(t, 0, "ready", 20*time.Second)
	h.p.Type(t, keys)
	h.p.WaitFor(t, 0, "got="+hex.EncodeToString([]byte(keys))+".", 20*time.Second)
	h.clean(h.wait())

	paste := strings.Repeat("z", 64<<10)
	h = startHost(t, "keys", strconv.Itoa(len(paste)), "", true)
	h.p.WaitFor(t, 0, "ready", 20*time.Second)
	h.p.Type(t, paste)
	h.p.WaitFor(t, 0, fmt.Sprintf("got %d bytes, %d of them z.", len(paste), len(paste)), 20*time.Second)
	h.clean(h.wait())
}

// TestHostTermCarriesInterruptResizeAndTermination: Ctrl-C typed, a resize of
// the window, an interrupt, a termination and a hang-up sent to abcd all reach
// the child, and its exit status comes back.
func TestHostTermCarriesInterruptResizeAndTermination(t *testing.T) {
	h := startHost(t, "signals", "", "", true)
	h.pid()
	h.p.Type(t, "\x03")
	at := h.p.WaitFor(t, 0, "sig=interrupt size=80x24.", 20*time.Second)
	if err := ptytest.SetSize(h.p.Terminal, 111, 33); err != nil {
		t.Fatal(err)
	}
	at = h.p.WaitFor(t, at, fmt.Sprintf("sig=%v size=111x33.", syscall.SIGWINCH), 20*time.Second)
	_ = h.cmd.Process.Signal(syscall.SIGINT)
	at = h.p.WaitFor(t, at, "sig=interrupt", 20*time.Second)
	_ = h.cmd.Process.Signal(syscall.SIGTERM)
	h.p.WaitFor(t, at, "sig=terminated", 20*time.Second)
	r := h.wait()
	h.clean(r)
	if r.Code != 3 || r.Ended != syscall.SIGTERM.String() {
		t.Errorf("exit %d, ended by %q; want 3 after SIGTERM", r.Code, r.Ended)
	}

	for sig, code := range map[syscall.Signal]int{syscall.SIGHUP: 4, syscall.SIGQUIT: 5} {
		h = startHost(t, "signals", "", "", true)
		h.pid()
		_ = h.cmd.Process.Signal(sig)
		r = h.wait()
		h.clean(r)
		if r.Code != code || r.Ended != sig.String() {
			t.Errorf("%v: exit %d, ended by %q; want %d", sig, r.Code, r.Ended, code)
		}
	}

	// A child that will not end is ended after the grace.
	h = startHost(t, "stubborn", "", "", true)
	child := h.pid()
	_ = h.cmd.Process.Signal(syscall.SIGTERM)
	r = h.wait()
	h.clean(r)
	if r.Signal != syscall.SIGKILL.String() || r.Ended != syscall.SIGTERM.String() || !hostGone(child) {
		t.Errorf("a child ignoring the termination: signal %q, ended by %q", r.Signal, r.Ended)
	}
}

// hostWindow is a person's terminal whose controlling end the test holds
// itself, where ptytest's will not do: it is read at the test's own pace and
// can really be closed, which ptytest's, held open by the read draining it,
// cannot.
type hostWindow struct {
	t      *testing.T
	master int
	cmd    *exec.Cmd
	report *os.File
	done   chan struct{}
}

// startOwnWindow runs the driver on such a terminal.
func startOwnWindow(t *testing.T, mode, arg, file string) *hostWindow {
	t.Helper()
	master, path, err := openHostPty()
	if err != nil {
		t.Skipf("no pseudo-terminal: %v", err)
	}
	if err := syscall.SetNonblock(master, true); err != nil {
		t.Fatal(err)
	}
	// Opened so that a write to it waits, as on a shell's descriptor:
	// os.OpenFile would make it one that never does.
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	slave := os.NewFile(uintptr(fd), path)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), hostRoleEnv+"=driver", hostModeEnv+"="+mode, hostArgEnv+"="+arg, hostFileEnv+"="+file)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.ExtraFiles = []*os.File{w}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	w.Close()
	slave.Close()
	h := &hostWindow{t: t, master: master, cmd: cmd, report: r, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(h.done) }()
	t.Cleanup(func() {
		h.close()
		_ = cmd.Process.Kill()
		<-h.done
		r.Close()
	})
	return h
}

// close closes the window, once.
func (h *hostWindow) close() {
	if h.master >= 0 {
		_ = syscall.Close(h.master)
		h.master = -1
	}
}

// read takes what the window has been sent, up to len(buf), without waiting.
func (h *hostWindow) read(buf []byte) []byte {
	n, _ := syscall.Read(h.master, buf)
	return buf[:max(n, 0)]
}

func (h *hostWindow) wait() hostReport {
	h.t.Helper()
	select {
	case <-h.done:
	case <-time.After(30 * time.Second):
		h.t.Fatal("the driver did not end")
	}
	var rep hostReport
	b, _ := io.ReadAll(h.report)
	if err := json.Unmarshal(b, &rep); err != nil {
		h.t.Fatalf("no report: %v (%v)", err, h.cmd.ProcessState)
	}
	return rep
}

// TestHostTermCarriesAClosedWindow: the person's terminal closing, not only a
// signal naming it, reaches the child as a hang-up and ends the session.
func TestHostTermCarriesAClosedWindow(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sig")
	h := startOwnWindow(t, "signals", "", file)
	var seen []byte
	buf := make([]byte, 4096)
	for deadline := time.Now().Add(20 * time.Second); !bytes.Contains(seen, []byte("ready")); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the child never said it was ready: %q", seen)
		}
		seen = append(seen, h.read(buf)...)
	}
	h.close()
	if got := hostRecord(t, file); got != syscall.SIGHUP.String() {
		t.Errorf("the child got %q, want the hang-up", got)
	}
	rep := h.wait()
	if rep.Code != 4 || rep.Ended != syscall.SIGHUP.String() || !rep.ChildGone || rep.Goroutines > 0 || rep.Late > 0 {
		t.Errorf("after the window closed: %+v", rep)
	}
}

// TestHostTermKeepsTheClipboardFromTheWindow: end to end, a write and a query,
// bare, wrapped for tmux and screen, and split between two writes at every
// position, never reach the window.
func TestHostTermKeepsTheClipboardFromTheWindow(t *testing.T) {
	const write = "\x1b]52;c;bWFkZS11cA==\x07"
	var parts []string
	part := func(s string) { parts = append(parts, base64.StdEncoding.EncodeToString([]byte(s))) }
	forms := []string{write, "\x1b]52;c;?\x1b\\", tmuxWrap(write), screenWrap(write)}
	for _, f := range forms {
		part("[" + f + "]")
	}
	for _, f := range forms {
		for i := 1; i < len(f); i++ {
			part("<" + f[:i])
			part(f[i:] + ">")
		}
	}
	// In runs, so no environment value grows past the system's limit.
	for len(parts) > 0 {
		n := min(len(parts), 80)
		h := startHost(t, "emit", strings.Join(parts[:n], ","), "", true)
		h.clean(h.wait())
		out := h.p.Settled(t, 100*time.Millisecond)
		out, _, ok := strings.Cut(out, "\x18\x1b[?2026l")
		if !ok {
			t.Errorf("the relay's reset is missing: %q", tail(out))
		}
		for _, not := range []string{"52", "bWFkZS11cA", "Ptmux", "\x1bP", "\x1b]"} {
			if strings.Contains(out, not) {
				t.Fatalf("%q reached the window: %q", not, tail(out))
			}
		}
		if got, want := strings.NewReplacer("[]", "", "<>", "").Replace(out), ""; got != want {
			t.Errorf("beside the brackets the window got %q", tail(got))
		}
		parts = parts[n:]
	}
}

// hostFloodLine is line i of the "flood" stand-in. Each carries its number, so
// a line repeated, lost or out of its place shows in the content.
func hostFloodLine(i int) string {
	return fmt.Sprintf("%06d", i) + strings.Repeat("x", 1017) + "\r\n"
}

// hostFlooded is what the window is owed for the "flood" stand-in of that many
// lines: what the child wrote, then the relay's reset and its closing query,
// and nothing else.
func hostFlooded(lines int) string {
	var b strings.Builder
	for i := range lines {
		b.WriteString(hostFloodLine(i))
	}
	b.WriteString("END-OF-FLOOD\r\n")
	b.Write(newHostTermFilter(false).reset())
	b.WriteString(hostQuery)
	return b.String()
}

// hostSameBytes holds the window's bytes to want, byte for byte, and names the
// first place they differ.
func hostSameBytes(t *testing.T, window, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	i := 0
	for i < min(len(got), len(want)) && got[i] == want[i] {
		i++
	}
	around := func(s string) string { return s[max(0, i-40):min(len(s), i+200)] }
	t.Errorf("%s got %d bytes, want %d; they differ at byte %d:\n got %q\nwant %q", window, len(got), len(want), i, around(got), around(want))
}

// TestHostTermDeliversEverything: what the child wrote before it ended all
// reaches the window, once and in order.
func TestHostTermDeliversEverything(t *testing.T) {
	h := startHost(t, "flood", "1024", "", true)
	h.clean(h.wait())
	hostSameBytes(t, "the window", h.p.Settled(t, 200*time.Millisecond), hostFlooded(1024))

	// A slow window: the child ends while abcd still holds much of what it
	// wrote, and takes longer over it than the reading of a terminal is bounded.
	slow := startOwnWindow(t, "flood", "192", "")
	var got []byte
	buf := make([]byte, 1024)
	for running, deadline := true, time.Now().Add(60*time.Second); running && time.Now().Before(deadline); {
		select {
		case <-slow.done:
			running = false
		case <-time.After(5 * time.Millisecond):
		}
		got = append(got, slow.read(buf)...)
	}
	for b := slow.read(buf); len(b) > 0; b = slow.read(buf) {
		got = append(got, b...)
	}
	// This window never answers the query, so it is also told that answers
	// are still to come.
	hostSameBytes(t, "the slow window", string(got), hostFlooded(192)+hostTermLate)
}

// TestHostTermReadsOffWhatTheTerminalStillAnswers: a child that asks and ends
// at once leaves the answer to abcd, never to the shell.
func TestHostTermReadsOffWhatTheTerminalStillAnswers(t *testing.T) {
	h := startHost(t, "emit", base64.StdEncoding.EncodeToString([]byte("\x1b[6n\x1b]11;?\x07")), "", false)
	h.p.WaitFor(t, 0, hostQuery, 20*time.Second)
	// The terminal is slow to answer: the child is long gone.
	time.Sleep(500 * time.Millisecond)
	h.p.Type(t, "\x1b[24;1R\x1b]11;rgb:0000/0000/0000\x07")
	time.Sleep(20 * time.Millisecond)
	h.p.Type(t, hostReply)
	r := h.wait()
	h.clean(r)

}

// hostAsked waits for the query that follows the reset, which is abcd's own.
func (h *hostRig) hostAsked() {
	h.t.Helper()
	h.p.WaitFor(h.t, h.p.WaitFor(h.t, 0, "\x1b[?2026l", 20*time.Second), hostQuery, 20*time.Second)
}

// hostNotAnswered is in what the person is told when the terminal is handed
// back with answers still to come.
const hostNotAnswered = "has not answered all it was asked"

// TestHostTermWaitsForTheAnswerToItsOwnQuery: the child can ask what abcd asks
// at the end, so the first such answer to come may be to its question, with
// more still on the way. abcd waits for the answer to its own.
func TestHostTermWaitsForTheAnswerToItsOwnQuery(t *testing.T) {
	h := startHost(t, "emit", base64.StdEncoding.EncodeToString([]byte("\x1b[c\x1b[6n")), "", false)
	h.hostAsked()
	h.p.Type(t, hostReply) // the answer to the child's own question
	// The rest is slow. abcd must not have let go of the terminal meanwhile.
	select {
	case <-h.done:
		t.Fatal("the terminal was handed back on the answer to the child's question")
	case <-time.After(700 * time.Millisecond):
	}
	h.p.Type(t, "\x1b[24;1R")
	h.p.Type(t, hostReply)
	h.clean(h.wait())
	if out := h.p.Settled(t, 100*time.Millisecond); strings.Contains(out, hostNotAnswered) {
		t.Errorf("all was answered, and the person was told otherwise: %q", tail(out))
	}
}

// TestHostTermCountsTheAnswersTheChildRead: an answer the child had while it
// ran is not waited for again, and a terminal that leaves a question unanswered
// holds the person up only so long, and then the person is told.
func TestHostTermCountsTheAnswersTheChildRead(t *testing.T) {
	h := startHost(t, "asks", "", "", false)
	h.p.WaitFor(t, 0, hostQuery, 20*time.Second)
	h.p.Type(t, hostReply)
	h.p.WaitFor(t, 0, "answered", 20*time.Second)
	h.hostAsked()
	h.p.Type(t, hostReply)
	r := h.wait()
	h.clean(r)
	if r.Unanswered || r.Unfinished {
		t.Errorf("a whole hand-back was reported as unanswered %v, unfinished %v", r.Unanswered, r.Unfinished)
	}
	if out := h.p.Settled(t, 100*time.Millisecond); strings.Contains(out, hostNotAnswered) {
		t.Errorf("all was answered, and the person was told otherwise: %q", tail(out))
	}

	h = startHost(t, "mute", "", "", false)
	r = h.wait()
	h.clean(r)
	if !r.Unanswered || r.Unfinished {
		t.Errorf("questions unanswered were reported to the caller as unanswered %v, unfinished %v", r.Unanswered, r.Unfinished)
	}
	if out := h.p.Settled(t, 100*time.Millisecond); !strings.Contains(out, hostNotAnswered) {
		t.Errorf("handed back with questions unanswered, and the person was not told: %q", tail(out))
	}
}

// TestHostTermRecordsASignalAfterTheChild: a termination that arrives once the
// child has ended, while the terminal is being handed back, is the caller's to
// act on.
func TestHostTermRecordsASignalAfterTheChild(t *testing.T) {
	h := startHost(t, "emit", "", "", false)
	h.hostAsked()
	if err := h.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	h.p.Type(t, hostReply)
	r := h.wait()
	h.clean(r)
	if r.Ended != syscall.SIGTERM.String() || r.Code != 0 {
		t.Errorf("exit %d, ended by %q; want exit 0 and the termination", r.Code, r.Ended)
	}
}

// TestHostTermHandsBackAWindowStillBeingWritten: a child that will not end and
// does not stop writing is killed with output still held for the window, which
// is handed back in order all the same.
func TestHostTermHandsBackAWindowStillBeingWritten(t *testing.T) {
	h := startOwnWindow(t, "chatty", "", "")
	var got []byte
	buf := make([]byte, 1024)
	told, answered := false, false
	for running, deadline := true, time.Now().Add(60*time.Second); running; {
		if time.Now().After(deadline) {
			t.Fatalf("the driver did not end; the window last got %q", tail(string(got)))
		}
		select {
		case <-h.done:
			running = false
		case <-time.After(5 * time.Millisecond): // a window slower than the child
		}
		got = append(got, h.read(buf)...)
		if !told && bytes.Contains(got, []byte("ready")) {
			told = true
			_ = h.cmd.Process.Signal(syscall.SIGTERM)
		}
		if !answered && bytes.HasSuffix(got, []byte(hostQuery)) {
			answered = true
			_, _ = syscall.Write(h.master, []byte(hostReply))
		}
	}
	for b := h.read(buf); len(b) > 0; b = h.read(buf) {
		got = append(got, b...)
	}
	r := h.wait()
	hostClean(t, r)
	if r.Signal != syscall.SIGKILL.String() || r.Ended != syscall.SIGTERM.String() {
		t.Errorf("signal %q, ended by %q; want a kill after SIGTERM", r.Signal, r.Ended)
	}
	after := string(got[bytes.LastIndexByte(got, 'y')+1:])
	for _, want := range []string{"\x1b[?1049l", "\x1b[?1000l", "\x1b[?2004l", "\x1b[?25h", hostQuery} {
		if !strings.Contains(after, want) {
			t.Errorf("after the child's last output the window lacks %q: %q", want, tail(after))
		}
	}
}

// TestHostTermTurnsOffWhatTheChildLeftOn: the modes a child left on are off in
// the window when abcd returns it, after a normal end.
func TestHostTermTurnsOffWhatTheChildLeftOn(t *testing.T) {
	on := "\x1b[?1049h\x1b[>1u\x1b[?1000h\x1b[?1006h\x1b[?2004h\x1b[?25l"
	h := startHost(t, "emit", base64.StdEncoding.EncodeToString([]byte(on)), "", true)
	h.clean(h.wait())
	out := h.p.Settled(t, 100*time.Millisecond)
	_, after, ok := strings.Cut(out, on)
	if !ok {
		t.Fatalf("the child's modes did not reach the window: %q", tail(out))
	}
	for _, want := range []string{"\x1b[<1u", "\x1b[?1049l", "\x1b[?1000l", "\x1b[?1006l", "\x1b[?2004l", "\x1b[?25h", hostQuery} {
		if !strings.Contains(after, want) {
			t.Errorf("after the child's end the window lacks %q: %q", want, after)
		}
	}
}

// TestHostTermRestoresOnAPanic: a panic inside the relay goes on, with the
// terminal restored, its modes off, the child ended and nothing left.
func TestHostTermRestoresOnAPanic(t *testing.T) {
	h := startHost(t, "panic", "panic", "", true)
	child := h.pid()
	r := h.wait()
	h.clean(r)
	if r.Panic != "forced inside the relay" {
		t.Errorf("panic %q", r.Panic)
	}
	if !hostGone(child) {
		t.Error("the child outlived the panic")
	}
	out := h.p.Settled(t, 100*time.Millisecond)
	for _, want := range []string{"\x1b[?1049l", "\x1b[?1000l"} {
		if !strings.Contains(out, want) {
			t.Errorf("after a panic the window lacks %q: %q", want, tail(out))
		}
	}
}

// TestHostTermEndsTheGroupAndClosesTheTerminal: the child's process group is
// ended. A program that left it survives, but with the terminal closed it
// reads an end and can neither write nor reopen it.
//
// Recorded (the step asks what /dev/tty gives such a program), on macOS 27: a
// program that left by setsid has no controlling terminal, and opening
// /dev/tty answers "device not configured". One that only left the process
// group stays in the session; the session ended with its leader, the kernel
// took its terminal away, and /dev/tty answers the same. A read answers an end
// (0 bytes) and a write "input/output error" on both, and opening the old
// path answers "no such file or directory". Linux is built and untried.
func TestHostTermEndsTheGroupAndClosesTheTerminal(t *testing.T) {
	file := filepath.Join(t.TempDir(), "kin")
	h := startHost(t, "family", "", file, true)
	r := h.wait()
	h.clean(r)
	out := h.p.Settled(t, 100*time.Millisecond)
	pids := map[string]int{}
	for _, m := range regexp.MustCompile(`(stays|setsid|setpgid)=(\d+)`).FindAllStringSubmatch(out, -1) {
		pids[m[1]], _ = strconv.Atoi(m[2])
	}
	if len(pids) != 3 {
		t.Fatalf("the child did not name its programs: %q", tail(out))
	}
	defer func() {
		for _, pid := range pids {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	}()
	// A number seen to end is left out of the cleanup: it may be another's.
	if hostGone(pids["stays"]) {
		delete(pids, "stays")
	} else {
		t.Error("a program in the child's group outlived the session")
	}
	for _, how := range []string{"setsid", "setpgid"} {
		got := hostRecord(t, file+"."+how)
		t.Logf("a program that left by %s, the terminal closed:\n%s", how, got)
		if !strings.Contains(got, "read=0,") {
			t.Errorf("%s: it did not read an end:\n%s", how, got)
		}
		if strings.Contains(got, "write=ok") {
			t.Errorf("%s: it could still write:\n%s", how, got)
		}
		if strings.Contains(got, "reopen=opened\n") {
			t.Errorf("%s: it could reopen the terminal and write:\n%s", how, got)
		}
		if strings.Contains(got, "devtty=opened\n") {
			t.Errorf("%s: /dev/tty still writes somewhere:\n%s", how, got)
		}
		if hostGone(pids[how]) {
			delete(pids, how)
		}
	}
	if after := h.p.Settled(t, 100*time.Millisecond); strings.Contains(after, "late") || strings.Contains(after, "reopened") || strings.Contains(after, "by-devtty") {
		t.Errorf("an escaped program reached the window: %q", tail(after))
	}
}

// TestHostTermKilledOutright records what a killed abcd leaves, the one way
// out nothing can restore on.
//
// Recorded, on macOS 27: the person's terminal stays in raw mode (the shell,
// or `stty sane` or `reset`, puts it back) with whatever modes the child had
// on. The kernel closes abcd's end, so the child is sent a hang-up, which ends
// it unless it holds on; one that does reads an end and can no longer write.
func TestHostTermKilledOutright(t *testing.T) {
	file := filepath.Join(t.TempDir(), "orphan")
	h := startHostAs(t, "shell", "orphan", "", file, false)
	child := h.pid()
	defer func() { _ = syscall.Kill(child, syscall.SIGKILL) }()
	// The shell's line may come after the child's.
	job := regexp.MustCompile(`abcd=(\d+)[ \r\n]`)
	for deadline := time.Now().Add(20 * time.Second); !job.MatchString(h.p.Output()) && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	m := job.FindStringSubmatch(h.p.Output())
	if m == nil {
		t.Fatalf("the shell did not name its job: %q", h.p.Output())
	}
	abcd, _ := strconv.Atoi(m[1])
	if err := syscall.Kill(abcd, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	got := hostRecord(t, file)
	t.Logf("the child of a killed abcd, holding on: %s", got)
	if !strings.Contains(got, "hup=true") || !strings.Contains(got, "read=0,") || strings.Contains(got, "write=ok") {
		t.Errorf("the child of a killed abcd: %s", got)
	}
	after, err := ptytest.Attrs(h.p.Terminal)
	if err != nil {
		t.Fatal(err)
	}
	if ptytest.Same(after, h.before) {
		t.Error("the terminal of a killed abcd was restored; the record above is out of date")
	}
}

// TestHostTermRefusesWithoutATerminal: standard input or output that is no
// terminal is refused by name and nothing is started; a command that cannot
// start leaves the terminal as it was.
func TestHostTermRefusesWithoutATerminal(t *testing.T) {
	p := ptytest.Open(t, 80, 24)
	was, err := ptytest.Attrs(p.Terminal)
	if err != nil {
		t.Fatal(err)
	}
	_, err = runHostTerm(exec.Command(filepath.Join(t.TempDir(), "no-such-program")), p.Terminal, p.Terminal)
	if err == nil || !strings.Contains(err.Error(), "no-such-program") {
		t.Errorf("a command that cannot start: %v", err)
	}
	if now, err := ptytest.Attrs(p.Terminal); err != nil || !ptytest.Same(now, was) {
		t.Errorf("a command that cannot start left the terminal changed (%v)", err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	for name, ends := range map[string][2]*os.File{"input": {r, p.Terminal}, "output": {p.Terminal, w}} {
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), hostRoleEnv+"=standin", hostModeEnv+"=")
		_, err := runHostTerm(cmd, ends[0], ends[1])
		if err == nil || !strings.Contains(err.Error(), "terminal") || cmd.Process != nil {
			t.Errorf("%s no terminal: err %v, started %v", name, err, cmd.Process != nil)
		}
	}
}

// TestHostTermReturnsTheStatusWithARelayError: where the relay itself fails,
// the child is ended and how it ended is returned beside the error. The relay
// is made to fail by a terminal on a descriptor too high to be waited on.
func TestHostTermReturnsTheStatusWithARelayError(t *testing.T) {
	p := ptytest.Open(t, 80, 24)
	high, _, errno := syscall.Syscall(syscall.SYS_FCNTL, p.Terminal.Fd(), syscall.F_DUPFD, 1100)
	if errno != 0 {
		t.Skipf("no descriptor that high: %v", errno)
	}
	person := os.NewFile(high, "person")
	defer person.Close()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), hostRoleEnv+"=standin", hostModeEnv+"=stubborn")
	exit, err := runHostTerm(cmd, person, person)
	if err == nil || !strings.Contains(err.Error(), "waited on") {
		t.Fatalf("the relay did not fail: %v", err)
	}
	if !exit.Status.Signaled() || exit.Status.Signal() != syscall.SIGKILL {
		t.Errorf("exit %d, signaled %v; want the kill beside the error", exit.Status.ExitStatus(), exit.Status.Signaled())
	}
}

// TestHostTermActsWhileTheWindowTakesNothing: a window that stops reading holds
// up neither a termination nor the end of the grace, and the caller is told
// that the window was not handed back whole. "stuck-shared" is where the window
// cannot be opened a second time.
func TestHostTermActsWhileTheWindowTakesNothing(t *testing.T) {
	for _, mode := range []string{"stuck", "stuck-shared"} {
		t.Run(mode, func(t *testing.T) {
			h := startOwnWindow(t, mode, "", "")
			child, _ := h.ready()
			// The termination comes first, and the window still takes what it is
			// sent. Then the window fills, all but one byte of it is taken, so
			// that it reports room for less than it is offered, and nothing is
			// read after that. The grace ends with the window in that state.
			if err := h.cmd.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			// Three times over, which leaves the same state whatever was
			// being written when the first began.
			for range 3 {
				time.Sleep(100 * time.Millisecond)
				var waiting int32
				if err := hostIoctl(h.master, syscall.TIOCOUTQ, uintptr(unsafe.Pointer(&waiting))); err == nil && waiting > 1 {
					h.read(make([]byte, waiting-1))
				}
			}
			h.childEnds(child)
			rep, _ := h.handedBack()
			hostClean(t, rep)
			if rep.Signal != syscall.SIGKILL.String() || rep.Ended != syscall.SIGTERM.String() {
				t.Errorf("signal %q, ended by %q; want a kill after SIGTERM", rep.Signal, rep.Ended)
			}
			if !rep.Unfinished || !rep.Unanswered {
				t.Errorf("the caller was told unfinished %v, unanswered %v; want both", rep.Unfinished, rep.Unanswered)
			}
		})
	}
}

// ready reads the window until the child has named itself, and returns its
// number and what was read.
func (h *hostWindow) ready() (int, []byte) {
	h.t.Helper()
	ready := regexp.MustCompile(`pid=(\d+)[ \r\n]`)
	var seen []byte
	buf := make([]byte, 64)
	for deadline := time.Now().Add(20 * time.Second); !ready.Match(seen); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			h.t.Fatalf("the child never said it was ready: %q", seen)
		}
		seen = append(seen, h.read(buf)...)
	}
	child, _ := strconv.Atoi(string(ready.FindSubmatch(seen)[1]))
	return child, seen
}

// childEnds waits for the child to have ended and been collected.
func (h *hostWindow) childEnds(child int) {
	h.t.Helper()
	for deadline := time.Now().Add(20 * time.Second); !errors.Is(syscall.Kill(child, 0), syscall.ESRCH); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			h.t.Fatal("the child was not ended while the window took nothing")
		}
	}
}

// handedBack waits for the driver's report with the window taking nothing,
// then reads the window so the driver can end, and returns both.
func (h *hostWindow) handedBack() (hostReport, []byte) {
	h.t.Helper()
	reported := make(chan hostReport, 1)
	go func() {
		var rep hostReport
		_ = json.NewDecoder(h.report).Decode(&rep)
		reported <- rep
	}()
	var rep hostReport
	select {
	case rep = <-reported:
	case <-time.After(40 * time.Second):
		h.t.Fatal("the terminal was not handed back while the window took nothing")
	}
	var got []byte
	buf := make([]byte, 1024)
	for running := true; running; {
		select {
		case <-h.done:
			running = false
		case <-time.After(time.Millisecond):
		}
		for b := h.read(buf); len(b) > 0; b = h.read(buf) {
			got = append(got, b...)
		}
	}
	return rep, got
}

// TestHostTermBoundsTheWritingAfterTheChild: what is held for the window when
// the child has ended is written for a bounded time, and an ending signal ends
// the writing at once. Either way the terminal is handed back and the caller
// is told.
func TestHostTermBoundsTheWritingAfterTheChild(t *testing.T) {
	for _, c := range []struct {
		name, mode string
		signal     os.Signal
		ended      string
	}{
		{"an ending signal", "held", syscall.SIGTERM, syscall.SIGTERM.String()},
		{"the bound", "held-bounded", nil, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := startOwnWindow(t, c.mode, "", "")
			child, seen := h.ready()
			h.childEnds(child)
			if c.signal != nil {
				if err := h.cmd.Process.Signal(c.signal); err != nil {
					t.Fatal(err)
				}
			}
			rep, got := h.handedBack()
			hostClean(t, rep)
			if rep.Code != 0 || rep.Ended != c.ended {
				t.Errorf("exit %d, ended by %q; want exit 0, ended by %q", rep.Code, rep.Ended, c.ended)
			}
			if !rep.Unfinished {
				t.Error("the caller was not told that the window did not take all it was owed")
			}
			if strings.Contains(string(seen)+string(got), "the last line") {
				t.Error("what was held was written all the same")
			}
		})
	}
}

// TestHostTermOpensAHandleOfItsOwnOnTheWindow: what abcd writes to the window
// goes through a handle that never waits, and the descriptor the shell shares
// is left as it was.
func TestHostTermOpensAHandleOfItsOwnOnTheWindow(t *testing.T) {
	p := ptytest.Open(t, 80, 24)
	fd, err := hostFd(p.Terminal)
	if err != nil {
		t.Fatal(err)
	}
	flags := func(fd int) uintptr {
		got, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFL, 0)
		if errno != 0 {
			t.Fatal(errno)
		}
		return got
	}
	was := flags(fd)
	own, ok := hostOwnWindow(fd)
	if !ok || own == fd {
		t.Fatalf("no handle of its own: %d, %v", own, ok)
	}
	defer func() { _ = syscall.Close(own) }()
	if flags(own)&syscall.O_NONBLOCK == 0 {
		t.Error("a write through abcd's handle may wait")
	}
	if flags(fd) != was {
		t.Errorf("the shared descriptor's flags went from %#x to %#x", was, flags(fd))
	}
	if _, err := syscall.Write(own, []byte("by a handle of its own")); err != nil {
		t.Fatal(err)
	}
	p.WaitFor(t, 0, "by a handle of its own", 20*time.Second)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if other, ok := hostOwnWindow(int(w.Fd())); ok {
		_ = syscall.Close(other)
		t.Error("a pipe was opened a second time as a window")
	}
}

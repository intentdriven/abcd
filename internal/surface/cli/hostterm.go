//go:build darwin || linux

package cli

// The host of a fenced session runs on a terminal of abcd's own, relayed to
// the person's (spc-2612261243535264, "The terminal"; step 4). The person's
// terminal stays with abcd, outside the fence: the child's three streams and
// its controlling terminal are a pseudo-terminal, so what it types into or
// reads from "its terminal" is never the person's.
//
// The relay is one loop on the calling goroutine, which alone writes to
// either terminal; beside it run a goroutine that hands signals over and one
// that waits for the child, both joined before runHostTerm returns. Whatever
// way out is taken, an error and a panic included, a deferred close ends the
// child's process group, puts back the modes it changed, reads off what the
// terminal has yet to answer and puts the person's terminal back. Where the
// window did not take all of that, or the answers did not all come, the caller
// is told, to say so once the terminal is its own again.
//
// The window. abcd writes to it through a handle of its own that never waits,
// so a window that stops reading holds up no signal and no bound, and the
// descriptor abcd shares with the shell is left as it was. Where the window
// cannot be opened again, the shared descriptor is written to in pieces small
// enough that one does not wait. What is held when the child ends is written
// for at most hostTermOutMost, and an ending signal ends that writing at once.
//
// Signalling. The child and its group are signalled by number only until the
// child is collected, and it is collected only after the last signal its group
// is owed, so the number is still its own.
//
// The answers. Every terminal answers the primary device attributes request,
// after all it was asked before. The relay ends with one, and counts those the
// child made, so only the answer to its own ends the wait. If that does not
// come in time the person is told, since what comes later is read by whatever
// reads next.
//
// Nothing in abcd calls the relay yet.
//
// Signals. Ctrl-C and every other key travel as bytes, and the child's own
// terminal makes the signal. A resize sets the child's terminal's size, which
// signals the child. An interrupt sent to abcd is passed on. A termination, a
// hang-up (a closed window included) or a quit is passed on and, if the child
// has not ended within hostTermGrace, the child's group is killed; the caller
// is told which it was and keeps running, to finish the session. A child that
// stops itself is continued, since no shell here could continue it. Two ways
// out cannot be caught: a kill of abcd, which leaves the person's terminal in
// raw mode and hangs up the child's, and a panic on another goroutine of the
// process.
//
// Raw mode is entered here and not through term.StartRaw, whose answer to a
// signal is to end this process by it, before the child has heard of it or
// its status has come back.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strconv"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/intentdriven/abcd/internal/term"
	xterm "golang.org/x/term"
)

var (
	// hostTermGrace is how long a child told to end has before it is killed.
	hostTermGrace = 5 * time.Second
	// hostTermAnswer bounds how long the person's terminal may be silent
	// while its answers are awaited, or take nothing of the reset, and
	// hostTermAnswerMost bounds either altogether.
	hostTermAnswer     = time.Second
	hostTermAnswerMost = 10 * time.Second
	// hostTermOutMost bounds the writing of what is held for the window when
	// the child has ended, and hostTermHeld is how many bytes are held for a
	// side that is not taking them before the other side stops being read.
	hostTermOutMost = time.Minute
	hostTermHeld    = 64 << 10
	// hostTermTick is called with each piece the window has taken. A test
	// panics from it.
	hostTermTick = func(written []byte) {}
	// hostTermKill sends every signal abcd sends the child. A test watches it.
	hostTermKill = syscall.Kill
	// hostOwnWindow opens the window a second time, for abcd's own writes. A
	// test makes it fail.
	hostOwnWindow = openHostWindow
)

const (
	// hostTermChunk is the most written to the window at once: less than the
	// room a terminal that reports itself writable has, so that a write to the
	// shared descriptor, where abcd has no handle of its own, does not wait.
	hostTermChunk = 512
	// hostTermDrain bounds how long an ended child's terminal is still read,
	// which a program that outlived it could write to for ever, and
	// hostTermIdle is the silence that ends the reading sooner. What has been
	// read is then written however slow the window, while it takes any.
	hostTermDrain = 500 * time.Millisecond
	hostTermIdle  = 50 * time.Millisecond
	// hostTermSettle is the silence after the terminal's last answer.
	hostTermSettle = 100 * time.Millisecond
)

// hostTermLate is what the person reads when the terminal is handed back with
// answers still to come.
const hostTermLate = "\r\nabcd: this terminal has not answered all it was asked. What it sends late may appear on the next command line: clear that line before you press Enter.\r\n"

// hostDeviceReply is a terminal's answer to the primary device attributes
// request.
var hostDeviceReply = regexp.MustCompile(`\x1b\[\?[0-9;]*c`)

// hostTermExit is how a session on abcd's own terminal ended.
type hostTermExit struct {
	// Status is the child's wait status.
	Status syscall.WaitStatus
	// Signal is the signal from outside that ended the session, or nil: a
	// termination, a quit, or a hang-up, which a closed window is too.
	Signal os.Signal
	// Unfinished is set where the window did not take all it was owed, what
	// turns off the modes the child left on among it.
	Unfinished bool
	// Unanswered is set where the terminal was handed back with answers still
	// to come.
	Unanswered bool
}

type hostRelay struct {
	person, window *os.File
	in, out        int // their descriptors
	own            int // abcd's own handle on the window, or -1
	orig           *xterm.State
	master         int
	slave          *os.File
	wake           [2]int // a pipe that interrupts the loop's wait
	sigs, got      chan os.Signal
	ended          chan syscall.WaitStatus
	wg             sync.WaitGroup
	filter         *hostTermFilter

	replies int    // answers to device attributes requests read so far
	heard   []byte // the end of what was read, where one may be half in

	pid int
	// mu is held over each signal to the child's group, and over the child's
	// collection, after which its number is no longer signalled.
	mu         sync.Mutex
	collected  bool
	exited     bool
	exit       hostTermExit
	killAt     time.Time
	drainBy    time.Time
	outBy      time.Time // when the writing of an ended child's output is given up
	lastOutput time.Time

	toChild, toWindow           []byte
	inGone, windowGone, ptyGone bool
	discard                     bool // the child's later output is read and thrown away
}

// runHostTerm runs cmd on a pseudo-terminal of abcd's own, relayed to the
// person's terminal (person, read) and window (window, written), and returns
// how it ended. cmd carries the program, its arguments, environment, folder
// and extra files; its streams and process attributes are set here, and it
// must have no context, whose end would be waited for by exec.Cmd.Wait, which
// is not called.
//
// A caller reads Unfinished and Unanswered on every return, one with an error
// included, and tells the person. Where the hand-back was unfinished its
// message begins with CAN (0x18), which cancels a half-sent sequence, and
// names `reset`, the command that puts a terminal back. What the caller prints
// before the session, the lists of what is open and closed among it, it makes
// available again afterwards or by a command.
func runHostTerm(cmd *exec.Cmd, person, window *os.File) (exit hostTermExit, err error) {
	if !term.IsTerminal(person) || !term.IsTerminal(window) {
		return hostTermExit{}, errors.New("the session runs on a terminal of abcd's own, and that needs standard input and standard output to be a terminal")
	}
	if cmd.Stdin != nil || cmd.Stdout != nil || cmd.Stderr != nil || cmd.SysProcAttr != nil || cmd.Cancel != nil {
		return hostTermExit{}, errors.New("the command to run on abcd's terminal already has streams, process attributes or a context")
	}
	r := &hostRelay{
		person: person, window: window,
		own: -1, master: -1, wake: [2]int{-1, -1},
		filter: newHostTermFilter(hostTermEightBit(os.Getenv)),
	}
	if r.in, err = hostFd(person); err != nil {
		return hostTermExit{}, err
	}
	if r.out, err = hostFd(window); err != nil {
		return hostTermExit{}, err
	}
	if fd, ok := hostOwnWindow(r.out); ok {
		r.own, r.out = fd, fd
	}
	// What close collects is returned too.
	defer func() {
		r.close()
		exit = r.exit
	}()
	if err := r.start(cmd); err != nil {
		return hostTermExit{}, err
	}
	return exit, r.relay()
}

// start opens abcd's terminal as a copy of the person's, puts the person's
// into raw mode and starts the child.
func (r *hostRelay) start(cmd *exec.Cmd) error {
	master, path, err := openHostPty()
	if err != nil {
		return fmt.Errorf("a terminal of abcd's own could not be opened: %w", err)
	}
	r.master = master
	if err := syscall.SetNonblock(master, true); err != nil {
		return err
	}
	slave, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("a terminal of abcd's own could not be opened: %w", err)
	}
	r.slave = os.NewFile(uintptr(slave), path)
	// The child finds its terminal set as the person's is, and of its size.
	was, err := xterm.GetState(r.in)
	if err == nil {
		err = xterm.Restore(slave, was)
	}
	if err != nil {
		return fmt.Errorf("the terminal's settings could not be copied: %w", err)
	}
	r.resize()

	syscall.ForkLock.RLock()
	err = syscall.Pipe(r.wake[:])
	if err == nil {
		syscall.CloseOnExec(r.wake[0])
		syscall.CloseOnExec(r.wake[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return err
	}
	for _, fd := range r.wake {
		if err := syscall.SetNonblock(fd, true); err != nil {
			return err
		}
	}

	// Watched before raw mode is entered, so no signal finds the terminal raw
	// and unwatched. One abcd was started ignoring stays ignored.
	r.sigs, r.got = make(chan os.Signal, 32), make(chan os.Signal, 32)
	watched := []os.Signal{syscall.SIGWINCH, syscall.SIGCONT}
	for _, s := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		if !signal.Ignored(s) {
			watched = append(watched, s)
		}
	}
	signal.Notify(r.sigs, watched...)
	// Ends when close has stopped the signals and closed sigs, and then closes
	// got, so close reads every signal that came.
	go func() {
		defer close(r.got)
		for s := range r.sigs {
			r.got <- s
			r.nudge()
		}
	}()

	if r.orig, err = xterm.MakeRaw(r.in); err != nil {
		return fmt.Errorf("raw mode: %w", err)
	}

	hostCloseOnExec()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = r.slave, r.slave, r.slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		return err
	}
	r.pid = cmd.Process.Pid
	_ = cmd.Process.Release()
	r.ended = make(chan syscall.WaitStatus, 1)
	r.wg.Add(1)
	go r.await(r.pid)
	return nil
}

// await waits for the child, continuing it when it stops itself. Once it has
// ended, what is left of its group goes with it, and only then is it collected.
func (r *hostRelay) await(pid int) {
	defer r.wg.Done()
	uncollected := false
	for {
		stopped, err := hostWaitUncollected(pid)
		if err == syscall.EINTR {
			continue
		}
		if err == nil && stopped {
			r.signalGroup(syscall.SIGCONT)
			continue
		}
		uncollected = err == nil
		break
	}
	// Where the wait failed there is no telling that the child is uncollected,
	// so nothing is signalled, and the child is waited for without the lock.
	if uncollected {
		r.mu.Lock()
		_ = hostTermKill(-pid, syscall.SIGKILL)
	}
	var ws syscall.WaitStatus
	for {
		if _, err := syscall.Wait4(pid, &ws, 0, nil); err != syscall.EINTR {
			break
		}
	}
	if !uncollected {
		r.mu.Lock()
	}
	r.collected = true
	r.mu.Unlock()
	r.ended <- ws
	r.nudge()
}

// gone reports whether the child has ended and been collected.
func (r *hostRelay) gone() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.collected
}

// signalGroup sends s to the child's group while the child is uncollected.
func (r *hostRelay) signalGroup(s syscall.Signal) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.collected {
		_ = hostTermKill(-r.pid, s)
	}
}

// hostWaitUncollected waits until the child pid has stopped or ended, and
// reports which, leaving an ended one to be collected: waitid(2) with WNOWAIT,
// on the request numbers of hostWaitOptions.
func hostWaitUncollected(pid int) (stopped bool, err error) {
	// A siginfo_t is at most 128 bytes, and its third word is the code, on
	// both systems.
	var info [32]int32
	const byPid, codeStopped = 1, 5
	_, _, errno := syscall.Syscall6(syscall.SYS_WAITID, byPid, uintptr(pid), uintptr(unsafe.Pointer(&info[0])), hostWaitOptions, 0, 0)
	if errno != 0 {
		return false, errno
	}
	return info[2] == codeStopped, nil
}

func (r *hostRelay) nudge() { _, _ = syscall.Write(r.wake[1], []byte{0}) }

// relay carries bytes and signals until the child has ended and its last
// output is in the window.
func (r *hostRelay) relay() error {
	buf := make([]byte, 32<<10)
	for {
		now := time.Now()
		if r.exited {
			if now.After(r.drainBy) {
				r.ptyGone = true
			}
			if len(r.toWindow) > 0 && now.After(r.outBy) {
				// What is not written now never is, so what it undid is
				// undone by the reset instead.
				r.toWindow, r.exit.Unfinished = nil, true
				r.filter.modes.dropped()
				return nil
			}
			quiet := now.Sub(r.lastOutput)
			if len(r.toWindow) == 0 && (r.ptyGone || quiet >= hostTermIdle) || quiet > hostTermGrace {
				return nil
			}
		}
		if !r.killAt.IsZero() && now.After(r.killAt) {
			r.killAt = time.Time{}
			r.signalGroup(syscall.SIGKILL)
			// A killed child ends only once its output is read, so it is read
			// on whatever the window takes. What is already held still goes
			// to the window, which is handed back as after any other end.
			r.discard = true
		}

		reads, writes := []int{r.wake[0]}, []int{}
		if !r.exited && !r.inGone && len(r.toChild) < hostTermHeld {
			reads = append(reads, r.in)
		}
		if !r.ptyGone && (r.discard || len(r.toWindow) < hostTermHeld) {
			reads = append(reads, r.master)
		}
		if !r.exited && len(r.toChild) > 0 {
			writes = append(writes, r.master)
		}
		if len(r.toWindow) > 0 {
			writes = append(writes, r.out)
		}
		wait := time.Duration(-1)
		if r.exited || !r.killAt.IsZero() {
			wait = 10 * time.Millisecond
		}
		readable, writable, err := hostSelect(reads, writes, wait)
		if err != nil {
			return fmt.Errorf("relaying the terminal: %w", err)
		}

		if readable(r.wake[0]) {
			for {
				if n, _ := syscall.Read(r.wake[0], buf); n <= 0 {
					break
				}
			}
		}
		for pending := true; pending; {
			select {
			case s := <-r.got:
				r.signalled(s)
			case ws := <-r.ended:
				r.exited, r.exit.Status, r.killAt = true, ws, time.Time{}
				r.drainBy, r.lastOutput = time.Now().Add(hostTermDrain), time.Now()
				if r.outBy.IsZero() {
					r.outBy = time.Now().Add(hostTermOutMost)
				}
			default:
				pending = false
			}
		}

		if readable(r.master) {
			n, err := syscall.Read(r.master, buf)
			switch {
			case n > 0 && r.discard:
			case n > 0:
				r.lastOutput = time.Now()
				if passed := r.filter.filter(buf[:n]); !r.windowGone {
					r.toWindow = append(r.toWindow, passed...)
				}
			case !hostAgain(err):
				r.ptyGone = true
			}
		}
		if readable(r.in) {
			n, err := syscall.Read(r.in, buf)
			switch {
			case n > 0:
				r.hear(buf[:n])
				r.toChild = append(r.toChild, buf[:n]...)
			case !hostAgain(err):
				r.inGone = true
				r.terminate(syscall.SIGHUP)
			}
		}
		if len(r.toChild) > 0 && writable(r.master) {
			n, err := syscall.Write(r.master, r.toChild)
			switch {
			case n > 0:
				r.toChild = r.toChild[n:]
			case hostAgain(err):
				time.Sleep(time.Millisecond) // reported ready, taking nothing
			default:
				r.toChild = nil
			}
		}
		if len(r.toWindow) > 0 && writable(r.out) {
			n, err := syscall.Write(r.out, r.toWindow[:min(len(r.toWindow), hostTermChunk)])
			switch {
			case n > 0:
				r.lastOutput = time.Now()
				written := r.toWindow[:n]
				r.toWindow = r.toWindow[n:]
				hostTermTick(written)
			case hostAgain(err):
				time.Sleep(time.Millisecond) // reported ready, taking nothing
			default:
				r.windowGone, r.toWindow = true, nil
				r.terminate(syscall.SIGHUP)
			}
		}
	}
}

func (r *hostRelay) signalled(s os.Signal) {
	switch s {
	case syscall.SIGWINCH:
		r.resize()
	case syscall.SIGCONT: // whatever stopped abcd may have left the terminal cooked
		_, _ = xterm.MakeRaw(r.in)
		r.resize()
	case syscall.SIGINT:
		r.signalGroup(syscall.SIGINT)
	default:
		r.terminate(s.(syscall.Signal))
	}
}

// terminate passes an ending signal to the child and starts its grace. Where
// the child has already ended, it ends the writing of what the child left.
func (r *hostRelay) terminate(s syscall.Signal) {
	r.ending(s)
	if r.gone() {
		r.outBy = time.Now()
		return
	}
	if r.killAt.IsZero() && !r.discard {
		r.killAt = time.Now().Add(hostTermGrace)
	}
	r.signalGroup(s)
}

// ending records s for the caller, where it is a signal that ends the session,
// whether or not the child is still there to be told.
func (r *hostRelay) ending(s os.Signal) {
	switch s {
	case syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT:
		if r.exit.Signal == nil {
			r.exit.Signal = s
		}
	}
}

// hear counts the terminal's answers to device attributes requests in what was
// read from it.
func (r *hostRelay) hear(p []byte) {
	r.heard = append(r.heard, p...)
	found := hostDeviceReply.FindAllIndex(r.heard, -1)
	r.replies += len(found)
	if len(found) > 0 {
		r.heard = r.heard[found[len(found)-1][1]:]
	}
	r.heard = append(r.heard[:0], r.heard[max(0, len(r.heard)-64):]...)
}

// resize gives the child's terminal the window's size; the system then
// signals the child.
func (r *hostRelay) resize() {
	var size struct{ row, col, x, y uint16 }
	if hostIoctl(r.out, syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size))) == nil {
		_ = hostIoctl(r.master, syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size)))
	}
}

// close ends the relay, however far it got. The signals stay watched until
// the person's terminal is back.
func (r *hostRelay) close() {
	if r.pid > 0 && !r.exited {
		r.signalGroup(syscall.SIGKILL)
	}
	// Closing both ends takes the terminal from whatever still holds it, and
	// lets a child ending with unread output end.
	if r.master >= 0 {
		_ = syscall.Close(r.master)
	}
	if r.slave != nil {
		_ = r.slave.Close()
	}
	if r.pid > 0 && !r.exited {
		r.exit.Status, r.exited = <-r.ended, true
	}
	if r.orig != nil {
		if r.pid > 0 {
			r.handBack()
		}
		_ = xterm.Restore(r.in, r.orig)
		if r.pid > 0 {
			_ = term.DiscardInput(r.person)
		}
	}
	if r.sigs != nil {
		signal.Stop(r.sigs) // what came before this is in sigs when it returns
		close(r.sigs)
		for s := range r.got {
			r.ending(s)
		}
	}
	r.wg.Wait()
	for _, fd := range []int{r.wake[0], r.wake[1], r.own} {
		if fd >= 0 {
			_ = syscall.Close(fd)
		}
	}
}

// handBack puts back what the child changed and reads off what the terminal
// has yet to answer, while it is still raw, so no answer is echoed or left for
// the shell to read. What did not happen is noted for the caller.
func (r *hostRelay) handBack() {
	if r.windowGone {
		r.exit.Unfinished = true
		return
	}
	// What is still held goes first: its modes were noted as it was read.
	if !r.put(append(append(r.toWindow, r.filter.reset()...), "\x1b[c"...)) {
		r.exit.Unfinished = true
	}
	if r.inGone {
		return
	}
	buf := make([]byte, 4096)
	last := time.Now()
	most := last.Add(hostTermAnswerMost)
	answered := false
	for {
		answered = r.replies > r.filter.modes.asked
		until := last.Add(hostTermAnswer)
		if answered {
			until = last.Add(hostTermSettle)
		}
		wait := min(time.Until(until), time.Until(most))
		if wait <= 0 {
			break
		}
		readable, _, err := hostSelect([]int{r.in}, nil, wait)
		if err != nil {
			break
		}
		if !readable(r.in) {
			continue
		}
		n, err := syscall.Read(r.in, buf)
		if n > 0 {
			r.hear(buf[:n])
			last = time.Now()
		} else if !hostAgain(err) {
			break
		}
	}
	if !answered {
		r.exit.Unanswered = true
		r.put([]byte(hostTermLate))
	}
	_ = term.DiscardInput(r.person)
}

// put writes msg to the window, giving up on one that takes nothing, and
// reports whether the window took all of it.
func (r *hostRelay) put(msg []byte) bool {
	last := time.Now()
	most := last.Add(hostTermAnswerMost)
	for len(msg) > 0 {
		wait := min(time.Until(last.Add(hostTermAnswer)), time.Until(most))
		if wait <= 0 {
			return false
		}
		_, writable, err := hostSelect(nil, []int{r.out}, wait)
		if err != nil {
			return false
		}
		if !writable(r.out) {
			continue
		}
		n, err := syscall.Write(r.out, msg[:min(len(msg), hostTermChunk)])
		if n > 0 {
			msg, last = msg[n:], time.Now()
		} else if !hostAgain(err) {
			return false
		} else {
			time.Sleep(time.Millisecond) // reported ready, taking nothing
		}
	}
	return true
}

// openHostWindow opens the terminal behind the descriptor fd a second time, to
// be written without waiting. Whether a descriptor waits is a property of the
// open terminal, which the shell shares, so abcd needs an open of its own.
func openHostWindow(fd int) (int, bool) {
	var was, is syscall.Stat_t
	if syscall.Fstat(fd, &was) != nil || was.Mode&syscall.S_IFMT != syscall.S_IFCHR {
		return -1, false
	}
	path, err := hostTtyPath(fd)
	if err != nil {
		return -1, false
	}
	own, err := syscall.Open(path, syscall.O_WRONLY|syscall.O_NOCTTY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, false
	}
	// The name may since have gone to another terminal.
	if syscall.Fstat(own, &is) != nil || is.Rdev != was.Rdev {
		_ = syscall.Close(own)
		return -1, false
	}
	return own, true
}

// hostAgain reports whether a read or write came to nothing for now only.
func hostAgain(err error) bool {
	return errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EINTR)
}

// hostFd is f's descriptor, reached so that the file keeps its blocking mode.
func hostFd(f *os.File) (int, error) {
	rc, err := f.SyscallConn()
	if err != nil {
		return -1, err
	}
	fd := -1
	err = rc.Control(func(d uintptr) { fd = int(d) })
	return fd, err
}

// hostCloseOnExec marks every descriptor above standard error to close on
// exec, so none abcd was handed (a shell's own hold on the person's terminal
// among them) reaches the child. A command's extra files are passed all the
// same.
func hostCloseOnExec() {
	d, err := os.Open("/dev/fd")
	var names []string
	if err == nil {
		names, err = d.Readdirnames(-1)
		_ = d.Close()
	}
	if err != nil {
		for fd := 3; fd < 1024; fd++ {
			syscall.CloseOnExec(fd)
		}
		return
	}
	for _, n := range names {
		if fd, err := strconv.Atoi(n); err == nil && fd > 2 {
			syscall.CloseOnExec(fd)
		}
	}
}

// hostSelect waits until a descriptor of reads can be read or one of writes
// written, or wait has passed (a negative wait: no bound), and returns what is
// ready. A signal interrupting it answers nothing ready.
func hostSelect(reads, writes []int, wait time.Duration) (readable, writable func(int) bool, err error) {
	var r, w syscall.FdSet
	bits := int(unsafe.Sizeof(r.Bits[0])) * 8
	highest := 0
	set := func(s *syscall.FdSet, fds []int) error {
		for _, fd := range fds {
			if fd < 0 || fd/bits >= len(s.Bits) {
				return fmt.Errorf("descriptor %d cannot be waited on", fd)
			}
			s.Bits[fd/bits] |= 1 << (uint(fd) % uint(bits))
			highest = max(highest, fd)
		}
		return nil
	}
	if err := errors.Join(set(&r, reads), set(&w, writes)); err != nil {
		return nil, nil, err
	}
	var tv *syscall.Timeval
	if wait >= 0 {
		t := syscall.NsecToTimeval(wait.Nanoseconds())
		tv = &t
	}
	if err := sysSelect(highest+1, &r, &w, tv); err != nil {
		if !errors.Is(err, syscall.EINTR) {
			return nil, nil, err
		}
		r, w = syscall.FdSet{}, syscall.FdSet{}
	}
	in := func(s *syscall.FdSet) func(int) bool {
		return func(fd int) bool {
			return fd >= 0 && fd/bits < len(s.Bits) && s.Bits[fd/bits]&(1<<(uint(fd)%uint(bits))) != 0
		}
	}
	return in(&r), in(&w), nil
}

// hostIoctl makes one terminal request on fd.
func hostIoctl(fd int, req, arg uintptr) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, arg); errno != 0 {
		return errno
	}
	return nil
}

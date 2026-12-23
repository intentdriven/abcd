package matrix

// localserver.go holds the one local inference server a launch serves its
// local cells from (decision 12, spc-2610161949559050 steps 3 and 12,
// acceptance criterion 18): one at a time across the run's local cells,
// started as one owned process group and stopped as one when its cells end,
// through the handle the launch holds and never by a pattern. The machine
// serves one local model at a time (the intent's scope conditions), so a
// second cell's server waits for the first's to stop rather than start beside
// it.
//
// The trust boundary: the server is a long-lived process abcd starts on this
// machine, so what it runs is named by the person alone, in their machine
// layer's runner.local_servers (runner.Config.LocalServer), never by the
// run's declaration or the repository, and it is started only under the core
// cap the person consented to.
//
//   - The group is led by abcd's supervisor (procgroup.SuperviseArgs), which
//     runs the server in its own foreground and ends the group whole from inside
//     once abcd's end of a pipe closes: when stop closes it, and when abcd is
//     gone however it ended, so a server never outlives the launch that started
//     it. Its backstop is past the longest the copies it serves can take
//     (serverBackstop). What the server leaves of its group once it ends by
//     itself is killed as it is seen to end, before its leader is reaped
//     (procgroup.AwaitExit; on a system with no such wait, after). The group is written to the run's
//     records while it lives (groups.go).
//   - abcd signals by number only when the watcher did not end the group
//     within serverGrace, and then only while the group's leader is
//     unreaped and still leads its own group, so a reused pid is never
//     signalled.
//   - The server is not started where something already answers at its
//     address, since that would serve the cell from a server abcd did not
//     start; it is waited for, within serverReadyWait, until its address
//     answers, and a server that ends first, or never answers, is the run's
//     error and never a copy's failure. Its readiness is asked of its address
//     on this machine alone, through no proxy and following no redirect, and
//     counts only while the started command still runs, through a short
//     settling time after it first answers. A later copy of the cell runs only
//     while that server still runs.
//   - What the server writes on its error stream is kept, its tail bounded,
//     and a start that fails says it, sealed by the repository's secret
//     scanner and made inert for a terminal.
//   - A process that leaves the group by setsid is out of every kill's reach,
//     as a hidden test's is (dcn-2611251934117439), so a command that
//     daemonises is not one abcd can stop.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// serverGrace bounds the wait for a stopped server's group to end, and for
// its address to stop answering once it has.
const serverGrace = 5 * time.Second

// serverReadyWait bounds the wait for a started server to answer at its
// address: long enough for a large model to load.
const serverReadyWait = 10 * time.Minute

// serverPoll is the pause between two asks of a starting server's address.
const serverPoll = 200 * time.Millisecond

// serverSettle is how long a started server must go on running once its
// address first answers before it is taken as ready.
const serverSettle = 2 * time.Second

// maxServerWords bounds the tail of the server's error stream kept, and what
// of it a refusal says.
const (
	maxServerWords = 16 << 10
	maxServerSaid  = 1 << 10
)

// tailBuffer keeps the last limit bytes written to it.
type tailBuffer struct {
	mu    sync.Mutex
	limit int
	buf   []byte
	// cut says bytes were dropped from the front.
	cut bool
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	if over := len(b.buf) - b.limit; over > 0 {
		b.buf = append(b.buf[:0], b.buf[over:]...)
		b.cut = true
	}
	return len(p), nil
}

// tail is what the buffer holds, from its first whole word where it dropped
// bytes from the front.
func (b *tailBuffer) tail() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := string(b.buf)
	if !b.cut {
		return s
	}
	i := strings.IndexFunc(s, unicode.IsSpace)
	if i < 0 {
		return ""
	}
	return s[i:]
}

// lines is what the buffer holds, from its first whole line where it dropped
// bytes from the front: a line cut in two is not screened as a whole one.
func (b *tailBuffer) lines() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.cut {
		return b.buf
	}
	_, rest, _ := bytes.Cut(b.buf, []byte("\n"))
	return rest
}

// serverCopyMargin is what a server's backstop allows for each copy it serves
// beside the time its runner may run: its checks, its hidden tests and the
// waits between its tries.
const serverCopyMargin = maxHiddenDeadline + time.Hour

// serverBackstop is when a cell's server is ended with no word from abcd: past
// the longest the copies copies it serves can take, each tried as often as an
// outage lets it be, at limit a try, or the longest any runner may run where
// limit is 0. It is far past any launch's end, which stops the server itself; a
// launch that is gone ends it at once, by its pipe.
func serverBackstop(copies int, limit time.Duration) time.Duration {
	if limit <= 0 {
		limit = runner.MaxTimeout
	}
	return serverReadyWait + time.Duration(max(1, copies))*(outageTries*runner.LongestRun(limit)+serverCopyMargin)
}

// LoadCapEnv names the variable a local server's command finds the run's
// consented core cap in, so the person's command can hold the server's
// threads to it.
const LoadCapEnv = "ABCD_MATRIX_LOAD_CAP"

// serverSpec is how one cell's server is started: the command the person's
// machine layer names, the base URL it answers at ("" for a server no
// address is asked of), what its environment adds, its working folder, and
// the checkout whose secret scanner seals what it writes.
type serverSpec struct {
	argv     []string
	base     string
	env      []string
	dir      string
	scanRoot string
	// backstop is when the server's group ends with no word from abcd; 0 is one
	// copy's longest (serverBackstop).
	backstop time.Duration
}

// localServer is the launch's one local inference server. The zero value
// serves nothing.
type localServer struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	cell string
	base string
	// alive is abcd's end of the pipe the group's watcher reads: closing it
	// ends the group.
	alive *os.File
	done  chan struct{}
	// words is the tail of what the server wrote on its error stream, read
	// from wordsIn until drained closes.
	words   *tailBuffer
	wordsIn *os.File
	drained chan struct{}
}

// start starts spec as the server for cell, leading its own process group,
// and returns once it answers at its address, unless that cell's server
// already runs. A server running for another cell refuses it: one local
// server serves at a time. A server that ended by itself frees the slot.
func (s *localServer) start(ctx context.Context, cell string, spec serverSpec) error {
	if len(spec.argv) == 0 || spec.argv[0] == "" {
		return errors.New("a local server needs the command that serves the cell's model")
	}
	addr := ""
	if spec.base != "" {
		var err error
		if addr, err = serverAddr(spec.base); err != nil {
			return fmt.Errorf("the local server for cell %s: %w", cell, err)
		}
	}
	s.mu.Lock()
	if s.runningLocked() {
		running := s.cell
		s.mu.Unlock()
		if running == cell {
			return nil
		}
		return fmt.Errorf("the local server for cell %s is still running, and one local server serves at a time; "+
			"it is stopped when that cell's copies end, before cell %s's starts", running, cell)
	}
	if addr != "" && answers(addr) {
		s.mu.Unlock()
		return fmt.Errorf("something already answers at %s, where the local server for cell %s would serve; "+
			"abcd starts a cell's server only where no other serves, so stop that one, or name no runner.local_servers command for this model", addr, cell)
	}
	if spec.backstop <= 0 {
		spec.backstop = serverBackstop(1, 0)
	}
	args, err := procgroup.SuperviseArgs("abcd-local-server", spec.argv[0], spec.argv[1:], spec.backstop)
	if err != nil {
		s.mu.Unlock()
		return fmt.Errorf("the local server for cell %s: %w", cell, err)
	}
	lr, alive, err := os.Pipe()
	if err != nil {
		s.mu.Unlock()
		return err
	}
	cmd := exec.Command(procgroup.SuperviseShell, args...)
	cmd.Dir = spec.dir
	cmd.Env = append(os.Environ(), spec.env...)
	cmd.ExtraFiles = []*os.File{lr}
	// The error stream is a pipe abcd made and reads itself, so the
	// server's end is seen the moment its leader is reaped, whatever else
	// holds the stream.
	wordsIn, wordsOut, err := os.Pipe()
	if err != nil {
		_ = lr.Close()
		_ = alive.Close()
		s.mu.Unlock()
		return err
	}
	cmd.Stderr = wordsOut
	procgroup.Lead(cmd)
	forked := time.Now()
	if err := cmd.Start(); err != nil {
		_ = lr.Close()
		_ = alive.Close()
		_ = wordsIn.Close()
		_ = wordsOut.Close()
		s.mu.Unlock()
		return fmt.Errorf("the local server for cell %s did not start: %w", cell, err)
	}
	_ = lr.Close()
	_ = wordsOut.Close()
	words := &tailBuffer{limit: maxServerWords}
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		_, _ = io.Copy(words, wordsIn)
	}()
	recorded, unrecorded := procgroup.Record(ctx, cmd.Process.Pid, forked)
	done := make(chan struct{})
	go func() {
		// What a server that ended by itself left of its group, the
		// supervisor's watchers among them, ends with it, before the
		// leader is reaped, so the group's id is still its own.
		if procgroup.AwaitExit(cmd) == nil {
			procgroup.KillLeft(cmd)
			_ = cmd.Wait()
		} else {
			// No wait that leaves the leader unreaped here: the group is
			// signalled after the reap, as before.
			_ = cmd.Wait()
			procgroup.KillLeft(cmd)
		}
		recorded()
		close(done)
	}()
	s.cmd, s.cell, s.base, s.alive, s.done = cmd, cell, spec.base, alive, done
	s.words, s.wordsIn, s.drained = words, wordsIn, drained
	s.mu.Unlock()
	if unrecorded != nil {
		return errors.Join(fmt.Errorf("the local server for cell %s is not run: %w", cell, unrecorded), s.stop())
	}
	if spec.base == "" {
		return nil
	}
	if err := awaitServer(ctx, done, spec.base); err != nil {
		if ended(done, 0) {
			// What the group wrote as it ended is read first, within a bound.
			ended(drained, time.Second)
			if said := serverSaid(spec.scanRoot, words.tail()); said != "" {
				err = fmt.Errorf("%w; it wrote: %s", err, said)
			}
		}
		return errors.Join(fmt.Errorf("the local server for cell %s: %w", cell, err), s.stop())
	}
	return nil
}

// serverSaid is the last of what a server wrote on its error stream made fit
// to show: the whole of it sealed by scanRoot's secret scanner (described,
// never echoed, where the scanner cannot run) and made one inert line, and
// only then cut to its last maxServerSaid bytes.
func serverSaid(scanRoot, words string) string {
	words = strings.TrimSpace(strings.ToValidUTF8(words, "?"))
	if words == "" {
		return ""
	}
	said := termsafe.SanitizeLine(scanner.RedactRefusal(scanRoot, words))
	if len(said) <= maxServerSaid {
		return said
	}
	const lead = "…"
	cut := len(said) - (maxServerSaid - len(lead))
	for cut < len(said) && !utf8.RuneStart(said[cut]) {
		cut++
	}
	return lead + said[cut:]
}

// serving names the cell the running server serves, "" when none runs.
func (s *localServer) serving() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.runningLocked() {
		return ""
	}
	return s.cell
}

// stop stops the running server's whole process group and waits for it to be
// reaped and its address to stop answering; with none running it does
// nothing.
func (s *localServer) stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd == nil {
		return nil
	}
	defer s.clearLocked()
	// The watcher ends the group from inside it.
	_ = s.alive.Close()
	if !ended(s.done, serverGrace) {
		// The watcher is gone. The group is killed through the leader's
		// pid only while the leader is unreaped and still leads its group.
		pid := s.cmd.Process.Pid
		if pgid, err := syscall.Getpgid(pid); err == nil && pgid == pid && !ended(s.done, 0) {
			_ = procgroup.Kill(s.cmd)
		}
		if !ended(s.done, serverGrace) {
			return fmt.Errorf("the local server for cell %s did not end after its group was killed", s.cell)
		}
	}
	if s.base != "" {
		if addr, err := serverAddr(s.base); err == nil {
			deadline := time.Now().Add(serverGrace)
			for answers(addr) {
				if time.Now().After(deadline) {
					return fmt.Errorf("the local server for cell %s ended and something still answers at %s", s.cell, addr)
				}
				time.Sleep(serverPoll)
			}
		}
	}
	return nil
}

// runningLocked reports whether a server runs, freeing the slot of one that
// ended by itself. The caller holds s.mu.
func (s *localServer) runningLocked() bool {
	if s.cmd == nil {
		return false
	}
	if ended(s.done, 0) {
		_ = s.alive.Close()
		s.clearLocked()
		return false
	}
	return true
}

func (s *localServer) clearLocked() {
	// Closing abcd's end of the error stream ends its reader, whatever else
	// still holds the stream.
	if s.wordsIn != nil {
		_ = s.wordsIn.Close()
	}
	s.cmd, s.cell, s.base, s.alive, s.done = nil, "", "", nil, nil
	s.words, s.wordsIn, s.drained = nil, nil, nil
}

// ended reports whether done closes within wait.
func ended(done <-chan struct{}, wait time.Duration) bool {
	if wait <= 0 {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-done:
		return true
	case <-t.C:
		return false
	}
}

// serverAddr is the host and port base, a base URL on this machine, is
// reached at; a base URL elsewhere is refused.
func serverAddr(base string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || !openaiapi.IsLocal(base) {
		return "", fmt.Errorf("its base URL is not on this machine, and a local server is asked for nowhere else")
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	return net.JoinHostPort(u.Hostname(), port), nil
}

// answers reports whether something accepts a connection at addr.
func answers(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

// readyClient asks a starting server whether it answers: on this machine
// alone, through no proxy, following no redirect.
var readyClient = &http.Client{
	Timeout:   2 * time.Second,
	Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// errServerEnded is a started server that ended before it was ready.
var errServerEnded = errors.New("it ended before it answered at its address")

// awaitServer waits, within serverReadyWait, until the server at base answers
// its model listing with any status but a server error, which a runtime
// answers while it loads its model. A server that ends first, or ctx ending,
// stops the wait.
func awaitServer(ctx context.Context, done <-chan struct{}, base string) error {
	listing := strings.TrimRight(base, "/") + "/models"
	ctx, cancel := context.WithTimeout(ctx, serverReadyWait)
	defer cancel()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, listing, nil)
		if err != nil {
			return err
		}
		if ended(done, 0) {
			return errServerEnded
		}
		if resp, err := readyClient.Do(req); err == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
			_ = resp.Body.Close()
			if resp.StatusCode < http.StatusInternalServerError {
				// The answer is the started server's only while it runs,
				// and it must go on running a while after.
				select {
				case <-done:
					return errServerEnded
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(serverSettle):
				}
				if ended(done, 0) {
					return errServerEnded
				}
				return nil
			}
		}
		select {
		case <-done:
			return errServerEnded
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return fmt.Errorf("it did not answer at its address within %s", serverReadyWait)
			}
			return ctx.Err()
		case <-time.After(serverPoll):
		}
	}
}

// localSlot is a launch's hold on its one local server across its local
// cells: a local cell's copy runs while the slot is its cell's, and another
// cell's copy waits until those have ended and the server is stopped. The local
// lane asks for one copy at a time (lanes.go); the slot itself keeps only the
// cells apart. A local cell the machine names no server command for
// holds the slot all the same and starts nothing, its model served by
// whatever the person runs, so the cells still load one local model at a
// time.
type localSlot struct {
	mu     sync.Mutex
	server localServer
	cell   string
	// served says a server was started for cell, which its later copies
	// need running.
	served  bool
	running int
	// stopErr is a server's stop that failed: the slot is held by it, so no
	// other server starts beside what is left of that one.
	stopErr error
	// left is each local cell's copies the launch has yet to end.
	left    map[string]int
	changed chan struct{}
	loadCap *int
	cores   int
	// spec is a local cell's server, nil where the machine names none.
	spec func(CellPin) (*serverSpec, error)
}

// newLocalSlot is the slot for a launch whose run consented to loadCap cores
// on a machine of cores, making the copies of the local cells pins names.
func newLocalSlot(loadCap *int, cores int, pins []CellPin, spec func(CellPin) (*serverSpec, error)) *localSlot {
	l := &localSlot{left: map[string]int{}, changed: make(chan struct{}), loadCap: loadCap, cores: cores, spec: spec}
	for _, p := range pins {
		if p.Source == SourceLocal {
			l.left[p.Cell]++
		}
	}
	return l
}

// errSlotStopped is an acquire that started nothing because the launch had
// stopped while it waited.
var errSlotStopped = errors.New("the launch stopped before the copy's turn came")

// acquire holds the slot for one copy of pin's cell, starting the cell's
// server where none serves it, and returns the release the copy calls once it
// has ended. A cell that is not local holds nothing. It waits while another
// cell's copies run, and refuses, starting nothing, a run that consented to
// no load cap or one not below this machine's cores, a copy of a cell whose
// server has ended, and every copy once a server's stop has failed. stopped,
// where it is not nil, is asked before a server is started: one that reports
// the launch stopped makes acquire return errSlotStopped, starting nothing.
func (l *localSlot) acquire(ctx context.Context, pin CellPin, stopped func() bool) (func() error, error) {
	if pin.Source != SourceLocal {
		return func() error { return nil }, nil
	}
	if l.loadCap == nil {
		return nil, fmt.Errorf("cell %s runs locally and the run records no load cap the person consented to, "+
			"so no local server starts; start a new run whose declaration names a load_cap", pin.Cell)
	}
	if *l.loadCap >= l.cores {
		return nil, fmt.Errorf("cell %s runs locally and the run's load cap of %d is not below this machine's %d cores, "+
			"so no local server starts; start a new run of the declaration on this machine", pin.Cell, *l.loadCap, l.cores)
	}
	for {
		l.mu.Lock()
		switch {
		case l.stopErr != nil:
			err := l.stopErr
			l.mu.Unlock()
			return nil, fmt.Errorf("an earlier local server could not be stopped, so no other local cell's copy runs: %w", err)
		case l.cell == pin.Cell:
			if l.served && l.server.serving() != pin.Cell {
				l.mu.Unlock()
				return nil, fmt.Errorf("the local server for cell %s ended while the cell's copies ran, "+
					"so no further copy of it runs", pin.Cell)
			}
			l.running++
			l.mu.Unlock()
			return l.releaser(pin.Cell), nil
		case l.cell == "":
			if stopped != nil && stopped() {
				l.mu.Unlock()
				return nil, errSlotStopped
			}
			served, err := l.startLocked(ctx, pin)
			if err != nil {
				l.mu.Unlock()
				return nil, err
			}
			l.cell, l.served, l.running = pin.Cell, served, 1
			l.mu.Unlock()
			return l.releaser(pin.Cell), nil
		case l.running == 0:
			// The other cell's copies have ended: its server stops first.
			if err := l.stopLocked(); err != nil {
				l.mu.Unlock()
				return nil, err
			}
			l.mu.Unlock()
			continue
		}
		changed := l.changed
		l.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// startLocked starts pin's cell's server, where the machine names one, and
// reports whether it started one. The caller holds l.mu.
func (l *localSlot) startLocked(ctx context.Context, pin CellPin) (bool, error) {
	spec, err := l.spec(pin)
	if err != nil || spec == nil {
		return false, err
	}
	run := *spec
	run.env = append(slices.Clone(spec.env), LoadCapEnv+"="+strconv.Itoa(*l.loadCap))
	return true, l.server.start(ctx, pin.Cell, run)
}

// stopLocked stops the server and frees the slot; a stop that fails holds
// the slot instead (stopErr). The caller holds l.mu.
func (l *localSlot) stopLocked() error {
	if err := l.server.stop(); err != nil {
		l.stopErr = err
		l.broadcastLocked()
		return err
	}
	l.cell, l.served, l.running = "", false, 0
	l.broadcastLocked()
	return nil
}

func (l *localSlot) broadcastLocked() {
	close(l.changed)
	l.changed = make(chan struct{})
}

// releaser is the release of one copy of cell: once the cell's last copy in
// the launch has ended its server is stopped.
func (l *localSlot) releaser(cell string) func() error {
	var once sync.Once
	return func() error {
		var err error
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.running--
			l.left[cell]--
			if l.running == 0 && l.left[cell] <= 0 {
				err = l.stopLocked()
				return
			}
			l.broadcastLocked()
		})
		return err
	}
}

// skip counts a copy of pin's cell the launch will not make, so the cell's
// server is not kept for it.
func (l *localSlot) skip(pin CellPin) error {
	if pin.Source != SourceLocal {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.left[pin.Cell]--
	if l.cell == pin.Cell && l.running == 0 && l.left[pin.Cell] <= 0 {
		return l.stopLocked()
	}
	return nil
}

// close stops whatever server still runs, however the launch ended.
func (l *localSlot) close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.stopLocked()
}

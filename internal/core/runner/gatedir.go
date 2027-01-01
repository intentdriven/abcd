package runner

// gatedir.go is the gate directory of a command that cannot judge the load gate
// itself (spc-2610161751056096, step 16): inside a fence a waiter sees the
// fence's view of the machine and cannot write its hold, so it asks through
// this directory and whoever started the command answers from outside.
//
//	<dir>/ask/<id>.part        a request while it is written (PutGateRequest)
//	<dir>/ask/<id>.request     the waiter's closed request (GateRequest)
//	<dir>/ask/<id>.done        written when its command has ended
//	<dir>/answer/<id>/         the answer, which a fenced command may only read
//	<dir>/answer/closed.json   written once the command has asked too often
//	<dir>/order/<id>/          abcd's order to its outer waiter, which a fenced
//	                           command may neither read nor write
//
// GateServer serves it. For each request it starts `abcd implement load --gate
// <dir>/order/<id>`, the outer waiter, which stands in the queue as itself,
// with its own start, and holds in its own name. From its view of the machine
// it leaves out the processes of the launch it serves, which it knows from
// what abcd started (the launch's process, its descendants and its group,
// checked by start time) and from nothing the command writes or says of
// itself.
//
// A request is its writer's alone: the asking waiter's arguments name it, so
// the end of another asker ends neither it nor the place it was given. One
// that ends before it was answered is answered as shut.
//
// One case takes no place of its own: a request whose asking waiter descends
// from one already answered open, at a gate that answer's outer waiter holds.
// That run is part of the work the launch holds the place for, as a nested
// waiter is outside a fence, so its outer waiter is no waiter in the process
// table and takes no hold.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// GateDirEnv names the gate directory to the command it was made for.
const GateDirEnv = "ABCD_STAGE_GATE"

// The gates a request may name, as implement's GateTests, GateRace and
// GateNarrow spell them.
const (
	gateTests  = "tests"
	gateRace   = "race"
	gateNarrow = "narrow"
)

const (
	gateAskDir     = fence.GateAsk
	gateAnswerDir  = fence.GateAnswer
	gateOrderDir   = fence.GateOrders
	gateOrderFile  = "order.json"
	gateAnswerFile = "answer.json"
	gateClosedFile = "closed.json"
	// gateReleasePrefix starts the folder of an order a release is given in.
	gateReleasePrefix = "release-"
	gateMaxBytes      = 64 << 10
	gateSchema        = 1

	// MaxGateTimeout bounds the timeout a request may carry.
	MaxGateTimeout = 24 * time.Hour
	// maxGateRequests bounds the requests one command is answered for, and
	// maxGateHeld how many outer waiters it may have at once (a preflight's
	// whole run and its race stage, and room to spare).
	maxGateRequests = 256
	maxGateHeld     = 4
	// maxGateListed bounds the names of ask/ one look reads.
	maxGateListed = 4 * maxGateRequests
	// maxGateLeft bounds the names a look cannot unlink before every request
	// is answered as shut.
	maxGateLeft = 64
	// maxGateBlind is the looks a request waits for a process table that
	// reads before it is refused.
	maxGateBlind = 20

	gatePartSuffix = ".part"

	gatePollEvery = 500 * time.Millisecond
	// gateReleaseGrace is how long an outer waiter has to release its hold
	// once told to, before it is killed.
	gateReleaseGrace = 10 * time.Second
	// gateRemoveWait bounds the removal of the directory at Close.
	gateRemoveWait = 10 * time.Second
)

var (
	gateIDRe = regexp.MustCompile(`^[0-9a-f]{16}$`)
	// gateSequenceRe is the shape of a narrow sequence's token.
	gateSequenceRe = regexp.MustCompile(`^[0-9a-f]{16,64}$`)
)

// GateRequest is what a waiter inside asks: closed fields, and nothing that
// names a process.
type GateRequest struct {
	SchemaVersion int     `json:"schema_version"`
	Gate          string  `json:"gate"`
	TimeoutS      float64 `json:"timeout_s"`
	// Command is a narrow run's words, which key its budget and are never run.
	Command []string `json:"command,omitempty"`
	// Sequence is a narrow run's --narrow-sequence token.
	Sequence string `json:"sequence,omitempty"`
}

// GateLaunch names the process abcd started for a launch.
type GateLaunch struct {
	PID       int   `json:"pid"`
	StartUnix int64 `json:"start_unix"`
}

// GateOrder is what abcd tells the outer waiter it starts.
type GateOrder struct {
	SchemaVersion int      `json:"schema_version"`
	Gate          string   `json:"gate,omitempty"`
	TimeoutS      float64  `json:"timeout_s,omitempty"`
	Command       []string `json:"command,omitempty"`
	Sequence      string   `json:"sequence,omitempty"`
	// HasCommand and RaceCommand are read from the asker's own arguments, as
	// every other waiter reads them.
	HasCommand  bool `json:"has_command,omitempty"`
	RaceCommand bool `json:"race_command,omitempty"`
	// Dir is the root of the checkout the launch runs in and Stage the
	// launch's write folders, both as abcd set them.
	Dir   string `json:"dir,omitempty"`
	Stage string `json:"stage,omitempty"`
	// Own is the root of the checkout abcd itself runs in, where the outer
	// waiter reads the releases being cut. It is empty where abcd runs in no
	// checkout, or in the launch's own, which is never read for it.
	Own string `json:"own,omitempty"`
	// Launch is the served launch.
	Launch GateLaunch `json:"launch"`
	// Under is the outer waiter of this launch whose held place a nested
	// request runs under, or zero.
	Under int `json:"under,omitempty"`
	// Release, alone, asks for the holds of an outer waiter that was killed
	// or died to be given up.
	Release int `json:"release,omitempty"`
}

// GateAnswer is the outer side's answer: Result is the waiter's report, or
// Refused says why the gate stays shut.
type GateAnswer struct {
	SchemaVersion int             `json:"schema_version"`
	Refused       string          `json:"refused,omitempty"`
	Result        json.RawMessage `json:"result,omitempty"`
}

// IsGateID reports whether id has the shape of a request's name.
func IsGateID(id string) bool { return gateIDRe.MatchString(id) }

// NewGateID is a request's name.
func NewGateID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// GateRequestPath, GateDonePath and GateAnswerPath are request id's files under
// the gate directory dir.
func GateRequestPath(dir, id string) string { return filepath.Join(dir, gateAskDir, id+".request") }
func GateDonePath(dir, id string) string    { return filepath.Join(dir, gateAskDir, id+".done") }
func GateAnswerPath(dir, id string) string {
	return filepath.Join(dir, gateAnswerDir, id, gateAnswerFile)
}

// PutGateRequest writes request id into the gate directory dir: under a name a
// look leaves alone, then renamed, so no look takes half of one.
func PutGateRequest(dir, id string, raw []byte) error {
	part := filepath.Join(dir, gateAskDir, id+gatePartSuffix)
	if err := os.WriteFile(part, raw, 0o600); err != nil {
		return err
	}
	gatePartWritten()
	return os.Rename(part, GateRequestPath(dir, id))
}

// ReadGateAnswer reads request id's answer; an error that is fs.ErrNotExist
// means there is none yet. A request abcd has not taken up, in a directory it
// has closed, is answered by the closing word.
func ReadGateAnswer(dir, id string) (GateAnswer, error) {
	var a GateAnswer
	// Read through answer/ alone, which is all of the directory a waiter behind
	// a fence is given to read.
	root, err := os.OpenRoot(filepath.Join(dir, gateAnswerDir))
	if err != nil {
		return a, err
	}
	defer root.Close()
	raw, err := fsutil.ReadGuardedInRoot(root, filepath.Join(id, gateAnswerFile), 1<<20)
	if errors.Is(err, fs.ErrNotExist) {
		if _, taken := root.Lstat(id); errors.Is(taken, fs.ErrNotExist) {
			raw, err = fsutil.ReadGuardedInRoot(root, gateClosedFile, gateMaxBytes)
		}
	}
	if err != nil {
		return a, err
	}
	return a, json.Unmarshal(raw, &a)
}

// ReadGateOrder reads the order in an outer waiter's directory, for the waiter
// whose parent is the process server. An order counts only where abcd puts one,
// under order/ of a gate directory of this account's whose owner lock server
// holds. It is read as an answer is: bounded, and through no link.
//
// That is a small limit: it does not show that abcd made the directory. A
// program of the same account can only serve itself by an order, since what one
// leaves out of the load reading, and the holds it gives up, are the starting
// process's own.
func ReadGateOrder(orderDir string, server int) (GateOrder, error) {
	var o GateOrder
	dir, rel, ok := gateOfOrder(orderDir)
	if !ok {
		return o, errors.New("it is in no gate directory abcd made")
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return o, err
	}
	if !info.IsDir() || !ownedHere(info) {
		return o, errors.New("its gate directory is not a folder of this account's")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return o, err
	}
	defer root.Close()
	if opened, err := root.Stat("."); err != nil || !os.SameFile(info, opened) {
		return o, errors.New("its gate directory was replaced while it was opened")
	}
	if err := gateServedBy(root, server); err != nil {
		return o, err
	}
	raw, err := fsutil.ReadGuardedInRoot(root, filepath.Join(rel, gateOrderFile), gateMaxBytes)
	if err != nil {
		return o, err
	}
	if err := jsonstrict.Decode(raw, &o); err != nil {
		return o, err
	}
	if o.SchemaVersion != gateSchema || (o.Release <= 1 && (o.Gate == "" || o.Launch.PID <= 1)) {
		return o, errors.New("it is not an order abcd wrote")
	}
	return o, nil
}

// gateOfOrder splits an order's directory into its gate directory and its path
// within that: order/<id>, or the folder in it a release is given in.
func gateOfOrder(orderDir string) (dir, rel string, ok bool) {
	if !filepath.IsAbs(orderDir) {
		return "", "", false
	}
	at := filepath.Clean(orderDir)
	if pid, release := strings.CutPrefix(filepath.Base(at), gateReleasePrefix); release {
		if _, err := strconv.Atoi(pid); err != nil {
			return "", "", false
		}
		at = filepath.Dir(at)
	}
	orders := filepath.Dir(at)
	dir = filepath.Dir(orders)
	if !gateIDRe.MatchString(filepath.Base(at)) || filepath.Base(orders) != gateOrderDir ||
		!strings.HasPrefix(filepath.Base(dir), gateDirPrefix) {
		return "", "", false
	}
	rel, err := filepath.Rel(dir, filepath.Clean(orderDir))
	return dir, rel, err == nil
}

// gateOrderPath is the directory of request id's order under the gate directory
// dir, which the outer waiter is given.
func gateOrderPath(dir, id string) string { return filepath.Join(dir, gateOrderDir, id) }

// WriteGateAnswer writes the answer to the order in orderDir, order/<id> of a
// gate directory, into that request's folder of answer/.
func WriteGateAnswer(orderDir string, a GateAnswer) error {
	return writeGateFile(GateAnswerPath(filepath.Dir(filepath.Dir(orderDir)), filepath.Base(orderDir)), a)
}

func writeGateFile(path string, a GateAnswer) error {
	a.SchemaVersion = gateSchema
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, append(raw, '\n'), 0o600)
}

// gateStopWait is how long Close waits for the serving goroutine once every
// outer waiter is let go, and gatePartGrace how long a look leaves a request
// that is being written. gateVetted runs between a removal's vetting of a folder
// and its open, and gatePartWritten between a request's write and its rename.
// Tests replace all four.
var (
	gateStopWait    = 5 * time.Second
	gatePartGrace   = 10 * time.Second
	gateVetted      = func(*os.Root, string) {}
	gatePartWritten = func() {}
)

// gateAlive reports whether pid is a process still, and ownExecutable is the
// running abcd; tests replace both.
var (
	gateAlive     = func(pid int) bool { return syscall.Kill(pid, 0) == nil }
	ownExecutable = os.Executable
)

// GateServer serves one command's gate directory from outside it.
type GateServer struct {
	dir, bin string
	checkout string
	own      string
	// unheld is why no release is read, where own is "".
	unheld        string
	said          *gateLines
	stage         string
	root          *os.Root
	owner         *os.File
	stop, stopped chan struct{}
	queued        atomic.Bool
	gone          bool

	// mu guards what Close reads while the serving goroutine may be inside a
	// look: live, the outer waiters started and not yet let go, and closing,
	// after which none is started and nothing is written.
	mu      sync.Mutex
	live    []*gateChild
	closing bool

	// Held by the serving goroutine alone.
	launch GateLaunch
	seen   map[string]bool
	blind  map[string]int
	active map[string]*gateChild
	closed bool
	// table is the process table as the current look read it.
	table *gateTableRead
	// parts is when a look first saw each request still being written.
	parts map[string]time.Time
}

// gateTableRead is one look's reading of the process table and of the
// arguments of the launch's processes, so a look reads each once however many
// requests it takes.
type gateTableRead struct {
	snap machineload.Snapshot
	args map[int][]string
	err  error
}

// gateChild is one outer waiter.
type gateChild struct {
	id      string
	once    sync.Once
	cmd     *exec.Cmd
	release io.Closer
	exited  chan struct{}
	exitErr error
	// hasCommand says the waiter it serves gates a command.
	hasCommand bool
	// asker is the asking waiter that wrote the request.
	asker int
	// places are the gates it takes a hold at, none for a nested one; under
	// is the outer waiter a nested one runs under.
	places []string
	under  int
	// stderr is what the waiter wrote there, read once it has exited.
	stderr *bytes.Buffer
	// answered says its answer is written, and open that the answer opened a
	// command's gate, which the launch then holds.
	answered atomic.Bool
	open     bool
}

// lastEnv is the value env gives key, "" when it gives none.
func lastEnv(env []string, key string) string {
	value := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, key+"="); ok {
			value = v
		}
	}
	return value
}

// ownCheckout is the root of the checkout abcd runs in, or why there is none
// whose releases it reads: it runs in no checkout, or in launch, the checkout
// of the command it serves.
func ownCheckout(launch string) (root, why string) {
	const none = "abcd runs in no checkout, or git did not answer there"
	wd, err := os.Getwd()
	if err != nil {
		return "", none
	}
	root, err = gitutil.CheckoutRoot(wd, "the gate")
	if err != nil {
		return "", none
	}
	own, ownErr := os.Stat(root)
	if ownErr != nil {
		return "", none
	}
	if other, err := os.Stat(launch); err == nil && os.SameFile(own, other) {
		return "", ownIsLaunch
	}
	return root, ""
}

// ownIsLaunch is why abcd reads no releases where it runs in the checkout of the
// command it serves.
const ownIsLaunch = "abcd runs in the launch's own checkout"

// abcdsCheckout is the checkout the server found abcd to run in, "" where that
// is the launch's own; an error says it could not be told.
func (s *GateServer) abcdsCheckout() (string, error) {
	switch {
	case s == nil:
		return "", errors.New("the launch's gate is not served")
	case s.own == "" && s.unheld != ownIsLaunch:
		return "", errors.New(s.unheld)
	}
	return s.own, nil
}

// servesGates refuses a binary that is not the abcd that is running: the file
// the process started from, or the copy of it a drive holds and starts
// (RunFromCopy).
func servesGates(bin string) error {
	if held := selfCopy.Load(); held != nil && bin == *held {
		return nil
	}
	own, err := ownExecutable()
	if err != nil {
		return err
	}
	ownInfo, err := os.Stat(own)
	if err != nil {
		return err
	}
	if info, err := os.Stat(bin); err != nil || !os.SameFile(info, ownInfo) {
		return errors.New("a gate is served only by the abcd that is running")
	}
	return nil
}

// commandCheckout is the root of the checkout a command started in dir works
// in, or dir where there is none.
func commandCheckout(dir string) string {
	if root, err := gitutil.CheckoutRoot(dir, "the gate"); err == nil {
		return root
	}
	return dir
}

// newGateServerIn makes a gate directory for a command about to be started in
// cmdDir with the write folders stage, served by bin, which is the running
// abcd or nothing. The directory is made in the folder in, "" for the system's
// temporary folder.
func newGateServerIn(in, bin, cmdDir, stage string) (*GateServer, error) {
	if err := servesGates(bin); err != nil {
		return nil, err
	}
	// Read before the command starts, so nothing it writes has a say.
	checkout := commandCheckout(cmdDir)
	releases, unheld := ownCheckout(checkout)
	said := &gateLines{}
	// What a killed abcd left is cleared beside the launch, which waits for
	// none of it.
	if in == "" {
		in = os.TempDir()
	}
	gateSweepBeside(in, said)
	dir, err := os.MkdirTemp(in, gateDirPrefix)
	if err != nil {
		return nil, err
	}
	s := &GateServer{dir: dir, bin: bin, checkout: checkout, own: releases, unheld: unheld, said: said, stage: stage,
		seen: map[string]bool{}, blind: map[string]int{}, active: map[string]*gateChild{}, parts: map[string]time.Time{}}
	for _, d := range []string{gateAskDir, gateAnswerDir, gateOrderDir} {
		if err = os.Mkdir(filepath.Join(dir, d), 0o700); err != nil {
			break
		}
	}
	if err == nil {
		s.owner, err = ownGateDir(dir, os.Getpid())
	}
	if err == nil {
		s.root, err = os.OpenRoot(dir)
	}
	if err != nil {
		_ = s.owner.Close()
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return s, nil
}

// Dir is the gate directory.
func (s *GateServer) Dir() string { return s.dir }

// Queued reports whether an outer waiter is still waiting for its gate, for
// the launch's clock. A nil server waits for none.
func (s *GateServer) Queued() bool { return s != nil && s.queued.Load() }

// Serve answers requests from the launch abcd started as pid at started, until
// Close.
func (s *GateServer) Serve(pid int, started time.Time) {
	s.launch = GateLaunch{PID: pid, StartUnix: started.Unix()}
	stop, stopped := make(chan struct{}), make(chan struct{})
	s.stop, s.stopped = stop, stopped
	go func() {
		defer close(stopped)
		tick := time.NewTicker(gatePollEvery)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				for id := range s.active {
					s.end(id, "the command it was asked by has ended")
				}
				return
			case <-tick.C:
				s.look()
			}
		}
	}()
}

// Close ends every outer waiter, which releases its hold, and removes the
// directory, saying when it could not. It lets the waiters go itself, so no
// look in progress keeps a place held, and returns within its bounds whether
// or not the serving goroutine does. A nil or closed server does nothing.
func (s *GateServer) Close() error {
	if s == nil || s.gone {
		return nil
	}
	s.gone = true
	s.mu.Lock()
	s.closing = true
	live := slices.Clone(s.live)
	s.mu.Unlock()
	if s.stop != nil {
		close(s.stop)
	}
	var let sync.WaitGroup
	for _, c := range live {
		let.Go(func() { s.finish(c) })
	}
	let.Wait()
	var stuck error
	if s.stop != nil {
		select {
		case <-s.stopped:
		case <-time.After(gateStopWait):
			stuck = fmt.Errorf("the gate directory %q was still being read %s after its command ended", fsutil.RedactHome(s.dir), gateStopWait)
		}
	}
	s.queued.Store(false)
	removed := make(chan error, 1)
	go func() {
		err := removeGateDir(s.root, s.dir)
		_ = s.root.Close()
		_ = s.owner.Close()
		removed <- err
	}()
	select {
	case err := <-removed:
		if err != nil {
			return errors.Join(stuck, fmt.Errorf("the gate directory %q was not removed: %w", fsutil.RedactHome(s.dir), gateWhy(err)))
		}
		return stuck
	case <-time.After(gateRemoveWait):
		return errors.Join(stuck, fmt.Errorf("the gate directory %q was not removed within %s", fsutil.RedactHome(s.dir), gateRemoveWait))
	}
}

// openGateDir opens the folder name in root to be listed. What the name is by
// then is the command's to choose, so the open waits for no other end of a
// pipe and takes a folder alone.
func openGateDir(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_DIRECTORY, 0)
}

// drop unlinks a name under ask/: a file, a link, a pipe or an empty folder. It
// walks nothing, so a look's work is bounded by the names it reads; a folder
// with something in it stays until Close. It reports whether the name is gone.
func (s *GateServer) drop(name string) bool {
	err := s.root.Remove(filepath.Join(gateAskDir, name))
	return err == nil || errors.Is(err, fs.ErrNotExist)
}

// look takes the requests not yet seen, ends the outer waiters whose work is
// over and keeps ask/ to what is being served.
func (s *GateServer) look() {
	for id, c := range s.active {
		exited := false
		select {
		case <-c.exited:
			exited = true
		default:
		}
		if !c.answered.Load() {
			if a, err := ReadGateAnswer(s.dir, id); err == nil {
				c.answered.Store(true)
				var got struct {
					Status string `json:"status"`
				}
				c.open = json.Unmarshal(a.Result, &got) == nil && got.Status == "open"
			}
		}
		_, err := s.root.Lstat(filepath.Join(gateAskDir, id+".done"))
		why := ""
		switch {
		case err == nil:
			why = "its waiter said it had ended before abcd answered"
		case exited:
			why = "the waiter abcd started outside ended with no answer"
		case !gateAlive(c.asker):
			why = "the process that asked is gone"
		case c.under != 0 && !s.holds(c.under):
			// A nested run is over when the place it runs under is.
			why = "the place it ran under was given up before abcd answered"
		}
		if why != "" {
			s.end(id, why)
			s.drop(id + ".done")
		}
	}
	_ = s.root.Chmod(gateAskDir, 0o700)
	s.table = nil
	if d, err := openGateDir(s.root, gateAskDir); err == nil {
		names, _ := d.Readdirnames(maxGateListed)
		_ = d.Close()
		slices.Sort(names)
		for name := range s.parts {
			if _, listed := slices.BinarySearch(names, name); !listed {
				delete(s.parts, name)
			}
		}
		left := 0
		for _, name := range names {
			if !s.askName(name) {
				left++
			}
		}
		if left > maxGateLeft {
			s.shut(fmt.Sprintf("this command's gate directory holds more than %d names that are not requests", maxGateLeft))
		}
	}
	queued := false
	for _, c := range s.active {
		queued = queued || !c.answered.Load()
	}
	s.queued.Store(queued)
}

// shut answers every request not yet taken as shut, from here on.
func (s *GateServer) shut(why string) {
	if !s.closed && !s.isClosing() {
		s.closed = writeGateFile(filepath.Join(s.dir, gateAnswerDir, gateClosedFile), GateAnswer{Refused: why}) == nil
	}
}

// isClosing reports whether Close has begun, after which nothing is written.
func (s *GateServer) isClosing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closing
}

// askName takes the request name holds, or unlinks what is none of the
// protocol's. It reports false when a name it meant to unlink is still there.
func (s *GateServer) askName(name string) bool {
	if id, ok := strings.CutSuffix(name, gatePartSuffix); ok && gateIDRe.MatchString(id) {
		first, seen := s.parts[name]
		if !seen {
			first = time.Now()
			s.parts[name] = first
		}
		return time.Since(first) < gatePartGrace || s.drop(name)
	}
	if id, ok := strings.CutSuffix(name, ".done"); ok && gateIDRe.MatchString(id) {
		// Kept while its request waits to be taken or is being served.
		_, asked := s.root.Lstat(filepath.Join(gateAskDir, id+".request"))
		if _, serving := s.active[id]; !serving && (s.seen[id] || errors.Is(asked, fs.ErrNotExist)) {
			return s.drop(name)
		}
		return true
	}
	id, ok := strings.CutSuffix(name, ".request")
	if !ok || !gateIDRe.MatchString(id) {
		return s.drop(name)
	}
	if s.seen[id] {
		return s.drop(name)
	}
	if s.closed || len(s.seen) >= maxGateRequests {
		s.shut(fmt.Sprintf("this command has asked for the gate %d times, the most it is answered for", maxGateRequests))
		if s.closed {
			return s.drop(name)
		}
		return true
	}
	why, later := s.take(id)
	if later {
		return true
	}
	s.seen[id] = true
	if why != "" {
		s.refuse(id, why)
	}
	return s.drop(name)
}

// holds reports whether the outer waiter pid still serves an open gate.
func (s *GateServer) holds(pid int) bool {
	for _, c := range s.active {
		if c.open && c.cmd.Process.Pid == pid {
			return true
		}
	}
	return false
}

// take starts the outer waiter of request id, or says why it is refused, or
// that it is to be looked at again.
func (s *GateServer) take(id string) (why string, later bool) {
	raw, err := fsutil.ReadGuardedInRoot(s.root, filepath.Join(gateAskDir, id+".request"), gateMaxBytes)
	if err != nil {
		return "the request could not be read", false
	}
	var r GateRequest
	if err := jsonstrict.Decode(raw, &r); err != nil || r.SchemaVersion != gateSchema {
		return "the request does not parse", false
	}
	switch r.Gate {
	case gateTests, gateRace:
		if len(r.Command) > 0 || r.Sequence != "" {
			return "only a narrow run's request carries a command or a sequence", false
		}
	case gateNarrow:
		if !machineload.IsNarrowCommand(r.Command) {
			return "the command is not a narrow run", false
		}
		if r.Sequence != "" && !gateSequenceRe.MatchString(r.Sequence) {
			return "the request's sequence is not a sequence token", false
		}
	default:
		return "the request names no gate there is", false
	}
	if r.TimeoutS < 0 || r.TimeoutS > MaxGateTimeout.Seconds() {
		return fmt.Sprintf("the request's timeout is past the bound of %s", MaxGateTimeout), false
	}
	if len(s.active) >= maxGateHeld {
		return fmt.Sprintf("this command already has %d gates", maxGateHeld), false
	}
	asker, words, under, err := s.asker(r.Gate, id)
	if err != nil {
		s.blind[id]++
		if s.blind[id] < maxGateBlind {
			return "", true
		}
		return "the process table could not be read outside: " + err.Error(), false
	}
	if asker == 0 {
		return "no waiter at this gate is writing this request in the command's own process tree", false
	}
	// One request at a time waits for a place; a nested one takes none.
	if under == 0 {
		for _, c := range s.active {
			if !c.answered.Load() && c.under == 0 {
				return "another request from this command is still waiting for its answer", false
			}
		}
	}
	order := GateOrder{SchemaVersion: gateSchema, Gate: r.Gate, TimeoutS: r.TimeoutS, Command: r.Command, Sequence: r.Sequence,
		HasCommand: len(words) > 0, RaceCommand: machineload.IsRaceCommand(words), Dir: s.checkout, Own: s.own, Stage: s.stage,
		Launch: s.launch, Under: under}
	if err := s.start(id, order, asker); err != nil {
		// The cause may name a folder of the person's, which the answer the
		// launch reads does not.
		s.said.say("abcd: the waiter outside could not be started: " + fsutil.RedactHome(err.Error()))
		return "the waiter outside could not be started", false
	}
	return "", false
}

// asker is the waiter asking at gate in the launch's tree whose arguments name
// request id, the oldest where more than one does, 0 when there is none, with
// the command after its "--" and the outer waiter it is nested under. err means
// the table did not read.
func (s *GateServer) asker(gate, id string) (pid int, command []string, under int, err error) {
	if s.table == nil {
		t := &gateTableRead{}
		t.snap, t.err = readTable()
		if t.err == nil && !t.snap.HasProcs {
			t.err = errors.New("it holds no process")
		}
		if t.err == nil {
			t.args, t.err = readArgs(machineload.QueuedCandidates(t.snap, s.launch.PID))
		}
		s.table = t
	}
	snap, args, err := s.table.snap, s.table.args, s.table.err
	if err != nil {
		return 0, nil, 0, err
	}
	age := map[int]time.Duration{}
	for _, p := range snap.Procs {
		age[p.PID] = p.Age
	}
	for _, q := range machineload.AskersUnder(snap, s.launch.PID, args) {
		kind, _ := machineload.WaiterGate(args[q])
		if kind != gate || machineload.AskID(args[q]) != id || (pid != 0 && age[q] <= age[pid]) {
			continue
		}
		pid = q
		command = nil
		if i := slices.Index(args[q], "--"); i >= 0 {
			command = args[q][i+1:]
		}
	}
	if pid == 0 {
		return 0, nil, 0, nil
	}
	// Nested: beneath an asker whose gate is open and holds this gate's place.
	for _, c := range s.active {
		if c.open && c.under == 0 && slices.Contains(c.places, gate) && machineload.Descends(snap.Procs, pid, c.asker) {
			under = c.cmd.Process.Pid
		}
		if c.open && c.under != 0 && slices.Contains(s.placesOf(c.under), gate) && machineload.Descends(snap.Procs, pid, c.asker) {
			under = c.under
		}
	}
	return pid, command, under, nil
}

// placesOf is the gates the outer waiter pid holds a place at.
func (s *GateServer) placesOf(pid int) []string {
	for _, c := range s.active {
		if c.cmd.Process.Pid == pid {
			return c.places
		}
	}
	return nil
}

// outerArgs are the outer waiter's arguments: spelt as the waiter it is, which
// is what puts it in the queue every other waiter reads. A nested one is
// spelt as none.
func outerArgs(orderDir string, o GateOrder, asker int) []string {
	args := []string{"implement", "load"}
	if o.Under != 0 || o.Release != 0 {
		return append(args, "--gate", orderDir)
	}
	switch o.Gate {
	case gateRace:
		args = append(args, "--race-gate")
	case gateNarrow:
		args = append(args, "--wait", machineload.NarrowMark)
	default:
		args = append(args, "--wait")
	}
	if o.RaceCommand {
		args = append(args, machineload.ForRaceRunFlag)
	}
	args = append(args, machineload.ForAskerFlag+"="+strconv.Itoa(asker), "--gate", orderDir)
	if o.Gate == gateNarrow {
		args = append(append(args, "--"), o.Command...)
	}
	return args
}

// outer is the command of the outer waiter serving the order written into dir,
// for the asking waiter at asker.
func (s *GateServer) outer(ctx context.Context, dir string, order GateOrder, asker int) (*exec.Cmd, error) {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(order)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, gateOrderFile), raw, 0o600); err != nil {
		return nil, err
	}
	// #nosec G204 -- bin is the running abcd (newGateServerIn); the directory is
	// one abcd made, and a narrow run's words follow "--" and are never run.
	cmd := exec.CommandContext(ctx, s.bin, outerArgs(dir, order, asker)...)
	// Outside every checkout: the outer waiter runs no git in the command's.
	cmd.Dir = dir
	cmd.WaitDelay = gateReleaseGrace
	cmd.Env = sealedEnv(gitutil.ScrubbedEnv(), []string{GateDirEnv})
	return cmd, nil
}

// start starts the outer waiter of request id. Its standard input is what it
// holds by: it releases and exits when that closes, abcd's own death included.
func (s *GateServer) start(id string, order GateOrder, asker int) error {
	// Held until the waiter is in live, so Close misses none.
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closing {
		return errors.New("the command it was asked by has ended")
	}
	cmd, err := s.outer(context.Background(), gateOrderPath(s.dir, id), order, asker)
	if err != nil {
		return err
	}
	// The request's folder of answer/ says to its waiter that abcd has taken it
	// up.
	if err := os.Mkdir(filepath.Join(s.dir, gateAnswerDir, id), 0o700); err != nil {
		return err
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stderr := &bytes.Buffer{}
	cmd.Stderr = &bounded{w: stderr, remaining: gateMaxBytes}
	if err := cmd.Start(); err != nil {
		return err
	}
	if s.own == "" && order.Under == 0 && order.Gate != gateNarrow {
		s.said.say("abcd: a served full run is not held for a release being cut, and carries no mark: " + s.unheld)
	}
	c := &gateChild{id: id, cmd: cmd, release: in, exited: make(chan struct{}), asker: asker, under: order.Under,
		hasCommand: order.HasCommand, stderr: stderr}
	if order.Under == 0 {
		c.places = []string{order.Gate}
		if order.Gate == gateTests && order.RaceCommand {
			c.places = append(c.places, gateRace)
		}
	}
	go func() { c.exitErr = cmd.Wait(); close(c.exited) }()
	s.active[id] = c
	s.live = append(s.live, c)
	return nil
}

// refuse answers request id as shut.
func (s *GateServer) refuse(id, why string) {
	if s.isClosing() {
		return
	}
	if err := os.MkdirAll(filepath.Join(s.dir, gateAnswerDir, id), 0o700); err != nil {
		return
	}
	_ = WriteGateAnswer(gateOrderPath(s.dir, id), GateAnswer{Refused: why})
}

// end lets request id's outer waiter go, and answers as shut, for why, a
// request that has no answer.
func (s *GateServer) end(id, why string) {
	c := s.active[id]
	delete(s.active, id)
	s.finish(c)
	if _, err := os.Lstat(GateAnswerPath(s.dir, id)); errors.Is(err, fs.ErrNotExist) {
		s.refuse(id, why)
	}
}

// finish releases c and waits for it, once, killing one that does not go. It
// touches nothing of the serving goroutine's, so Close runs it as well. A
// waiter still queued holds nothing yet or is about to give it up, so it has
// less time. The holds of one that did not leave cleanly are given up for it,
// but for the settle hold of a wait that had answered and gated no command,
// which lasts its settle.
func (s *GateServer) finish(c *gateChild) {
	c.once.Do(func() {
		_ = c.release.Close()
		grace := gateReleaseGrace
		if !c.answered.Load() {
			grace = gateReleaseGrace / 2
		}
		killed := false
		select {
		case <-c.exited:
		case <-time.After(grace):
			killed = true
			_ = c.cmd.Process.Kill()
			<-c.exited
		}
		s.said.relay(c.stderr.String())
		if (killed || c.exitErr != nil) && c.under == 0 {
			if _, err := os.Lstat(GateAnswerPath(s.dir, c.id)); c.hasCommand || err != nil {
				s.releaseFor(c.id, c.cmd.Process.Pid)
			}
		}
		s.mu.Lock()
		s.live = slices.DeleteFunc(s.live, func(o *gateChild) bool { return o == c })
		s.mu.Unlock()
	})
}

// releaseFor has abcd give up the holds in the name of the outer waiter pid.
func (s *GateServer) releaseFor(id string, pid int) {
	ctx, cancel := context.WithTimeout(context.Background(), gateReleaseGrace)
	defer cancel()
	dir := filepath.Join(gateOrderPath(s.dir, id), gateReleasePrefix+strconv.Itoa(pid))
	cmd, err := s.outer(ctx, dir, GateOrder{SchemaVersion: gateSchema, Release: pid}, 0)
	if err == nil {
		_ = cmd.Run()
	}
}

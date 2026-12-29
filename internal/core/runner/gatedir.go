package runner

// gatedir.go is the gate directory of a command that cannot judge the load gate
// itself (spc-2610161751056096, step 16): inside a fence a waiter sees the
// fence's view of the machine and cannot write its hold, so it asks through
// this directory and whoever started the command answers from outside.
//
//	<dir>/ask/<id>.request     the waiter's closed request (GateRequest)
//	<dir>/ask/<id>.done        written when its command has ended
//	<dir>/answer/<id>/         abcd's own, which a fence gives no write
//
// GateServer serves it. For each request it finds the asking waiter itself, in
// the process tree of the command it started, and starts `abcd implement load
// --gate <dir>/answer/<id>`, the outer waiter. That one judges the machine in
// the asking waiter's place: the asker is the entry in the queue, seen by every
// account's waiters as any waiter is, the hold is written in its name, and the
// outer waiter is no waiter in the process table. Nothing the command writes
// says which process is left out of the outer waiter's view, or how anybody
// else is counted: that is the asker abcd found, and nothing else.

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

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
	gateAskDir     = "ask"
	gateAnswerDir  = "answer"
	gateOrderFile  = "order.json"
	gateAnswerFile = "answer.json"
	gateMaxBytes   = 64 << 10
	gateSchema     = 1

	// MaxGateTimeout bounds the timeout a request may carry.
	MaxGateTimeout = 24 * time.Hour
	// maxGateRequests bounds the requests one command is answered for, and
	// maxGateHeld how many of them may hold a gate at once (a preflight's
	// whole run and its race stage, and room to spare).
	maxGateRequests = 256
	maxGateHeld     = 4

	gatePollEvery = 500 * time.Millisecond
	// gateReleaseGrace is how long an outer waiter has to release its hold
	// once told to, before it is killed.
	gateReleaseGrace = 10 * time.Second
)

var gateIDRe = regexp.MustCompile(`^[0-9a-f]{16}$`)

// GateRequest is what a waiter inside asks: closed fields, and nothing that
// names a process.
type GateRequest struct {
	SchemaVersion int     `json:"schema_version"`
	Gate          string  `json:"gate"`
	TimeoutS      float64 `json:"timeout_s"`
	// Command is a narrow run's words, which key its budget and are never run.
	Command []string `json:"command,omitempty"`
}

// GateOrder is what abcd tells the outer waiter it starts.
type GateOrder struct {
	SchemaVersion int `json:"schema_version"`
	// AskerPID is the asking waiter, found by abcd in the command's own process
	// tree. The outer waiter judges the gate as that process.
	AskerPID int      `json:"asker_pid"`
	Gate     string   `json:"gate"`
	TimeoutS float64  `json:"timeout_s"`
	Command  []string `json:"command,omitempty"`
	// HasCommand and RaceCommand are read from the asker's own arguments, as
	// every other waiter reads them.
	HasCommand  bool `json:"has_command,omitempty"`
	RaceCommand bool `json:"race_command,omitempty"`
	// Dir is the directory the command was started in, for the hold to name.
	Dir string `json:"dir,omitempty"`
}

// GateAnswer is the outer side's answer: Result is the waiter's report, or
// Refused says why the gate stays shut.
type GateAnswer struct {
	SchemaVersion int             `json:"schema_version"`
	Refused       string          `json:"refused,omitempty"`
	Result        json.RawMessage `json:"result,omitempty"`
}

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

// ReadGateAnswer reads request id's answer; an error that is fs.ErrNotExist
// means there is none yet.
func ReadGateAnswer(dir, id string) (GateAnswer, error) {
	var a GateAnswer
	root, err := os.OpenRoot(dir)
	if err != nil {
		return a, err
	}
	defer root.Close()
	raw, err := fsutil.ReadGuardedInRoot(root, filepath.Join(gateAnswerDir, id, gateAnswerFile), 1<<20)
	if err != nil {
		return a, err
	}
	return a, json.Unmarshal(raw, &a)
}

// ReadGateOrder reads the order in an outer waiter's directory.
func ReadGateOrder(orderDir string) (GateOrder, error) {
	var o GateOrder
	raw, err := os.ReadFile(filepath.Join(orderDir, gateOrderFile))
	if err != nil {
		return o, err
	}
	if err := jsonstrict.Decode(raw, &o); err != nil {
		return o, err
	}
	if o.SchemaVersion != gateSchema || o.AskerPID <= 1 {
		return o, errors.New("it is not an order abcd wrote")
	}
	return o, nil
}

// WriteGateAnswer writes the answer into an outer waiter's directory.
func WriteGateAnswer(orderDir string, a GateAnswer) error {
	a.SchemaVersion = gateSchema
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(filepath.Join(orderDir, gateAnswerFile), append(raw, '\n'), 0o600)
}

// gateAlive reports whether pid is a process still; tests replace it.
var gateAlive = func(pid int) bool { return syscall.Kill(pid, 0) == nil }

// GateServer serves one command's gate directory from outside it.
type GateServer struct {
	dir, bin, cmdDir string
	root             *os.Root
	stop, stopped    chan struct{}

	// Held by the serving goroutine alone.
	seen   map[string]bool
	active map[string]*gateChild
}

// gateChild is one outer waiter.
type gateChild struct {
	cmd      *exec.Cmd
	release  io.Closer
	exited   chan struct{}
	asker    int
	answered bool
}

// NewGateServer makes a gate directory for a command about to be started in
// cmdDir, served by the abcd binary bin.
func NewGateServer(bin, cmdDir string) (*GateServer, error) {
	dir, err := os.MkdirTemp("", "abcd-gate-")
	if err != nil {
		return nil, err
	}
	s := &GateServer{dir: dir, bin: bin, cmdDir: cmdDir, seen: map[string]bool{}, active: map[string]*gateChild{}}
	for _, d := range []string{gateAskDir, gateAnswerDir} {
		if err = os.Mkdir(filepath.Join(dir, d), 0o700); err != nil {
			break
		}
	}
	if err == nil {
		s.root, err = os.OpenRoot(dir)
	}
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return s, nil
}

// Dir is the gate directory.
func (s *GateServer) Dir() string { return s.dir }

// Serve answers requests from the process tree the command rootPID leads,
// until Close.
func (s *GateServer) Serve(rootPID int) {
	s.stop, s.stopped = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(s.stopped)
		tick := time.NewTicker(gatePollEvery)
		defer tick.Stop()
		for {
			select {
			case <-s.stop:
				for id := range s.active {
					s.end(id)
				}
				return
			case <-tick.C:
				s.look(rootPID)
			}
		}
	}()
}

// Close ends every outer waiter, which releases its hold, and removes the
// directory.
func (s *GateServer) Close() {
	if s.stop != nil {
		close(s.stop)
		<-s.stopped
		s.stop = nil
	}
	_ = s.root.Close()
	_ = os.RemoveAll(s.dir)
}

// look takes the requests not yet seen and ends the outer waiters whose work
// is over.
func (s *GateServer) look(rootPID int) {
	for id, c := range s.active {
		exited := false
		select {
		case <-c.exited:
			exited = true
		default:
		}
		if !c.answered {
			if _, err := s.root.Lstat(filepath.Join(gateAnswerDir, id, gateAnswerFile)); err == nil {
				c.answered = true
			} else if exited {
				s.refuse(id, "the waiter abcd started outside ended with no answer")
			}
		}
		_, err := s.root.Lstat(filepath.Join(gateAskDir, id+".done"))
		if err == nil || exited || !gateAlive(c.asker) {
			s.end(id)
		}
	}
	d, err := s.root.Open(gateAskDir)
	if err != nil {
		return
	}
	names, _ := d.Readdirnames(4 * maxGateRequests)
	_ = d.Close()
	slices.Sort(names)
	for _, name := range names {
		id, ok := strings.CutSuffix(name, ".request")
		if !ok || !gateIDRe.MatchString(id) || s.seen[id] || len(s.seen) >= maxGateRequests {
			continue
		}
		s.seen[id] = true
		if why := s.take(rootPID, id); why != "" {
			s.refuse(id, why)
		}
	}
}

// take starts the outer waiter of request id, or says why it is refused.
func (s *GateServer) take(rootPID int, id string) string {
	for _, c := range s.active {
		if !c.answered {
			return "another request from this command is still waiting for its answer"
		}
	}
	if len(s.active) >= maxGateHeld {
		return fmt.Sprintf("this command already holds %d gates", maxGateHeld)
	}
	raw, err := fsutil.ReadGuardedInRoot(s.root, filepath.Join(gateAskDir, id+".request"), gateMaxBytes)
	if err != nil {
		return "the request could not be read"
	}
	var r GateRequest
	if err := jsonstrict.Decode(raw, &r); err != nil || r.SchemaVersion != gateSchema {
		return "the request does not parse"
	}
	switch r.Gate {
	case gateTests, gateRace:
		if len(r.Command) > 0 {
			return "only a narrow run's request carries a command"
		}
	case gateNarrow:
		if !machineload.IsNarrowCommand(r.Command) {
			return "the command is not a narrow run"
		}
	default:
		return "the request names no gate there is"
	}
	if r.TimeoutS < 0 || r.TimeoutS > MaxGateTimeout.Seconds() {
		return fmt.Sprintf("the request's timeout is past the bound of %s", MaxGateTimeout)
	}
	asker, words, ok := s.asker(rootPID, r.Gate)
	if !ok {
		return "no waiter at this gate is queued in the command's own process tree"
	}
	order := GateOrder{SchemaVersion: gateSchema, AskerPID: asker, Gate: r.Gate, TimeoutS: r.TimeoutS, Command: r.Command,
		HasCommand: len(words) > 0, RaceCommand: machineload.IsRaceCommand(words), Dir: s.cmdDir}
	if err := s.start(id, order); err != nil {
		return "the waiter outside could not be started: " + fsutil.RedactHome(err.Error())
	}
	return ""
}

// asker is the oldest waiter queued at gate in the tree rootPID leads that no
// outer waiter serves yet, with the command after its "--". It is read from
// the process table alone.
func (s *GateServer) asker(rootPID int, gate string) (pid int, command []string, ok bool) {
	snap, err := readTable()
	if err != nil || !snap.HasProcs {
		return 0, nil, false
	}
	args, err := readArgs(machineload.QueuedCandidates(snap, rootPID))
	if err != nil {
		return 0, nil, false
	}
	age := map[int]time.Duration{}
	for _, p := range snap.Procs {
		age[p.PID] = p.Age
	}
	served := map[int]bool{}
	for _, c := range s.active {
		served[c.asker] = true
	}
	for _, q := range machineload.QueuedUnder(snap, rootPID, args) {
		kind, words := gateKind(args[q])
		if kind != gate || served[q] || (ok && age[q] <= age[pid]) {
			continue
		}
		pid, command, ok = q, words, true
	}
	return pid, command, ok
}

// gateKind is the gate a waiter's arguments put it at, with the command after
// its "--".
func gateKind(args []string) (gate string, command []string) {
	head := args
	if i := slices.Index(args, "--"); i >= 0 {
		head, command = args[:i], args[i+1:]
	}
	switch {
	case slices.Contains(head, "--race-gate") || slices.Contains(head, "--race-gate=true"):
		return gateRace, command
	case slices.Contains(head, machineload.NarrowMark) && machineload.IsNarrowCommand(command):
		return gateNarrow, command
	}
	return gateTests, command
}

// start starts the outer waiter of request id. Its standard input is what it
// holds by: it releases and exits when that closes, abcd's own death included.
func (s *GateServer) start(id string, order GateOrder) error {
	orderDir := filepath.Join(s.dir, gateAnswerDir, id)
	if err := os.Mkdir(orderDir, 0o700); err != nil {
		return err
	}
	raw, err := json.Marshal(order)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(orderDir, gateOrderFile), raw, 0o600); err != nil {
		return err
	}
	// #nosec G204 -- bin is abcd's own binary; the directory is one abcd made.
	cmd := exec.Command(s.bin, "implement", "load", "--gate", orderDir)
	// Outside every checkout: the outer waiter runs no git in the command's.
	cmd.Dir = orderDir
	cmd.Env = sealedEnv(gitutil.ScrubbedEnv(), []string{GateDirEnv})
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	var errb bytes.Buffer
	cmd.Stderr = &bounded{w: &errb, remaining: gateMaxBytes}
	if err := cmd.Start(); err != nil {
		return err
	}
	c := &gateChild{cmd: cmd, release: in, exited: make(chan struct{}), asker: order.AskerPID}
	go func() { _ = cmd.Wait(); close(c.exited) }()
	s.active[id] = c
	return nil
}

// refuse answers request id as shut.
func (s *GateServer) refuse(id, why string) {
	orderDir := filepath.Join(s.dir, gateAnswerDir, id)
	if err := os.MkdirAll(orderDir, 0o700); err != nil {
		return
	}
	_ = WriteGateAnswer(orderDir, GateAnswer{Refused: why})
}

// end releases request id's outer waiter and kills one that does not go. A
// waiter still queued holds nothing and reads nothing, so it is killed at once.
func (s *GateServer) end(id string) {
	c := s.active[id]
	delete(s.active, id)
	_ = c.release.Close()
	grace := gateReleaseGrace
	if !c.answered {
		grace = time.Second
	}
	select {
	case <-c.exited:
	case <-time.After(grace):
		_ = c.cmd.Process.Kill()
		<-c.exited
	}
}

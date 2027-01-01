package implement

// load_ask.go is the load gate seen from inside a fence and served from outside
// it (spc-2610161751056096, step 16; the directory's shape is in
// internal/core/runner/gatedir.go). A waiter that is named a gate directory
// asks through it and never judges the machine itself; one that cannot write
// its hold refuses, rather than open; and the outer waiter, ServeGate, stands
// in the queue as itself, judges and holds for the launch.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
)

const (
	// askPoll is how often an asking waiter looks for its answer, and
	// askMargin how long past its own timeout it still looks, so the outer
	// waiter's timeout is the one that answers.
	askPoll   = time.Second
	askMargin = 2 * time.Minute
)

// fenced reports whether err is what a write refused to the whole process
// gives: no permission, or a filesystem mounted read-only. Any other failure,
// a full disk among them, says nothing of a fence.
func fenced(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EROFS)
}

// holdRefused is the refusal of a waiter that cannot write its hold.
func holdRefused(err error) error {
	return fmt.Errorf("the load gate cannot write its hold under %s, as is so inside a fence, so it opens nothing here (%s); "+
		"nothing was waited for", abcdhome.Display(), fsutil.RedactHome(err.Error()))
}

// holdWritable writes and removes a file of the waiter's own beside the holds.
// Some gates open without writing one (the race gate at one preflight at a
// time), so this is asked before any of them. Only a fenced failure refuses;
// any other is left to the checks that follow.
func holdWritable(root *os.Root, pid int) error {
	name := fmt.Sprintf(".load-probe-%d", pid)
	if err := fsutil.WriteFileAtomicInRoot(root, name, nil, abcdhome.FileMode); err != nil {
		return err
	}
	return root.Remove(name)
}

// askGate asks for res.Gate through the gate directory dir and waits for the
// answer. An open answer to a command leaves EndMark to say the command ended.
// A preflight's watch on its own checkout is kept here, inside, where reading
// the checkout runs nothing outside.
func askGate(req WaitRequest, dir string, res WaitResult, now func() time.Time, sleep func(time.Duration)) (WaitResult, error) {
	fail := func(format string, a ...any) (WaitResult, error) {
		return res, fmt.Errorf("the gate directory %s names "+format, append([]any{runner.GateDirEnv}, a...)...)
	}
	id := req.AskID
	if id == "" {
		drawn, err := runner.NewGateID()
		if err != nil {
			return res, err
		}
		id = drawn
	}
	ask := runner.GateRequest{SchemaVersion: 1, Gate: res.Gate, TimeoutS: req.Timeout.Seconds()}
	if req.Narrow {
		ask.Command, ask.Sequence = req.Words, req.Sequence
	}
	raw, err := json.Marshal(ask)
	if err != nil {
		return res, err
	}
	path := runner.GateRequestPath(dir, id)
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		return fail("is not one abcd made, so nothing was waited for: %v", err)
	}
	if err := runner.PutGateRequest(dir, id, raw); err != nil {
		return fail("took no request, so nothing was waited for: %v", err)
	}
	done := sync.OnceFunc(func() { _ = os.WriteFile(runner.GateDonePath(dir, id), nil, 0o600) })
	if req.OnAsk != nil {
		req.OnAsk()
	}
	limit := req.Timeout
	if req.Race {
		limit *= WaitRaceCeilingFactor
	}
	start := now()
	tree := preflightTreeFor(req)
	for {
		if changed := tree.changed(); changed != "" {
			done()
			res.Status, res.GaveUp, res.Asked = WaitGaveUp, changed, true
			res.Reason = changed + ", so this run could not mint a receipt"
			res.Still, res.WaitedS = nil, now().Sub(start).Seconds()
			return res, nil
		}
		a, err := runner.ReadGateAnswer(dir, id)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			done()
			return fail("holds an answer that cannot be read: %v", err)
		case a.Refused != "":
			done()
			return res, fmt.Errorf("the gate outside the fence stayed shut: %s", a.Refused)
		default:
			var got WaitResult
			if err := json.Unmarshal(a.Result, &got); err != nil {
				done()
				return fail("holds an answer that cannot be read: %v", err)
			}
			got.Asked = true
			if req.Command && got.Status == WaitOpen {
				got.EndMark = done
			} else {
				done()
			}
			return got, nil
		}
		if !now().Before(start.Add(limit + askMargin)) {
			done()
			res.Status, res.Asked = WaitTimedOut, true
			res.Still, res.WaitedS = []string{}, now().Sub(start).Seconds()
			res.Reason = unanswered(dir, id)
			return res, nil
		}
		sleep(askPoll)
	}
}

// unanswered says why request id's asking waiter passed its own limit with no
// answer. A folder of answer/ for it means abcd took it up and started a waiter
// outside, which had not opened its gate: it may be waiting still, its release
// mark taken off among the reasons, which starts its wait again.
func unanswered(dir, id string) string {
	if _, err := os.Lstat(filepath.Dir(runner.GateAnswerPath(dir, id))); err == nil {
		return "the waiter outside the fence started and had not opened its gate"
	}
	return "the gate outside the fence did not answer"
}

// ServeGate is the outer waiter of one request: it stands in the queue as this
// process, judges the gate its order names without the served launch's own
// processes, writes the answer for the asking waiter to read, and holds until
// released is closed. base carries the readers; the order sets what is waited for. A
// waiter released while still queued returns at once, holding nothing.
func ServeGate(orderDir string, base WaitRequest, released <-chan struct{}) (err error) {
	server := os.Getppid()
	order, err := runner.ReadGateOrder(orderDir, server)
	if err != nil {
		return fmt.Errorf("no order to serve: %w", err)
	}
	home := base.Home
	if home == "" {
		home, _ = abcdhome.MachineHome()
	}
	if order.Release > 1 {
		return releaseHoldsOf(home, order.Release, server)
	}
	req := base
	req.server = server
	if req.Self == (machineload.Self{}) {
		req.Self = machineload.Self{PID: os.Getpid(), UID: uint32(os.Geteuid())}
	}
	req.Timeout = time.Duration(order.TimeoutS * float64(time.Second))
	req.Race, req.Narrow = order.Gate == GateRace, order.Gate == GateNarrow
	req.Words, req.Command, req.RaceCommand = order.Command, order.HasCommand, order.RaceCommand
	req.Dir, req.NoHold, req.Stop = order.Dir, order.Under != 0, released
	// A sequence waives only what this launch's own runs hold.
	req.Sequence = ""
	if order.Sequence != "" {
		req.Sequence = fmt.Sprintf("served-%d-%d-%s", order.Launch.PID, order.Launch.StartUnix, order.Sequence)
	}
	// The releases being cut are read in the checkout abcd runs in.
	req.ReadReleases = nil
	if read := base.ReadReleases; read != nil && order.Own != "" {
		req.ReadReleases = func(_ string, at time.Time) ([]ReleaseCut, error) { return read(order.Own, at) }
	}
	// The checkout is the launch's to write, so nothing here runs git in it.
	req.PreflightState = ""
	req.ReadHead = func(string) (string, error) { return "", errors.New("a served wait reads no checkout") }
	req.ReadTree = func(string) (TreeState, error) { return TreeState{}, errors.New("a served wait reads no checkout") }
	getenv := base.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	req.Getenv = func(name string) string {
		switch name {
		case runner.GateDirEnv:
			return ""
		case runner.StageWritesEnv:
			return order.Stage
		}
		return getenv(name)
	}
	read := base.Read
	if read == nil {
		read = machineload.Read
	}
	now := base.Now
	if now == nil {
		now = time.Now
	}
	req.Read = launchLeftOut(read, order, req.Self.PID, server, now)
	if req.Mark == nil {
		req.Mark = servedMark
	}
	// A release wakes a sleeping wait, so it is given up at once.
	sleep := req.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	req.Sleep = func(d time.Duration) {
		slept := make(chan struct{})
		go func() {
			sleep(d)
			close(slept)
		}()
		select {
		case <-released:
		case <-slept:
		}
	}
	// A hold here is this waiter's own. It is given up where the wait ended in
	// no answer, and where it gated a command, which is over once this waiter is
	// released. A wait that gated none leaves its settle hold to last its
	// settle, as one taken outside a fence does: what it admitted has not yet
	// shown in the load or in the process table.
	answered := false
	defer func() {
		if !answered || order.HasCommand {
			err = errors.Join(err, releaseHoldsOf(home, req.Self.PID, 0))
		}
	}()
	res, err := WaitLoad(req)
	// The mark shows this process as running the launch's command, for as long
	// as it holds.
	unmark := func() {
		if res.Unmark != nil {
			res.Unmark()
		}
	}
	defer unmark()
	if stopped(released) {
		return nil
	}
	if err != nil {
		return runner.WriteGateAnswer(orderDir, runner.GateAnswer{Refused: fsutil.RedactHome(err.Error())})
	}
	if res.Status == WaitOpen && req.Command && res.Unmark == nil {
		stop, err := req.Mark()
		if err == nil {
			res.Unmark = stop
		}
	}
	raw, err := json.Marshal(answerable(res))
	if err == nil {
		err = runner.WriteGateAnswer(orderDir, runner.GateAnswer{Result: raw})
	}
	if err != nil {
		return err
	}
	answered = true
	if res.Status == WaitOpen {
		<-released
	}
	return nil
}

// stopped reports whether stop is closed; a nil stop never is.
func stopped(stop <-chan struct{}) bool {
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

// launchLeftOut reads the machine without the processes of the launch the
// order serves: the process abcd started, its descendants and its process
// group, once that process is a descendant of server, the abcd serving it, and
// its start is the one abcd recorded. A process that left both counts like any
// other. A nested request's waiter is read as a child of the outer waiter
// whose place it runs under, once that waiter too is a descendant of server,
// so it is judged as any nested waiter.
func launchLeftOut(read func() (machineload.Snapshot, error), order runner.GateOrder, self, server int, now func() time.Time) func() (machineload.Snapshot, error) {
	return func() (machineload.Snapshot, error) {
		snap, err := read()
		if err != nil || !snap.HasProcs {
			return snap, err
		}
		launch := order.Launch.PID
		start, ok := procStart(snap, launch, now())
		ok = ok && start-order.Launch.StartUnix <= holdStartSlack && order.Launch.StartUnix-start <= holdStartSlack &&
			machineload.Descends(snap.Procs, launch, server)
		procs := make([]machineload.Proc, 0, len(snap.Procs))
		for _, p := range snap.Procs {
			if ok && p.PID != self && (p.PID == launch || p.PGID == launch || machineload.Descends(snap.Procs, p.PID, launch)) {
				continue
			}
			if p.PID == self && order.Under > 1 && machineload.Descends(snap.Procs, order.Under, server) {
				p.PPID = order.Under
			}
			procs = append(procs, p)
		}
		snap.Procs = procs
		return snap, nil
	}
}

// servedMark is a served waiter's mark: a child that lasts as long as this
// process holds its pipe, so it ends with the waiter however the waiter ends.
func servedMark() (func(), error) {
	c := exec.Command("/bin/cat")
	in, err := c.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := c.Start(); err != nil {
		return nil, err
	}
	return sync.OnceFunc(func() {
		_ = in.Close()
		_ = c.Wait()
	}), nil
}

// releaseHoldsOf gives up every hold in pid's name, and where server is not zero
// only those a waiter took for that abcd.
func releaseHoldsOf(home string, pid, server int) error {
	root, err := fsutil.OpenHomeScope(home, abcdhome.Rel())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer root.Close()
	return fsutil.WithFileLockIn(root, waitLockFileName, waitLockTimeout, func() error {
		for _, gate := range []string{GateTests, GateRace, GateNarrow} {
			h, ok := readHoldIn(root, gate)
			if !ok || h.PID != pid || (server != 0 && h.Server != server) {
				continue
			}
			if err := root.Remove(holdFileName(gate)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		return nil
	})
}

// answerable is what of a wait's report the asking side is given: what it
// prints or acts on. The fields are named one by one, so one added to the
// report stays outside until it is added here. It names no checkout and no
// path under the person's home. A failed reading of the releases being cut is
// said without its cause, which may name the checkout abcd reads them in; the
// outer waiter says the cause on its standard error.
func answerable(r WaitResult) WaitResult {
	note := ""
	if r.ReleaseNote != "" {
		note = releasesUnread
	}
	out := WaitResult{
		Status: r.Status, WaitedS: r.WaitedS, WaitedOn: slices.Clone(r.WaitedOn), Still: slices.Clone(r.Still), Polls: r.Polls,
		Load: r.Load, WaitLoad: r.WaitLoad, LimitSource: fsutil.RedactHome(r.LimitSource), Cores: r.Cores,
		RaceRuns: r.RaceRuns, UngatedTests: r.UngatedTests, Gate: r.Gate, Reason: fsutil.RedactHome(r.Reason),
		Slots: r.Slots, SlotsSource: r.SlotsSource, SlotsNote: fsutil.RedactHome(r.SlotsNote),
		RaceRunsLimit: r.RaceRunsLimit, RaceRunsSource: r.RaceRunsSource,
		RaceRunsFull: r.RaceRunsFull, RaceRunsElsewhere: r.RaceRunsElsewhere,
		NarrowRuns: r.NarrowRuns, NarrowSource: r.NarrowSource,
		DiskNote: fsutil.RedactHome(r.DiskNote), DiskTrim: fsutil.RedactHome(r.DiskTrim),
		Memory: r.Memory, MemoryNote: fsutil.RedactHome(r.MemoryNote),
		Backoffs: r.Backoffs, Holders: r.Holders, Progress: r.Progress, AtCeiling: r.AtCeiling, PausedS: r.PausedS,
		ReleaseCuts: slices.Clone(r.ReleaseCuts), ReleaseRuns: r.ReleaseRuns, ReleaseNote: note,
	}
	if h := r.Holder; h != nil {
		c := *h
		c.Dir, c.Sequence, c.Server = "", "", 0
		out.Holder = &c
	}
	if q := r.Quiet; q != nil {
		c := *q
		c.Checkout = ""
		out.Quiet = &c
	}
	return out
}

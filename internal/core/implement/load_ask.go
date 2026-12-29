package implement

// load_ask.go is the load gate seen from inside a fence and served from outside
// it (spc-2610161751056096, step 16; the directory's shape is in
// internal/core/runner/gatedir.go). A waiter that is named a gate directory
// asks through it and never judges the machine itself; one that cannot write
// its hold refuses, rather than open; and the outer waiter, ServeGate, judges
// and holds in the asking waiter's place.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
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

// holdRefused is the refusal of a waiter that cannot write its hold.
func holdRefused(err error) error {
	return fmt.Errorf("the load gate cannot write its hold under %s, as is so inside a fence, so it opens nothing here (%s); "+
		"nothing was waited for", abcdhome.Display(), fsutil.RedactHome(err.Error()))
}

// holdWritable writes and removes a file of the waiter's own beside the holds.
// Some gates open without writing one (the race gate at one preflight at a
// time), so this is asked before any of them.
func holdWritable(root *os.Root, pid int) error {
	name := fmt.Sprintf(".load-probe-%d", pid)
	if err := fsutil.WriteFileAtomicInRoot(root, name, nil, abcdhome.FileMode); err != nil {
		return err
	}
	return root.Remove(name)
}

// askGate asks for res.Gate through the gate directory dir and waits for the
// answer. An open answer to a command leaves EndMark to say the command ended.
func askGate(req WaitRequest, dir string, res WaitResult, now func() time.Time, sleep func(time.Duration)) (WaitResult, error) {
	fail := func(format string, a ...any) (WaitResult, error) {
		return res, fmt.Errorf("the gate directory %s names "+format, append([]any{runner.GateDirEnv}, a...)...)
	}
	id, err := runner.NewGateID()
	if err != nil {
		return res, err
	}
	ask := runner.GateRequest{SchemaVersion: 1, Gate: res.Gate, TimeoutS: req.Timeout.Seconds()}
	if req.Narrow {
		ask.Command = req.Words
	}
	raw, err := json.Marshal(ask)
	if err != nil {
		return res, err
	}
	path := runner.GateRequestPath(dir, id)
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		return fail("is not one abcd made, so nothing was waited for: %v", err)
	}
	if err := fsutil.WriteFileAtomic(path, raw, 0o600); err != nil {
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
	for {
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
			res.Reason = "nothing outside answered"
			return res, nil
		}
		sleep(askPoll)
	}
}

// ServeGate is the outer waiter of one request: it judges the gate as the
// asking waiter its order names, writes the answer beside the order, and holds
// until released is closed. base carries the readers; the order sets what is
// waited for. A waiter released while still queued returns at once, holding
// nothing.
func ServeGate(orderDir string, base WaitRequest, released <-chan struct{}) error {
	order, err := runner.ReadGateOrder(orderDir)
	if err != nil {
		return fmt.Errorf("no order to serve: %w", err)
	}
	req := base
	req.Self.PID, req.Self.UID = order.AskerPID, uint32(os.Geteuid())
	req.Timeout = time.Duration(order.TimeoutS * float64(time.Second))
	req.Race, req.Narrow = order.Gate == GateRace, order.Gate == GateNarrow
	req.Words, req.Command, req.RaceCommand = order.Command, order.HasCommand, order.RaceCommand
	req.HoldDir, req.PreflightState, req.Sequence = order.Dir, "", ""
	getenv := base.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	req.Getenv = func(name string) string {
		if name == runner.GateDirEnv {
			return ""
		}
		return getenv(name)
	}
	type outcome struct {
		res WaitResult
		err error
	}
	waited := make(chan outcome, 1)
	go func() {
		res, err := WaitLoad(req)
		waited <- outcome{res, err}
	}()
	var got outcome
	select {
	case got = <-waited:
	case <-released:
		return nil
	}
	if got.err != nil {
		return runner.WriteGateAnswer(orderDir, runner.GateAnswer{Refused: got.err.Error()})
	}
	res := got.res
	// The mark shows this process as running a command; the asker's command is
	// what runs, under the asker.
	if res.Unmark != nil {
		res.Unmark()
	}
	raw, err := json.Marshal(res)
	if err == nil {
		err = runner.WriteGateAnswer(orderDir, runner.GateAnswer{Result: raw})
	}
	if err == nil && res.Status == WaitOpen {
		<-released
	}
	if res.EndMark != nil {
		res.EndMark()
	}
	if res.Hold != nil && res.Hold.Form == HoldCommand {
		home := req.Home
		if home == "" {
			home, _ = abcdhome.MachineHome()
		}
		err = errors.Join(err, ReleaseWaitHold(home, *res.Hold))
	}
	return err
}

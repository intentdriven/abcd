//go:build unix

package loop

import (
	"context"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/testtiming"
)

// TestAReservationRenewsDuringACall: an agent's call outlasting half the lease
// renews what the lane holds while it runs, before its receipt is handed back.
func TestAReservationRenewsDuringACall(t *testing.T) {
	was := terminalRenewTick
	terminalRenewTick = 20 * time.Millisecond
	t.Cleanup(func() { terminalRenewTick = was })
	// The agent stays in its call until the run records a renewal (the
	// untilrenewed turn), so the renewal is made while it is there however
	// long a fetch and a push take on the runner, where a call of a fixed
	// second could end first on a slow one, the shape that failed the
	// preflight test below (iss-2612022218392055).
	w := newTerminalWorld(t, "shape", "untilrenewed")
	renewed := os.Getenv(terminalScriptEnv) + ".renewed"
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	var at atomic.Int64
	at.Store(time.Now().UTC().UnixNano())
	o := w.options(t)
	o.Options.Now = func() time.Time { return time.Unix(0, at.Load()).UTC() }
	o.MaxLanes = 1
	for i := range w.stages {
		if w.stages[i].Name == StageImplement {
			run := w.stages[i].Run
			w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
				at.Add(int64(90 * time.Minute))
				go func() {
					seen := testtiming.Await(t, 5*time.Millisecond, func() bool {
						select {
						case <-stop:
							return true
						default:
							return renewalRecorded(c.RepoRoot, c.State.RunID)
						}
					})
					if seen {
						_ = os.WriteFile(renewed, nil, 0o600)
					}
				}()
				return run(c, l)
			}
		}
	}
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if _, err := os.Stat(renewed + ".seen"); err != nil {
		t.Fatalf("the reservation was not renewed while the agent was in its call:\n%s", strings.Join(w.lines, "\n"))
	}
}

// renewalRecorded reports whether runID's record holds a renewal of what its
// lanes hold.
func renewalRecorded(root, runID string) bool {
	run, err := ReadState(root, runID)
	if err != nil {
		return false
	}
	for _, e := range run.Record {
		if e.Stage == StageReservationRenewed {
			return true
		}
	}
	return false
}

// TestAReservationRenewsDuringAPreflight: a preflight queued or running past half
// the lease renews what the lane holds too.
func TestAReservationRenewsDuringAPreflight(t *testing.T) {
	was := terminalRenewTick
	terminalRenewTick = 20 * time.Millisecond
	t.Cleanup(func() { terminalRenewTick = was })
	w := newTerminalWorld(t)
	w.needsPreflight = true
	var at atomic.Int64
	at.Store(time.Now().UTC().UnixNano())
	o := w.options(t)
	o.Options.Now = func() time.Time { return time.Unix(0, at.Load()).UTC() }
	o.MaxLanes = 1
	renewed := false
	inner := o.Preflight
	o.Preflight = func(ctx context.Context, wt, head string, _ io.Writer) error {
		at.Add(int64(90 * time.Minute))
		st, _, err := readDrain(w.repo.Root())
		if err != nil || len(st.Lanes) == 0 {
			t.Errorf("no drain: %v", err)
			return inner(ctx, wt, head, io.Discard)
		}
		// A renewal is a fetch and a push, which a loaded runner once took
		// past a five-second wait to make while this stand-in waited
		// (iss-2612022218392055): it waits for the run's record of one as
		// long as the test can.
		renewed = testtiming.Await(t, 20*time.Millisecond, func() bool { return renewalRecorded(w.repo.Root(), st.Lanes[0].RunID) })
		return inner(ctx, wt, head, io.Discard)
	}
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if !renewed {
		t.Fatalf("the reservation was not renewed while the preflight ran:\n%s", strings.Join(w.lines, "\n"))
	}
}

package matrix

// lanes.go makes a launch's copies in lanes (spc-2612160118357936 step 2).
// Every local model shares one lane, so one local copy at a time uses this
// machine's memory and its tokens a second are its own; each remote route has
// a lane of its own beside it. A lane makes its copies one after another, and
// the run's declared concurrency bounds the remote lanes together, never the
// local one, which they do not wait for and which does not wait for them.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// localLane is the lane of every local model's copies.
const localLane = ""

// laneOf is the lane pin's copies are made in: localLane, or the provider its
// model's route names, which is a remote route.
func laneOf(pin CellPin) string {
	if pin.Source == SourceLocal {
		return localLane
	}
	provider, _, _ := strings.Cut(pin.Model, "/")
	return provider
}

// laneRun is one launch's copies being made in their lanes.
type laneRun struct {
	l      *copyLauncher
	rec    RunRecord
	picks  []launchPick
	slot   *localSlot
	budget *spendBudget
	// reviews asks a task's review once its last try is in (reviews.go).
	reviews *reviewLane
	// remote holds one token for each remote copy being made.
	remote chan struct{}

	mu sync.Mutex
	// err is the run's error, every lane's joined; once one stands, no lane
	// starts another copy.
	err error
	// claimed says a copy was claimed, so the launch wrote something.
	claimed bool
	// results is how each pick came out, nil for one no lane reached.
	results []*LaunchedCopy
	// atWork is when each copy being made began (load.go).
	atWork map[TrialKey]time.Time
}

// run makes every pick, each in its lane in the order it stands in picks, and
// returns once every lane, the reviews' included, has ended.
func (r *laneRun) run(ctx context.Context) {
	r.remote = make(chan struct{}, max(1, r.rec.Concurrency))
	r.results = make([]*LaunchedCopy, len(r.picks))
	lanes := map[string][]int{}
	for i, p := range r.picks {
		lanes[laneOf(p.pin)] = append(lanes[laneOf(p.pin)], i)
	}
	var wg sync.WaitGroup
	for _, lane := range lanes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, i := range lane {
				if !r.next(ctx, i) {
					return
				}
			}
		}()
	}
	if r.reviews == nil {
		wg.Wait()
		return
	}
	go func() {
		wg.Wait()
		if r.l.reading != nil && ctx.Err() == nil && !r.stopped() {
			r.l.reading()
		}
		close(r.reviews.due)
	}()
	r.reviews.run(ctx, r.budget, r.slot, r.stopped)
}

func (r *laneRun) fail(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = errors.Join(r.err, err)
}

// settle ends s, and keeps a record of it that could not be written as the run's
// error.
func (r *laneRun) settle(s *spender, cost *oracle.Cost, ran bool) {
	if err := s.settle(cost, ran); err != nil {
		r.fail(err)
	}
}

func (r *laneRun) stopped() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err != nil
}

// next makes pick i, and reports whether its lane goes on: not once the launch
// is stopped, or any lane met the run's error.
func (r *laneRun) next(ctx context.Context, i int) bool {
	p := r.picks[i]
	if laneOf(p.pin) != localLane {
		select {
		case r.remote <- struct{}{}:
			defer func() { <-r.remote }()
		case <-ctx.Done():
		}
	}
	if ctx.Err() != nil || r.stopped() {
		return false
	}
	s, err := r.budget.begin(ctx, copySpend(p.h.Key), p.pin)
	if errors.Is(err, errSpendingUnkept) {
		r.fail(fmt.Errorf("copy %s: %w", p.h.Key, err))
		return false
	}
	if ctx.Err() != nil {
		r.settle(s, nil, false)
		return false
	}
	if err != nil {
		r.results[i] = &LaunchedCopy{Key: p.h.Key, State: p.h.State, Reason: termsafe.SanitizeLine(err.Error())}
		if err := r.slot.skip(p.pin); err != nil {
			r.fail(fmt.Errorf("the local server could not be stopped: %w", err))
			return false
		}
		r.reviews.in(p)
		return true
	}
	// A local cell's copy starts its cell's server where none serves it, the
	// cell before it having stopped its own.
	release, err := r.slot.acquire(r.l.recordGroups(ctx, r.rec.RunID, "servers/"+p.pin.Cell), p.pin, r.stopped)
	if err != nil {
		r.settle(s, nil, false)
		if ctx.Err() == nil && !errors.Is(err, errSlotStopped) {
			r.fail(fmt.Errorf("copy %s: %w", p.h.Key, err))
		}
		return false
	}
	// A server can be long to start: a run error raised meanwhile stops the
	// launch before this copy runs.
	if r.stopped() || ctx.Err() != nil {
		if rerr := release(); rerr != nil {
			r.fail(fmt.Errorf("the local server could not be stopped: %w", rerr))
		}
		r.settle(s, nil, false)
		return false
	}
	ended := r.began(p.h.Key)
	lc, spent, took, err := r.l.one(ctx, r.rec, p, s)
	ended()
	// The copy's error is the run's before its lane or its place among the
	// remote copies is given up, so no copy waiting for either runs after it.
	if err != nil {
		r.fail(fmt.Errorf("copy %s: %w", p.h.Key, err))
	}
	if rerr := release(); rerr != nil {
		r.fail(fmt.Errorf("the local server could not be stopped once cell %s's copies ended: %w", p.pin.Cell, rerr))
	}
	r.settle(s, spent, took && !lc.idle)
	r.mu.Lock()
	r.results[i] = &lc
	r.claimed = r.claimed || took
	r.mu.Unlock()
	if err == nil {
		r.reviews.in(p)
	}
	return true
}

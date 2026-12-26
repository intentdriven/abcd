package checklist_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/checklist"
)

// deadline_test.go — a caller with a deadline is answered within it and
// nothing is moved after it, however long the scan or the merge takes
// (iss-2612241040232726).

// slowScan is a scanner augmenter whose runs from the nth on do not end while
// the test runs.
type slowScan struct {
	nth           int32
	runs, held    *atomic.Int32
	release, gone chan struct{}
}

func (s slowScan) Available() error { return nil }

func (s slowScan) Scan(string, string) []scanner.Finding {
	if s.runs.Add(1) < s.nth {
		return nil
	}
	s.held.Add(1)
	select {
	case <-s.release:
		// The test is over: end this goroutine where it stands.
		s.gone <- struct{}{}
		runtime.Goexit()
	case <-time.After(slowRun):
		s.held.Add(-1)
	}
	return nil
}

// slowRun is how long a slow scan lasts, and late the bound an answer under a
// deadline of a second must come within.
const (
	slowRun = 20 * time.Second
	late    = 10 * time.Second
)

func slowFrom(t *testing.T, nth int32) {
	t.Helper()
	s := slowScan{nth: nth, runs: new(atomic.Int32), held: new(atomic.Int32),
		release: make(chan struct{}), gone: make(chan struct{}, 16)}
	restore := scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return s })
	t.Cleanup(func() {
		restore()
		close(s.release)
		// Waiting for each held run orders what it did before what the
		// next test does.
		for range s.held.Load() {
			<-s.gone
		}
	})
}

// The first run is the move's first look and the fourth its second.
func TestAMoveEndsWithinItsDeadline(t *testing.T) {
	for name, nth := range map[string]int32{"in the first look": 1, "in the second look": 4} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, sample())
			before := tierFiles(t, root)
			slowFrom(t, nth)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			started := time.Now()
			_, err := checklist.Protect(ctx, root)
			if took := time.Since(started); took > late {
				t.Errorf("the move took %v under a deadline of a second", took)
			}
			if !errors.Is(err, checklist.ErrLate) || !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("err = %v, want ErrLate", err)
			}
			if blocked(root) {
				t.Error("the list was moved after the deadline")
			}
			after := tierFiles(t, root)
			delete(after, checklist.LockRelPath)
			delete(before, checklist.LockRelPath)
			if !maps.Equal(before, after) {
				t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
			}
		})
	}
}

func TestAReadEndsWithinItsDeadline(t *testing.T) {
	root := unmoved(t, sample())
	slowFrom(t, 1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	started := time.Now()
	res := checklist.ReadContext(ctx, root)
	if took := time.Since(started); took > late {
		t.Errorf("the read took %v under a deadline of a second", took)
	}
	if res.Source != checklist.FromNothing || !strings.Contains(res.Reason, "time") {
		t.Errorf("a read cut off = %s %q", res.Source, res.Reason)
	}
}

// Two lists whose many ids are alike up to the length bound, each under
// another title, are merged in a time that grows with their number and not
// with its square or its cube.
func TestManyLongIdsAlikeAreMergedQuickly(t *testing.T) {
	const n = 5000
	list := func(title string) checklist.Checklist {
		c := sample()
		c.Items = make([]checklist.Item, n)
		for i := range c.Items {
			c.Items[i] = checklist.Item{
				ID:    fmt.Sprintf("%s%06d", strings.Repeat("a", 58), i),
				Title: fmt.Sprintf("%s %d", title, i),
				State: checklist.Working,
			}
		}
		return c
	}
	root := newRepo(t)
	plant(t, abs(root, oldRel), marshal(t, list("one")))
	plant(t, abs(root, liveRel), marshal(t, list("the other")))
	started := time.Now()
	res := checklist.Read(root)
	if took := time.Since(started); took > 30*time.Second {
		t.Errorf("the read took %v", took)
	}
	if got := len(res.Checklist.Items); got != 2*n {
		t.Errorf("%d items, want %d: %s", got, 2*n, res.Reason)
	}
}

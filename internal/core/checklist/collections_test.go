package checklist_test

import (
	"bytes"
	"math"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// collections_test.go — no garbage is collected while a test stops a write by a
// panic, or ends a held scan with runtime.Goexit. In every Go release up to the
// one go.mod names, a collection that runs while either is unwinding can mark an
// object already freed, and the runtime then dies of "found pointer to free
// object" or "found bad pointer in Go heap" (golang/go 82394, amd64 only).
// This file and its callers go once go.mod names a release with the fix.

// holdCollections turns the collector off, having waited for any collection
// under way, and returns the restore. It serves tests that run alone.
func holdCollections() (restore func()) {
	// A memory limit set from outside collects even with the collector off.
	limit := debug.SetMemoryLimit(math.MaxInt64)
	percent := debug.SetGCPercent(-1)
	return func() {
		debug.SetGCPercent(percent)
		debug.SetMemoryLimit(limit)
	}
}

// endHeld tells gone that a held scan is released, then ends its goroutine where
// it stands. It has a name of its own so that awaitUnwound can see it on a stack.
func endHeld(gone chan<- struct{}) {
	gone <- struct{}{}
	runtime.Goexit()
}

// awaitUnwound waits until no goroutine is still in endHeld, so that the
// unwinding each started is over before the collector is back on: a goroutine
// sends on gone before its unwinding begins. It fails the test after a minute.
func awaitUnwound(t *testing.T) {
	t.Helper()
	buf := make([]byte, 1<<16)
	for until := time.Now().Add(time.Minute); ; time.Sleep(time.Millisecond) {
		n := runtime.Stack(buf, true)
		if n == len(buf) {
			buf = make([]byte, 2*n)
			continue
		}
		if !bytes.Contains(buf[:n], []byte("checklist_test.endHeld(")) {
			return
		}
		if time.Now().After(until) {
			t.Error("a released scan has not finished unwinding")
			return
		}
	}
}

// TestAReleasedScanIsWaitedForUntilItHasUnwound: the wait lasts through the
// deferred calls that run after the scan has said it is released.
func TestAReleasedScanIsWaitedForUntilItHasUnwound(t *testing.T) {
	defer holdCollections()()
	gone := make(chan struct{})
	var unwound atomic.Bool
	go func() {
		defer func() {
			time.Sleep(100 * time.Millisecond)
			unwound.Store(true)
		}()
		endHeld(gone)
	}()
	<-gone
	awaitUnwound(t)
	if !unwound.Load() {
		t.Error("the wait ended while the scan was still unwinding")
	}
}

// heapFloor is the least the heap holds before the next collection between runs.
const heapFloor = 64 << 20

// betweenRuns collects, with the collector otherwise held off, only while no
// run of runs side by side is under way.
type betweenRuns struct {
	// runs is read-held by each run and held to collect.
	runs sync.RWMutex
	// next is the size of the heap at which to collect again.
	next  atomic.Uint64
	moved atomic.Bool
}

// begin collects if the heap has grown enough, then starts a run; end it with
// what begin returns. A collection that ends during a run fails the test.
func (b *betweenRuns) begin(t *testing.T) (end func()) {
	t.Helper()
	if heapBytes() >= max(b.next.Load(), heapFloor) {
		b.collect()
	}
	b.runs.RLock()
	before := collections()
	return func() {
		defer b.runs.RUnlock()
		if collections() != before && !b.moved.Swap(true) {
			t.Error("a collection ran while a run that may panic was under way (golang/go 82394)")
		}
	}
}

func (b *betweenRuns) collect() {
	b.runs.Lock()
	defer b.runs.Unlock()
	// Another run may have collected while this one waited.
	if heapBytes() < max(b.next.Load(), heapFloor) {
		return
	}
	runtime.GC()
	b.next.Store(2 * heapBytes())
}

func readMetric(name string) uint64 {
	s := []metrics.Sample{{Name: name}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

// heapBytes is the heap's objects, dead ones not yet swept among them.
func heapBytes() uint64 { return readMetric("/memory/classes/heap/objects:bytes") }

// collections is how many collections have ended.
func collections() uint64 { return readMetric("/gc/cycles/total:gc-cycles") }

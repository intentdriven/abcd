package checklist_test

import (
	"math"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"sync"
	"sync/atomic"
	"testing"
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

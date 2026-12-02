// Package testtiming is the one way a test judges how long something took
// (iss-2612022218392055). A hosted runner can be several times slower than the
// machine a bound was written on, and slower again under the race detector, so
// a test that holds a run to a fixed time fails there on code with nothing
// wrong: over sixty days of CI, half the failing runs were a wall-clock bound
// or a fixed budget running out. A test judges time by a Bound instead, in one
// of two ways:
//
//   - against a reference measured in the same run, on the same machine at the
//     same moment, so a slow runner slows both alike: a cost against the cost
//     of a smaller input, by the ratio of the sizes, or a refusal that must come
//     at once against one pass over its input;
//   - against the alternative a run must cut short (CutShort): a call that a
//     context or a kill ends comes back well inside the time the work it ended
//     would have taken, so the test makes that work long and judges the call by
//     a fraction of it, never by a constant just above the context.
//
// A Bound is never under its Floor, so a scheduler or collector pause cannot
// fail a run whose reference was a few milliseconds. CPU is the clock for a
// cost: it does not charge the time a loaded machine keeps the process off a
// core. A test that waits for another goroutine or process to reach a point
// waits for a sign that it did, never for a fixed sleep, and a fake clock is
// the only clock a fixture built on it reads.
package testtiming

import (
	"fmt"
	"syscall"
	"time"
)

// Bound is the most a measured run may take: Ratio times a reference measured
// in the same run, and never less than Floor.
type Bound struct {
	// Ratio is how many times the reference the run may take.
	Ratio float64
	// Floor is the least the bound is, whatever the reference.
	Floor time.Duration
}

// CutShort judges a run that must cut short an alternative, the work a
// context, a deadline or a kill ends: it comes back in under half the time
// the alternative takes. A slow runner adds to the run what it adds to
// starting and stopping a process, seconds at most, so the alternative is made
// long enough that half of it is far past that, and the run is still told from
// one that waited the alternative out.
var CutShort = Bound{Ratio: 0.5}

// Limit is the most a run judged against reference may take.
func (b Bound) Limit(reference time.Duration) time.Duration {
	return max(time.Duration(b.Ratio*float64(reference)), b.Floor)
}

// Check is nil when took is within b's limit for reference, and otherwise an
// error naming what was measured, the reference, the ratio and the floor.
func (b Bound) Check(what string, took, reference time.Duration) error {
	if limit := b.Limit(reference); took > limit {
		return fmt.Errorf("%s took %v, over its bound of %v (%g times the reference of %v, and never under %v)",
			what, took, limit, b.Ratio, reference, b.Floor)
	}
	return nil
}

// CPU is the CPU time this process has used, user and system, across every
// thread, the collector's work included. It counts the work a run does and not
// the time it waits for a core, so a cost read off it on a loaded machine reads
// as on an idle one (iss-2609240046582859); a slower core still slows it, which
// is why a cost is judged against a reference rather than a constant. It is
// the process's clock, not one thread's: Linux reads a thread's time without
// the slice it is running, so a run shorter than a scheduler tick could read as
// nothing. getrusage is the call on the macOS and Linux the tests run on.
func CPU() time.Duration {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		panic("getrusage: " + err.Error())
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

package checklist

import (
	"context"
	"errors"
)

// deadline.go — a caller with a deadline, a session start above all, is
// answered within it however long the reading takes, and nothing is moved
// after it.

// ErrLate is Protect's answer when its context ended before the old name was
// closed: nothing was moved.
var ErrLate = errors.New("checklist: the time given ran out before the list was moved, so nothing was moved")

// within answers f's result, or ctx's error once ctx ends, whichever comes
// first. A scan and a merge cannot be told to stop, so f runs beside the
// caller and may run on after it has been answered: it must change nothing that
// is kept. The one file it may make, and takes away again, is the probe of how
// the volume compares names (tracked.go), under the temp name a later write
// clears where a process ends first. A panic in f is raised in the caller.
func within[T any](ctx context.Context, f func() (T, error)) (T, error) {
	if ctx.Done() == nil {
		return f()
	}
	type result struct {
		value T
		err   error
		fault any
	}
	done := make(chan result, 1)
	go func() {
		var r result
		defer func() {
			r.fault = recover()
			done <- r
		}()
		r.value, r.err = f()
	}()
	var none T
	select {
	case <-ctx.Done():
		return none, ctx.Err()
	case r := <-done:
		if r.fault != nil {
			panic(r.fault)
		}
		if err := ctx.Err(); err != nil {
			return none, err
		}
		return r.value, r.err
	}
}

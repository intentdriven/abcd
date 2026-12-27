package checklist

import (
	"os"
	"time"
)

// SwapStepForTest replaces the step run before each change a write makes, and
// returns the restore.
func SwapStepForTest(fn func(string) error) (restore func()) {
	prev := step
	step = func(_, name string) error { return fn(name) }
	return func() { step = prev }
}

// SwapStepAtForTest is SwapStepForTest told the checkout as well, for writes
// that run side by side.
func SwapStepAtForTest(fn func(root, name string) error) (restore func()) {
	prev := step
	step = fn
	return func() { step = prev }
}

// WriterWaitForTest is how long one writer waits for another's lock.
func WriterWaitForTest() time.Duration { return lockTimeout }

// SwapProtectWaitForTest shortens a session start's wait for a writer and
// returns the restore.
func SwapProtectWaitForTest(d time.Duration) (restore func()) {
	prev := protectWait
	protectWait = d
	return func() { protectWait = prev }
}

// SwapLinkForTest replaces how a file is given a second name, and returns the
// restore.
func SwapLinkForTest(fn func(*os.Root, string, string) error) (restore func()) {
	prev := linkIn
	linkIn = fn
	return func() { linkIn = prev }
}

// TakenStepForTest is the step before which a move reads the file it has taken,
// where a write through a handle opened earlier can still land.
const TakenStepForTest = "read-taken"

// DropTakenStepForTest is the step before which a move still holds, under its
// kept name, the file it took.
const DropTakenStepForTest = "drop-taken"

// LiveRelPathForTest is the list's own name.
const LiveRelPathForTest = FileRelPath

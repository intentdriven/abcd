package checklist

import (
	"os"
	"time"
)

// SwapStepForTest replaces the step run before each change a write makes, and
// returns the restore.
func SwapStepForTest(fn func(string) error) (restore func()) {
	prev := step
	step = fn
	return func() { step = prev }
}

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

// LiveRelPathForTest is the list's own name.
const LiveRelPathForTest = FileRelPath

package checklist

import "time"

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

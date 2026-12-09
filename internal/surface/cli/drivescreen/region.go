package drivescreen

// region.go is when the live region is drawn again on its own: the
// spinner's frame and how long the board may stand unchanged before its
// clocks are drawn afresh. It produces times and writes nothing.

import "time"

// SpinnerEvery is the time between two frames of the spinner: its ten frames
// turn at five a second.
const SpinnerEvery = 200 * time.Millisecond

// SpinnerFrame is the spinner's frame at now for a stage running since start,
// for Frame.Spinner; a time before the start is its first frame.
func SpinnerFrame(start, now time.Time) int {
	return int(max(0, now.Sub(start)) / SpinnerEvery)
}

// RedrawEvery is how long the region may stand unchanged before it is drawn
// again for its clocks: SpinnerEvery while the lane in hand runs a stage
// outside a wait and f animates, so the spinner turns, and once a minute
// otherwise, for the elapsed times and the wall clock. The live writer still
// writes nothing for a frame equal to the one standing.
func (f Frame) RedrawEvery(m *Model) time.Duration {
	if f.Animates() {
		if r := m.Current(); r != nil && r.Wait == nil {
			if st, _ := r.Running(); st != nil {
				return SpinnerEvery
			}
		}
	}
	return time.Minute
}

// NextRedraw is how long from now the region waits before it is drawn again
// for its clocks: RedrawEvery, except that a wait of a minute ends on the next
// minute of the wall clock, so the board's clock and the minutes of the
// elapsed times turn when the room's clock does, never up to a minute late.
func (f Frame) NextRedraw(m *Model, now time.Time) time.Duration {
	every := f.RedrawEvery(m)
	if every < time.Minute {
		return every
	}
	next := now.Truncate(time.Minute).Add(time.Minute).Sub(now)
	if next <= 0 {
		next = time.Minute
	}
	return min(every, next)
}

package drivescreen

// region.go is when the live region is drawn again on its own: the
// spinner's frame and how long the board may stand unchanged before its
// clocks are drawn afresh. It produces times and writes nothing.

import "time"

// SpinnerEvery is the time between two frames of the spinner: its ten frames
// turn at ten a second, so a working row is seen to work.
const SpinnerEvery = 100 * time.Millisecond

// SpinnerAt is the spinner's frame at now on the board's own clock: every
// working row turns with it at each tick of the board, whether or not an
// event came, so a row stays seen to work while its agent is silent.
func SpinnerAt(now time.Time) int {
	return int(now.UnixNano() / int64(SpinnerEvery) % int64(len(spinner)))
}

// RedrawEvery is how long the region may stand unchanged before it is drawn
// again for its clocks: SpinnerEvery while a row of the board works (Spinning)
// and f animates, so the spinner turns, and once a minute otherwise, for the
// elapsed times and the wall clock. The live writer still writes nothing for
// a frame equal to the one standing, and only the rows that changed for one
// that is not.
func (f Frame) RedrawEvery(m *Model) time.Duration {
	if f.Animates() && m.Spinning() {
		return SpinnerEvery
	}
	return time.Minute
}

// Spinning reports whether a row of the board works: a lane in hand running
// a stage outside a wait, or, before the first lane, a drive at work on its
// start-up.
func (m *Model) Spinning() bool {
	if len(m.Runs) == 0 {
		return m.State.Word == "" || m.State.Word == "working"
	}
	for _, r := range m.Runs {
		if !r.InHand() || r.Wait != nil {
			continue
		}
		if st, _ := r.Running(); st != nil {
			return true
		}
	}
	return false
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

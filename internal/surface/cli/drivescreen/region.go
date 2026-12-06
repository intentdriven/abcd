package drivescreen

// region.go is the live region (spc-2611251805244246 step 7): the card, the
// key bar and the status bar, as the lines the live writer draws in place. It
// produces lines and writes nothing; the writer takes them with the frame.
//
// It takes lines and knows nothing of the card: each card line comes with how
// soon it goes when the window is short (Drop), so the card can change what
// it draws without this file changing. The region is never taller than the
// window less one row, the row the cursor stands on below it: it sheds what
// follows, then the failed round's line, then the stages done, then the card
// whole, then the key bar, and keeps the status bar.

import "time"

// Drop is how soon a line of the card leaves a region too tall for its window:
// the higher, the sooner. The lines at DropWithCard (the header, the running
// or waiting line) go together, and only once every other card line has gone.
type Drop int

// The drops of the card's lines, in the order the region keeps them longest.
const (
	DropWithCard Drop = iota
	DropDone
	DropFailed
	DropNext
)

// RegionLine is a line of the card and how soon it goes.
type RegionLine struct {
	Line Line
	Drop Drop
}

// Region is what the live region holds: the card for the lane in hand (none
// between lanes), the key bar (nil for none) and the status bar.
type Region struct {
	Card   []RegionLine
	Keys   Line
	Status Line
}

// Region is r's lines in f, top to bottom: the card's lines in the order
// given, the key bar, the status bar, each fitted to the row's room, with
// what does not fit in the window less one row shed in the order the file
// names. A window whose height is not known (Rows 0) sheds nothing. A plain
// frame has no region.
func (f Frame) Region(r Region) []Line {
	if f.Plain() {
		return nil
	}
	budget := len(r.Card) + 2
	if f.Rows > 0 {
		budget = f.Rows - 1
	}
	var foot []Line
	if budget >= 1 && r.Status != nil {
		foot = append(foot, r.Status)
		budget--
	}
	if budget >= 1 && r.Keys != nil {
		foot = append([]Line{r.Keys}, foot...)
		budget--
	}
	keep := cardKept(r.Card, budget)
	out := make([]Line, 0, len(keep)+len(foot))
	for i, l := range r.Card {
		if keep[i] {
			out = append(out, f.FitLine(l.Line, f.Room()))
		}
	}
	for _, l := range foot {
		out = append(out, f.FitLine(l, f.Room()))
	}
	return out
}

// cardKept is which of card's lines stand in rows rows: every one where they
// fit, else the lines of the highest drop go, one drop at a time, and where
// the lines that go with the card do not fit, none stands.
func cardKept(card []RegionLine, rows int) []bool {
	keep := make([]bool, len(card))
	for i := range keep {
		keep[i] = true
	}
	count := len(card)
	for d := DropNext; count > rows && d > DropWithCard; d-- {
		for i, l := range card {
			if keep[i] && l.Drop >= d {
				keep[i] = false
				count--
			}
		}
	}
	if count > rows {
		clear(keep)
	}
	return keep
}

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
// minute of the wall clock, so the status bar's clock and the minutes of the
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

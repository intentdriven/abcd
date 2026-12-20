package autonomy

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxSettledByLen bounds the words a step is settled by, in characters.
const MaxSettledByLen = 200

var (
	// ErrSettleRange is a --settle index with no open step at it.
	ErrSettleRange = errors.New("autonomy: no open step at that number")
	// ErrSettleBlank is a settle with no words for what settled the step.
	ErrSettleBlank = errors.New("autonomy: --by names nothing: give a decision or issue id, or a short reason")
	// ErrSettleLong is a --by past MaxSettledByLen.
	ErrSettleLong = errors.New("autonomy: --by is too long")
)

// Settling is what settled a queued step: who or what the settler names (a
// decision or issue id, or a short reason), and when. A settled step is kept,
// never deleted, and no longer counts as owed to the person.
type Settling struct {
	By string    `json:"by"`
	At time.Time `json:"at"`
}

// Open reports whether the step is still owed to the person.
func (q QueuedStep) Open() bool { return q.Settled == nil }

// OpenSteps are the steps still owed to the person, oldest first.
func (r *Record) OpenSteps() []QueuedStep {
	var out []QueuedStep
	for _, q := range r.Queue {
		if q.Open() {
			out = append(out, q)
		}
	}
	return out
}

// OpenCount is the number of steps still owed to the person.
func (r *Record) OpenCount() int {
	n := 0
	for _, q := range r.Queue {
		if q.Open() {
			n++
		}
	}
	return n
}

// Settle marks the n-th open step (1-based, as the listing numbers them)
// settled by the given words at now, and keeps it. It refuses a blank or
// over-long by and an n with no open step, changing nothing.
func (r *Record) Settle(n int, by string, now time.Time) error {
	by = strings.Join(strings.Fields(by), " ")
	if by == "" {
		return ErrSettleBlank
	}
	if c := utf8.RuneCountInString(by); c > MaxSettledByLen {
		return fmt.Errorf("%w: %d characters, at most %d", ErrSettleLong, c, MaxSettledByLen)
	}
	open := r.OpenCount()
	if n < 1 || n > open {
		return fmt.Errorf("%w: %d (%d open)", ErrSettleRange, n, open)
	}
	seen := 0
	for i := range r.Queue {
		if !r.Queue[i].Open() {
			continue
		}
		if seen++; seen == n {
			r.Queue[i].Settled = &Settling{By: by, At: now.Truncate(time.Second)}
			return nil
		}
	}
	return ErrSettleRange
}

// SettleStep is `abcd mode queue --settle <n> --by <words>` from cwd: the n-th
// open step of the record not yet ended is marked settled, under the store's
// lock, and the record written. It refuses when no record stands.
func SettleStep(cwd string, n int, by string, o Options) (*Record, error) {
	_, st, err := Resolve(cwd, o)
	if err != nil {
		return nil, err
	}
	now := o.now()
	return st.Update(func(cur *Record) (*Record, error) {
		if cur == nil || cur.Closed != nil {
			return nil, fmt.Errorf("%w: no away record stands, so there is no queue to settle a step in", ErrNotAway)
		}
		if err := cur.Settle(n, by, now); err != nil {
			return nil, err
		}
		return cur, nil
	})
}

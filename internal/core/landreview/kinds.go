package landreview

import "errors"

// kinds.go sorts the refusals for a caller that must choose what becomes of a
// review it could not send (spc-2612281014127771 step 2). A refusal is one of
// three kinds, and where one change gives several, the first of these decides:
// a rule that keeps the change at home (Refusal.Home), a cause in the change
// itself (Refusal.InChange), and something outside the change, a check that
// cannot run among them. `abcd land review` asks for no kinds and stops at its
// first refusal.

func (r *Refusal) rank() int {
	switch {
	case r.Home:
		return 2
	case r.InChange:
		return 1
	}
	return 0
}

// inChange marks a refusal as one whose cause lies in the change itself.
func inChange(r *Refusal) *Refusal {
	r.InChange = true
	return r
}

// tally keeps, of the refusals that did not stop the reading, the first of the
// kind that decides.
type tally struct{ worst *Refusal }

// pass is what a refusal that need not stop the reading comes to: r itself
// where no kinds are asked for, and otherwise nil, so that a rule that keeps
// the change at home is still found behind it.
func (f frame) pass(r *Refusal) error {
	if f.found == nil {
		return r
	}
	if f.found.worst == nil || r.rank() > f.found.worst.rank() {
		f.found.worst = r
	}
	return nil
}

// passed reports whether a refusal is already kept.
func (f frame) passed() bool { return f.found != nil && f.found.worst != nil }

// decide is the refusal of a reading that ended in err: the one kept, unless
// err is of a kind that comes before it.
func (t *tally) decide(err error) error {
	if t.worst == nil {
		return err
	}
	var r *Refusal
	if errors.As(err, &r) && r.rank() > t.worst.rank() {
		return r
	}
	return t.worst
}

package landreview

import (
	"context"
	"errors"
)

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

// maxRefits bounds how often a request is cut again for what masking added.
const maxRefits = 3

// fitted is screen for a caller that asks for kinds and whose limit holds for
// the request as it leaves: masking and the list of masked places add bytes
// after the files are fitted, so where they take the request over the limit its
// files are cut further and it is measured again. It is too large only once
// every file that can be cut has been. The diff is never cut.
func fitted(ctx context.Context, res Result, root string, allow []string, tok string, f frame) (Result, error) {
	tooLarge := func() error {
		return inChange(refuse(2, "the review material is over the cap of %d bytes once its secrets are masked, "+
			"even with files sent in part; nothing was sent", f.most()))
	}
	for try := 0; ; try++ {
		f.found = &tally{}
		out, err := screen(ctx, res, root, allow, tok, f)
		if err = f.found.decide(err); err != nil {
			var r *Refusal
			// A stopped reading has not looked for every rule that keeps a
			// change at home, so nothing it found short of one decides.
			if stop := ctx.Err(); stop != nil && (!errors.As(err, &r) || !r.Home) {
				err = stopped(stop)
			}
			return out, err
		}
		over := len(out.instr) + len(out.clean) - f.most()
		if over <= 0 {
			return out, nil
		}
		// With the whole limit kept back, what was measured is the smallest
		// request there is.
		if f.spare >= f.most() {
			return out, tooLarge()
		}
		// What masking added is kept back, and more where a cut before it
		// added more than the last. The last try keeps back everything, since
		// what masking added to a text now left out is no part of the request.
		if f.spare = max(out.added, f.spare+over); try >= maxRefits {
			f.spare = f.most()
		}
		f.spare = min(f.spare, f.most())
	}
}

package receipt

// shown.go is the dry run abcd draws for itself (iss-2611281623098395). A verb
// a person types stands on a receipt that person's dry run left. Some acts that
// move records are made with no preview asked of anyone: a step of an
// unattended drive, and the ledger moves an ingest makes. For those the step draws the
// act's own plan, keeps what stands at every path the plan touches, and draws
// it again immediately before the act, which is made only when the two are the
// same. No receipt is written: both draws are made inside one step.
//
// Two rules hold the comparison. A draw that was not read whole is no draw: a
// plan that reports something it could not read, or a path that cannot be read,
// admits nothing, and two such answers are never equal. And only what an
// earlier act of the same step was to leave is set aside: a path such an act
// wrote is compared with the bytes it was to hold, never with the first draw.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// maxNamedChanges bounds the paths a refusal names.
const maxNamedChanges = 8

// Shown is a dry run abcd drew for itself, kept by the step that will act.
type Shown struct {
	base  string
	draw  func() (dryrun.Plan, error)
	state State
	err   error
	// plan and judged are the draw Again last admitted: what its act was to
	// write, and what stood there just before it.
	plan   dryrun.Plan
	judged State
}

// Show draws the act's plan and keeps what it touches. base is the root the
// plan's paths are relative to, and draw the act's own dry run. A draw that
// fails is kept too, and Again refuses the act with it.
func Show(base string, draw func() (dryrun.Plan, error)) *Shown {
	s := &Shown{base: base, draw: draw}
	_, s.state, s.err = s.read()
	return s
}

// Whole is a draw's error: err, or that the plan was not read whole, as the
// first note of unread that is not empty says. A dry run reports a link walk or
// a review request it could not read in its result rather than as an error.
func Whole(err error, unread ...string) error {
	if err != nil {
		return err
	}
	for _, note := range unread {
		if note != "" {
			return errors.New("its dry run could not be read whole: " + termsafe.Sanitize(note))
		}
	}
	return nil
}

func (s *Shown) read() (dryrun.Plan, State, error) {
	p, err := s.draw()
	if err != nil {
		return dryrun.Plan{}, State{}, err
	}
	st := Observe("", Targets(s.base, "", p.Paths()))
	for _, ps := range st.Paths {
		if ps.Digest == unreadable {
			return dryrun.Plan{}, State{}, fmt.Errorf("its dry run could not be read whole: %s cannot be read", termsafe.Sanitize(ps.Path))
		}
	}
	return p, st, nil
}

// Undrawn is why the dry run Show drew admits nothing, under the preview gate's
// code, or nil where it was drawn whole. A step with several acts asks it of
// each before it makes the first.
func (s *Shown) Undrawn() error { return refusal.Wrap(refusal.DryRunRequired, s.err) }

// Again draws the act's plan once more, immediately before the act, and refuses
// it where either draw could not be had or the two differ: a path one of them
// touches and the other does not, or one that no longer holds what it held.
// made is the dry runs of the acts the same step has made since, each admitted
// by its own Again: a path one of them wrote must hold what it was to leave.
func (s *Shown) Again(made ...*Shown) error {
	if err := s.Undrawn(); err != nil {
		return err
	}
	p, now, err := s.read()
	if err != nil {
		return refusal.Wrap(refusal.DryRunRequired, err)
	}
	left := map[string]string{}
	for _, m := range made {
		m.leaves(left)
	}
	if diff := s.differs(now, left); len(diff) > 0 {
		return refusal.Wrap(refusal.DryRunRequired, &ChangedSinceShown{Changed: diff})
	}
	s.plan, s.judged = p, now
	return nil
}

// differs is each path on which now is not the first draw, or, for a path left
// names, on which what stands is not what was to be left.
func (s *Shown) differs(now State, left map[string]string) []string {
	was, is := digests(s.state), digests(now)
	var out []string
	seen := map[string]bool{}
	for _, p := range append(slices.Clone(now.Paths), s.state.Paths...) {
		if seen[p.Path] {
			continue
		}
		seen[p.Path] = true
		if want, own := left[p.Path]; own {
			if digest(Targets(s.base, "", []string{p.Path})[0].Abs) != want {
				out = append(out, p.Path)
			}
			continue
		}
		before, inWas := was[p.Path]
		after, inNow := is[p.Path]
		if !inWas || !inNow || before != after {
			out = append(out, p.Path)
		}
	}
	return out
}

// leaves adds to into what the act s admitted was to leave at each path it
// writes. A move whose plan composes no bytes is a rename, which keeps them. A
// write whose bytes the plan cannot name matches nothing.
func (s *Shown) leaves(into map[string]string) {
	stood := digests(s.judged)
	for _, w := range s.plan.Writes {
		switch {
		case w.Action == dryrun.Delete:
			into[w.Path] = absent
		case w.Content != nil:
			sum := sha256.Sum256(w.Content)
			into[w.Path] = "sha256:" + hex.EncodeToString(sum[:])
		case w.From != "":
			into[w.Path] = stood[w.From]
		default:
			into[w.Path] = ""
		}
		if w.From != "" {
			into[w.From] = absent
		}
	}
}

// digests is st's digests by path.
func digests(st State) map[string]string {
	out := map[string]string{}
	for _, p := range st.Paths {
		out[p.Path] = p.Digest
	}
	return out
}

// ChangedSinceShown is an act whose plan is not the one first drawn. Changed
// names each path that differs.
type ChangedSinceShown struct{ Changed []string }

func (c *ChangedSinceShown) Error() string {
	named := c.Changed
	if len(named) > maxNamedChanges {
		named = append(named[:maxNamedChanges:maxNamedChanges], "…")
	}
	return "what abcd's own dry run of this act read has changed since it was drawn (" +
		termsafe.Sanitize(strings.Join(named, ", ")) + "), so the act was not made"
}

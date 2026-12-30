package receipt

// shown.go is the dry run abcd draws for itself (iss-2611281623098395). A
// verb a person types stands on a receipt that person's dry run left. Some acts
// that move records have no such person: a step of an unattended drive, or a
// ledger move that a verdict decides only as it is ingested. For those the step
// draws the act's own plan, keeps what stands at every path the plan touches,
// and draws it again immediately before the act, which is made only when the
// two are the same. No receipt is written: both draws are made inside one step.

import (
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
}

// Show draws the act's plan and keeps what it touches. base is the root the
// plan's paths are relative to, and draw the act's own dry run. A draw that
// fails is kept too, and Again refuses the act with it.
func Show(base string, draw func() (dryrun.Plan, error)) *Shown {
	s := &Shown{base: base, draw: draw}
	s.state, s.err = s.read()
	return s
}

func (s *Shown) read() (State, error) {
	p, err := s.draw()
	if err != nil {
		return State{}, err
	}
	return Observe("", Targets(s.base, "", p.Paths())), nil
}

// Again draws the act's plan once more, immediately before the act, and refuses
// it where the plan cannot be drawn or differs from the one Show kept: a path
// one of the two touches and the other does not, or one that no longer holds
// what it held. moved is the dry runs of the acts the same step has made since:
// what they touched is the step's own writing and is no difference.
func (s *Shown) Again(moved ...*Shown) error {
	now, err := s.read()
	if err != nil {
		return err
	}
	if s.err != nil {
		return s.err
	}
	if now.key() == s.state.key() {
		return nil
	}
	own := map[string]bool{}
	for _, m := range moved {
		for _, p := range m.state.Paths {
			own[p.Path] = true
		}
	}
	var diff []string
	for _, p := range changed(Receipt{Paths: s.state.Paths}, now) {
		if !own[p] {
			diff = append(diff, p)
		}
	}
	if len(diff) == 0 {
		return nil
	}
	return refusal.Wrap(refusal.DryRunRequired, &ChangedSinceShown{Changed: diff})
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

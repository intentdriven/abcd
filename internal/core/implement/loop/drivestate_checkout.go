package loop

// drivestate_checkout.go is the checkout's block of a drive's state
// (spc-2611251808377435 step 6; itd-2611141610201875 criterion 2): a
// fast-forward of the drive's checkout that was declined, at the start or at a
// boundary, named where `abcd implement status` prints it under the state line
// and where the view by login will carry it. The drive sets it when a
// fast-forward is declined and clears it when one moves or the checkout is
// found level. A reader drops it for a drive that reads stopped
// (ReadDriveState), since nothing keeps it current once the drive no longer
// runs. DriveLine does not read it.
//
// The kind and the count are fields of their own, apart from the sentence and
// the paths, so a published line can say a checkout is behind and why in one
// word without naming a file of the person's.

import (
	"fmt"
	"slices"
	"time"
)

// driveCheckoutVersion is the first version of the drive's state file that
// writes the checkout's block. A file of an earlier version is read with no
// block, whatever it carries there (DriveStateVersion's rule).
const driveCheckoutVersion = 2

// DriveCheckout is a declined fast-forward of the drive's checkout.
type DriveCheckout struct {
	// Behind is the count of commits the checkout is behind the tip.
	Behind int `json:"behind"`
	// Default is origin's default branch, as the drive asked origin for it.
	Default string `json:"default,omitempty"`
	// Tip is the commit origin reported for its default branch.
	Tip string `json:"tip,omitempty"`
	// Kind is one word of checkoutff's fixed list (ffKinds).
	Kind string `json:"kind"`
	// Sentence says what declined it, and Paths name at most five of the
	// repository-relative paths in the way.
	Sentence string   `json:"sentence,omitempty"`
	Paths    []string `json:"paths,omitempty"`
	// Since is when the drive first found the checkout held back, kept while
	// each later fast-forward is declined, whatever the reason.
	Since time.Time `json:"since"`
}

// checkoutBlock is the block a fast-forward to tip of branch that ended as res
// leaves, given the block that stood before: a declined result sets one,
// keeping prev's since; one that moved, or found nothing to do, clears it. A
// declined result whose kind is not one of the fixed list leaves prev as it
// stands, as does any other result, so the kind stored is always a word of
// the list. now dates a block that is new.
func checkoutBlock(prev *DriveCheckout, branch, tip string, res ffResult, now time.Time) *DriveCheckout {
	switch res.Outcome {
	case ffMoved, ffNothing:
		return nil
	case ffDeclined:
	default:
		return prev
	}
	if !slices.Contains(ffKinds, res.Kind) {
		return prev
	}
	since := now
	if prev != nil {
		since = prev.Since
	}
	return &DriveCheckout{Behind: res.Commits, Default: branch, Tip: tip, Kind: string(res.Kind), Sentence: res.Sentence,
		Paths: slices.Clone(res.Paths[:min(len(res.Paths), ffMaxNamed)]), Since: since}
}

// same reports whether c and o are the same block field by field, two nils
// included: a fast-forward declined again for the same reason builds a new block
// equal to the one before, and is no change to write (iss-2612051001101058).
func (c *DriveCheckout) same(o *DriveCheckout) bool {
	if c == nil || o == nil {
		return c == o
	}
	return c.Behind == o.Behind && c.Default == o.Default && c.Tip == o.Tip && c.Kind == o.Kind &&
		c.Sentence == o.Sentence && slices.Equal(c.Paths, o.Paths) && c.Since.Equal(o.Since)
}

// stored is c as the drive's state stores it and a reader hands it on: a copy,
// its words masked and its home redacted (driveText), at most five paths, and
// its since in UTC; nil for none.
func (c *DriveCheckout) stored() *DriveCheckout {
	if c == nil {
		return nil
	}
	s := *c
	s.Default, s.Tip, s.Kind, s.Sentence = driveText(c.Default), driveText(c.Tip), driveText(c.Kind), driveText(c.Sentence)
	s.Paths = nil
	for _, p := range c.Paths[:min(len(c.Paths), ffMaxNamed)] {
		s.Paths = append(s.Paths, driveText(p))
	}
	s.Since = c.Since.UTC()
	return &s
}

// readCheckout is the block of a stored value as a reader takes it from a file
// of version: none from a version that does not write it; none, with a note
// saying why, for a kind outside this abcd's fixed list (iss-2612051000577109),
// so the kind costs the block and not the drive's line; a refusal for a count
// below none, which no drive stores; and otherwise the block as stored, masked
// again. The note's kind is masked. The drop defends against a file edited by
// hand or damaged: a newer abcd's file never reaches it, since a kind added to
// ffKinds raises DriveStateVersion and parseDriveState refuses that file whole.
func readCheckout(c *DriveCheckout, version int) (block *DriveCheckout, note string, err error) {
	if c == nil || version < driveCheckoutVersion {
		return nil, "", nil
	}
	if c.Behind < 0 {
		return nil, "", fmt.Errorf("%s states a count behind of %d in its checkout, so it is not one a drive wrote", DriveStateRel, c.Behind)
	}
	if !slices.Contains(ffKinds, ffKind(c.Kind)) {
		return nil, fmt.Sprintf("the drive's state names the kind %q in its checkout, which this abcd does not know and no drive of the file's version writes: the file was edited or damaged",
			driveText(c.Kind)), nil
	}
	return c.stored(), "", nil
}

// noteCheckout records in the drive's state what a fast-forward to tip of
// branch that ended as res leaves of the checkout's block (checkoutBlock).
// Every value the drive writes from then on carries it (writeState), and a
// block that changed, compared field by field (same), is written at once where
// the drive has written a state already; before its first, that first value
// carries it.
func (t *terminal) noteCheckout(branch, tip string, res ffResult) {
	t.stateMu.Lock()
	prev := t.ffBlock
	t.ffBlock = checkoutBlock(prev, branch, tip, res, t.now())
	changed := !t.ffBlock.same(prev)
	t.state.Checkout = t.ffBlock
	t.stateMu.Unlock()
	if changed {
		t.rewriteState(terminalRenewTick)
	}
}

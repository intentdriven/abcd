package statusline

// The view follows the chip (spc-2611281205023617 step 2; decision 5,
// criterion 5). The table carries three columns, and which one a row is drawn
// from is chosen here, from the role the chip names and the merge mode alone:
// the product thinker's view while the chip names the product thinker for a
// block, else the facilitator's under auto where facilitator.mode resolves to
// auto, else the facilitator's working by hand, `abcd-managed` and
// `building ...` included.
//
// A pending review sets the chip, never the view, and no setting chooses a
// role: a person who holds both roles sees whichever the oldest block names.
// A mode the kept reading does not know reads as human (criterion 22).

// viewFor is the view a chip and a merge mode give.
func viewFor(c Chip, m MergingState) View {
	if c.Kind == ChipRole && c.ForBlock && c.Role == StateProductThinker {
		return ViewProductThinker
	}
	if m == MergingAuto {
		return ViewFacilitatorAuto
	}
	return ViewFacilitatorHuman
}

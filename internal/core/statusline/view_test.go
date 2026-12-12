package statusline

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The view follows the chip (spc-2611281205023617 step 2; criterion 5,
// decision 5): the product thinker's view while the chip names the product
// thinker for a block, else the facilitator's working by hand or under auto.

// TestAReviewTurnsTheChipButNotTheView: a review owed to the product thinker
// names them on the chip and leaves the facilitator's view up; a block owed
// to them alone turns the view.
func TestAReviewTurnsTheChipButNotTheView(t *testing.T) {
	in := chipInput(t, StateManaged, 0, MergingHuman)
	in.Reviews = []Review{{Role: StateProductThinker, Since: chipNow.Add(-time.Hour)}}
	c := chooseChip(in)
	if c.Role != StateProductThinker || c.ForBlock {
		t.Fatalf("chip = %+v, want the product thinker named for a review", c)
	}
	if got := viewFor(c, in.Merging.State); got != ViewFacilitatorHuman {
		t.Errorf("a review turned the view to %q", got)
	}

	in = chipInput(t, StateProductThinker, time.Hour, MergingHuman)
	if got := viewFor(chooseChip(in), in.Merging.State); got != ViewProductThinker {
		t.Errorf("a block owed to the product thinker gave the view %q", got)
	}
}

// TestBlocksOwedToBothRolesGiveTheOldestBlocksView is the pair that can occur
// once spc-2611251806215442 step 8 adds the drive as a block source, given
// here through the block seam: the mode store's product-thinker block since
// 09:00 and a drive's facilitator block since 11:00 give the product
// thinker's view, and the ages swapped give the facilitator's.
func TestBlocksOwedToBothRolesGiveTheOldestBlocksView(t *testing.T) {
	day := func(h int) time.Time { return time.Date(2026, 11, 28, h, 0, 0, 0, time.UTC) }
	in := chipInput(t, StateProductThinker, 0, MergingHuman)
	in.Now = day(12)

	in.StateSince = day(9)
	in.Blocks = []Block{{Role: StateFacilitator, Since: day(11)}}
	if got := viewFor(chooseChip(in), in.Merging.State); got != ViewProductThinker {
		t.Errorf("the product thinker's older block gave the view %q", got)
	}
	in.StateSince = day(11)
	in.Blocks = []Block{{Role: StateFacilitator, Since: day(9)}}
	if got := viewFor(chooseChip(in), in.Merging.State); got != ViewFacilitatorHuman {
		t.Errorf("the facilitator's older block gave the view %q", got)
	}
}

// TestTheProductThinkersViewLeavesTheTechnicalPartsOut: a row the chip turns
// to the product thinker's view carries none of the five keys decision 33
// leaves out, over a payload that supplies the model and the context.
func TestTheProductThinkersViewLeavesTheTechnicalPartsOut(t *testing.T) {
	in := chipInput(t, StateProductThinker, time.Hour, MergingHuman)
	row := renderRow(in, Defaults())
	for _, k := range leftOutOfThePTView {
		if _, ok := row.Element(k); ok {
			t.Errorf("the product thinker's view carries %s: %q", k, row.Plain())
		}
	}
	// The facilitator's view over the same payload carries the model, so it
	// is the view that left it out, not the payload.
	in = chipInput(t, StateFacilitator, time.Hour, MergingHuman)
	if _, ok := renderRow(in, Defaults()).Element(KeyModel); !ok {
		t.Errorf("precondition: the facilitator's view carries the model")
	}
}

// TestNoRoleSettingIsRead: the view is the chip's and the mode's, never a
// setting, so neither the person's settings nor the table carries a role or
// a view to choose it by.
func TestNoRoleSettingIsRead(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeOf(Settings{}), reflect.TypeOf(Table{})} {
		for i := 0; i < typ.NumField(); i++ {
			name := strings.ToLower(typ.Field(i).Name)
			if name == "role" || name == "view" {
				t.Errorf("%s carries a %s field", typ.Name(), typ.Field(i).Name)
			}
		}
	}
	raw, err := json.Marshal(Defaults())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"role"`, `"view"`} {
		if strings.Contains(string(raw), key) {
			t.Errorf("the person's settings carry %s: %s", key, raw)
		}
	}
	// The same chip under any settings gives the same view.
	in := chipInput(t, StateManaged, 0, MergingHuman)
	in.Reviews = []Review{{Role: StateProductThinker, Since: chipNow.Add(-time.Hour)}}
	set := Defaults()
	set.TextMode, set.Theme = true, ThemeLight
	for _, s := range []Settings{Defaults(), set} {
		row := renderRow(in, s)
		if _, ok := row.Element(KeyModel); !ok {
			t.Errorf("a review under these settings turned the view: %q", row.Plain())
		}
	}
}

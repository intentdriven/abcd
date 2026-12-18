package experiment

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func row(id string, size Size, reason string) WorkRow {
	return WorkRow{Item: Item{Kind: KindIntent, ID: id}, Size: size, Reason: reason}
}

// The rows a draw is made from: two small, one medium and one large item that
// are ready, a small one the lab cannot take, and one with no size.
func drawRows() []WorkRow {
	return []WorkRow{
		row("itd-1", SizeSmall, ""), row("itd-2", SizeSmall, ""), row("itd-3", SizeMedium, ""), row("itd-4", SizeLarge, ""),
		row("itd-5", SizeSmall, "the lab takes no such item"), row("itd-6", "", ""),
	}
}

// A draw holds only ready items of the sizes ticked, each once, as many as
// asked; an item of no size is never drawn.
func TestADrawHoldsOnlyReadyItemsOfTheTickedSizesEachOnce(t *testing.T) {
	for range 200 {
		for _, tc := range []struct {
			sizes []Size
			count int
			from  []string
		}{
			{[]Size{SizeSmall}, 2, []string{"itd-1", "itd-2"}},
			{[]Size{SizeSmall, SizeMedium}, 3, []string{"itd-1", "itd-2", "itd-3"}},
			{[]Size{SizeLarge}, 1, []string{"itd-4"}},
			{[]Size{SizeSmall, SizeMedium, SizeLarge}, 3, []string{"itd-1", "itd-2", "itd-3", "itd-4"}},
		} {
			got, err := Draw(drawRows(), tc.sizes, tc.count)
			if err != nil || len(got) != tc.count {
				t.Fatalf("a draw of %d from %v = %v (%v)", tc.count, tc.sizes, got, err)
			}
			seen := map[string]bool{}
			for _, it := range got {
				if !slices.Contains(tc.from, it.ID) || seen[it.ID] {
					t.Fatalf("a draw of %d from %v holds %v, which is not ready items of those sizes once each", tc.count, tc.sizes, got)
				}
				seen[it.ID] = true
			}
		}
	}
}

// Items of no size and ones the lab cannot take are never drawn, whatever is
// asked, and asking for more than is ready is an error and not a short draw.
func TestADrawNeverTakesAnItemOfNoSizeAndNeverFallsShort(t *testing.T) {
	all := []Size{SizeSmall, SizeMedium, SizeLarge}
	for range 200 {
		got, err := Draw(drawRows(), all, 4)
		if err != nil || len(got) != 4 || slices.ContainsFunc(got, func(i Item) bool { return i.ID == "itd-6" || i.ID == "itd-5" }) {
			t.Fatalf("a draw of every ready item = %v (%v)", got, err)
		}
	}
	if got, err := Draw(drawRows(), all, 5); err == nil {
		t.Errorf("a draw of 5 from 4 ready items = %v; want it refused", got)
	}
	if got, err := Draw(drawRows(), nil, 1); err == nil {
		t.Errorf("a draw from no size = %v; want it refused", got)
	}
	if got, err := Draw(drawRows(), all, 0); err == nil {
		t.Errorf("a draw of none = %v; want it refused", got)
	}
}

// Every ready item is drawn some time, so the draw is at random and not the
// first rows; the items come in the order the rows are.
func TestADrawIsAtRandomAndKeepsTheRowsOrder(t *testing.T) {
	first := map[string]int{}
	for range 400 {
		got, err := Draw(drawRows(), []Size{SizeSmall, SizeMedium, SizeLarge}, 2)
		if err != nil {
			t.Fatal(err)
		}
		if got[0].ID > got[1].ID {
			t.Fatalf("the draw %v is not in the rows' order", got)
		}
		first[got[0].ID+got[1].ID]++
	}
	if len(first) != 6 {
		t.Errorf("400 draws of 2 from 4 gave %d of the 6 pairs: %v", len(first), first)
	}
}

// The count of ready items of each size is what the Sizes step shows; an item
// of no size and one the lab cannot take are in none.
func TestReadyBySizeCountsOnlyWhatCanBeDrawn(t *testing.T) {
	got := ReadyBySize(drawRows())
	if got[SizeSmall] != 2 || got[SizeMedium] != 1 || got[SizeLarge] != 1 || len(got) != 3 {
		t.Errorf("the ready items by size are %v; want 2 small, 1 medium, 1 large", got)
	}
}

// What a draw came to is what the run is recorded with and the report names: a
// random experiment's tasks are the items drawn, and the report says which.
func TestARandomExperimentIsRecordedWithTheItemsDrawn(t *testing.T) {
	r, h := machine(t)
	standInRunner(t)
	_ = r
	a := chosen()
	rows := []WorkRow{row("itd-2610161733316518", SizeSmall, ""), row("itd-2612141509467149", SizeSmall, "")}
	drawn, err := Draw(rows, []Size{SizeSmall}, 1)
	if err != nil {
		t.Fatal(err)
	}
	a.Pick, a.Sizes, a.Count, a.Work = PickRandom, []Size{SizeSmall}, 1, drawn
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := p.Start(context.Background(), p.Plan.Digest, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := ReadReport(h.RepoRoot, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Checks) != 1 || rep.Checks[0].Task != drawn[0].ID {
		t.Errorf("the report names the checks %v; want the one item drawn, %s", rep.Checks, drawn[0].ID)
	}
	if strings.Contains(rep.Checks[0].Task, "itd-2610161733316518") == (drawn[0].ID != "itd-2610161733316518") {
		t.Errorf("the report names %s, the draw was %s", rep.Checks[0].Task, drawn[0].ID)
	}
}

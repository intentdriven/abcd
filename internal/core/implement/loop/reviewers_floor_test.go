package loop

import (
	"strings"
	"testing"
)

// floorSet is a review set whose class map gives research, top, default and
// small the models named, in that order.
func floorSet(research, top, def, small string) ReviewSet {
	var rs ReviewSet
	for i, m := range []string{research, top, def, small} {
		rs.Classes = append(rs.Classes, ReviewClass{Class: Classes[i], Model: m, Effort: BundledEffort})
	}
	return rs
}

const (
	floorOpus   = "anthropic/claude-opus-5-5"
	floorSonnet = "anthropic/claude-sonnet-5-5"
	floorHaiku  = "anthropic/claude-haiku-4-5"
	floorWriter = "claude-opus-5-5"
)

// TestAMovedReviewerNeverStepsDownToSmall: a reviewer moved off its class
// because a writer holds that class's model settles on a class at or above
// default, even where a sibling already holds that class's model and only
// small would hold a model no sibling does (iss-2612092109501194).
func TestAMovedReviewerNeverStepsDownToSmall(t *testing.T) {
	rs := floorSet(floorOpus, floorOpus, floorSonnet, floorHaiku)
	siblings := []string{floorSonnet}
	for _, entry := range rs.Classes[:2] {
		got, ok := otherClass(rs, RoleRuthless, entry, []string{floorWriter}, siblings)
		if !ok || got.Class == ClassSmall {
			t.Errorf("the %s reviewer is never moved to small: %+v %v", entry.Class, got, ok)
		}
		if got.Class != ClassDefault || got.Model != floorSonnet {
			t.Errorf("the %s reviewer shares default with its sibling rather than take small: %+v", entry.Class, got)
		}
	}
}

// TestASmallEntryKeepsSmall: a reviewer the set itself asked small of stays on
// small when its model is another than every writer's.
func TestASmallEntryKeepsSmall(t *testing.T) {
	rs := floorSet(floorOpus, floorOpus, floorSonnet, floorHaiku)
	got, ok := otherClass(rs, RoleRuthless, rs.Classes[3], []string{floorWriter}, []string{floorSonnet})
	if !ok || got.Class != ClassSmall || got.Model != floorHaiku {
		t.Fatalf("the small reviewer the set named keeps small: %+v %v", got, ok)
	}
}

// TestOnlySmallDiffersIsNoOtherClass: where small alone holds a model other
// than the writers', no class is taken, so the lane is handed back.
func TestOnlySmallDiffersIsNoOtherClass(t *testing.T) {
	rs := floorSet(floorOpus, floorOpus, floorOpus, floorHaiku)
	for _, entry := range rs.Classes[:3] {
		if got, ok := otherClass(rs, RoleRuthless, entry, []string{floorWriter}, nil); ok {
			t.Errorf("the %s reviewer takes no class when small alone differs: %+v", entry.Class, got)
		}
	}
}

// floorMap is a machine class map whose small class alone holds a model other
// than the Fable writer's.
const floorMap = `{"models":{"classes":{"research":"anthropic/claude-fable-5","top":"anthropic/claude-fable-5",` +
	`"default":"anthropic/claude-fable-5","small":"anthropic/claude-haiku-4-5"}}}`

// TestAFreshHandOutNeverTakesSmall: a lane whose writer shares every class at
// or above default is handed back, never reviewed on small, and the reason
// names the classes that collided and says small is passed over.
func TestAFreshHandOutNeverTakesSmall(t *testing.T) {
	repo, id := otherModelRun(t, floorMap, "claude-fable-5")
	res, err := advance(repo.Root(), id, DefaultStages(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	hb := res.HandBack
	if hb == nil || hb.Kind != HandBackStuck || !strings.HasPrefix(hb.Reason, noOtherModel) {
		t.Fatalf("the lane is handed back as stuck, never handed to small: %+v", res)
	}
	for _, want := range []string{"at or above default", "research's `anthropic/claude-fable-5`", "default's `anthropic/claude-fable-5`",
		"small's `anthropic/claude-haiku-4-5` is another model, but a moved reviewer never steps down to small"} {
		if !strings.Contains(hb.Reason, want) {
			t.Errorf("the reason says %q:\n%s", want, hb.Reason)
		}
	}
	if !strings.Contains(hb.Home, "models.classes") {
		t.Errorf("the remedy names the class map: %s", hb.Home)
	}
}

// TestAReviewerStoredAtSmallBeforeTheFloorStillReads: a run whose reviewer the
// walk before the floor handed out at small reads, so a run in flight across
// the fix is not refused as a state the loop never wrote; a class neither
// walk gives is still refused.
func TestAReviewerStoredAtSmallBeforeTheFloorStillReads(t *testing.T) {
	// Handed out while the writer is another model, the research reviewer
	// stays on research; the edit then makes the state the old walk wrote
	// for a Fable writer: the reviewer moved to small.
	repo, id := otherModelRun(t, floorMap, "claude-opus-5-5")
	first := stepAwait(t, repo, id, DefaultStages(), Options{})
	if first.Class != ClassResearch {
		t.Fatalf("premise: the research reviewer keeps research: %+v", first)
	}
	moveTo := func(class, model string) func(doc map[string]any) {
		return func(doc map[string]any) {
			lane := doc["lanes"].([]any)[0].(map[string]any)
			receipts := lane["receipts"].([]any)
			receipts[len(receipts)-1].(map[string]any)["model"] = "claude-fable-5"
			v := firstValidator(doc, 0)
			v["writer_models"] = []any{"claude-fable-5"}
			v["class"], v["model"], v["reviewer_model"] = class, model, model
			for _, a := range lane["awaits"].([]any) {
				if a := a.(map[string]any); a["receipt"] == first.Receipt {
					a["class"], a["model"] = class, model
				}
			}
		}
	}
	orig := stateBytes(t, repo.Root(), id)
	stateRefusedOnRead(t, repo.Root(), id, orig, editedBytes(t, orig, moveTo(ClassTop, "anthropic/claude-fable-5")))
	editState(t, repo.Root(), id, moveTo(ClassSmall, "anthropic/claude-haiku-4-5"))
	st, err := ReadState(repo.Root(), id)
	if err != nil {
		t.Fatalf("a reviewer the old walk handed out at small reads: %v", err)
	}
	if v := st.Lanes[0].Validation[0].Validators[0]; v.Class != ClassSmall || v.ReviewerModel != "anthropic/claude-haiku-4-5" {
		t.Fatalf("premise: the reviewer is stored at small: %+v", v)
	}
}

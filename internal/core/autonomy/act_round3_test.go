package autonomy

import (
	"errors"
	"strings"
	"testing"
)

// TestHeldPushAndOtherReservedAreClassesTheAwayBlockLists: the class list the
// away block prints names both, and other-reserved needs the step to name the
// page or invariant.
func TestHeldPushAndOtherReservedAreClassesTheAwayBlockLists(t *testing.T) {
	route := QuestionRoute(true)
	for _, c := range []string{"held-push", "other-reserved"} {
		if !strings.Contains(route, c) {
			t.Errorf("the away block's class list leaves out %s:\n%s", c, route)
		}
	}
	if err := checkAct("other-reserved", "approve the thing", false); !errors.Is(err, ErrActOtherUnnamed) {
		t.Errorf("an other-reserved step naming nothing: err = %v, want ErrActOtherUnnamed", err)
	}
	for _, step := range []string{"per commands/mode.md the person signs the cut", "the brief invariant on embargo names this as the person's"} {
		if err := checkAct("other-reserved", step, true); err != nil {
			t.Errorf("%q: %v", step, err)
		}
	}
}

// TestALapsedRecordHoldingOnlySettledStepsStillTellsThePerson.
func TestALapsedRecordHoldingOnlySettledStepsStillTellsThePerson(t *testing.T) {
	r := &Record{Queue: []QueuedStep{{Step: "plain", Settled: &Settling{By: "x"}}}}
	if r.LapsedLine(false) == "" || r.LapsedSessionLine(false) == "" {
		t.Fatal("a lapsed record holding a settled step gave the person no line")
	}
	if !strings.Contains(r.LapsedLine(false), "1 settled step") {
		t.Errorf("lapsed line %q, want it to count the settled step", r.LapsedLine(false))
	}
}

// TestQueueStepOnceActGivesAnOpenUnclassedStepTheClass: the same words
// already queued with no class take the class instead of being skipped, and
// the same words under the same class write nothing.
func TestQueueStepOnceActGivesAnOpenUnclassedStepTheClass(t *testing.T) {
	root, o := awayFor(t)
	if _, err := queueStep(root, "publish it", o); err != nil {
		t.Fatal(err)
	}
	if _, _, err := QueueStepOnceAct(root, "publish it", "publish", o); err != nil {
		t.Fatal(err)
	}
	q := queueOf(t, root, o)
	if len(q) != 1 || q[0].Act != "publish" {
		t.Fatalf("queue = %+v, want the one step now under publish", q)
	}
	queued, _, err := QueueStepOnceAct(root, "publish it", "publish", o)
	if err != nil || queued {
		t.Fatalf("again: queued %v, err %v, want nothing queued", queued, err)
	}
	if q := queueOf(t, root, o); len(q) != 1 {
		t.Fatalf("queue = %+v, want still one step", q)
	}
}

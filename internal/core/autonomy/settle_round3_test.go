package autonomy

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// fillQueue queues long steps, alternately under the publish class and none,
// up to four fifths of the queue's budget, and marks every one settled.
func fillQueue(t *testing.T) *Record {
	t.Helper()
	r := &Record{}
	long := strings.Repeat("w ", 120)
	now := time.Now()
	for n := 0; jsonLen(r.Queue) < queueBudget*4/5; n++ {
		act := ""
		if n%2 == 0 {
			act = "publish"
		}
		if err := r.AddStepAct(long+strings.Repeat("b", n), "/copy", act, now); err != nil {
			t.Fatal(err)
		}
	}
	for i := range r.Queue {
		r.Queue[i].Settled = &Settling{By: "settled for the test", From: "/copy", At: now}
	}
	return r
}

// TestAClassedSettledStepIsNeverShedAndTheRestAreCounted: under the queue
// budget only a settled step with no class is let go, each counted in
// ShedSettled; once only classed settled and open steps remain, the new step
// is refused naming the budget and nothing is lost.
func TestAClassedSettledStepIsNeverShedAndTheRestAreCounted(t *testing.T) {
	r := fillQueue(t)
	now := time.Now()
	classed := map[string]bool{}
	for _, q := range r.Queue {
		if q.Act != "" && !q.Open() {
			classed[q.ID()] = true
		}
	}
	if len(classed) == 0 {
		t.Fatal("no classed settled step to protect; the test needs more")
	}
	var refused error
	for n := 0; n < 400 && refused == nil; n++ {
		refused = r.AddStepAct("filler "+strings.Repeat("f", n%50)+strings.Repeat("g", n/50)+strings.Repeat("x ", 100), "/copy", "", now)
	}
	if !errors.Is(refused, ErrQueueFull) || !strings.Contains(refused.Error(), "budget") {
		t.Fatalf("the queue never refused, or not naming the budget: %v", refused)
	}
	kept := 0
	for _, q := range r.Queue {
		if classed[q.ID()] {
			kept++
		}
	}
	if kept != len(classed) {
		t.Errorf("%d of %d classed settled steps kept; one was shed", kept, len(classed))
	}
	if r.ShedSettled == 0 {
		t.Error("ShedSettled = 0, but unclassed settled steps were let go")
	}
}

// TestFitCountsTheSettledStepsItLetsGo: Fit lets an unclassed settled step go
// before an open one and counts it in ShedSettled, not DroppedSteps.
func TestFitCountsTheSettledStepsItLetsGo(t *testing.T) {
	r := &Record{}
	r.Queue = []QueuedStep{{Step: "open one"}, {Step: strings.Repeat("s", 400), Settled: &Settling{By: "x"}}}
	for i := 0; i < 200; i++ {
		r.Queue = append(r.Queue, QueuedStep{Step: strings.Repeat("o", 480)})
	}
	r.Fit()
	if r.DroppedSteps == 0 {
		t.Fatal("record fits; the test needs a larger queue")
	}
	if r.ShedSettled != 1 {
		t.Errorf("ShedSettled = %d, want 1", r.ShedSettled)
	}
	if want := 201 - len(r.Queue); r.DroppedSteps != want {
		t.Errorf("DroppedSteps = %d, want %d: only owed steps are counted there", r.DroppedSteps, want)
	}
}

// TestLinesNameTheSettledStepsLetGo: back's lines say how many settled steps
// were let go.
func TestLinesNameTheSettledStepsLetGo(t *testing.T) {
	r := &Record{ShedSettled: 2}
	if got := strings.Join(r.Lines(), "\n"); !strings.Contains(got, "2 settled steps") {
		t.Errorf("lines %q, want a line naming 2 settled steps let go", got)
	}
}

// TestSettlingKeepsTheSessionAndWhetherAnAgentMarkerWasSet: the settled line
// carries both, beside By, From and At.
func TestSettlingKeepsTheSessionAndWhetherAnAgentMarkerWasSet(t *testing.T) {
	root, o := queueThree(t)
	q := queueOf(t, root, o)
	if _, _, err := SettleStep(root, q[0].Handle, "the person approved this", Caller{Agent: "CLAUDECODE", Session: "sess-123"}, o); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SettleStep(root, q[1].Handle, "done at the desk", Caller{}, o); err != nil {
		t.Fatal(err)
	}
	q = queueOf(t, root, o)
	if s := q[0].Settled; s.Session != "sess-123" || !s.Agent {
		t.Errorf("settling = %+v, want session sess-123 and an agent marker", s)
	}
	if s := q[1].Settled; s.Session != "" || s.Agent {
		t.Errorf("settling = %+v, want no session and no agent marker", s)
	}
	if line := q[0].SettledLine(); !strings.Contains(line, "sess-123") || !strings.Contains(line, "agent marker set") {
		t.Errorf("settled line %q, want the session and the agent marker", line)
	}
	if line := q[1].SettledLine(); !strings.Contains(line, "no agent marker") {
		t.Errorf("settled line %q, want it to say no agent marker was set", line)
	}
}

// TestAStepWithNoStoredHandleIsSettledByItsComputedOne: a record read from
// disk with no handles settles by the handle computed from the step, and the
// handle is then kept.
func TestAStepWithNoStoredHandleIsSettledByItsComputedOne(t *testing.T) {
	root, o := queueThree(t)
	home, err := o.home()
	if err != nil {
		t.Fatal(err)
	}
	st, err := openStore(home, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Update(func(cur *Record) (*Record, error) {
		for i := range cur.Queue {
			cur.Queue[i].Handle = ""
		}
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}
	q := queueOf(t, root, o)
	if q[1].Handle != "" {
		t.Fatalf("handle %q stored, want none on disk", q[1].Handle)
	}
	h := q[1].ID()
	if _, _, err := SettleStep(root, h, "dcn-x", Caller{}, o); err != nil {
		t.Fatalf("settling by the computed handle: %v", err)
	}
	q = queueOf(t, root, o)
	if q[1].Settled == nil || q[1].Handle != h || q[0].Settled != nil || q[2].Settled != nil {
		t.Fatalf("queue = %+v, want only the second settled and its handle kept as %s", q, h)
	}
}

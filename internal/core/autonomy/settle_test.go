package autonomy

import (
	"errors"
	"strings"
	"testing"
)

func queueThree(t *testing.T) (string, Options) {
	t.Helper()
	root, o := awayFor(t)
	for _, s := range []string{"first step", "second step", "third step"} {
		if _, err := QueueStep(root, s, o); err != nil {
			t.Fatal(err)
		}
	}
	return root, o
}

// TestSettleStepMarksTheStepByItsHandleAndKeepsIt: the step the handle names
// is marked settled with its settler, the copy it came from and the time,
// never deleted.
func TestSettleStepMarksTheStepByItsHandleAndKeepsIt(t *testing.T) {
	root, o := queueThree(t)
	q := queueOf(t, root, o)
	if q[1].Handle == "" || q[1].Handle == q[0].Handle {
		t.Fatalf("handles %q and %q, want one each, distinct", q[0].Handle, q[1].Handle)
	}
	if _, _, err := SettleStep(root, q[1].Handle, "dcn-2612201900000001", Caller{}, o); err != nil {
		t.Fatal(err)
	}
	q = queueOf(t, root, o)
	if len(q) != 3 {
		t.Fatalf("queue has %d steps, want all 3 kept", len(q))
	}
	s := q[1].Settled
	if s == nil || s.By != "dcn-2612201900000001" || s.At.IsZero() || s.From != root {
		t.Fatalf("second step settled = %+v, want the decision, a time and the copy %q", s, root)
	}
	if q[0].Settled != nil || q[2].Settled != nil {
		t.Fatalf("the others settled: %+v", q)
	}
}

// TestSettleStepNeverSettlesAnotherStep: a handle names one step whatever
// peers settled since it was read, so a second settle of the same handle
// refuses instead of settling the next step along (the position race).
func TestSettleStepNeverSettlesAnotherStep(t *testing.T) {
	root, o := queueThree(t)
	q := queueOf(t, root, o)
	if _, _, err := SettleStep(root, q[0].Handle, "dcn-a", Caller{}, o); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SettleStep(root, q[0].Handle, "dcn-b", Caller{}, o); !errors.Is(err, ErrSettleNoStep) {
		t.Fatalf("second settle of the same handle: err = %v, want ErrSettleNoStep", err)
	}
	if _, _, err := SettleStep(root, "ffffffff", "dcn-b", Caller{}, o); !errors.Is(err, ErrSettleNoStep) {
		t.Fatalf("unknown handle: err = %v, want ErrSettleNoStep", err)
	}
	q = queueOf(t, root, o)
	if q[1].Settled != nil || q[2].Settled != nil || q[0].Settled.By != "dcn-a" {
		t.Fatalf("queue = %+v, want only the first settled, by dcn-a", q)
	}
}

// TestSettleStepRefusesABlankOrLongBy: nothing is written.
func TestSettleStepRefusesABlankOrLongBy(t *testing.T) {
	root, o := queueThree(t)
	h := queueOf(t, root, o)[0].Handle
	for _, by := range []string{"", "   "} {
		if _, _, err := SettleStep(root, h, by, Caller{}, o); !errors.Is(err, ErrSettleBlank) {
			t.Errorf("by=%q: err = %v, want ErrSettleBlank", by, err)
		}
	}
	if _, _, err := SettleStep(root, h, strings.Repeat("x", MaxSettledByLen+1), Caller{}, o); !errors.Is(err, ErrSettleLong) {
		t.Errorf("long by: err = %v, want ErrSettleLong", err)
	}
	for _, s := range queueOf(t, root, o) {
		if s.Settled != nil {
			t.Errorf("step %+v: a refusal changed it", s)
		}
	}
}

// TestSettleStepRefusesAClassedStepToAnAgent: dcn-2612201925414700. A step
// queued under an act class is settled by the person only: an agent's
// session is refused, naming the act, with nothing written. A step with no
// class is settled by either, and the person settles a classed one.
func TestSettleStepRefusesAClassedStepToAnAgent(t *testing.T) {
	root, o := awayFor(t)
	if _, err := QueueStepAct(root, "approve the embargo close", "embargo-approve", true, o); err != nil {
		t.Fatal(err)
	}
	if _, err := QueueStep(root, "plain step", o); err != nil {
		t.Fatal(err)
	}
	q := queueOf(t, root, o)
	_, _, err := SettleStep(root, q[0].Handle, "dcn-x", Caller{Agent: "CLAUDECODE"}, o)
	if !errors.Is(err, ErrSettleReserved) || !strings.Contains(err.Error(), "embargo-approve") {
		t.Fatalf("agent settling a classed step: err = %v, want ErrSettleReserved naming the act", err)
	}
	if queueOf(t, root, o)[0].Settled != nil {
		t.Fatal("the refusal wrote")
	}
	if _, _, err := SettleStep(root, q[1].Handle, "dcn-x", Caller{Agent: "CLAUDECODE"}, o); err != nil {
		t.Fatalf("agent settling an unclassed step: %v", err)
	}
	if _, _, err := SettleStep(root, q[0].Handle, "approved", Caller{}, o); err != nil {
		t.Fatalf("the person settling a classed step: %v", err)
	}
}

// TestSettledStepsStayVisibleInBackLines: what mode back prints lists every
// settled step under its own heading, with its class, handle, settler, copy
// and time, and open steps count as queued only.
func TestSettledStepsStayVisibleInBackLines(t *testing.T) {
	root, o := awayFor(t)
	if _, err := QueueStepAct(root, "approve the embargo close", "embargo-approve", false, o); err != nil {
		t.Fatal(err)
	}
	if _, err := QueueStep(root, "plain step", o); err != nil {
		t.Fatal(err)
	}
	q := queueOf(t, root, o)
	rec, _, err := SettleStep(root, q[0].Handle, "the person said yes", Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if got := rec.OpenCount(); got != 1 {
		t.Fatalf("OpenCount = %d, want 1", got)
	}
	if !strings.Contains(rec.PersonLine(), "1 step queued") {
		t.Errorf("status line %q, want 1 step queued", rec.PersonLine())
	}
	lines := strings.Join(rec.Lines(), "\n")
	for _, want := range []string{"queued: plain step", "settled", "[embargo-approve] approve the embargo close", q[0].Handle, "the person said yes", showCopy(root)} {
		if !strings.Contains(lines, want) {
			t.Errorf("back lines lack %q:\n%s", want, lines)
		}
	}
	if strings.Contains(lines, "queued: approve the embargo close") {
		t.Errorf("a settled step printed as queued:\n%s", lines)
	}
}

// TestAStepWithNoStoredHandleIsAddressableByItsComputedOne: a record written
// before handles stored none; the handle is computed on read, the same each
// time, and settles it.
func TestAStepWithNoStoredHandleIsAddressableByItsComputedOne(t *testing.T) {
	root, o := queueThree(t)
	q := queueOf(t, root, o)
	old := q[1]
	old.Handle = ""
	if old.ID() != q[1].Handle || old.ID() == "" {
		t.Fatalf("computed %q, stored %q, want equal", old.ID(), q[1].Handle)
	}
}

// TestQueueBudgetCountsActHandleAndSettledFields: a settled step is shed
// before an open one is refused, silently as to DroppedSteps, so a queue full
// of settled steps takes a new open one, and a full one of open steps still
// refuses.
func TestQueueBudgetCountsActHandleAndSettledFields(t *testing.T) {
	root, o := awayFor(t)
	long := strings.Repeat("w ", 245) // under MaxStepLen
	n := 0
	for {
		if _, err := QueueStepAct(root, long+string(rune('a'+n%26))+strings.Repeat("b", n/26), "publish", false, o); err != nil {
			if !errors.Is(err, ErrQueueFull) {
				t.Fatal(err)
			}
			break
		}
		n++
		if n > 200 {
			t.Fatal("the queue never filled")
		}
	}
	if n < 10 {
		t.Fatalf("only %d steps fitted", n)
	}
	for _, s := range queueOf(t, root, o) {
		if _, _, err := SettleStep(root, s.Handle, strings.Repeat("r", 150), Caller{}, o); err != nil && !errors.Is(err, ErrQueueFull) {
			t.Fatal(err)
		}
	}
	rec, err := QueueStepAct(root, "a new open step", "publish", false, o)
	if err != nil {
		t.Fatalf("a queue of settled steps refused a new open step: %v", err)
	}
	if rec.DroppedSteps != 0 {
		t.Errorf("DroppedSteps = %d, want 0: a shed settled step is not an owed one", rec.DroppedSteps)
	}
	if jsonLen(rec.Queue) > queueBudget {
		t.Errorf("queue is %d bytes, past its %d bound", jsonLen(rec.Queue), queueBudget)
	}
	open := rec.OpenSteps()
	if len(open) == 0 || open[len(open)-1].Step != "a new open step" {
		t.Errorf("open steps = %+v, want the new one kept", open)
	}
}

// TestFitShedsSettledStepsWithoutCountingThem: Fit lets a settled step go
// first and does not call it a dropped owed step.
func TestFitShedsSettledStepsWithoutCountingThem(t *testing.T) {
	r := &Record{}
	r.Queue = []QueuedStep{{Step: "open one"}, {Step: strings.Repeat("s", 400), Settled: &Settling{By: "x"}}}
	for i := 0; i < 200; i++ {
		r.Queue = append(r.Queue, QueuedStep{Step: strings.Repeat("o", 480)})
	}
	r.Fit()
	if r.DroppedSteps == 0 {
		t.Fatal("record fits; the test needs a larger queue")
	}
	for _, q := range r.Queue {
		if q.Settled != nil {
			t.Fatalf("a settled step survived while open ones were dropped")
		}
	}
	if want := 201 - len(r.Queue); r.DroppedSteps != want {
		t.Errorf("DroppedSteps = %d, want %d: only owed steps are counted", r.DroppedSteps, want)
	}
}

// TestHeldPushIsAClassAndTheStopCheckPassesIt: the stop check's instruction
// to queue a held push names a command that works on auto (--act held-push).
func TestHeldPushIsAClassAndTheStopCheckPassesIt(t *testing.T) {
	if CheckAct("held-push", "push feat/x", true) != nil {
		t.Fatal("held-push is not an act class")
	}
	rec := &Record{HoldPushes: true}
	item := OwedItem{Branch: "feat/x"}
	for name, got := range map[string]string{
		"pushWords":      pushWords(rec, item),
		"unclaimedWords": unclaimedWords(rec, item),
		"Terms":          strings.Join(rec.Terms(), "\n"),
	} {
		if !strings.Contains(got, "--act held-push") {
			t.Errorf("%s = %q, want the command to carry --act held-push", name, got)
		}
	}
}

// TestQueueStepOnceKeepsTheClass: the embargo publish step is queued under
// the publish class.
func TestQueueStepOnceKeepsTheClass(t *testing.T) {
	root, o := awayFor(t)
	if _, _, err := QueueStepOnceAct(root, "publish it", "publish", o); err != nil {
		t.Fatal(err)
	}
	if q := queueOf(t, root, o); len(q) != 1 || q[0].Act != "publish" {
		t.Fatalf("queue = %+v, want the step under publish", q)
	}
}

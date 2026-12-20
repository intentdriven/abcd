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

// TestSettleStepMarksTheNthOpenStepAndKeepsIt: the n-th open step is marked
// settled with its settler and time, never deleted, and numbering then runs
// over the steps still open.
func TestSettleStepMarksTheNthOpenStepAndKeepsIt(t *testing.T) {
	root, o := queueThree(t)
	if _, err := SettleStep(root, 2, "dcn-2612201900000001", o); err != nil {
		t.Fatal(err)
	}
	q := queueOf(t, root, o)
	if len(q) != 3 {
		t.Fatalf("queue has %d steps, want all 3 kept", len(q))
	}
	if q[1].Settled == nil || q[1].Settled.By != "dcn-2612201900000001" || q[1].Settled.At.IsZero() {
		t.Fatalf("second step = %+v, want settled by the decision with a time", q[1])
	}
	if q[0].Settled != nil || q[2].Settled != nil {
		t.Fatalf("the others settled: %+v", q)
	}
	// The third step is now open step 2.
	if _, err := SettleStep(root, 2, "a short reason", o); err != nil {
		t.Fatal(err)
	}
	if q = queueOf(t, root, o); q[2].Settled == nil || q[0].Settled != nil {
		t.Fatalf("queue = %+v, want the third settled by number 2", q)
	}
}

// TestSettleStepRefusesWhatItCannotSettle: an index out of range, one past
// the open steps (an already-settled step is no longer open), and a blank
// --by are refused with nothing written.
func TestSettleStepRefusesWhatItCannotSettle(t *testing.T) {
	root, o := queueThree(t)
	for _, n := range []int{0, 4, -1} {
		if _, err := SettleStep(root, n, "why", o); !errors.Is(err, ErrSettleRange) {
			t.Errorf("n=%d: err = %v, want ErrSettleRange", n, err)
		}
	}
	for _, by := range []string{"", "   "} {
		if _, err := SettleStep(root, 1, by, o); !errors.Is(err, ErrSettleBlank) {
			t.Errorf("by=%q: err = %v, want ErrSettleBlank", by, err)
		}
	}
	for range 3 {
		if _, err := SettleStep(root, 1, "done", o); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := SettleStep(root, 1, "again", o); !errors.Is(err, ErrSettleRange) {
		t.Errorf("with every step settled: err = %v, want ErrSettleRange", err)
	}
	for _, s := range queueOf(t, root, o) {
		if s.Settled == nil || s.Settled.By != "done" {
			t.Errorf("step %+v: a refusal changed it", s)
		}
	}
}

// TestSettledStepsAreNotOwed: what reads the queue as owed counts open steps
// only: the away line, the lapsed line, and what `abcd mode back` prints.
func TestSettledStepsAreNotOwed(t *testing.T) {
	root, o := queueThree(t)
	if _, err := SettleStep(root, 1, "iss-1", o); err != nil {
		t.Fatal(err)
	}
	rec, err := SettleStep(root, 1, "iss-2", o)
	if err != nil {
		t.Fatal(err)
	}
	if got := rec.OpenCount(); got != 1 {
		t.Fatalf("OpenCount = %d, want 1", got)
	}
	if !strings.Contains(rec.PersonLine(), "1 step queued") {
		t.Errorf("status line %q, want 1 step queued", rec.PersonLine())
	}
	var queued []string
	for _, l := range rec.Lines() {
		if strings.HasPrefix(l, "queued:") {
			queued = append(queued, l)
		}
	}
	if len(queued) != 1 || !strings.Contains(queued[0], "third step") {
		t.Errorf("back lines = %v, want only the third step", queued)
	}
}

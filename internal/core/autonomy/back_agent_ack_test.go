package autonomy

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// back_agent_ack_test.go — what the person's acknowledgement hands back, and
// what a full queue names (iss-2612222328489228). These tests read only what
// the person sees, the answers log and the refusal's words, and call
// Acknowledge whatever the shape of its results, so they build against the
// code before the fix and fail there on what they assert.

// acknowledge runs Acknowledge from root as the person and fails the test on
// its error, whatever else it returns.
func acknowledge(t *testing.T, root string, o Options) {
	t.Helper()
	out := reflect.ValueOf(Acknowledge).Call([]reflect.Value{reflect.ValueOf(root), reflect.ValueOf(Caller{}), reflect.ValueOf(o)})
	if err, _ := out[len(out)-1].Interface().(error); err != nil {
		t.Fatalf("acknowledge: %v", err)
	}
}

// handedBack counts the answers log's lines that hand a queued step back.
func handedBack(t *testing.T, root string) int {
	t.Helper()
	got, err := readAnswers(root)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, a := range got.Entries {
		if a.Verb == AnswerVerbModeBack && a.Outcome == AnswerHandedBack {
			n++
		}
	}
	return n
}

// TestAcknowledgeHandsTheStepsBackOnce: an agent's close hands nothing back;
// the person's acknowledgement hands the record's three open steps back, one
// line each in the answers log, and a second acknowledgement hands nothing.
func TestAcknowledgeHandsTheStepsBackOnce(t *testing.T) {
	root, o := queueThree(t)
	if _, err := Back(root, agentCaller, o); err != nil {
		t.Fatal(err)
	}
	if n := handedBack(t, root); n != 0 {
		t.Fatalf("an agent's close handed back %d steps, want none", n)
	}
	acknowledge(t, root, o)
	if n := handedBack(t, root); n != 3 {
		t.Fatalf("the acknowledgement handed back %d steps, want the three open ones", n)
	}
	acknowledge(t, root, o)
	if n := handedBack(t, root); n != 3 {
		t.Fatalf("a second acknowledgement took the log to %d lines, want it to hand nothing back", n)
	}
}

// TestAFullQueueNamesWhatEmptiesACarriedOne: the refusal says the person's
// own mode back, or --ack, is what empties a carried queue.
func TestAFullQueueNamesWhatEmptiesACarriedOne(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	r, _ := begin(nil, alice, now, time.Time{}, false)
	var err error
	for i := 0; i < 600 && err == nil; i++ {
		err = r.AddStep(fmt.Sprintf("%d %s", i, strings.Repeat("<", MaxStepLen-8)), "/work/a", now)
	}
	if !errors.Is(err, ErrQueueFull) || !strings.Contains(err.Error(), "abcd mode back --ack") || !strings.Contains(err.Error(), "what empties a carried queue") {
		t.Fatalf("queue-full refusal %v, want it to name what empties a carried queue", err)
	}
}

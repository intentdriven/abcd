package autonomy

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func awayFor(t *testing.T) (string, Options) {
	t.Helper()
	root, home := managedCopy(t)
	o := fixedOptions(home, time.Now().Truncate(time.Second))
	if _, err := SetAway(root, "", false, o); err != nil {
		t.Fatal(err)
	}
	return root, o
}

func queueOf(t *testing.T, root string, o Options) []QueuedStep {
	t.Helper()
	home, err := o.home()
	if err != nil {
		t.Fatal(err)
	}
	st, err := openStore(home, root)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	return rec.Queue
}

// TestQueueStepActRefusesAStepWithNoClassUnderAuto: while the facilitator is
// on auto a step with no act class is refused, naming `abcd decide`, and
// nothing is written (iss-2612201903496156).
func TestQueueStepActRefusesAStepWithNoClassUnderAuto(t *testing.T) {
	root, o := awayFor(t)
	_, err := QueueStepAct(root, "choose the review round count", "", true, o)
	if !errors.Is(err, ErrActRequired) || !strings.Contains(err.Error(), "abcd decide") {
		t.Fatalf("err = %v, want ErrActRequired naming abcd decide", err)
	}
	if q := queueOf(t, root, o); len(q) != 0 {
		t.Fatalf("queue = %+v, want nothing written", q)
	}
}

// TestQueueStepActTakesAnAskedForOrCriticalMatter: the two classes the
// question check takes beside the reserved acts are queued too, each with its
// reason, so neither is decided for a person who is away.
func TestQueueStepActTakesAnAskedForOrCriticalMatter(t *testing.T) {
	root, o := awayFor(t)
	for class, step := range map[string]string{
		"asked-for": "you asked about the storage format",
		"critical":  "the harm is lost work on every run",
	} {
		if _, err := QueueStepAct(root, step, class, true, o); err != nil {
			t.Errorf("%s: %v", class, err)
		}
	}
	if q := queueOf(t, root, o); len(q) != 2 {
		t.Fatalf("queue = %+v, want both steps", q)
	}
	for step, class := range map[string]string{
		"storage format":                   "asked-for",
		"the storage format changes today": "critical",
		"harm done":                        "critical",
	} {
		if _, err := QueueStepAct(root, step, class, true, o); !errors.Is(err, ErrActMatterUnsaid) {
			t.Errorf("%s %q: err = %v, want ErrActMatterUnsaid", class, step, err)
		}
	}
	for _, class := range Matters {
		if !strings.Contains(QuestionRoute(true), "`--act "+class+"`") || strings.Contains(QuestionRoute(false), "`--act "+class+"`") {
			t.Errorf("the route under auto alone names %s", class)
		}
	}
}

// TestQueueStepActKeepsTheClassWithTheStep: a valid class under auto is
// accepted and stored with the step.
func TestQueueStepActKeepsTheClassWithTheStep(t *testing.T) {
	root, o := awayFor(t)
	if _, err := QueueStepAct(root, "approve the embargo close", "embargo-approve", true, o); err != nil {
		t.Fatal(err)
	}
	q := queueOf(t, root, o)
	if len(q) != 1 || q[0].Act != "embargo-approve" {
		t.Fatalf("queue = %+v, want the step with its class", q)
	}
}

// TestQueueStepActRefusesAnUnknownClass: a class outside the set is refused,
// naming the set, in auto or not, and nothing is written.
func TestQueueStepActRefusesAnUnknownClass(t *testing.T) {
	root, o := awayFor(t)
	for _, auto := range []bool{true, false} {
		_, err := QueueStepAct(root, "step", "design-choice", auto, o)
		if !errors.Is(err, ErrActUnknown) || !strings.Contains(err.Error(), "release-signoff") {
			t.Fatalf("auto=%v: err = %v, want ErrActUnknown naming the set", auto, err)
		}
	}
	if q := queueOf(t, root, o); len(q) != 0 {
		t.Fatalf("queue = %+v, want nothing written", q)
	}
}

// TestQueueStepActOutsideAutoTakesNoClass: outside auto the class stays
// optional, and a step queued without one carries none.
func TestQueueStepActOutsideAutoTakesNoClass(t *testing.T) {
	root, o := awayFor(t)
	if _, err := QueueStepAct(root, "push feat/x", "", false, o); err != nil {
		t.Fatal(err)
	}
	if q := queueOf(t, root, o); len(q) != 1 || q[0].Act != "" {
		t.Fatalf("queue = %+v, want one step with no class", q)
	}
}

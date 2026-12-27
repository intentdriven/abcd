package modelapi

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// A wait for the first byte that is longer than the limit between a stream's
// events holds for the first event too: a provider that sends its headers at
// once and thinks for longer than that limit is still waited for. The short
// times stand in for the ten and more minutes of a real call.
func TestARaisedWaitOutlastsTheEventLimit(t *testing.T) {
	l := StartLimits(HoldForAnswer(context.Background()), time.Minute, time.Minute)
	defer l.Stop()
	l.Send(600 * time.Millisecond)
	l.WatchEvents(20 * time.Millisecond)
	time.Sleep(150 * time.Millisecond)
	if err := l.Context().Err(); err != nil {
		t.Fatalf("the event limit ended the call inside the wait: %v", context.Cause(l.Context()))
	}
	select {
	case <-l.Context().Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the call never ended")
	}
	w := testWire("provider.test")
	w.FirstByte = 600 * time.Millisecond
	got := w.CallError(l, l.Context().Err())
	if !errors.Is(got, ErrFirstByteLimit) || !strings.Contains(got.Error(), "600ms") {
		t.Fatalf("the refusal is %v", got)
	}
}

// Once an event has arrived the event limit is the one that was set.
func TestTheEventLimitHoldsAfterTheFirstEvent(t *testing.T) {
	l := StartLimits(HoldForAnswer(context.Background()), time.Minute, time.Minute)
	defer l.Stop()
	l.Send(30 * time.Second)
	l.WatchEvents(20 * time.Millisecond)
	l.Event()
	select {
	case <-l.Context().Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the event limit did not come back")
	}
}

// Every time limit that ends a call before its answer begins says so to the
// caller, whichever it was; one that ends an answer part way does not.
func TestATimeLimitBeforeTheAnswerIsToldApart(t *testing.T) {
	for name, tc := range map[string]struct {
		wait, total, events time.Duration
		alive, event, want  bool
	}{
		"the event limit, keep-alives only": {wait: 10 * time.Millisecond, total: time.Minute, events: 50 * time.Millisecond, alive: true, want: true},
		"the whole call's limit":            {wait: 10 * time.Second, total: 20 * time.Millisecond, want: true},
		"the whole call, mid answer":        {wait: 10 * time.Second, total: 200 * time.Millisecond, events: time.Minute, alive: true, event: true},
	} {
		t.Run(name, func(t *testing.T) {
			l := StartLimits(context.Background(), tc.total, time.Minute)
			defer l.Stop()
			l.Send(tc.wait)
			if tc.events > 0 {
				l.WatchEvents(tc.events)
			}
			if tc.alive {
				l.alive()
			}
			if tc.event {
				l.Event()
			}
			select {
			case <-l.Context().Done():
			case <-time.After(30 * time.Second):
				t.Fatal("the call never ended")
			}
			if got := testWire("provider.test").CallError(l, l.Context().Err()); errors.Is(got, ErrFirstByteLimit) != tc.want {
				t.Fatalf("%v", got)
			}
		})
	}
}

// A held call whose provider opens its stream, sends one keep-alive and says
// no more is waited for as long as the wait says, past the silence limit; the
// silence limit is the set one again once the answer has begun.
func TestAHeldWaitOutlastsAKeepAliveAndSilence(t *testing.T) {
	l := StartLimits(HoldForAnswer(context.Background()), time.Minute, 20*time.Millisecond)
	defer l.Stop()
	l.Send(600 * time.Millisecond)
	l.WatchEvents(50 * time.Millisecond)
	l.alive()
	time.Sleep(200 * time.Millisecond)
	if err := l.Context().Err(); err != nil {
		t.Fatalf("the call was ended inside the wait: %v", context.Cause(l.Context()))
	}
	select {
	case <-l.Context().Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the call never ended")
	}
	if got := testWire("provider.test").CallError(l, l.Context().Err()); !errors.Is(got, ErrFirstByteLimit) {
		t.Fatalf("the refusal does not say no answer began: %v", got)
	}

	l = StartLimits(HoldForAnswer(context.Background()), time.Minute, 20*time.Millisecond)
	defer l.Stop()
	l.Send(30 * time.Second)
	l.WatchEvents(time.Minute)
	l.alive()
	l.Event()
	select {
	case <-l.Context().Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the silence limit did not come back with the answer")
	}
}

// A caller that only names its waits, as oracle's connect does with its total
// limit as the first-byte wait, is ended by the silence and event limits as it
// always was.
func TestAnUnheldWaitLeavesTheOtherLimitsAsTheyWere(t *testing.T) {
	for name, tc := range map[string]struct {
		alive bool
		want  string
	}{
		"silence after a keep-alive": {true, "in the middle of its answer"},
		"no event":                   {false, "no answer within 50ms"},
	} {
		t.Run(name, func(t *testing.T) {
			idle := time.Minute
			if tc.alive {
				idle = 20 * time.Millisecond
			}
			l := StartLimits(context.Background(), 30*time.Second, idle)
			defer l.Stop()
			l.Send(30 * time.Second)
			l.WatchEvents(50 * time.Millisecond)
			if tc.alive {
				l.alive()
			}
			select {
			case <-l.Context().Done():
			case <-time.After(10 * time.Second):
				t.Fatal("a limit that used to end the call no longer does")
			}
			got := testWire("provider.test").CallError(l, l.Context().Err())
			if !strings.Contains(got.Error(), tc.want) {
				t.Fatalf("%v", got)
			}
			if tc.alive && errors.Is(got, ErrFirstByteLimit) {
				t.Fatalf("an unheld call's silence is told as before its answer: %v", got)
			}
		})
	}
}

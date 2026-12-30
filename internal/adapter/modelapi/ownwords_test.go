package modelapi

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestACallSaysWhichOfItsEndingsAreAbcdsWordsAlone: a call its caller ended is
// said in abcd's own sentence and says so; a fault in the transport's words
// does not.
func TestACallSaysWhichOfItsEndingsAreAbcdsWordsAlone(t *testing.T) {
	w := Wire{Prefix: "x", Host: "example.invalid", Total: time.Minute}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	passed, done := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer done()
	fault := errors.New("a fault the other end worded")
	for name, tc := range map[string]struct {
		ctx   context.Context
		alone bool
	}{
		"cancelled":             {cancelled, true},
		"the caller's deadline": {passed, true},
		"a transport fault":     {context.Background(), false},
	} {
		l := StartLimits(tc.ctx, time.Minute, time.Minute)
		err := w.CallError(l, fault)
		l.Stop()
		if got := errors.Is(err, ErrOwnWords); got != tc.alone {
			t.Errorf("%s: says it is abcd's words alone = %v, want %v: %v", name, got, tc.alone, err)
		}
	}
}

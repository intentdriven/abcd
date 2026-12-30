package probe

// The limit on one line, tried on a program that only sleeps and on one that
// only prints: no shell is started.

import (
	"context"
	"testing"
	"time"
)

func TestRunOneStopsAtItsLimitAndSaysSo(t *testing.T) {
	got := runOne(context.Background(), []string{"/bin/sleep", "30"}, t.TempDir(), nil, 200*time.Millisecond)
	if !got.TimedOut || got.Exit == 0 {
		t.Errorf("got %+v, want a line stopped at its limit", got)
	}
}

func TestRunOneKeepsWhatWasPrintedAndTheExit(t *testing.T) {
	got := runOne(context.Background(), []string{"/bin/echo", "a"}, t.TempDir(), nil, 10*time.Second)
	if got.TimedOut || got.Exit != 0 || got.Stdout != "a\n" || got.Truncated {
		t.Errorf("got %+v", got)
	}
}

package matrix

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestARunHoldsToWhatThePersonWasTold: the front door says what holds for the
// fence from its own reading of the switch, and the launch holds to that word,
// not to one the switch was changed to meanwhile.
func TestARunHoldsToWhatThePersonWasTold(t *testing.T) {
	r, m, rec, key, logs := refusalLab(t, "https://api.anthropic.com/v1", "")
	home := os.Getenv("HOME")
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	// The switch asks for no fence by now; the person was told of one.
	_, err := LaunchCopies(Told(context.Background(), true), r.Root(), home, m.ID, rec.RunID, &key)
	var fl *runner.Failure
	if !errors.As(err, &fl) || fl.Reason != runner.ReasonFenced {
		t.Fatalf("want the launch stopped for the fence, got %v", err)
	}
	if h := handOffNow(t, r, m, rec, key); h.State != HandOffAwaitingRunner {
		t.Fatalf("the copy was spent: %s, %s", h.State, h.Reason)
	}
	if _, err := os.Stat(filepath.Join(logs, "cwd")); err == nil {
		t.Fatal("the builder's runner was started")
	}
}

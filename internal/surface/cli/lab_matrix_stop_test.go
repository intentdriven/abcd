package cli

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/surface/cli/ask"
)

// A sweep that fails while its context is stopped ends as a stop, exit 130, even
// where the failure is not the context's own error (a git call the stop killed);
// the same failure under a live context is a bundling that failed, exit 2.
func TestAFailedSweepUnderAStopIsAStop(t *testing.T) {
	home := t.TempDir()
	for _, c := range []struct {
		name string
		stop bool
		want int
	}{{"live", false, 2}, {"stopped", true, ask.ExitInterrupted}} {
		t.Run(c.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if c.stop {
				cancel()
			}
			_, err := bundleScored(ctx, filepath.Join(home, "no-repo"), home, "lab-1", "mx-261217000000-0000")
			if err == nil {
				t.Fatal("a sweep of a lab that is not there did not fail")
			}
			if c.stop && errors.Is(err, context.Canceled) != true {
				t.Errorf("the failure %v does not read as the stop", err)
			}
			var ex *exitError
			if failure := bundleFailure("abcd lab matrix review", "the review is drawn", err); !errors.As(failure, &ex) || ex.Code != c.want {
				t.Errorf("bundleFailure = %v; want exit %d", failure, c.want)
			}
		})
	}
}

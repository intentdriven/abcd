package loop

// afterlane_refused_test.go holds the watch of the ask to stop after the lane
// on a drive that refuses to start: the watch run starts ends with the run,
// whichever way the start is refused, so no goroutine outlives a refused
// drive.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestARefusedStartEndsTheWatchOfTheAskToStopAfterTheLane: a start refused at
// its hold, and one refused because a check of hooked git commands is already
// set in the process, each end the watch of the ask with the run, and an ask
// after either is refused as the drive's end refuses it. Watched failing:
// both left the watch running.
func TestARefusedStartEndsTheWatchOfTheAskToStopAfterTheLane(t *testing.T) {
	refused := func(t *testing.T, refuse func(t *testing.T)) {
		t.Helper()
		repo, _, _ := hookedOrigin(t)
		refuse(t)
		a := NewAfterLane()
		tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Say: func(string) {}, AfterLane: a})
		if _, err := tm.run(context.Background()); err == nil {
			t.Fatal("premise: the start was not refused")
		}
		if tm.after.stop != nil {
			t.Fatal("the watch of the ask still runs after the refused start")
		}
		if _, _, err := a.Ask(AfterLaneKeys, time.Now()); !errors.Is(err, ErrAfterLaneEnded) {
			t.Fatalf("an ask after the refused start: %v, want %v", err, ErrAfterLaneEnded)
		}
	}
	t.Run("at its hold", func(t *testing.T) {
		refused(t, func(t *testing.T) {
			was := remoteHeadTip
			t.Cleanup(func() { remoteHeadTip = was })
			remoteHeadTip = func(context.Context, func(context.Context, string, ...string) (string, error), string, string) (string, string, error) {
				return "main", strings.Repeat("1", 40), nil
			}
		})
	})
	t.Run("with a check already set", func(t *testing.T) {
		refused(t, func(t *testing.T) {
			unset, err := gitutil.SetBeforeHookedGitAt(func(string, []string) error { return nil })
			if err != nil {
				t.Fatalf("premise: %v", err)
			}
			t.Cleanup(unset)
		})
	})
}

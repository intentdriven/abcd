package runner

import (
	"context"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
)

// codex_launch_end_test.go is what a Review holds a launch to and reads of it
// as it ends.

// review asks the rig's codex for one review bounded by timeout, admit running
// where the repository is admitted, and returns what Judge was given too.
func (r codexRig) review(t *testing.T, timeout time.Duration, admit func()) (reply, judged CodexReply, err error) {
	t.Helper()
	signedInProfile(t, r.home)
	reply, err = r.codex.Review(context.Background(), CodexReview{Role: r.req.Role, Dir: r.req.Dir, Prompt: "p", Timeout: timeout,
		Admit: func([]string) (string, error) {
			admit()
			return "listed", nil
		},
		Still: func(string) error { return nil },
		Judge: func(got CodexReply) (bool, error) {
			judged = got
			return false, nil
		}})
	return reply, judged, err
}

// A reset time codex names only in an error event, with no failed turn, is
// read as one a failed turn names.
func TestAResetNamedByAnErrorEventAloneIsRead(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	codextest.Put(t, rig.record, codextest.Events, codextest.Stream(
		map[string]any{"type": "turn.started"},
		map[string]any{"type": "error", "message": "You've hit your usage limit. Try again at Jan 2nd, 2030 3:05 PM."},
	))
	codextest.Put(t, rig.record, codextest.Exit, "1")
	_, judged, err := rig.review(t, time.Minute, func() {})
	if err != nil || judged.Waits == "" {
		t.Fatalf("premise: the run waits on the allowance: %+v %v", judged, err)
	}
	if want := time.Date(2030, 1, 2, 15, 5, 0, 0, time.UTC); !judged.ResetsAt.Equal(want) {
		t.Fatalf("ResetsAt = %v, want %v", judged.ResetsAt, want)
	}
}

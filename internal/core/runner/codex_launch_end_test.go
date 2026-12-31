package runner

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/abcdhome"
)

// codex_launch_end_test.go is what a Review holds a launch to and reads of it
// as it ends.

// review asks the rig's codex for one review bounded by timeout, and returns
// what Judge was given too.
func (r codexRig) review(t *testing.T, timeout time.Duration) (reply, judged CodexReply, err error) {
	t.Helper()
	signedInProfile(t, r.home)
	reply, err = r.codex.Review(context.Background(), CodexReview{Role: r.req.Role, Dir: r.req.Dir, Prompt: "p", Timeout: timeout,
		Admit: func([]string) (string, error) { return "listed", nil },
		Still: func(string) error { return nil },
		Judge: func(got CodexReply) (bool, error) {
			judged = got
			return false, nil
		}})
	return reply, judged, err
}

// checked runs then on what a launch bounded by timeout passed its checks with,
// the profile's slot still held.
func (r codexRig) checked(t *testing.T, timeout time.Duration, then func(codexReady)) {
	t.Helper()
	signedInProfile(t, r.home)
	ran := false
	err := r.codex.ready(context.Background(), Request{Role: r.req.Role, Dir: r.req.Dir, Timeout: timeout},
		func(ready codexReady) error {
			ran = true
			then(ready)
			return nil
		})
	if err != nil || !ran {
		t.Fatalf("premise: the launch passed its checks: %v", err)
	}
}

// launched is launchReview on ready, as Review runs it.
func (r codexRig) launched(ready codexReady) (CodexReply, error) {
	reply := CodexReply{Model: ready.model, Version: ready.version, Hosts: ready.hosts,
		Admitted: "listed", AdmittedAt: time.Now().UTC().Truncate(time.Second)}
	err := r.codex.launchReview(context.Background(), CodexReview{Role: r.req.Role, Dir: r.req.Dir, Prompt: "p",
		Judge: func(CodexReply) (bool, error) { return false, nil }}, ready, &reply)
	return reply, err
}

// The deadline the profile's slot states is the launch's: what has passed of it
// is not given to codex again, and a wait at the load gate, which stretches
// another harness's time, stretches none of this one's. The two later cases set
// the deadline by hand, so neither depends on how long the checks take.
func TestACodexLaunchEndsByTheDeadlineItsSlotStates(t *testing.T) {
	t.Run("it is the one the record states", func(t *testing.T) {
		rig := newCodexRig(t, codexMachine)
		rig.checked(t, time.Hour, func(ready codexReady) {
			data, err := os.ReadFile(abcdhome.Path(rig.home, codexLeaf, codexLocksLeaf, "reviewer.launch.json"))
			var holder codexHolder
			if err == nil {
				err = json.Unmarshal(data, &holder)
			}
			if err != nil {
				t.Fatalf("premise: the slot has its record: %v", err)
			}
			if !ready.deadline.Equal(holder.Deadline) {
				t.Fatalf("the launch is held to %s, the record states %s", ready.deadline, holder.Deadline)
			}
		})
	})
	t.Run("some of it is left", func(t *testing.T) {
		rig := newCodexRig(t, codexMachine)
		// Longer than what is left, and far shorter than a fresh hour: codex
		// ends by itself only where it was given more than the deadline.
		codextest.Put(t, rig.record, codextest.During, "exec /bin/sleep 40\n")
		rig.codex.launch.gateWaiting = func(int) bool { return true }
		rig.codex.launch.gatePoll = 100 * time.Millisecond
		rig.checked(t, time.Hour, func(ready codexReady) {
			// Room for the launch to be recorded on a loaded computer.
			ready.deadline = time.Now().Add(12 * time.Second)
			reply, err := rig.launched(ready)
			if err != nil || !reply.Sent {
				t.Fatalf("premise: codex was started: %+v %v", reply, err)
			}
			if !strings.Contains(reply.Broke, "did not finish within the time allowed") ||
				strings.Contains(reply.Broke, "(1h") || strings.Contains(reply.Broke, "load gate") {
				t.Fatalf("codex was not ended at what was left of the deadline: %q", reply.Broke)
			}
		})
	})
	t.Run("none of it is left", func(t *testing.T) {
		rig := newCodexRig(t, codexMachine)
		rig.checked(t, time.Hour, func(ready codexReady) {
			ready.deadline = time.Now().Add(-time.Second)
			reply, err := rig.launched(ready)
			started := slices.ContainsFunc(calls(rig.record), func(c string) bool { return c != "--version" })
			if err == nil || reply.Sent || started {
				t.Fatalf("codex was started past its deadline: %v %+v %v", started, reply, err)
			}
		})
	})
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
	_, judged, err := rig.review(t, time.Minute)
	if err != nil || judged.Waits == "" {
		t.Fatalf("premise: the run waits on the allowance: %+v %v", judged, err)
	}
	if want := time.Date(2030, 1, 2, 15, 5, 0, 0, time.UTC); !judged.ResetsAt.Equal(want) {
		t.Fatalf("ResetsAt = %v, want %v", judged.ResetsAt, want)
	}
}

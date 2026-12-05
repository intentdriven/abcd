package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// retryEventsRel is the recording of what a drive sends for a lane it set
// aside and then tried again, as TestARetriedSetAsideLaneIsWorkedUnderItsRun
// records it: the drive screen's test replays it (internal/surface/cli,
// TestDriveScreenPrintsARetriedLanesOutcomeLive), so the screen is proven on
// the events the loop sends for a retry, not on a feed written by hand.
const retryEventsRel = "testdata/drive-retry-set-aside.jsonl"

// retryEvent is one recorded event, the fields the drive screen's model reads
// to place it, free of ids, times and paths.
type retryEvent struct {
	Kind  string `json:"kind"`
	Stage string `json:"stage,omitempty"`
	Round int    `json:"round,omitempty"`
	Role  string `json:"role,omitempty"`
	Quiet bool   `json:"quiet,omitempty"`
	PR    int    `json:"pr,omitempty"`
}

// TestARetriedSetAsideLaneIsWorkedUnderItsRun: a lane set aside and then
// tried again (retrySetAside) is worked under the run it was set aside with:
// after the set-aside its run's next events are its stages' work, under the
// same run id and with no lane opened, up to its landing; a lane set aside at
// its landing goes on with the landing's end, with no stage started. The run's events from
// the set-aside on are the recording at retryEventsRel; ABCD_RETRY_GOT names
// a folder to write it to instead of comparing.
func TestARetriedSetAsideLaneIsWorkedUnderItsRun(t *testing.T) {
	w, run, home := setAsideBlockedByOther(t)
	var events []DriveEvent
	setAsideUntil(t, w, home, 4, func(o *TerminalOptions) {
		stopAtEmptyLook(o, make(chan struct{}))
		say := o.Say
		o.Event = func(e DriveEvent) {
			events = append(events, e)
			if e.Quiet {
				return
			}
			say(e.Sentence)
			if strings.HasPrefix(e.Sentence, "set aside ") {
				claimProcs(t, claimShell, claimDrive, claimLogin, claimShell, claimDrive)
			}
		}
	})
	var got []retryEvent
	aside, worked, landed := false, false, false
	for _, e := range events {
		if e.Run != run.RunID || e.Kind == EventActivity || e.Kind == EventStillRunning || e.Kind == EventNote {
			continue
		}
		if e.Kind == EventSetAside {
			aside = true
		}
		if !aside {
			continue
		}
		switch e.Kind {
		case EventOpened:
			t.Fatalf("the lane tried again was opened as a new lane: %+v", e)
		case EventStageStarted, EventStageDone, EventRoundFailed, EventRoundNotRun, EventWait:
			worked = worked || !e.Quiet
		case EventLanded:
			landed = true
		}
		got = append(got, retryEvent{Kind: e.Kind, Stage: e.Stage, Round: e.Round, Role: e.Role, Quiet: e.Quiet, PR: e.PR})
	}
	if !aside || !worked || !landed {
		t.Fatalf("the lane set aside is worked under its run and lands: set aside %v, worked %v, landed %v\n%s", aside, worked, landed, w.said())
	}
	var b strings.Builder
	for _, e := range got {
		line, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	if dir := os.Getenv("ABCD_RETRY_GOT"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(retryEventsRel)), []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(filepath.FromSlash(retryEventsRel))
	if err != nil {
		t.Fatalf("no recording to compare (write one with ABCD_RETRY_GOT): %v", err)
	}
	if string(want) != b.String() {
		t.Fatalf("the retried lane's events differ from the recording %s:\ngot\n%s\nwant\n%s", retryEventsRel, b.String(), want)
	}
}

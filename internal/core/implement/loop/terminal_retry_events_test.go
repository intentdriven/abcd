package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// retryEventsRel is the recording of what a drive sends for a lane it set
// aside at its landing and then tried again, as
// TestARetriedSetAsideLaneIsWorkedUnderItsRun records it, and
// retryWorkEventsRel the recording for a lane set aside before its
// implementer's stage, as TestARetriedSetAsideLaneWorksItsStagesUnderItsRun
// records it: the drive screen's tests replay both (internal/surface/cli,
// TestDriveScreenPrintsARetriedLanesOutcomeLive and
// TestDriveScreenHasTheCardOfARetriedLaneWhileItWorks), so the screen is
// proven on the events the loop sends for a retry, not on a feed written by
// hand.
const (
	retryEventsRel     = "testdata/drive-retry-set-aside.jsonl"
	retryWorkEventsRel = "testdata/drive-retry-set-aside-work.jsonl"
)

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
// after the set-aside its run's next events come under the same run id, with
// no lane opened, up to its landing. A lane set aside at its landing, as this
// one is, sends its landing next, with no stage's work between. The run's events from
// the set-aside on are the recording at retryEventsRel; ABCD_RETRY_GOT names
// a folder to write it to instead of comparing.
func TestARetriedSetAsideLaneIsWorkedUnderItsRun(t *testing.T) {
	recordRetry(t, StageValidate, retryEventsRel, false)
}

// TestARetriedSetAsideLaneWorksItsStagesUnderItsRun: a lane set aside before
// its implementer's stage and then tried again works its stages under the
// run it was set aside with, the card's work between the set-aside and the
// landing, with no lane opened. The run's events from the set-aside on are
// the recording at retryWorkEventsRel; ABCD_RETRY_GOT names a folder to
// write it to instead of comparing.
func TestARetriedSetAsideLaneWorksItsStagesUnderItsRun(t *testing.T) {
	recordRetry(t, StageBrief, retryWorkEventsRel, true)
}

// recordRetry drives a lane left in progress after the stage at, set aside
// for a live driver elsewhere and tried again once that driver is gone, and
// compares its run's events from the set-aside on with the recording at rel,
// or writes them to the folder ABCD_RETRY_GOT names. work says whether a
// stage's work comes between the set-aside and the landing.
func recordRetry(t *testing.T, at Stage, rel string, work bool) {
	t.Helper()
	w, run, home := setAsideBlockedAt(t, at)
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
	aside, landed, worked := false, false, false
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
		case EventLanded:
			landed = true
		case EventSetAside:
		default:
			if !landed && !e.Quiet {
				worked = true
			}
		}
		got = append(got, retryEvent{Kind: e.Kind, Stage: e.Stage, Round: e.Round, Role: e.Role, Quiet: e.Quiet, PR: e.PR})
	}
	if !aside || !landed {
		t.Fatalf("the lane set aside lands under its run: set aside %v, landed %v\n%s", aside, landed, w.said())
	}
	if worked != work {
		t.Fatalf("a stage's work between the set-aside and the landing: %v, want %v\n%+v", worked, work, got)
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
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(rel)), []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("no recording to compare (write one with ABCD_RETRY_GOT): %v", err)
	}
	if string(want) != b.String() {
		t.Fatalf("the retried lane's events differ from the recording %s:\ngot\n%s\nwant\n%s", rel, b.String(), want)
	}
}

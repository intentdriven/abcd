package cilimits

import (
	"strings"
	"testing"
	"time"
)

func envelopeOf(t *testing.T, body string) *Envelope {
	t.Helper()
	e, err := readEnvelope(writeEnvelope(t, body))
	if err != nil || e == nil {
		t.Fatalf("readEnvelope = %v, %v", e, err)
	}
	return e
}

// TestARaiseRestoresTheRoomRoundedUpAndMovesTheQueueFirst: eighteen days on
// from 6 December the line stands at about 80 minutes at the horizon's end;
// with 10 minutes' room and the watchdog's 5, the job's cap is proposed from 85
// to 100, rounded up to five minutes, and since 100 no longer sits 5 minutes
// under the queue's 90, the queue's timeout is proposed to 105, named first.
func TestARaiseRestoresTheRoomRoundedUpAndMovesTheQueueFirst(t *testing.T) {
	later := dec6.AddDate(0, 0, 18)
	f := evaluate(loopRace, growth(-35, 18), later, Defaults)
	r, why := propose(f, loopRace, envelopeOf(t, goodEnvelope), 90)
	if r == nil {
		t.Fatalf("no raise proposed: %s", why)
	}
	want := Raise{Job: "ubuntu-loop-race", JobCapFrom: 85, JobCapTo: 100, QueueFrom: 90, QueueTo: 105}
	if *r != want {
		t.Fatalf("Propose = %+v; want %+v", *r, want)
	}
	if w := raiseWords(*r); !strings.HasPrefix(w, "the merge queue's check timeout from 90 to 105 minutes first") {
		t.Errorf("raiseWords = %q; want the queue's raise named first", w)
	}
}

// TestNoEnvelopeOrNoWarningProposesNothing: an absent envelope proposes
// nothing and says so; a figure whose warning does not hold proposes nothing.
func TestNoEnvelopeOrNoWarningProposesNothing(t *testing.T) {
	f := Figure{Job: "ubuntu-loop-race", Warning: true, projected: 90 * time.Minute}
	if r, why := propose(f, loopRace, nil, 90); r != nil || !strings.Contains(why, EnvelopeRelPath) {
		t.Fatalf("Propose with no envelope = %+v, %q; want nothing, naming the envelope", r, why)
	}
	f.Warning = false
	if r, _ := propose(f, loopRace, envelopeOf(t, goodEnvelope), 90); r != nil {
		t.Fatalf("Propose with no warning = %+v; want nothing", r)
	}
}

// TestARaiseIsCutAtTheCeilingAndNeverPast120: a raise the job's ceiling cuts
// is marked cut; one that meets a cap already at its ceiling is not proposed
// and says only speed work remains; and however far the trend runs, the
// queue's timeout is never proposed past 120 minutes.
func TestARaiseIsCutAtTheCeilingAndNeverPast120(t *testing.T) {
	f := Figure{Job: "ubuntu-loop-race", Warning: true, projected: 81 * time.Minute}
	low := strings.Replace(goodEnvelope, `"ceiling_minutes":110`, `"ceiling_minutes":95`, 1)
	r, _ := propose(f, loopRace, envelopeOf(t, low), 90)
	if r == nil || r.JobCapTo != 95 || !r.Cut || r.QueueTo != 100 {
		t.Fatalf("Propose under a 95-minute ceiling = %+v; want the cap to 95, cut, and the queue to 100", r)
	}
	atCeiling := Limit{Key: "ubuntu-loop-race", Job: "ubuntu-loop-race", CapMinutes: 110, WatchdogMarginMinutes: 5}
	near := Figure{Job: "ubuntu-loop-race", Warning: true, projected: 100 * time.Minute}
	if r, why := propose(near, atCeiling, envelopeOf(t, goodEnvelope), 120); r != nil || !strings.Contains(why, "only speed work remains") {
		t.Fatalf("Propose at the ceiling = %+v, %q; want nothing, and only speed work left", r, why)
	}
	huge := Figure{Job: "suite", Warning: true, projected: 300 * time.Minute}
	suite := Limit{Key: "suite", Job: "suite", CapMinutes: 100, WatchdogMarginMinutes: 5}
	r, _ = propose(huge, suite, envelopeOf(t, goodEnvelope), 105)
	if r == nil || r.QueueTo > QueueCeilingMaxMinutes || r.JobCapTo > QueueCeilingMaxMinutes-5 || !r.Cut {
		t.Fatalf("Propose for a run far past every ceiling = %+v; want the queue at most 120, the cap at most 115, cut", r)
	}
}

// TestNoMergeQueueRecordedMovesNoQueueTimeout: where the mirror records no
// merge queue, the raise moves the job's cap alone.
func TestNoMergeQueueRecordedMovesNoQueueTimeout(t *testing.T) {
	f := Figure{Job: "ubuntu-loop-race", Warning: true, projected: 81 * time.Minute}
	r, why := propose(f, loopRace, envelopeOf(t, goodEnvelope), 0)
	if r == nil || r.QueueFrom != 0 || r.QueueTo != 0 || r.JobCapTo != 100 {
		t.Fatalf("Propose with no queue recorded = %+v (%s); want the cap to 100 and no queue raise", r, why)
	}
}

// TestARoomAlreadyMetIsNotCalledACeiling: when the job's cap already leaves
// the envelope's room above the trend, no raise is proposed and the reason
// says the room is met, not that the cap stands at its ceiling.
func TestARoomAlreadyMetIsNotCalledACeiling(t *testing.T) {
	f := Figure{Job: "ubuntu-loop-race", Warning: true, projected: 60 * time.Minute}
	r, why := propose(f, loopRace, envelopeOf(t, goodEnvelope), 90)
	if r != nil || !strings.Contains(why, "already leaves the envelope's room") || strings.Contains(why, "ceiling") {
		t.Fatalf("propose with the room met = %+v, %q; want no raise and the room named as met", r, why)
	}
}

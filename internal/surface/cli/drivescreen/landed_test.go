package drivescreen

import (
	"testing"
	"time"
)

// TestALandedLaneHoldsItsLandingAsThreeStages: the loop's one land stage is
// held as the landing's review, its pull request and the merge queue, each
// passed once the lane landed, the pull request's number kept.
func TestALandedLaneHoldsItsLandingAsThreeStages(t *testing.T) {
	at := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	const issue, run = "iss-2610262032111048", "run-2612111031001048"
	m := &Model{}
	m.Apply(Event{At: at, Kind: KindOpened, Issue: issue, Run: run, Lane: "lane-1"})
	m.Apply(Event{At: at, Kind: KindStageStarted, Issue: issue, Run: run, Lane: "lane-1", Stage: "land", Round: 1})
	m.Apply(Event{At: at.Add(20 * time.Minute), Kind: KindLanded, Issue: issue, Run: run, Lane: "lane-1", Stage: "land", PR: 2081})
	r := m.Find(issue)
	got := map[string]bool{}
	for _, s := range r.Stages {
		got[s.Name] = s.Done()
	}
	for _, name := range []string{"review", "pull request", "merge queue"} {
		if !got[name] {
			t.Fatalf("a landed lane does not hold %s as passed: %v", name, got)
		}
	}
	if _, ok := got["land"]; ok || r.PR != 2081 {
		t.Fatalf("the land stage is held under its own name, or the pull request is lost: %v, #%d", got, r.PR)
	}
}

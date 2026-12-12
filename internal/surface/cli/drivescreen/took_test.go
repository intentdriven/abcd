package drivescreen

import (
	"testing"
	"time"
)

// TestATakeUpMarksTheStagesBeforeItPassed: a lane the drive took up again at
// validate holds worktree, brief and implement as passed, with no time, since
// an earlier drive ran them (iss-2612092211102670); a stage the model saw run
// keeps its rounds.
func TestATakeUpMarksTheStagesBeforeItPassed(t *testing.T) {
	at := time.Date(2026, 12, 9, 10, 13, 0, 0, time.UTC)
	const issue, run = "iss-2612091013019824", "run-2612091013019824"
	m := &Model{}
	m.Apply(Event{At: at, Kind: KindTook, Issue: issue, Run: run, Lane: "lane-1", Stage: "validate"})
	m.Apply(Event{At: at, Kind: KindStageStarted, Issue: issue, Run: run, Lane: "lane-1", Stage: "validate", Round: 1})
	r := m.Find(issue)
	if r == nil {
		t.Fatal("no run for the take-up")
	}
	passed := map[string]*Stage{}
	for _, s := range r.Stages {
		passed[s.Name] = s
	}
	for _, name := range []string{"worktree", "brief", "implement"} {
		s := passed[name]
		if s == nil || !s.Done() {
			t.Fatalf("a lane taken up at validate does not hold %s as passed: %+v", name, r.Stages)
		}
		if s.Took() != 0 {
			t.Fatalf("%s took %s, but this drive never saw it run", name, s.Took())
		}
	}
	if v := passed["validate"]; v == nil || v.Done() || len(v.Rounds) != 1 {
		t.Fatalf("the stage taken up at is running, not passed: %+v", v)
	}
}

package loop

import "testing"

// A lane at its landing says where the landing stands on each event of it:
// its review while nothing is pushed, open once its pull request is, queued
// once it is armed; a take-up of it says the same, with the pull request's
// number, and a lane not at its landing says none.
func TestDriveEventSaysWhereALandingStands(t *testing.T) {
	cases := []struct {
		lane Lane
		want string
	}{
		{Lane{Stage: StageImplement}, ""},
		{Lane{Stage: StageLand, Landing: &Landing{}}, LandingReview},
		{Lane{Stage: StageValidate, Landing: &Landing{Records: "abc"}}, LandingReview},
		{Lane{Stage: StageLand, PR: 2081, Landing: &Landing{Pushed: "abc"}}, LandingOpen},
		{Lane{Stage: StageLand, PR: 2081, Landing: &Landing{Pushed: "abc", Armed: true}}, LandingQueued},
	}
	for _, c := range cases {
		if got := landingOf(c.lane); got != c.want {
			t.Errorf("a lane at %s with landing %+v: %q, want %q", c.lane.Stage, c.lane.Landing, got, c.want)
		}
	}
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	run := State{RunID: evRun, Key: evIssue, Lanes: []Lane{{ID: "lane-1", Key: evIssue, StepTitle: evTitle, Stage: StageLand, PR: 2081,
		Landing: &Landing{Pushed: "abc", Armed: true}}}}
	d.tm.sayTook(run, false)
	if e := d.one(t, EventTook); e.Landing != LandingQueued || e.PR != 2081 {
		t.Fatalf("a lane taken up in the merge queue: %+v", e)
	}
}

// A lane the merge queue dropped is said with the landing dropped, its pull
// request, and the check that failed as its cause; any other parked note
// carries no landing.
func TestDriveEventADroppedLaneNamesItsFailedCheck(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.sayParked([]DrainParked{
		{Issue: evIssue, RunID: evRun, PR: 2081, State: ParkedDropped, Note: "pull request #2081 left main's merge queue", check: "ubuntu-suite"},
		{Issue: "iss-2", RunID: "run-2", PR: 2082, State: ParkedWaiting, Note: "queued it again", acted: true},
	})
	got := d.ofKind(EventNote)
	if len(got) != 2 {
		t.Fatalf("two parked notes, got %+v", got)
	}
	if e := got[0]; e.Landing != LandingDropped || e.PR != 2081 || e.Cause != "ubuntu-suite" {
		t.Fatalf("the dropped lane's note: %+v", e)
	}
	if e := got[1]; e.Landing != "" || e.Cause != "" {
		t.Fatalf("a waiting lane's note: %+v", e)
	}
}

// Each reviewer's verdict on the latest review round is said once, quietly,
// with its role, round, whether it passed and its findings; one still out is
// said when it returns.
func TestDriveEventSaysEachReviewersVerdictOnce(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	l := Lane{ID: "lane-1", Key: evIssue, Stage: StageValidate, Landing: &Landing{}, Validation: []ValidationRound{{Round: 2, Validators: []ValidatorRun{
		{Role: RoleRuthless, Verdict: "SHIP", Pass: true},
		{Role: RoleSecurity, Verdict: "FIX_FIRST", Findings: []Finding{{File: "a.go", Line: 3}, {File: "b.go", Line: 9}}},
		{Role: RoleAuditor},
	}}}}
	d.tm.sayVerdicts(evRun, l)
	d.tm.sayVerdicts(evRun, l)
	got := d.ofKind(EventVerdict)
	if len(got) != 2 {
		t.Fatalf("two verdicts said once each, got %+v", got)
	}
	if e := got[0]; e.Role != RoleRuthless || !e.Passed || e.Cause != "SHIP" || e.Round != 2 || !e.Quiet || e.Landing != LandingReview || e.Stage != string(StageValidate) {
		t.Fatalf("the passing verdict: %+v", e)
	}
	if e := got[1]; e.Role != RoleSecurity || e.Passed || len(e.Findings) != 2 || e.Findings[1] != RoleSecurity+": b.go:9" {
		t.Fatalf("the failing verdict: %+v", e)
	}
	l.Validation[0].Validators[2].Verdict, l.Validation[0].Validators[2].Pass = "PASS", true
	d.tm.sayVerdicts(evRun, l)
	if got := d.ofKind(EventVerdict); len(got) != 3 || got[2].Role != RoleAuditor {
		t.Fatalf("the verdict that returned later: %+v", got)
	}
}

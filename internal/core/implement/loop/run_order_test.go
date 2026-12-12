package loop

import (
	"os"
	"testing"
	"time"
)

// TestRunsListsTwoRunsMintedInOneSecondInStartOrder: a run id is the second it
// was minted in plus four random digits, so two runs minted in one second sort
// by the digits, not by which started first. Runs lists them oldest first by
// when each was created, the id breaking only a tie.
func TestRunsListsTwoRunsMintedInOneSecondInStartOrder(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	now := time.Date(2026, 10, 26, 14, 13, 40, 0, time.UTC)
	start, err := Start(repo.Root(), "itd-10", Options{Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	older, err := ReadState(repo.Root(), start.RunID)
	if err != nil {
		t.Fatal(err)
	}
	// The later run's id sorts first: same second, smaller digits.
	newer := older
	newer.RunID = "run-2610261413400000"
	if newer.RunID >= older.RunID {
		older.RunID = "run-2610261413409999"
		if err := os.Rename(repo.Root()+"/"+runRel(start.RunID), repo.Root()+"/"+runRel(older.RunID)); err != nil {
			t.Fatal(err)
		}
	}
	newer.CreatedAt = now.Add(time.Minute)
	newer.UpdatedAt = newer.CreatedAt
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.Mkdir(runRel(newer.RunID), dirPerm); err != nil {
		t.Fatal(err)
	}
	for _, st := range []State{older, newer} {
		if err := writeState(root, st); err != nil {
			t.Fatal(err)
		}
	}
	runs, err := Runs(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 || runs[0].RunID != older.RunID || runs[1].RunID != newer.RunID {
		var got []string
		for _, r := range runs {
			got = append(got, r.RunID)
		}
		t.Fatalf("Runs lists %v, want the run created first (%s) before the later one (%s)", got, older.RunID, newer.RunID)
	}
}

// TestARunDatedAheadOfTheClockLendsNoLaterRunItsDate: a run created while the
// clock was set hours ahead is no tie the next run must follow; the run
// started after it is created at the clock's own time, so no reader of its
// creation (outages, liveness) inherits the misset date.
func TestARunDatedAheadOfTheClockLendsNoLaterRunItsDate(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	now := time.Date(2026, 10, 26, 14, 13, 40, 0, time.UTC)
	o := Options{Now: func() time.Time { return now }}
	first, err := Start(repo.Root(), "itd-10", o)
	if err != nil {
		t.Fatal(err)
	}
	ahead, err := ReadState(repo.Root(), first.RunID)
	if err != nil {
		t.Fatal(err)
	}
	// Over, so the next build starts a run of its own, and dated hours ahead.
	ahead.Pending, ahead.Lanes = nil, []Lane{}
	ahead.CreatedAt = now.Add(3 * time.Hour)
	ahead.UpdatedAt = ahead.CreatedAt
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := writeState(root, ahead); err != nil {
		t.Fatal(err)
	}
	next, err := Start(repo.Root(), "itd-10", o)
	if err != nil || next.RunID == ahead.RunID {
		t.Fatalf("a build after the run that is over starts a run of its own: %+v, %v", next, err)
	}
	st, err := ReadState(repo.Root(), next.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if !st.CreatedAt.Equal(now) {
		t.Fatalf("the run started at %s is created at %s, the date of the run ahead of the clock", now, st.CreatedAt)
	}
}

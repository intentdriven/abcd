package loop

import (
	"strings"
	"testing"
	"time"
)

// TestADrainInProgressIsNamedWithItsStartItsLastMoveAndItsLanes: a drain an
// earlier start left in progress is read from the checkout and named with
// when it began and last moved, each with its age, the lanes it has opened,
// its pace by its figures alone, and its cap; with no drain state the line
// says a new drain begins.
func TestADrainInProgressIsNamedWithItsStartItsLastMoveAndItsLanes(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	root := repo.Root()
	none, err := readDrainAge(root)
	if err != nil {
		t.Fatal(err)
	}
	if none.Found || none.line(time.Now()) != "drain: none in this checkout; a new drain begins" {
		t.Errorf("with no drain state: %+v, %q", none, none.line(time.Now()))
	}

	st := writtenDrain()
	st.UpdatedAt = st.StartedAt.Add(26 * time.Hour)
	st.Max = 8
	st.Pace = &Pace{WorkMinutes: PaceValue{Value: 50, Layer: "bundled", Origin: "a hand-chosen origin"},
		PauseMinutes: PaceValue{Value: 10, Layer: "bundled", Origin: "a hand-chosen origin"},
		SubAgents:    PaceValue{Value: 2, Layer: "bundled", Origin: "a hand-chosen origin"}}
	writeDrainAt(t, root, st, DrainSchemaVersion)
	a, err := readDrainAge(root)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Found || !a.Live || a.Lanes != 2 || a.Max != 8 || !a.StartedAt.Equal(st.StartedAt) || !a.UpdatedAt.Equal(st.UpdatedAt) {
		t.Fatalf("the drain in progress reads as %+v", a)
	}
	now := st.StartedAt.Add(3*24*time.Hour + 5*time.Hour)
	want := "drain: in progress, began 2026-10-12T09:00:00Z (3 days ago), last moved 2026-10-13T11:00:00Z (2 days ago), " +
		"2 lanes opened, pace 50/10 minutes with 2 sub-agents, a cap of 8 lanes"
	if got := a.line(now); got != want {
		t.Errorf("line =\n%s\nwant\n%s", got, want)
	}
	if got := a.line(st.UpdatedAt.Add(90 * time.Minute)); !strings.Contains(got, "last moved 2026-10-13T11:00:00Z (1 hour ago)") {
		t.Errorf("an hour and a half on, the last move reads %q", got)
	}
	a.Max, a.Pace, a.Lanes = 0, nil, 1
	if got := a.line(st.UpdatedAt.Add(7 * time.Minute)); !strings.HasSuffix(got, "(7 minutes ago), 1 lane opened, no pace, no cap") {
		t.Errorf("an uncapped drain of one lane reads %q", got)
	}
	if strings.Contains(a.line(now), "hand-chosen") {
		t.Error("the pace's stored origin reaches the line")
	}
}

// TestAnEndedDrainIsNamedAsEnded: an ended drain is named as ended, with when
// and why and the lanes it opened, and the line says a new drain begins; it
// never reads as in progress.
func TestAnEndedDrainIsNamedAsEnded(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	root := repo.Root()
	st := endedDrain()
	writeDrainAt(t, root, st, DrainSchemaVersion)
	a, err := readDrainAge(root)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Found || a.Live {
		t.Fatalf("the ended drain reads as %+v", a)
	}
	got := a.line(st.EndedAt.Add(30 * time.Second))
	if want := "drain: the last ended at its cap, 2026-10-12T12:00:00Z (just now), after opening 2 lanes; a new drain begins"; got != want {
		t.Errorf("line =\n%s\nwant\n%s", got, want)
	}
	if strings.Contains(got, "in progress") {
		t.Errorf("an ended drain reads as in progress: %q", got)
	}
}

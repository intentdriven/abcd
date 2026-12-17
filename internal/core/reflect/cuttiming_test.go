package reflect

import (
	"testing"
	"time"
)

func recordPhase(t *testing.T, root, base, phase string, start time.Time, secs int, refused bool) {
	t.Helper()
	p := CutPhase{Base: base, Phase: phase, Start: start, End: start.Add(time.Duration(secs) * time.Second), Refused: refused}
	if err := RecordCutPhase(root, p); err != nil {
		t.Fatalf("RecordCutPhase(%s): %v", phase, err)
	}
}

// iss-2612170911480630: a cut's phases are timed in the local tier, and the
// sum for one cut names its start, its end and each phase's runs in the order
// a cut runs them, a refused run counted as refused.
func TestCutTimingSumsOneCutsPhases(t *testing.T) {
	r := releaseRepo(t)
	t0 := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	recordPhase(t, r.Root(), "v0.1.0", PhasePreview, t0, 60, false)
	recordPhase(t, r.Root(), "v0.1.0", PhaseEmit, t0.Add(time.Hour), 5, false)
	recordPhase(t, r.Root(), "v0.1.0", PhasePreflight, t0.Add(2*time.Hour), 300, true)
	recordPhase(t, r.Root(), "v0.1.0", PhasePreflight, t0.Add(3*time.Hour), 240, false)
	recordPhase(t, r.Root(), "v0.1.0", PhaseIngest, t0.Add(3*time.Hour+5*time.Minute), 2, false)
	recordPhase(t, r.Root(), "v0.2.0", PhaseEmit, t0.Add(24*time.Hour), 5, false)

	got, ok, err := ReadCutTiming(r.Root(), "v0.1.0")
	if err != nil || !ok {
		t.Fatalf("ReadCutTiming = ok %v, err %v; want the cut", ok, err)
	}
	if !got.Start.Equal(t0) || !got.End.Equal(t0.Add(3*time.Hour+5*time.Minute+2*time.Second)) {
		t.Errorf("span = %s .. %s", got.Start, got.End)
	}
	if got.ElapsedSeconds != 3*3600+5*60+2 {
		t.Errorf("elapsed = %d", got.ElapsedSeconds)
	}
	want := []PhaseTime{
		{Phase: PhasePreview, Runs: 1, Seconds: 60},
		{Phase: PhaseEmit, Runs: 1, Seconds: 5},
		{Phase: PhasePreflight, Runs: 2, Refused: 1, Seconds: 540},
		{Phase: PhaseIngest, Runs: 1, Seconds: 2},
	}
	if len(got.Phases) != len(want) {
		t.Fatalf("phases = %+v, want %+v", got.Phases, want)
	}
	for i := range want {
		if got.Phases[i] != want[i] {
			t.Errorf("phase %d = %+v, want %+v", i, got.Phases[i], want[i])
		}
	}
	if _, ok, err := ReadCutTiming(r.Root(), "v9.9.9"); ok || err != nil {
		t.Errorf("an untimed cut = ok %v, err %v; want neither", ok, err)
	}
}

// The seed shows the release's cut beside the previous release's: v0.2.0 was
// cut from v0.1.0, and v0.1.0, the first release, from no tag.
func TestSeedShowsTheCutTimingBesideThePreviousCuts(t *testing.T) {
	r := releaseRepo(t)
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	recordPhase(t, r.Root(), "", PhaseEmit, t0, 10, false)
	recordPhase(t, r.Root(), "v0.1.0", PhaseEmit, t0.Add(48*time.Hour), 20, false)
	recordPhase(t, r.Root(), "v0.2.0", PhaseEmit, t0.Add(96*time.Hour), 30, false)

	s, err := BuildSeed(r.Root(), "v0.2.0")
	if err != nil {
		t.Fatalf("BuildSeed: %v", err)
	}
	ct := s.CutTiming
	if ct.Unreadable != "" {
		t.Fatalf("unreadable: %s", ct.Unreadable)
	}
	if ct.This == nil || ct.This.Base != "v0.1.0" || ct.This.ElapsedSeconds != 20 {
		t.Errorf("this cut = %+v, want the cut from v0.1.0 (20s)", ct.This)
	}
	if ct.Previous == nil || ct.Previous.Base != "" || ct.Previous.ElapsedSeconds != 10 {
		t.Errorf("previous cut = %+v, want the first cut (10s)", ct.Previous)
	}
}

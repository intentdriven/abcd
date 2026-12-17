package cli

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/reflect"
)

// iss-2612170911480630: a cut times each phase `abcd launch` runs — the
// preview, the emit step, and the ingest step's pre-flight, release record and
// payload render — under the cut's base tag, in the local tier, and a practice
// run times nothing.
func TestLaunchCutTimesEachPhaseItRuns(t *testing.T) {
	r := shipRenderableRepo(t)
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")

	if out, err := shipIn(t, r, "launch", "--dry-run"); exitCodeOf(err) != 0 {
		t.Fatalf("launch --dry-run: %v\n%s", err, out)
	}
	if out, err := shipIn(t, r, "launch", "ship"); exitCodeOf(err) != 0 {
		t.Fatalf("launch ship: %v\n%s", err, out)
	}
	if out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--dry-run"); exitCodeOf(err) != 0 {
		t.Fatalf("launch ship --dry-run: %v\n%s", err, out)
	}
	dest := filepath.Join(t.TempDir(), "payload")
	if out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--payload-dir", dest); exitCodeOf(err) != 0 {
		t.Fatalf("launch ship --changelog-json: %v\n%s", err, out)
	}

	got, ok, err := reflect.ReadCutTiming(r.Root(), "v0.4.0")
	if err != nil || !ok {
		t.Fatalf("ReadCutTiming(v0.4.0) = ok %v, err %v; want the cut timed", ok, err)
	}
	var phases []string
	for _, p := range got.Phases {
		phases = append(phases, p.Phase)
		if p.Runs != 1 || p.Refused != 0 {
			t.Errorf("phase %s = %+v, want one run, not refused (the practice run times nothing)", p.Phase, p)
		}
	}
	want := []string{reflect.PhasePreview, reflect.PhaseEmit, reflect.PhasePreflight, reflect.PhaseIngest, reflect.PhaseRender}
	if strings.Join(phases, ",") != strings.Join(want, ",") {
		t.Errorf("phases = %v, want %v", phases, want)
	}
}

// The retrospective seed shows the release's cut beside the previous one.
func TestReflectSeedShowsTheCutTiming(t *testing.T) {
	r := reflectRepo(t)
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	for _, p := range []reflect.CutPhase{
		{Base: "", Phase: reflect.PhaseEmit, Start: t0, End: t0.Add(90 * time.Second)},
		{Base: "v0.1.0", Phase: reflect.PhasePreflight, Start: t0.Add(48 * time.Hour), End: t0.Add(48*time.Hour + 5*time.Minute), Refused: true},
	} {
		if err := reflect.RecordCutPhase(r.Root(), p); err != nil {
			t.Fatal(err)
		}
	}
	out, err := reflectIn(t, r, "v0.2.0")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("exit = %d, want 0\n%s", code, out)
	}
	for _, want := range []string{
		"this cut:     started 2026-12-03 09:00Z, 5m0s to its last timed phase — preflight 1× 5m0s (1 refused)",
		"previous cut: started 2026-12-01 09:00Z, 1m30s to its last timed phase — emit 1× 1m30s",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the seed does not show %q:\n%s", want, out)
		}
	}
}

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/reflect"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A practice run's planned timing log names no directory above the root it
// runs from: in the main checkout it is root-relative, from a linked worktree
// the main checkout is named by a label, and a log the writer would refuse is
// not planned at all.
func TestTheTimingLogsPlannedPathNamesNothingAboveTheRoot(t *testing.T) {
	r := reflectRepo(t)
	if w, ok := cutTimingWrite(r.Root(), 2); !ok || w.Path != reflect.CutTimingRel || w.Action != dryrun.Create ||
		w.Bytes != 2*cutTimingLineBytes {
		t.Fatalf("the main checkout's plan = %+v, %v; want %s created", w, ok, reflect.CutTimingRel)
	}
	w, ok := cutTimingWrite(cutWorktree(t, r), 1)
	if !ok || w.Path != cutTimingMainLabel+reflect.CutTimingRel || strings.HasPrefix(w.Path, "..") || filepath.IsAbs(w.Path) {
		t.Fatalf("the worktree's plan = %+v, %v; want the main checkout's log by its label", w, ok)
	}
	for _, root := range rootSpellings(t, r.Root()) {
		if strings.Contains(w.Path, root) || strings.Contains(w.Path, filepath.Base(root)) {
			t.Errorf("the worktree's plan names the main checkout %s: %s", root, w.Path)
		}
	}
	blockTimingLog(t, r)
	if w, ok := cutTimingWrite(r.Root(), 1); ok {
		t.Errorf("a log the writer refuses was planned: %+v", w)
	}
}

// rootSpellings is root as given and as the kernel resolves it, the two
// spellings a leaked path can take.
func rootSpellings(t *testing.T, root string) []string {
	t.Helper()
	spellings := []string{root}
	if real, err := filepath.EvalSymlinks(root); err == nil && real != root {
		spellings = append(spellings, real)
	}
	return spellings
}

// blockTimingLog plants a regular file where the cut-timing log's directory
// goes, so every read and write of the log fails.
func blockTimingLog(t *testing.T, r *gittest.Repo) {
	t.Helper()
	r.Write(".abcd/.work.local/logs/launch", "not a directory\n")
}

// cutWorktree adds a linked worktree of r on a new branch and returns its
// path.
func cutWorktree(t *testing.T, r *gittest.Repo) string {
	t.Helper()
	wt := filepath.Join(t.TempDir(), "lane")
	r.Git("worktree", "add", "-q", "-b", "lane", wt)
	return wt
}

// An unreadable timing log is named in the seed without the checkout's path,
// in the JSON and the text alike: the error carries the main checkout's
// absolute path, which machine output never holds.
func TestReflectSeedNamesAnUnreadableTimingLogWithoutItsPath(t *testing.T) {
	r := reflectRepo(t)
	blockTimingLog(t, r)
	for _, args := range [][]string{{"v0.2.0", "--json"}, {"v0.2.0"}} {
		out, err := reflectIn(t, r, args...)
		if code := exitCodeOf(err); code != 0 {
			t.Fatalf("reflect %v: exit = %d, want 0\n%s", args, code, out)
		}
		if !strings.Contains(string(out), "unreadable") && !strings.Contains(string(out), "was not read") {
			t.Errorf("reflect %v does not name the unreadable log:\n%s", args, out)
		}
		for _, root := range rootSpellings(t, r.Root()) {
			if strings.Contains(string(out), root) {
				t.Errorf("reflect %v leaks the checkout's path %s:\n%s", args, root, out)
			}
		}
	}
}

// A timing write that fails refuses nothing: the emit step exits as it would
// and says once on stderr that the phase was not timed.
func TestLaunchShipATimingWriteThatFailsRefusesNothing(t *testing.T) {
	r := shipReadyRepo(t)
	blockTimingLog(t, r)
	out, err := shipIn(t, r, "launch", "ship")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("exit = %d, want 0\n%s", code, out)
	}
	if !strings.Contains(string(out), "the cut's emit phase was not timed") {
		t.Errorf("the failed timing write is not named:\n%s", out)
	}
}

// A pre-flight the gates refuse is timed, as refused.
func TestLaunchShipTimesARefusedPreflightAsRefused(t *testing.T) {
	r := shipRenderableRepo(t)
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	// An uncommitted file the dirty-tree gate refuses.
	if err := os.WriteFile(filepath.Join(r.Root(), "stray.txt"), []byte("uncommitted\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--payload-dir", filepath.Join(t.TempDir(), "payload"))
	if exitCodeOf(err) == 0 {
		t.Fatalf("the dirty tree was not refused:\n%s", out)
	}
	got, ok, rerr := reflect.ReadCutTimingForTest(r.Root(), "v0.4.0")
	if rerr != nil || !ok {
		t.Fatalf("ReadCutTimingForTest = ok %v, err %v; want the refused pre-flight timed", ok, rerr)
	}
	var found bool
	for _, p := range got.Phases {
		if p.Phase == reflect.PhasePreflight {
			found = true
			if p.Runs != 1 || p.Refused != 1 {
				t.Errorf("pre-flight = %+v, want one run, refused", p)
			}
		} else if p.Phase == reflect.PhaseIngest {
			t.Errorf("an ingest was timed after a refused pre-flight: %+v", p)
		}
	}
	if !found {
		t.Errorf("no pre-flight phase in %+v", got.Phases)
	}
}

// A cut made in a linked worktree is timed in the main checkout's log, so it
// outlives the worktree, and nothing lands in the worktree's own tier.
func TestLaunchShipFromALinkedWorktreeTimesInTheMainCheckout(t *testing.T) {
	r := shipReadyRepo(t)
	wt := cutWorktree(t, r)
	t.Chdir(wt)
	if out, err := runCLIErr(t, "launch", "ship"); exitCodeOf(err) != 0 {
		t.Fatalf("launch ship in the worktree: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(r.Root(), filepath.FromSlash(reflect.CutTimingRel))); err != nil {
		t.Errorf("the main checkout holds no timing log: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(wt, filepath.FromSlash(reflect.CutTimingRel))); err == nil {
		t.Errorf("the timing landed in the linked worktree's own tier")
	}
}

// reflect run in a linked worktree reads the main checkout's log.
func TestReflectFromALinkedWorktreeReadsTheMainCheckoutsTiming(t *testing.T) {
	r := reflectRepo(t)
	t0 := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	if err := reflect.RecordCutPhase(r.Root(), reflect.CutPhase{Base: "v0.1.0", Phase: reflect.PhaseEmit, Start: t0, End: t0.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	wt := cutWorktree(t, r)
	t.Chdir(wt)
	out, err := runCLIErr(t, "reflect", "v0.2.0")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("exit = %d, want 0\n%s", code, out)
	}
	if want := "this cut:     started 2026-12-03 09:00Z, 1m0s"; !strings.Contains(string(out), want) {
		t.Errorf("reflect in the worktree does not show %q:\n%s", want, out)
	}
}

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

	got, ok, err := reflect.ReadCutTimingForTest(r.Root(), "v0.4.0")
	if err != nil || !ok {
		t.Fatalf("ReadCutTimingForTest(v0.4.0) = ok %v, err %v; want the cut timed", ok, err)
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

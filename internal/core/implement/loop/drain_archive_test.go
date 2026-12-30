package loop

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// endedDrain is writtenDrain ended at its cap.
func endedDrain() DrainState {
	st := writtenDrain()
	at := st.StartedAt.Add(3 * time.Hour)
	st.UpdatedAt, st.EndedAt, st.Stopped = at, &at, DrainStoppedCap
	return st
}

// archived lists the folder's names, in order.
func archived(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(drainArchiveRel)))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// TestTheEndedDrainsStateIsCopiedUnderRunDrains: the ended drain's state is
// copied, whole, to run/drains/ with the private mode the drain state has; a
// drain in progress is refused, a drain that did nothing is not copied, and a
// symlinked folder is refused with nothing written through it.
func TestTheEndedDrainsStateIsCopiedUnderRunDrains(t *testing.T) {
	root := t.TempDir()
	st := endedDrain()
	now := time.Date(2026, 11, 27, 14, 5, 9, 0, time.UTC)
	rel, err := archiveEndedDrain(root, st, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := drainArchiveRel + "/drain-20261127T140509Z.json"; rel != want {
		t.Fatalf("copy = %q, want %q", rel, want)
	}
	path := filepath.Join(root, filepath.FromSlash(rel))
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm() != filePerm {
		t.Errorf("the copy is %v, want a regular file of mode %v", fi.Mode(), filePerm)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var back DrainState
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	again, err := json.Marshal(back)
	if err != nil {
		t.Fatal(err)
	}
	// An ended drain waits on nothing, so it is stored below the newest version.
	stored := st
	stored.SchemaVersion = drainSchemaVersionUnreviewed
	if want, err := json.Marshal(stored); err != nil || string(again) != string(want) {
		t.Errorf("the copy reads back as\n%s\nwant\n%s", again, want)
	}

	live := writtenDrain()
	if _, err := archiveEndedDrain(root, live, now.Add(time.Hour)); err == nil {
		t.Error("a drain in progress is copied")
	}
	quiet := DrainState{SchemaVersion: DrainSchemaVersion, StartedAt: now, UpdatedAt: now, Stopped: DrainStoppedEmpty, EndedAt: &now,
		Lanes: []DrainLane{}, HandBacks: []DrainRoute{}}
	if rel, err := archiveEndedDrain(root, quiet, now.Add(2*time.Hour)); err != nil || rel != "" {
		t.Errorf("a drain that opened, judged and handed back nothing is copied: %q, %v", rel, err)
	}
	if got := archived(t, root); len(got) != 1 {
		t.Errorf("the folder holds %v, want the one copy", got)
	}

	// The checkout's first drain has no state before it, and copies nothing.
	if rel, err := archiveEndedDrain(t.TempDir(), DrainState{}, now); err != nil || rel != "" {
		t.Errorf("a state with no start = %q, %v, want nothing copied and no error", rel, err)
	}
	// A drain that did no more than ask or take a judgement is worth a copy.
	for name, mod := range map[string]func(*DrainState){
		"took a judgement":   func(q *DrainState) { q.Judgements = []DrainJudgement{{Issue: "iss-1", At: now}} },
		"asked a judgement":  func(q *DrainState) { q.Judging = &DrainJudging{Issue: "iss-1", RequestedAt: now} },
		"lapsed a judgement": func(q *DrainState) { q.Lapsed = []DrainLapse{{Issue: "iss-1"}} },
	} {
		q := quiet
		mod(&q)
		if !drainWorthKeeping(q) {
			t.Errorf("a drain that %s and opened no lane is not worth keeping", name)
		}
	}

	// run/drains symlinked to another folder inside the checkout, or outside
	// it, is refused, and nothing is written through it.
	for _, inside := range []bool{true, false} {
		hostile := t.TempDir()
		away := t.TempDir()
		if inside {
			away = filepath.Join(hostile, "elsewhere")
			if err := os.Mkdir(away, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.MkdirAll(filepath.Join(hostile, filepath.FromSlash(RunRelDir)), 0o700); err != nil {
			t.Fatal(err)
		}
		// Inside the checkout the link is relative, the form os.Root follows
		// on its own, so only the proof of each level refuses it.
		link := away
		if inside {
			link = "../../../elsewhere"
		}
		if err := os.Symlink(link, filepath.Join(hostile, filepath.FromSlash(drainArchiveRel))); err != nil {
			t.Fatal(err)
		}
		if rel, err := archiveEndedDrain(hostile, st, now); err == nil {
			t.Errorf("a run/drains symlinked to a folder inside the checkout (%v) is written through: %q", inside, rel)
		}
		if entries, _ := os.ReadDir(away); len(entries) != 0 {
			t.Errorf("the symlink's target, inside the checkout %v, holds %d entries, want none", inside, len(entries))
		}
	}
}

// TestTheDrainsFolderKeepsTheNewestTwenty: twenty-five copies, two of them in
// one second, leave the newest twenty by the instant and counter in their
// names, and a file that is not a copy is never counted or removed.
func TestTheDrainsFolderKeepsTheNewestTwenty(t *testing.T) {
	root := t.TempDir()
	st := endedDrain()
	base := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	if _, err := archiveEndedDrain(root, st, base); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, filepath.FromSlash(drainArchiveRel), "notes.json")
	if err := os.WriteFile(other, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var made []string
	for i := 1; i < 24; i++ {
		rel, err := archiveEndedDrain(root, st, base.Add(time.Duration(i)*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		made = append(made, filepath.Base(rel))
	}
	clash, err := archiveEndedDrain(root, st, base.Add(23*time.Minute+400*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	if want := drainArchiveRel + "/drain-20261127T092300Z-2.json"; clash != want {
		t.Fatalf("a second copy in one second = %q, want %q", clash, want)
	}
	made = append(made, filepath.Base(clash))
	want := append(made[len(made)-drainArchiveKeep:], "notes.json")
	got := archived(t, root)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("the folder holds\n%v\nwant\n%v", got, want)
	}
}

// TestTheArchivesNameIsChosenByNoStateField: the copy's name is the move's
// clock in UTC, whatever times and words the state carries, and a clock in
// another zone names the same instant.
func TestTheArchivesNameIsChosenByNoStateField(t *testing.T) {
	root := t.TempDir()
	st := endedDrain()
	far := time.Date(1999, 1, 2, 3, 4, 5, 0, time.UTC)
	st.EndedAt, st.StartedAt, st.UpdatedAt = &far, far, far
	st.Stopped = "../../../escape"
	st.Rule = "../../drain-19990102T030405Z"
	zone := time.FixedZone("UTC+5", 5*60*60)
	now := time.Date(2026, 11, 27, 19, 30, 0, 0, zone)
	rel, err := archiveEndedDrain(root, st, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := drainArchiveRel + "/drain-20261127T143000Z.json"; rel != want {
		t.Errorf("copy = %q, want %q, named by the move's clock in UTC alone", rel, want)
	}
	if got := archived(t, root); len(got) != 1 || got[0] != "drain-20261127T143000Z.json" {
		t.Errorf("the folder holds %v", got)
	}
}

// plant writes a regular file named name in the archive folder, as an earlier
// copy, a hand or a clock that was ahead would have left it.
func plant(t *testing.T, root, name string) {
	t.Helper()
	if err := fsutil.EnsureRealDirAll(root, drainArchiveRel, dirPerm); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(drainArchiveRel), name), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestTheCutFallsByTheCounterWithinASecond: twelve copies made in one second,
// counters 1 to 12, and ten made later; the new copy keeps nineteen of the
// rest, so the cut falls inside the second and removes its first three by
// counter, the plain name, -2 and -3, never -10 to -12, which a sort by name
// would put first.
func TestTheCutFallsByTheCounterWithinASecond(t *testing.T) {
	root := t.TempDir()
	plant(t, root, "drain-20261127T090000Z.json")
	for n := 2; n <= 12; n++ {
		plant(t, root, fmt.Sprintf("drain-20261127T090000Z-%d.json", n))
	}
	for m := 1; m <= 10; m++ {
		plant(t, root, fmt.Sprintf("drain-20261127T09%02d00Z.json", m))
	}
	rel, err := archiveEndedDrain(root, endedDrain(), time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	got := archived(t, root)
	if len(got) != drainArchiveKeep {
		t.Fatalf("the folder holds %d copies, want %d: %v", len(got), drainArchiveKeep, got)
	}
	for _, gone := range []string{"drain-20261127T090000Z.json", "drain-20261127T090000Z-2.json", "drain-20261127T090000Z-3.json"} {
		if slices.Contains(got, gone) {
			t.Errorf("%s, among the oldest three by counter, is kept", gone)
		}
	}
	for _, kept := range []string{"drain-20261127T090000Z-4.json", "drain-20261127T090000Z-10.json", "drain-20261127T090000Z-12.json", filepath.Base(rel)} {
		if !slices.Contains(got, kept) {
			t.Errorf("%s is pruned: the folder holds %v", kept, got)
		}
	}
}

// TestTheCopyJustMadeIsNeverPruned: twenty names stamped years ahead of the
// clock, or twenty copies made before the clock was stepped back, sort after
// the new copy, and the new copy still stands: the oldest of the others goes
// instead.
func TestTheCopyJustMadeIsNeverPruned(t *testing.T) {
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	future := t.TempDir()
	plant(t, future, "drain-99990101T000000Z.json")
	for n := 2; n <= drainArchiveKeep; n++ {
		plant(t, future, fmt.Sprintf("drain-99990101T000000Z-%d.json", n))
	}
	stepped := t.TempDir()
	for i := 0; i < drainArchiveKeep; i++ {
		if _, err := archiveEndedDrain(stepped, endedDrain(), now.Add(24*time.Hour+time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	for name, root := range map[string]string{"twenty future names": future, "a clock stepped back": stepped} {
		rel, err := archiveEndedDrain(root, endedDrain(), now)
		if err != nil || rel == "" {
			t.Fatalf("with %s: %q, %v", name, rel, err)
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Errorf("with %s the copy just made is pruned: %v", name, err)
		}
		if got := archived(t, root); len(got) != drainArchiveKeep {
			t.Errorf("with %s the folder holds %d copies, want %d", name, len(got), drainArchiveKeep)
		}
	}
	if _, err := os.Lstat(filepath.Join(future, filepath.FromSlash(drainArchiveRel), "drain-99990101T000000Z.json")); err == nil {
		t.Error("the oldest of the future names is kept and another pruned")
	}
}

// TestNinetyNineCopiesInOneSecondAreTheBound: a second already holding the
// plain name and counters 2 to 99 takes no hundredth copy, and says so.
func TestNinetyNineCopiesInOneSecondAreTheBound(t *testing.T) {
	root := t.TempDir()
	plant(t, root, "drain-20261127T100000Z.json")
	for n := 2; n <= maxDrainArchiveClash; n++ {
		plant(t, root, fmt.Sprintf("drain-20261127T100000Z-%d.json", n))
	}
	rel, err := archiveEndedDrain(root, endedDrain(), time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	if err == nil || rel != "" {
		t.Fatalf("a hundredth copy in one second = %q, %v, want a refusal", rel, err)
	}
	if !strings.Contains(err.Error(), "none was added") {
		t.Errorf("the refusal does not say nothing was added: %v", err)
	}
	if got := archived(t, root); len(got) != maxDrainArchiveClash {
		t.Errorf("the folder holds %d names, want %d", len(got), maxDrainArchiveClash)
	}
}

// TestAFolderOverItsBoundTakesNoCopy: a folder holding more entries than the
// listing reads takes no copy and has nothing removed, so the drive never
// grows a folder past its bound; the error says no copy was added.
func TestAFolderOverItsBoundTakesNoCopy(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 25; i++ {
		plant(t, root, fmt.Sprintf("drain-20261127T08%02d00Z.json", i))
	}
	for i := 25; i <= maxDrainArchiveScan; i++ {
		plant(t, root, fmt.Sprintf("other-%d", i))
	}
	before := len(archived(t, root))
	rel, err := archiveEndedDrain(root, endedDrain(), time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	if err == nil || rel != "" {
		t.Fatalf("over the bound = %q, %v, want no path and a refusal", rel, err)
	}
	if errors.Is(err, errDrainArchiveUnpruned) || !strings.Contains(err.Error(), "no copy was added") {
		t.Errorf("the refusal does not say no copy was added: %v", err)
	}
	if _, serr := os.Lstat(filepath.Join(root, filepath.FromSlash(drainArchiveRel), "drain-20261127T100000Z.json")); serr == nil {
		t.Error("a copy is added to a folder over its bound")
	}
	if got := len(archived(t, root)); got != before {
		t.Errorf("the folder holds %d entries, want the %d it held", got, before)
	}
	for i := 0; i < 25; i++ {
		if _, serr := os.Lstat(filepath.Join(root, filepath.FromSlash(drainArchiveRel), fmt.Sprintf("drain-20261127T08%02d00Z.json", i))); serr != nil {
			t.Errorf("copy %d is pruned from a folder over the bound: %v", i, serr)
		}
	}
}

// TestAFutureStampedNameDoesNotOutrankARealCopy: nineteen copies made at real
// times and five names stamped years ahead of the clock; the new copy keeps
// the nineteen, and the five future names go, rather than the oldest real
// copies.
func TestAFutureStampedNameDoesNotOutrankARealCopy(t *testing.T) {
	root := t.TempDir()
	var real []string
	for i := 0; i < drainArchiveKeep-1; i++ {
		name := fmt.Sprintf("drain-20261127T08%02d00Z.json", i)
		plant(t, root, name)
		real = append(real, name)
	}
	var future []string
	for i := 0; i < 5; i++ {
		name := fmt.Sprintf("drain-2099010%dT000000Z.json", i+1)
		plant(t, root, name)
		future = append(future, name)
	}
	rel, err := archiveEndedDrain(root, endedDrain(), time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	got := archived(t, root)
	if len(got) != drainArchiveKeep {
		t.Fatalf("the folder holds %d copies, want %d: %v", len(got), drainArchiveKeep, got)
	}
	for _, name := range append(real, filepath.Base(rel)) {
		if !slices.Contains(got, name) {
			t.Errorf("%s, a copy made at a real time, is pruned while a future name stands: %v", name, got)
		}
	}
	for _, name := range future {
		if slices.Contains(got, name) {
			t.Errorf("%s, stamped ahead of the clock, outranks a real copy", name)
		}
	}
}

// TestOnlyRegularFilesAreCountedOrRemoved: a directory and a symlink holding
// the oldest copies' names are neither counted nor removed, and the symlink's
// target is untouched.
func TestOnlyRegularFilesAreCountedOrRemoved(t *testing.T) {
	root := t.TempDir()
	plant(t, root, "drain-20261127T080000Z.json")
	dir := filepath.Join(root, filepath.FromSlash(drainArchiveRel))
	if err := os.Mkdir(filepath.Join(dir, "drain-20261127T070000Z.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "target.json")
	if err := os.WriteFile(target, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "drain-20261127T070001Z.json")); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < drainArchiveKeep; i++ {
		plant(t, root, fmt.Sprintf("drain-20261127T08%02d00Z.json", i))
	}
	if _, err := archiveEndedDrain(root, endedDrain(), time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"drain-20261127T070000Z.json", "drain-20261127T070001Z.json"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s, not a regular file, is removed: %v", name, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(dir, "drain-20261127T080000Z.json")); err == nil {
		t.Error("the oldest regular copy is kept, so a name that is not a regular file was counted")
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("the symlink's target is touched: %v", err)
	}
}

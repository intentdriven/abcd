package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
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
	if want, err := json.Marshal(st); err != nil || string(again) != string(want) {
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

	hostile := t.TempDir()
	away := t.TempDir()
	if err := os.MkdirAll(filepath.Join(hostile, filepath.FromSlash(RunRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(away, filepath.Join(hostile, filepath.FromSlash(drainArchiveRel))); err != nil {
		t.Fatal(err)
	}
	if _, err := archiveEndedDrain(hostile, st, now); err == nil {
		t.Error("a symlinked run/drains is written through")
	}
	if entries, _ := os.ReadDir(away); len(entries) != 0 {
		t.Errorf("the symlink's target holds %d entries, want none", len(entries))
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

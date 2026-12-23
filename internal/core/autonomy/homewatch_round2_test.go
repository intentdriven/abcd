package autonomy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// homewatch_round2_test.go — the second review round of iss-2612201912320408.

func mkdirs(t *testing.T, home string, names ...string) {
	t.Helper()
	for _, d := range names {
		if err := os.Mkdir(filepath.Join(home, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
}

// TestHomeDirsAlarmSeesADirectoryMadeAgain: a watched directory removed and
// made again under its name before the check is a different directory, and
// the alarm names it as replaced; one left alone raises nothing.
func TestHomeDirsAlarmSeesADirectoryMadeAgain(t *testing.T) {
	now := time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC)
	home := t.TempDir()
	mkdirs(t, home, "a", "b")
	st := storeAtHome(t, home)
	dirs, _, err := st.listHomeDirs()
	if err != nil {
		t.Fatal(err)
	}
	rec := &Record{SchemaVersion: SchemaVersion, Start: now.Add(-time.Hour), Until: now.Add(time.Hour), HomeDirs: dirs}
	before, err := os.Lstat(filepath.Join(home, "a"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, "a")); err != nil {
		t.Fatal(err)
	}
	mkdirs(t, home, "a")
	after, err := os.Lstat(filepath.Join(home, "a"))
	if err != nil {
		t.Fatal(err)
	}
	d1, i1, ok1 := dirID(before)
	d2, i2, ok2 := dirID(after)
	if !ok1 || !ok2 || (d1 == d2 && i1 == i2) {
		t.Skip("this file system gave the directory made again the same identity")
	}
	got := st.HomeDirsAlarm(rec, now)
	if !strings.Contains(got, `"~/a" (replaced)`) || strings.Contains(got, `"~/b"`) {
		t.Errorf("~/a made again: alarm %q, want it naming ~/a as replaced and not ~/b", got)
	}
}

// TestHomeDirsAlarmMarksACutName: a long name is shown cut, with a mark and
// a short hash of the whole name, so two names sharing a long prefix read
// apart; a short name is shown exactly, its doubled space kept.
func TestHomeDirsAlarmMarksACutName(t *testing.T) {
	now := time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC)
	st := storeAtHome(t, t.TempDir())
	prefix := strings.Repeat("p", 150)
	rec := &Record{SchemaVersion: SchemaVersion, Start: now.Add(-time.Hour), Until: now.Add(time.Hour),
		HomeDirs: dirsNamed(prefix+"-one", prefix+"-two", "a  b")}
	got := st.HomeDirsAlarm(rec, now)
	if !strings.Contains(got, `"~/a  b" (gone)`) {
		t.Errorf("alarm %q does not show the short name exactly", got)
	}
	if strings.Count(got, "…") != 2 || !strings.Contains(got, shortHash(prefix+"-one")) || !strings.Contains(got, shortHash(prefix+"-two")) {
		t.Errorf("alarm %q does not mark both cut names and tell them apart", got)
	}
	if strings.Contains(got, "when it began") {
		t.Errorf("alarm %q dates the watch to the record's start", got)
	}
}

// TestSetAwayAgainKeepsTheWholeWatch: setting the mode again over a record
// still unclosed carries its whole watch, present directories included, so a
// re-set never shrinks it: not when names sorting first fill the cap, and
// not when the home folder cannot be listed.
func TestSetAwayAgainKeepsTheWholeWatch(t *testing.T) {
	root, home := managedCopy(t)
	mkdirs(t, home, "a", "b")
	now := time.Now().Truncate(time.Second)
	o := fixedOptions(home, now)
	if _, err := SetAway(root, "", false, o); err != nil {
		t.Fatal(err)
	}
	for i := range MaxHomeDirs + 2 {
		mkdirs(t, home, fmt.Sprintf("0%03d", i))
	}
	rec, err := SetAway(root, "", false, o)
	if err != nil {
		t.Fatal(err)
	}
	if names := rec.HomeDirNames(); !slices.Contains(names, "a") || !slices.Contains(names, "b") {
		t.Errorf("set again after 66 names sorting first: watching %q, want a and b kept", names)
	}

	// A home folder that cannot be listed keeps the carried watch whole and
	// its count of what is not watched, and says why. (The store itself
	// needs to read the home folder, so this is judged on the list alone.)
	unlisted := storeAtHome(t, filepath.Join(t.TempDir(), "gone"))
	dirs, unwatched, _, err := unlisted.watchHomeDirs(rec)
	if names := nameList(dirs); err == nil || !slices.Contains(names, "a") || !slices.Contains(names, "b") || unwatched != rec.HomeDirsUnwatched {
		t.Errorf("unlisted: err %v, watching %q, %d unwatched; want the error, a and b kept, %d unwatched", err, names, unwatched, rec.HomeDirsUnwatched)
	}
}

// TestSetAwayAgainOverALapsedRecordKeepsTheWatch: a record whose time has
// passed but which nobody closed is carried on begin's terms, its watch and
// its missing directories with it, and the person is told.
func TestSetAwayAgainOverALapsedRecordKeepsTheWatch(t *testing.T) {
	root, home := managedCopy(t)
	mkdirs(t, home, "a", "b")
	now := time.Now().Truncate(time.Second)
	if _, err := SetAway(root, now.Add(time.Hour).Format(time.RFC3339), false, fixedOptions(home, now)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, "a")); err != nil {
		t.Fatal(err)
	}
	var told []string
	o := fixedOptions(home, now.Add(2*time.Hour))
	o.HomeDirsMissing = func(alarm string) { told = append(told, alarm) }
	rec, err := SetAway(root, "", false, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(told) != 1 || !strings.Contains(told[0], `"~/a" (gone)`) || !slices.Contains(rec.HomeDirNames(), "a") {
		t.Errorf("set over a lapsed record with ~/a gone: told %q, watching %q; want it told and kept", told, rec.HomeDirNames())
	}
}

// TestBackNamesAMissingHomeDir: ending the mode, held or lapsed, names the
// watched directories that are missing, so the person learns of a delete at
// their own return; nothing missing says nothing.
func TestBackNamesAMissingHomeDir(t *testing.T) {
	for _, lapsed := range []bool{false, true} {
		root, home := managedCopy(t)
		mkdirs(t, home, "a", "b")
		now := time.Now().Truncate(time.Second)
		if _, err := SetAway(root, now.Add(time.Hour).Format(time.RFC3339), false, fixedOptions(home, now)); err != nil {
			t.Fatal(err)
		}
		at := now.Add(time.Minute)
		if lapsed {
			at = now.Add(2 * time.Hour)
		}
		if err := os.Remove(filepath.Join(home, "a")); err != nil {
			t.Fatal(err)
		}
		res, err := Back(root, Caller{}, fixedOptions(home, at))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(res.HomeDirsAlarm, `"~/a" (gone)`) || strings.Contains(res.HomeDirsAlarm, `"~/b"`) {
			t.Errorf("back (lapsed %v) with ~/a gone: alarm %q, want it naming ~/a only", lapsed, res.HomeDirsAlarm)
		}
	}
	root, home := managedCopy(t)
	now := time.Now().Truncate(time.Second)
	if _, err := SetAway(root, "", false, fixedOptions(home, now)); err != nil {
		t.Fatal(err)
	}
	if res, err := Back(root, Caller{}, fixedOptions(home, now)); err != nil || res.HomeDirsAlarm != "" {
		t.Errorf("back with nothing missing: alarm %q (%v), want none", res.HomeDirsAlarm, err)
	}
}

// shortFullRecord is an unclosed record begun an hour before now whose queue,
// stops and hand-backs are each filled to their budgets with the shortest
// entries, so the indent each line carries inside the record is at its most.
func shortFullRecord(now time.Time) *Record {
	r, _ := begin(nil, alice, now.Add(-time.Hour), time.Time{}, false)
	for i := 0; ; i++ {
		if err := r.AddStep(fmt.Sprintf("s%d", i), "/w", now); err != nil {
			break
		}
	}
	for i := 0; r.DroppedStops == 0; i++ {
		r.AddStop(Stop{Kind: StopWorkOwed, Detail: fmt.Sprint(i)}, now)
	}
	for i := 0; r.DroppedHandBacks == 0; i++ {
		r.AddHandBack(fmt.Sprintf("b%d", i), strings.Repeat("ab", 20), "", now)
	}
	return r
}

func storeShortFullRecord(t *testing.T, st Store, now time.Time) *Record {
	t.Helper()
	r := shortFullRecord(now)
	raw, _ := json.MarshalIndent(r, "", "  ")
	if err := st.WithLock(func() error { return os.WriteFile(st.RecordPath(), append(raw, '\n'), 0o600) }); err != nil {
		t.Fatal(err)
	}
	return r
}

// TestSetAwayFitsAWholeRecordAtItsBound: a carried record already at its
// bound, with short entries, takes the list only by letting its oldest stops
// go, counted: the record is fitted after the list is in.
func TestSetAwayFitsAWholeRecordAtItsBound(t *testing.T) {
	root, home := managedCopy(t)
	for i := range MaxHomeDirs {
		mkdirs(t, home, fmt.Sprintf("%03d%s", i, strings.Repeat("d", 55)))
	}
	now := time.Now().Truncate(time.Second)
	st, _ := openStore(home, root)
	storeShortFullRecord(t, st, now)
	carried, err := begin(shortFullRecord(now), alice, now, time.Time{}, false)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := SetAway(root, "", false, fixedOptions(home, now))
	if err != nil {
		t.Fatalf("set over a record at its bound: %v", err)
	}
	if rec.DroppedStops <= carried.DroppedStops {
		t.Errorf("dropped %d stops, carried %d dropped; want more let go to make room for the list", rec.DroppedStops, carried.DroppedStops)
	}
	if b, err := os.ReadFile(st.RecordPath()); err != nil || len(b) > MaxFileBytes {
		t.Errorf("the record holds %d bytes (%v), past %d", len(b), err, MaxFileBytes)
	}
}

// TestWritersKeepAFullRecordWithinItsBound: after the mode is set over a
// record at its bound with a full watch, each later writer keeps the whole
// record within MaxFileBytes, not only its own part within its budget.
func TestWritersKeepAFullRecordWithinItsBound(t *testing.T) {
	root, home := managedCopy(t)
	for i := range MaxHomeDirs {
		mkdirs(t, home, fmt.Sprintf("%03d%s", i, strings.Repeat("d", 55)))
	}
	now := time.Now().Truncate(time.Second)
	st, _ := openStore(home, root)
	storeShortFullRecord(t, st, now)
	if _, err := SetAway(root, "", false, fixedOptions(home, now)); err != nil {
		t.Fatalf("set over a record at its bound: %v", err)
	}
	for i := range 400 {
		if _, err := st.RecordStop(Stop{Kind: StopNoNextLook, Detail: fmt.Sprintf("n%d", i)}, now); err != nil {
			t.Fatalf("stop %d: %v", i, err)
		}
		if _, err := st.RecordHandBack(fmt.Sprintf("h%d", i), strings.Repeat("cd", 20), "", now); err != nil {
			t.Fatalf("hand-back %d: %v", i, err)
		}
	}
	if b, err := os.ReadFile(st.RecordPath()); err != nil || len(b) > MaxFileBytes {
		t.Errorf("the record holds %d bytes (%v), past %d", len(b), err, MaxFileBytes)
	}
}

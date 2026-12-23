package autonomy

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// homeFixture is a home folder in t.TempDir with three real directories, a
// plain file, a link to a directory and a link to a file.
func homeFixture(t *testing.T) (Store, string) {
	t.Helper()
	home := t.TempDir()
	for _, d := range []string{".config", "go", "Documents"} {
		if err := os.Mkdir(filepath.Join(home, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, "notes.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("go", filepath.Join(home, "golink")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("notes.txt", filepath.Join(home, "noteslink")); err != nil {
		t.Fatal(err)
	}
	st, err := StoreAt(home, strings.Repeat("ab", 20))
	if err != nil {
		t.Fatal(err)
	}
	return st, home
}

// TestListHomeDirsRealDirectoriesOnly: the away mode records the names of
// the home folder's top-level real directories, judged by Lstat, sorted;
// plain files and links, to a directory or not, are left out.
func TestListHomeDirsRealDirectoriesOnly(t *testing.T) {
	st, _ := homeFixture(t)
	dirs, unwatched, err := st.listHomeDirs()
	if err != nil {
		t.Fatal(err)
	}
	names := nameList(dirs)
	if want := []string{".config", "Documents", "go"}; !slices.Equal(names, want) || unwatched != 0 {
		t.Errorf("listHomeDirs = %q, %d unwatched; want %q, 0", names, unwatched, want)
	}
}

// TestListHomeDirsCapped: past MaxHomeDirs real directories, the first
// MaxHomeDirs by name are recorded and the rest counted as not watched.
func TestListHomeDirsCapped(t *testing.T) {
	home := t.TempDir()
	for i := range MaxHomeDirs + 6 {
		if err := os.Mkdir(filepath.Join(home, fmt.Sprintf("d%03d", i)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	st, err := StoreAt(home, strings.Repeat("ab", 20))
	if err != nil {
		t.Fatal(err)
	}
	dirs, unwatched, err := st.listHomeDirs()
	if err != nil {
		t.Fatal(err)
	}
	names := nameList(dirs)
	if len(names) != MaxHomeDirs || unwatched != 6 || names[0] != "d000" || names[MaxHomeDirs-1] != fmt.Sprintf("d%03d", MaxHomeDirs-1) {
		t.Errorf("listHomeDirs: %d names (%q…), %d unwatched; want %d names from d000, 6 unwatched", len(names), names[:min(len(names), 2)], unwatched, MaxHomeDirs)
	}
}

// TestHomeDirsAlarm: the alarm is raised, naming each, for a recorded
// directory that is absent or no longer a directory while the record holds,
// and for nothing else: no record, an older record with no list, a record
// the person ended, every directory in place, a plain file or link gone, a
// name that is not one path element, or a read that fails for another
// reason than absence.
func TestHomeDirsAlarm(t *testing.T) {
	now := time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC)
	st, home := homeFixture(t)
	names, _, err := st.listHomeDirs()
	if err != nil {
		t.Fatal(err)
	}
	holding := func(dirs []HomeDir) *Record {
		return &Record{SchemaVersion: SchemaVersion, Start: now.Add(-time.Hour), Until: now.Add(time.Hour), HomeDirs: dirs}
	}

	// Everything in place; then the file and the links go: no alarm.
	if got := st.HomeDirsAlarm(holding(names), now); got != "" {
		t.Errorf("all in place: alarm %q, want none", got)
	}
	for _, f := range []string{"notes.txt", "golink", "noteslink"} {
		if err := os.Remove(filepath.Join(home, f)); err != nil {
			t.Fatal(err)
		}
	}
	if got := st.HomeDirsAlarm(holding(names), now); got != "" {
		t.Errorf("a file and links gone: alarm %q, want none", got)
	}

	// ~/.config removed whole and ~/go replaced by a link to a directory.
	if err := os.RemoveAll(filepath.Join(home, ".config")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, "go")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("Documents", filepath.Join(home, "go")); err != nil {
		t.Fatal(err)
	}
	closed := holding(names)
	closed.Closed = &Closing{At: now.Add(-time.Minute)}
	for _, tc := range []struct {
		name string
		rec  *Record
		want bool
	}{
		{"no record", nil, false},
		{"an older record with no list", holding(nil), false},
		{"a record the person ended", closed, false},
		{"a name that is not one path element", holding(dirsNamed("../gone", "a/b", "..", ".")), false},
		{"recorded directories missing while away", holding(names), true},
	} {
		got := st.HomeDirsAlarm(tc.rec, now)
		if (got != "") != tc.want {
			t.Errorf("%s: alarm %q, want one: %v", tc.name, got, tc.want)
		}
		if !tc.want {
			continue
		}
		for _, w := range []string{`"~/.config" (gone)`, `"~/go" (no longer a directory)`, "home folder may have been deleted"} {
			if !strings.Contains(got, w) {
				t.Errorf("%s: alarm %q does not say %q", tc.name, got, w)
			}
		}
		if strings.Contains(got, "Documents") {
			t.Errorf("%s: alarm %q names a directory still in place", tc.name, got)
		}
	}

	// The sentinel gone too: AwayAlarm says both, the advice once.
	both := holding(names)
	both.SentinelLaid = true
	got := st.AwayAlarm(both, now)
	if !strings.Contains(got, SentinelDir) || !strings.Contains(got, `"~/.config" (gone)`) || strings.Count(got, alarmAdvice) != 1 {
		t.Errorf("sentinel and directories gone: AwayAlarm %q; want both named and the advice once", got)
	}
	if got := st.AwayAlarm(holding(names), now); got != st.HomeDirsAlarm(holding(names), now) {
		t.Errorf("directories alone: AwayAlarm %q; want the directories' alarm", got)
	}

	// A home folder this account cannot search: every read fails, none for
	// absence, so no alarm.
	if err := os.Chmod(home, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(home, 0o700) })
	if _, err := os.Lstat(filepath.Join(home, "Documents")); err == nil {
		t.Skip("this account searches a mode-0 folder (root?)")
	}
	if got := st.HomeDirsAlarm(holding(dirsNamed("Documents")), now); got != "" {
		t.Errorf("home not searchable: alarm %q, want none", got)
	}
}

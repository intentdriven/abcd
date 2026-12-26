package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// watchedDir is the folder the home-watch tests make in the stand-in home and
// then remove. No system uses the name: on Linux a stand-in home already holds
// .config, with the Go telemetry file gittest.Env writes.
const watchedDir = ".watched-stand-in"

// watchedGone is the alarm's words for watchedDir removed.
const watchedGone = `"~/` + watchedDir + `" (gone)`

// TestHookStopHomeDirsAlarm: setting the away mode records the names of the
// home folder's top-level real directories, and the stop check, while the
// mode holds, raises the sentinel's alarm, naming each, when one has gone or
// is no longer a directory, though the sentinel itself is still in place
// (iss-2612201912320408: on 17 Dec a delete removed ~/.config whole and most
// of ~/go and never reached abcd's folder). Plain files and links are not
// watched, and the person ending the mode ends the check.
func TestHookStopHomeDirsAlarm(t *testing.T) {
	root := awayCheckout(t)
	home := os.Getenv("HOME")
	for _, d := range []string{watchedDir, "go", "Documents"} {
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
	pinStopClock(t, stopTestNow, time.UTC)
	owed := autonomy.Owed{}
	fakeOwed(t, &owed)
	setAwayAt(t, root, stopTestNow, false)

	rec := readAway(t, root)
	for _, d := range []string{watchedDir, "go", "Documents"} {
		if !slices.Contains(rec.HomeDirNames(), d) {
			t.Errorf("the away record does not watch %s: %q", d, rec.HomeDirNames())
		}
	}
	for _, f := range []string{"notes.txt", "golink"} {
		if slices.Contains(rec.HomeDirNames(), f) {
			t.Errorf("the away record watches %s, not a real directory: %q", f, rec.HomeDirNames())
		}
	}

	// Everything in place, then the file and the link gone: silence.
	if _, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.", "*/30 * * * *")); so != "" || strings.Contains(se, "home folder") {
		t.Fatalf("all in place: stdout %q stderr %q; want silence", so, se)
	}
	for _, f := range []string{"notes.txt", "golink"} {
		if err := os.Remove(filepath.Join(home, f)); err != nil {
			t.Fatal(err)
		}
	}
	if _, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.", "*/30 * * * *")); so != "" || strings.Contains(se, "home folder") {
		t.Fatalf("a file and a link gone: stdout %q stderr %q; want silence", so, se)
	}

	// The watched folder removed whole, ~/go replaced by a plain file; the sentinel
	// stays. The allowed stop tells the person, on stderr too.
	if err := os.RemoveAll(filepath.Join(home, watchedDir)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, "go")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "go"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(awayStore(t, root).SentinelPath()); err != nil {
		t.Fatalf("the sentinel is not in place: %v", err)
	}
	held, so, _ := runStop(t, stopHookPayload(t, "s1", root, false, "Done.", "*/30 * * * *"))
	if held.Decision != "block" || !strings.Contains(held.Reason, watchedGone) {
		t.Errorf("directories gone, the first stop: %s; want it held with the alarm", so)
	}
	out, so, se := runStop(t, stopHookPayload(t, "s1", root, true, "Done.", "*/30 * * * *"))
	for _, w := range []string{watchedGone, `"~/go" (no longer a directory)`, "home folder may have been deleted"} {
		if out.Decision != "" || !strings.Contains(out.SystemMessage, w) {
			t.Errorf("directories gone, the next stop: stdout %q; want a systemMessage saying %q", so, w)
		}
		if !strings.Contains(se, w) {
			t.Errorf("directories gone: stderr %q; want %q there too", se, w)
		}
	}
	if strings.Contains(out.SystemMessage, "Documents") {
		t.Errorf("the alarm names a directory still in place: %q", out.SystemMessage)
	}

	// Work owed: the held stop gives the agent the alarm alone.
	owed = autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
	out, so, _ = runStop(t, stopHookPayload(t, "s2", root, false, "Done.", "*/10 * * * *"))
	if out.Decision != "block" || !strings.HasPrefix(out.Reason, "abcd: ") ||
		!strings.Contains(out.Reason, watchedGone) || strings.Contains(out.Reason, "feat/behind") {
		t.Errorf("directories gone, stop held: %s; want the alarm alone", so)
	}

	// The check wrote nothing in the home folder: the watched folder is still gone.
	if _, err := os.Lstat(filepath.Join(home, watchedDir)); !os.IsNotExist(err) {
		t.Errorf("the watched folder after the check: %v; want it still absent", err)
	}

	// The person ends the mode: no alarm.
	if _, err := autonomy.Back(root, autonomy.Caller{}, autonomy.Options{Home: home, Now: func() time.Time { return stopTestNow.Add(time.Minute) }}); err != nil {
		t.Fatal(err)
	}
	owed = autonomy.Owed{}
	if _, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.")); so != "" || strings.Contains(se, "home folder") {
		t.Errorf("after mode back: stdout %q stderr %q; want silence", so, se)
	}
}

// TestModeAutonomousSaysAWatchedHomeDirIsMissing: setting the mode again
// while it holds says on stderr which watched directory has already gone,
// so the person extending their absence is told, and the new record keeps
// watching it.
func TestModeAutonomousSaysAWatchedHomeDirIsMissing(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	home := os.Getenv("HOME")
	if err := os.Mkdir(filepath.Join(home, watchedDir), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := runSplit(t, "", "mode", "autonomous"); err != nil || strings.Contains(stderr, "(gone)") {
		t.Fatalf("mode autonomous: %v stderr %q; want it set with nothing missing", err, stderr)
	}
	if err := os.Remove(filepath.Join(home, watchedDir)); err != nil {
		t.Fatal(err)
	}
	_, stderr, err := runSplit(t, "", "mode", "autonomous")
	if err != nil {
		t.Fatalf("mode autonomous again: %v (%s)", err, stderr)
	}
	if !strings.Contains(stderr, watchedGone) || !strings.Contains(stderr, "home folder may have been deleted") {
		t.Errorf("set again with the watched folder gone: stderr %q; want the alarm naming it", stderr)
	}
	if !slices.Contains(readAway(t, root).HomeDirNames(), watchedDir) {
		t.Errorf("set again: the record no longer watches the watched folder: %q", readAway(t, root).HomeDirNames())
	}
}

// TestModeBackNamesAMissingHomeDir: the person's own `abcd mode back` names
// a watched directory that has gone, so a delete while away is told at their
// return and not only in a session nobody read.
func TestModeBackNamesAMissingHomeDir(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	home := os.Getenv("HOME")
	if err := os.Mkdir(filepath.Join(home, watchedDir), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := runSplit(t, "", "mode", "autonomous"); err != nil {
		t.Fatalf("mode autonomous: %v (%s)", err, stderr)
	}
	if err := os.Remove(filepath.Join(home, watchedDir)); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := runSplit(t, "", "mode", "back")
	if err != nil {
		t.Fatalf("mode back: %v (%s)", err, stderr)
	}
	if !strings.Contains(stdout, watchedGone) || !strings.Contains(stdout, "home folder may have been deleted") {
		t.Errorf("mode back with the watched folder gone: stdout %q; want the alarm naming it", stdout)
	}
}

// TestModeAutonomousSaysWhichHomeDirsAreNotWatched: past the cap, setting
// the mode says in one line on stderr how many of the home folder's
// directories are not watched, and the record counts them.
func TestModeAutonomousSaysWhichHomeDirsAreNotWatched(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	home := os.Getenv("HOME")
	for i := range autonomy.MaxHomeDirs + 3 {
		if err := os.Mkdir(filepath.Join(home, fmt.Sprintf("d%03d", i)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	_, stderr, err := runSplit(t, "", "mode", "autonomous", "--until", "09:00")
	if err != nil {
		t.Fatalf("mode autonomous: %v (%s)", err, stderr)
	}
	rec := readAway(t, root)
	if len(rec.HomeDirs) != autonomy.MaxHomeDirs || rec.HomeDirsUnwatched < 3 {
		t.Errorf("record: %d watched, %d unwatched; want %d watched and at least 3 not", len(rec.HomeDirs), rec.HomeDirsUnwatched, autonomy.MaxHomeDirs)
	}
	if !strings.Contains(stderr, "not watched") {
		t.Errorf("stderr %q; want one line saying which directories are not watched", stderr)
	}
}

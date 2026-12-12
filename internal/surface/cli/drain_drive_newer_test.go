package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/dogfood"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
)

// TestADriveSaysOnceInGreyThatANewerAbcdStandsWhereItStarted is
// iss-2612111527027414: a drive keeps running on the copy of the abcd it started
// on, and once the file it started from holds another build it says so in one
// line, at most about hourly, naming the version it runs, the newer one and the
// command that starts it again; it says each newer build once, and nothing while
// the file holds what it runs.
func TestADriveSaysOnceInGreyThatANewerAbcdStandsWhereItStarted(t *testing.T) {
	dir := t.TempDir()
	// The line names the file as a person sees it, with the home as ~: the
	// home is set above the test's folder, as a runner's cache under its home
	// is, so the redacted case is the one held on every machine.
	t.Setenv("HOME", filepath.Dir(dir))
	started, running := filepath.Join(dir, "abcd"), filepath.Join(dir, "abcd-copy")
	for _, p := range []string{started, running} {
		if err := os.WriteFile(p, []byte("the build it started on"), 0o500); err != nil {
			t.Fatal(err)
		}
	}
	var said []string
	clock := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	const resume = "abcd drain --drive --until 2026-12-14T15:50:27Z"
	n := newDriveNewer("", dir, started, running, "v0.18.2", resume, func(l string) { said = append(said, l) })
	n.now = func() time.Time { return clock }
	n.last = clock

	clock = clock.Add(2 * time.Hour)
	n.check()
	if len(said) != 0 {
		t.Fatalf("a drive whose start file holds what it runs said: %q", said)
	}
	if err := os.Remove(started); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(started, []byte("a newer build"), 0o500); err != nil {
		t.Fatal(err)
	}
	clock = clock.Add(10 * time.Minute)
	n.check()
	if len(said) != 0 {
		t.Fatalf("the drive looked again within the hour: %q", said)
	}
	clock = clock.Add(time.Hour)
	n.check()
	if len(said) != 1 {
		t.Fatalf("a newer build where the drive started was said %d times, want once: %q", len(said), said)
	}
	// The file claims no release, so nothing says it is newer: it has changed.
	if strings.Contains(said[0], "newer") {
		t.Fatalf("a changed file of no checked release is called newer: %q", said[0])
	}
	shown := fsutil.RedactHome(started)
	if !strings.HasPrefix(shown, "~") {
		t.Fatalf("the home above the test's folder is not shown as ~: %q", shown)
	}
	for _, want := range []string{"the abcd at " + shown + " has changed", "v0.18.2", resume, "carries on"} {
		if !strings.Contains(said[0], want) {
			t.Fatalf("the line does not name %q: %q", want, said[0])
		}
	}
	clock = clock.Add(2 * time.Hour)
	n.check()
	if len(said) != 1 {
		t.Fatalf("the same newer build was said again: %q", said)
	}
}

// TestADriveStartedFromADogfoodBuildLooksAtTheStoresTipNotItsOwnBuild: a commit's
// build never changes, so a drive started from one compares the build of the
// reviewed tip the store now names, and with no checkout listed it compares
// nothing; any other drive compares the file it started from.
func TestADriveStartedFromADogfoodBuildLooksAtTheStoresTipNotItsOwnBuild(t *testing.T) {
	home := t.TempDir()
	sha := strings.Repeat("a", 40)
	build := filepath.Join(home, filepath.FromSlash(dogfood.StoreRelPath), sha, sha, "abcd")
	if got, tip := driveNewerCandidate(home, t.TempDir(), build); got != "" || tip {
		t.Fatalf("a drive started from a dogfood build in a checkout listed nowhere compares %q", got)
	}
	other := filepath.Join(home, "bin", "abcd")
	if got, tip := driveNewerCandidate(home, t.TempDir(), other); got != other || tip {
		t.Fatalf("a drive started from %q compares %q", other, got)
	}
	if got := driveBuildName(build, strings.Repeat("b", 64)); got != "the build of "+sha[:12] {
		t.Fatalf("a dogfood build is named %q", got)
	}
}

// TestADrivesGreyLineIsLoggedAndDrawnGrey: the newer-abcd line goes to the log
// stamped, as every line the drive says, and stands above the region in grey.
func TestADrivesGreyLineIsLoggedAndDrawnGrey(t *testing.T) {
	var out, log strings.Builder
	s := newDriveScreen(driveScreenConfig{out: &out, err: &out, inReader: strings.NewReader(""), log: &log, now: time.Now})
	s.sayGrey("abcd drain --drive: a newer abcd is ready")
	if !strings.Contains(log.String(), "a newer abcd is ready") {
		t.Fatalf("the line is not in the log: %q", log.String())
	}
	if !strings.Contains(out.String(), "a newer abcd is ready") {
		t.Fatalf("the line is not on the screen: %q", out.String())
	}
	// Where a region is drawn, the line waits above it in grey for the next draw.
	s.region, s.pausing = true, true
	s.sayGrey("abcd drain --drive: a newer abcd is ready")
	if n := len(s.printed); n != 1 || len(s.printed[0]) != 1 || s.printed[0][0].Style != drivescreen.Dim {
		t.Fatalf("the line is not drawn grey above the region: %+v", s.printed)
	}
}

// TestADriveCallsAChangedBuildNewerOnlyWhereThatIsKnown: the dogfood store's
// verified tip is said to be newer; a changed file is not, whatever it is.
func TestADriveCallsAChangedBuildNewerOnlyWhereThatIsKnown(t *testing.T) {
	dir := t.TempDir()
	running, there := filepath.Join(dir, "abcd-copy"), filepath.Join(dir, "abcd")
	if err := os.WriteFile(running, []byte("the build it runs"), 0o500); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(there, []byte("another build"), 0o500); err != nil {
		t.Fatal(err)
	}
	for _, tip := range []bool{true, false} {
		var said []string
		clock := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
		n := newDriveNewer("", dir, there, running, "v0.18.2", "abcd drain --drive", func(l string) { said = append(said, l) })
		n.candidate = func() (string, bool) { return there, tip }
		n.now = func() time.Time { return clock }
		n.last = clock
		clock = clock.Add(2 * time.Hour)
		n.check()
		if len(said) != 1 || strings.Contains(said[0], "a newer abcd is ready") != tip {
			t.Fatalf("verified tip %v said %q", tip, said)
		}
	}
}

package runner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestTheRecordOfRunningDrivesNamesTheLiveOnesStartedFromAFile
// (iss-2612111527027414): each drive records the file it started from while it
// runs; the drives named for a file are the live ones that started from it,
// links followed, and the record of a drive no longer running goes as it is
// read; a drive's own removal takes its record away.
func TestTheRecordOfRunningDrivesNamesTheLiveOnesStartedFromAFile(t *testing.T) {
	home := t.TempDir()
	bin := t.TempDir()
	installed := filepath.Join(bin, "abcd")
	if err := os.WriteFile(installed, []byte("a release"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(bin, "abcd-link")
	if err := os.Symlink(installed, link); err != nil {
		t.Fatal(err)
	}
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	remove, err := RecordRunningDrive(home, RunningDrive{PID: os.Getpid(), Checkout: "/c/one", StartedFrom: link, CopySHA256: "aa", Resume: "abcd drain --drive"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RecordRunningDrive(home, RunningDrive{PID: os.Getppid(), Checkout: "/c/two", StartedFrom: filepath.Join(bin, "other")}); err != nil {
		t.Fatal(err)
	}
	if _, err := RecordRunningDrive(home, RunningDrive{PID: gone.Process.Pid, Checkout: "/c/three", StartedFrom: installed}); err != nil {
		t.Fatal(err)
	}
	got := RunningDrivesFrom(home, installed)
	if len(got) != 1 || got[0].PID != os.Getpid() || got[0].Checkout != "/c/one" || got[0].Resume != "abcd drain --drive" {
		t.Fatalf("the drives started from the installed file are %+v; want this process's alone", got)
	}
	dead := filepath.Join(abcdhome.Path(home, "run", "drives"), strconv.Itoa(gone.Process.Pid)+".json")
	if _, err := os.Stat(dead); err == nil {
		t.Fatal("the record of a drive no longer running was kept")
	}
	remove()
	if got := RunningDrivesFrom(home, installed); len(got) != 0 {
		t.Fatalf("a drive that ended is still named: %+v", got)
	}
}

package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// The drive's own reading of the disk (iss-2612231831480238).

// shortDisk is a reading of one volume with 1 GiB free, below floor.
func shortDisk(floor uint64) implement.DiskCheck {
	return implement.DiskCheck{Status: implement.DiskLow, FloorBytes: floor, Volumes: []implement.DiskVolume{{
		Holds: []string{implement.DiskHoldsWorktreeStore}, Mount: "/data", FreeBytes: 1 << 30, Low: true}}}
}

const shortDiskAct = "free space on /data: 1.0 GiB free, 8.0 GiB needed"

// readDiskAs makes implement.ReadDisk read for the test's length, and returns
// the floors it was asked to judge against.
func readDiskAs(t *testing.T, read func(floor uint64) implement.DiskCheck) *[]uint64 {
	t.Helper()
	prev := implement.ReadDisk
	t.Cleanup(func() { implement.ReadDisk = prev })
	floors := &[]uint64{}
	implement.ReadDisk = func(_ string, floor uint64) implement.DiskCheck {
		*floors = append(*floors, floor)
		return read(floor)
	}
	return floors
}

// preflightAs runs drivePreflight with script, a shell script, as the
// preflight program, its context ctx.
func preflightAs(t *testing.T, ctx context.Context, script string) error {
	t.Helper()
	was := drivePreflightProgram
	t.Cleanup(func() { drivePreflightProgram = was })
	drivePreflightProgram = func() (string, []string, error) { return "/bin/sh", []string{"-c", script}, nil }
	w := newDriveWorld(t)
	p, err := runner.DriveProfile(w.home, "")
	if err != nil {
		t.Fatal(err)
	}
	p.Repo = w.repo
	if _, err := runner.WriteWallSettings(p, runner.SelfBinary()); err != nil {
		t.Fatal(err)
	}
	return drivePreflight(io.Discard, p, t.TempDir(), takenDriveTools(p))(ctx, t.TempDir(), "", nil)
}

// TestAPreflightThatFailsWithTheDiskShortSaysSo: the drive reads the disk as
// the failed preflight left it, before the folder made for the run is removed,
// and returns the reading with the error the run would otherwise have given.
func TestAPreflightThatFailsWithTheDiskShortSaysSo(t *testing.T) {
	for name, exit := range map[string]string{"exit 1": "1", "exit 2": "2"} {
		t.Run(name, func(t *testing.T) {
			where := filepath.Join(t.TempDir(), "where")
			stands := func() (string, bool) {
				raw, err := os.ReadFile(where)
				if err != nil {
					return "", false
				}
				dir := strings.TrimSpace(string(raw))
				_, err = os.Stat(dir)
				return dir, err == nil
			}
			// The disk is short exactly while the run's own folder stands.
			readDiskAs(t, func(floor uint64) implement.DiskCheck {
				if _, ok := stands(); ok {
					return shortDisk(floor)
				}
				return implement.DiskCheck{Status: implement.DiskOK, FloorBytes: floor}
			})

			err := preflightAs(t, context.Background(), `mkdir -p "$GOCACHE" && echo "$GOCACHE" > '`+where+`'; exit `+exit)

			var low *loop.PreflightDiskLow
			if !errors.As(err, &low) || low.Short.Act != shortDiskAct {
				t.Fatalf("the reading is not returned: %#v", err)
			}
			var ran *loop.PreflightRunFailed
			if got := errors.As(err, &ran); got != (exit == "2") {
				t.Fatalf("the run's own error is wrapped: %v, a failed run %v", err, got)
			}
			if dir, ok := stands(); dir == "" || ok {
				t.Fatalf("premise: the run's folder %q is removed once the preflight returns", dir)
			}
		})
	}
}

// TestAPreflightThatFailsWithRoomIsAsBefore: with room, or with a disk that
// cannot be read, a failed preflight is what it was.
func TestAPreflightThatFailsWithRoomIsAsBefore(t *testing.T) {
	for name, status := range map[string]string{"room": implement.DiskOK, "not read": implement.DiskUnknown} {
		t.Run(name, func(t *testing.T) {
			floors := readDiskAs(t, func(floor uint64) implement.DiskCheck {
				return implement.DiskCheck{Status: status, FloorBytes: floor}
			})

			err := preflightAs(t, context.Background(), "exit 2")

			var low *loop.PreflightDiskLow
			var ran *loop.PreflightRunFailed
			if errors.As(err, &low) || !errors.As(err, &ran) {
				t.Fatalf("want the failed run alone: %#v", err)
			}
			if len(*floors) == 0 {
				t.Fatal("premise: the disk was read")
			}
		})
	}
}

// TestAStoppedPreflightReadsNoDisk: a preflight the drive ended says nothing of
// the disk.
func TestAStoppedPreflightReadsNoDisk(t *testing.T) {
	floors := readDiskAs(t, shortDisk)
	started := filepath.Join(t.TempDir(), "started")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		testtiming.Await(t, 10*time.Millisecond, func() bool {
			_, err := os.Stat(started)
			return err == nil || ctx.Err() != nil
		})
		cancel()
	}()

	err := preflightAs(t, ctx, "echo > '"+started+"'; exec sleep 600")

	var low *loop.PreflightDiskLow
	if err == nil || errors.As(err, &low) || len(*floors) != 0 {
		t.Fatalf("a stopped preflight: %v, %d readings", err, len(*floors))
	}
}

// TestTheDriveHandsItsTerminalTheDiskReading: the terminal loop is given a
// reading judged against the floor a lane's preflight is judged by, which the
// environment's count does not move, with what is asked above it, and the log a
// preflight's output is written to.
func TestTheDriveHandsItsTerminalTheDiskReading(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	w.machineConfig(t, `{"runner":{"claude":{}},"load":{"preflights":3}}`)
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	read := w.terminal.Disk
	if read == nil {
		t.Fatal("the drive hands its terminal no reading of the disk")
	}
	if w.terminal.OutputLog == "" {
		t.Error("the drive does not name its log")
	} else if _, err := os.Stat(filepath.Join(w.repo, filepath.FromSlash(w.terminal.OutputLog))); err != nil {
		t.Errorf("the log named is not there: %v", err)
	}

	t.Setenv(implement.PreflightSlotsEnv, "1")
	floors := readDiskAs(t, shortDisk)
	short := read(loop.DiskLook{Above: implement.DiskPerPreflight})
	// A short look reads a second time, once what the drive left is cleared.
	if want := 4 * implement.DiskPerPreflight; !slices.Equal(*floors, []uint64{want, want}) {
		t.Fatalf("asked %v, want the three runs' floor and one run more, twice: %d", *floors, want)
	}
	if !strings.HasPrefix(short.Act, "free space on /data: 1.0 GiB free, 16.0 GiB needed") || short.Need != "free space on /data: 16.0 GiB needed" {
		t.Fatalf("the reading's words: %+v", short)
	}
	readDiskAs(t, func(floor uint64) implement.DiskCheck {
		return implement.DiskCheck{Status: implement.DiskUnknown, FloorBytes: floor, Reason: "no volume could be read"}
	})
	if short := read(loop.DiskLook{}); short != (loop.DiskShort{}) {
		t.Fatalf("a disk that cannot be read is room: %+v", short)
	}
}

// TestADriveJudgesAbcdsHomeVolumeAboutAPreflight: a preflight builds into a
// cache under abcd's home, so the volume of the person's own cache holds up an
// agent alone.
func TestADriveJudgesAbcdsHomeVolumeAboutAPreflight(t *testing.T) {
	newDriveWorld(t)
	homeLow := false
	readDiskAs(t, func(floor uint64) implement.DiskCheck {
		free := uint64(100) << 30
		if homeLow {
			free = 1 << 30
		}
		return implement.DiskCheck{Status: implement.DiskLow, FloorBytes: floor, Volumes: []implement.DiskVolume{
			{Holds: []string{implement.DiskHoldsGoCache}, Mount: "/cache", FreeBytes: 1 << 30, Low: true},
			{Holds: []string{implement.DiskHoldsWorktreeStore}, Mount: "/data", FreeBytes: free, Low: homeLow},
		}}
	})

	if short := driveDisk(loop.DiskLook{}); short != (loop.DiskShort{}) {
		t.Fatalf("a preflight does not wait for the person's cache: %+v", short)
	}
	if short := driveDisk(loop.DiskLook{Agent: true}); !strings.Contains(short.Act, "/cache") {
		t.Fatalf("an agent waits for the person's cache: %+v", short)
	}
	homeLow = true
	if short := driveDisk(loop.DiskLook{}); !strings.Contains(short.Act, "/data") || strings.Contains(short.Act, "/cache") {
		t.Fatalf("a preflight waits for abcd's home alone: %+v", short)
	}
}

// TestADiskReadThatHangsReadsAsRoom: a volume that does not answer holds up
// neither the drive nor a second reading, and the disk is read again once it
// answers.
func TestADiskReadThatHangsReadsAsRoom(t *testing.T) {
	newDriveWorld(t)
	was := driveDiskLimit
	driveDiskLimit = 20 * time.Millisecond
	t.Cleanup(func() { driveDiskLimit = was })
	release := make(chan struct{})
	released := sync.OnceFunc(func() { close(release) })
	var reads atomic.Int32
	realRead := implement.ReadDisk
	t.Cleanup(func() { released(); implement.ReadDisk = realRead })
	implement.ReadDisk = func(_ string, floor uint64) implement.DiskCheck {
		reads.Add(1)
		<-release
		return shortDisk(floor)
	}
	got := make(chan loop.DiskShort, 2)
	go func() {
		got <- driveDisk(loop.DiskLook{})
		got <- driveDisk(loop.DiskLook{})
	}()

	if !testtiming.Await(t, 10*time.Millisecond, func() bool { return len(got) == 2 }) {
		t.Fatal("the reading holds the drive")
	}
	if first, second := <-got, <-got; first != (loop.DiskShort{}) || second != (loop.DiskShort{}) || reads.Load() != 1 {
		t.Fatalf("a hung volume reads as room, and is not asked again meanwhile: %+v %+v, %d readings", first, second, reads.Load())
	}
	released()
	if !testtiming.Await(t, 10*time.Millisecond, func() bool { return driveDisk(loop.DiskLook{}) != (loop.DiskShort{}) }) {
		t.Fatal("the disk is not read again once it answers")
	}
}

// walledDrive is a drive's world with its stage's files laid out, and the
// profile that names them.
func walledDrive(t *testing.T) runner.Profile {
	t.Helper()
	w := newDriveWorld(t)
	p, err := runner.DriveProfile(w.home, "")
	if err != nil {
		t.Fatal(err)
	}
	p.Repo = w.repo
	if _, err := runner.WriteWallSettings(p, runner.SelfBinary()); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestAShortLookClearsWhatTheDriveLeftAndReadsAgain: the stage's home and an
// earlier preflight's Go folder are removed by the next start that a short
// disk would stop, so the look removes them first and reads once more. The git
// settings in the stage's home are not written again, since a full disk takes
// no write.
func TestAShortLookClearsWhatTheDriveLeftAndReadsAgain(t *testing.T) {
	for name, left := range map[string]func(p runner.Profile) string{
		"in the stage's home": func(p runner.Profile) string { return filepath.Join(p.ShellHome, "cache", "left") },
		"in an earlier preflight's Go folder": func(p runner.Profile) string {
			return filepath.Join(p.StageRoot, "preflight-go-0123", "left")
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := walledDrive(t)
			file := left(p)
			if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("left"), 0o600); err != nil {
				t.Fatal(err)
			}
			settings := filepath.Join(p.ShellHome, ".gitconfig")
			// An old time, which a file written again would not carry.
			old := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
			if err := os.Chtimes(settings, old, old); err != nil {
				t.Fatal(err)
			}
			before, err := os.Stat(settings)
			if err != nil {
				t.Fatal(err)
			}
			// Go leaves its module directories read-only.
			if err := os.Chmod(filepath.Dir(file), 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(filepath.Dir(file), 0o700) })
			floors := readDiskAs(t, func(floor uint64) implement.DiskCheck {
				if _, err := os.Stat(file); err == nil {
					return shortDisk(floor)
				}
				return implement.DiskCheck{Status: implement.DiskOK, FloorBytes: floor}
			})

			short := driveDiskLook(io.Discard, p)(loop.DiskLook{})

			if short != (loop.DiskShort{}) || len(*floors) != 2 {
				t.Fatalf("cleared and read again: %+v after %d readings", short, len(*floors))
			}
			if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("what was left stands: %v", err)
			}
			after, err := os.Stat(settings)
			if err != nil || !os.SameFile(before, after) || !after.ModTime().Equal(before.ModTime()) {
				t.Fatalf("the stage's git settings are kept as they were, not written again: %v", err)
			}
		})
	}
}

// TestWhatAShortLookCannotClearIsSaidOnOneCleanLine: two folders that cannot
// be removed are said on one line, parted by a semicolon, with no control
// character of a folder's name in it.
func TestWhatAShortLookCannotClearIsSaidOnOneCleanLine(t *testing.T) {
	p := walledDrive(t)
	left := []string{"preflight-go-a\x1b[31m", "preflight-go-b\nc"}
	for _, name := range left {
		if err := os.Mkdir(filepath.Join(p.StageRoot, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// No entry can leave a folder with no write access.
	if err := os.Chmod(p.StageRoot, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p.StageRoot, 0o700) })
	readDiskAs(t, shortDisk)
	var said bytes.Buffer

	driveDiskLook(&said, p)(loop.DiskLook{})

	if _, err := os.Stat(filepath.Join(p.StageRoot, left[0])); err != nil {
		t.Skipf("this account removes it anyway: %v", err)
	}
	line, ended := strings.CutSuffix(said.String(), "\n")
	if !ended || !strings.HasPrefix(line, "clearing what the drive left") || !strings.Contains(line, "; ") {
		t.Fatalf("both are said, parted by a semicolon: %q", said.String())
	}
	if strings.ContainsAny(line, "\n\x1b") {
		t.Fatalf("one line with no control character: %q", line)
	}
}

// TestAShortDiskThatStaysShortSaysWhereToLook: what a test left in the
// person's temporary folder is not the drive's to remove.
func TestAShortDiskThatStaysShortSaysWhereToLook(t *testing.T) {
	p := walledDrive(t)
	readDiskAs(t, shortDisk)

	short := driveDiskLook(io.Discard, p)(loop.DiskLook{})

	want := fsutil.RedactHome(filepath.Clean(os.TempDir()))
	if !strings.HasPrefix(short.Act, shortDiskAct) || !strings.Contains(short.Act, "look under "+want) {
		t.Fatalf("the act says where to look: %q", short.Act)
	}
	if strings.Contains(short.Need, "look under") {
		t.Fatalf("the reason names volume and need alone: %q", short.Need)
	}
}

// TestAHungTemporaryFolderDoesNotHoldTheLook: asking which volume the
// temporary folder is on is waited for no longer than a reading of the disk,
// and what was read of the disk stands without it.
func TestAHungTemporaryFolderDoesNotHoldTheLook(t *testing.T) {
	p := walledDrive(t)
	readDiskAs(t, shortDisk)
	was, same := driveTmpLimit, driveSameVolume
	driveTmpLimit = 20 * time.Millisecond
	release := make(chan struct{})
	released := sync.OnceFunc(func() { close(release) })
	driveSameVolume = func(string, string) bool {
		<-release
		return true
	}
	t.Cleanup(func() {
		released()
		testtiming.Await(t, 10*time.Millisecond, func() bool { return !driveTmpAsking.Load() })
		driveTmpLimit, driveSameVolume = was, same
	})
	got := make(chan loop.DiskShort, 1)
	go func() { got <- driveDiskLook(io.Discard, p)(loop.DiskLook{}) }()

	if !testtiming.Await(t, 10*time.Millisecond, func() bool { return len(got) == 1 }) {
		t.Fatal("the question about the temporary folder holds the drive")
	}
	if short := <-got; !strings.HasPrefix(short.Act, shortDiskAct) || strings.Contains(short.Act, "look under") {
		t.Fatalf("the short reading stands, with no word on the folder: %q", short.Act)
	}
}

// TestTheReadingAsAPreflightFailsRemovesNothing: what the failed run wrote is
// what says the disk was short, so it is read before anything is removed.
func TestTheReadingAsAPreflightFailsRemovesNothing(t *testing.T) {
	var left string
	readDiskAs(t, func(floor uint64) implement.DiskCheck {
		if raw, err := os.ReadFile(left); err == nil {
			if _, err := os.Stat(strings.TrimSpace(string(raw))); err == nil {
				return shortDisk(floor)
			}
		}
		return implement.DiskCheck{Status: implement.DiskOK, FloorBytes: floor}
	})
	left = filepath.Join(t.TempDir(), "where")

	err := preflightAs(t, context.Background(), `echo big > "$HOME/left" && echo "$HOME/left" > '`+left+`'; exit 2`)

	var low *loop.PreflightDiskLow
	if !errors.As(err, &low) {
		t.Fatalf("the reading sees what the run left: %v", err)
	}
}

// TestTheDriveLogKeepsOneStateLineForAWaitOnTheDisk: the act carries the free
// figure, which moves at every look, and the loop says what is short itself.
func TestTheDriveLogKeepsOneStateLineForAWaitOnTheDisk(t *testing.T) {
	var out, log bytes.Buffer
	s := &driveScreen{out: &out, log: &log, model: &drivescreen.Model{}, now: time.Now}
	at := time.Now()
	state := func(word, on, do string) {
		s.state(loop.DriveState{Version: loop.DriveStateVersion, State: word, On: on, Do: do, Written: at})
	}

	for _, free := range []string{"11.0", "10.5", "11.2"} {
		state(loop.DriveWaiting, "free disk space", "free space on /data: "+free+" GiB free, 12.0 GiB needed")
	}
	if n := strings.Count(log.String(), "state: "); n != 1 {
		t.Fatalf("one line for the wait, %d:\n%s", n, log.String())
	}
	state(loop.DriveWorking, "iss-1", "")
	state(loop.DriveWaiting, "origin", "do this")
	state(loop.DriveWaiting, "origin", "do that")
	if n := strings.Count(log.String(), "state: "); n != 4 {
		t.Fatalf("every other change still has its line, %d:\n%s", n, log.String())
	}
}

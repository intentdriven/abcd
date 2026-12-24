package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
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
	if want := 4 * implement.DiskPerPreflight; len(*floors) != 1 || (*floors)[0] != want {
		t.Fatalf("asked %v, want the three runs' floor and one run more: %d", *floors, want)
	}
	if short.Act != "free space on /data: 1.0 GiB free, 16.0 GiB needed" || short.Need != "free space on /data: 16.0 GiB needed" {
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

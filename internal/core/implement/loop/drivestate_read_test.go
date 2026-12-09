package loop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The reader of a drive's stored state (spc-2611141617199772 step 5): a status surface
// shows the line a drive stored while that drive runs, reads stopped once it is gone
// (criterion 7), and shows no line, saying why, for a file a drive did not write.

// readerPID is the drive's process in the reader's tests, started readerAge before
// the table is read.
const (
	readerPID = 7311
	readerAge = 3 * time.Hour
)

// readerTable is the machine's process table read at now, holding readerPID started
// age before it.
func readerTable(now time.Time, age time.Duration) sessionname.Table {
	return sessionname.Table{ReadAt: now, Procs: []machineload.Proc{
		{PID: 1, Name: "launchd", Age: 48 * time.Hour},
		{PID: readerPID, PPID: 1, Name: "abcd", Age: age},
	}}
}

// readerProcs has every read of the process table answer tab, or fail where err is
// not nil.
func readerProcs(t *testing.T, tab sessionname.Table, err error) {
	t.Helper()
	old := readProcs
	readProcs = func() (sessionname.Table, error) { return tab, err }
	t.Cleanup(func() { readProcs = old })
}

// storedWorking writes, at written, a working drive whose process is p, due again
// within the renewal tick and its margin, and returns the checkout.
func storedWorking(t *testing.T, p DriveProcess, written time.Time) string {
	t.Helper()
	repo := t.TempDir()
	s := DriveState{State: DriveWorking, Since: written.Add(-5 * time.Minute), On: "iss-4 at implement", Process: p,
		Lanes: DriveLanes{Done: 2, InFlight: 1}}
	if _, err := writeDriveState(repo, s, written, terminalRenewTick+driveStateMargin); err != nil {
		t.Fatal(err)
	}
	return repo
}

// readerProcess is readerPID as the drive recorded itself, readerAge before at.
func readerProcess(at time.Time) DriveProcess {
	return DriveProcess{PID: readerPID, StartUnix: at.Add(-readerAge).Unix(), SlackMS: 1000}
}

// While the recorded process runs, the reader shows the value the drive stored.
func TestADriveStateReadsAsStoredWhileItsDriveRuns(t *testing.T) {
	written := driveAt(10)
	repo := storedWorking(t, readerProcess(written), written)
	now := driveAt(12)
	readerProcs(t, readerTable(now, readerAge+2*time.Minute), nil)
	got, err := ReadDriveState(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != DriveWorking || got.On != "iss-4 at implement" || !got.Since.Equal(driveAt(5)) || got.Lanes.Done != 2 {
		t.Fatalf("the stored value read back as %+v", got)
	}
	if line := DriveLine(got, now); line != "working 7m · on iss-4 at implement · you: nothing to do" {
		t.Fatalf("the line: %q", line)
	}
}

// A drive whose recorded process is gone reads stopped, not heard from since the value
// was written, and never working, however recently it wrote and whatever it said.
func TestAGoneDriveReadsStoppedNeverWorking(t *testing.T) {
	written := driveAt(10)
	for _, c := range []struct {
		name string
		tab  func(now time.Time) sessionname.Table
	}{
		{"its id is not in the table", func(now time.Time) sessionname.Table { return sessionname.Table{ReadAt: now} }},
		{"its id is held by a process that started later", func(now time.Time) sessionname.Table { return readerTable(now, time.Minute) }},
		{"its id is held by a process that started earlier", func(now time.Time) sessionname.Table { return readerTable(now, readerAge+time.Hour) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := storedWorking(t, readerProcess(written), written)
			now := driveAt(11)
			readerProcs(t, c.tab(now), nil)
			got, err := ReadDriveState(repo, now)
			if err != nil {
				t.Fatal(err)
			}
			if got.State != DriveStopped || !got.Since.Equal(written) || got.Do != "" || got.Until != nil {
				t.Fatalf("a gone drive read as %+v", got)
			}
			want := "stopped 1m · on the drive, not heard from since 2026-11-25T10:10:00Z · you: needs a look"
			if line := DriveLine(got, now); line != want || strings.Contains(line, DriveWorking) {
				t.Fatalf("the line: %q, want %q", line, want)
			}
		})
	}
}

// A drive recorded with its start on the boot clock is judged by it: it reads as stored
// though the wall clock was set since, which moves the start time a table gives it, and
// stopped once a process that started at another tick holds its id. The start on the
// boot clock names no boot, so a table of the machine's next boot is judged by start
// time: a process it started at the drive's id and tick, with the start time an hour
// off, is not the drive.
func TestADriveStateOutlastsAStepOfTheWallClock(t *testing.T) {
	const ticks = 100 * 4000
	written := driveAt(10)
	p := readerProcess(written)
	p.StartTicks, p.BootID = ticks, loopTestBoot
	now := driveAt(12)
	for _, c := range []struct {
		name  string
		set   time.Duration
		boot  string
		ticks int64
		want  string
	}{
		{"the wall clock set an hour on", time.Hour, loopTestBoot, ticks, DriveWorking},
		{"the wall clock set a day back", -24 * time.Hour, loopTestBoot, ticks, DriveWorking},
		{"its id held by a process started at another tick", 0, loopTestBoot, ticks + 1, DriveStopped},
		{"the next boot, its id held at its tick, an hour off", time.Hour, loopNextBoot, ticks, DriveStopped},
		{"the next boot, its id held at another tick, the start alike", 0, loopNextBoot, ticks + 1, DriveWorking},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := storedWorking(t, p, written)
			tab := readerTable(now.Add(c.set), readerAge+2*time.Minute)
			tab.BootID = c.boot
			tab.Procs[1].StartTicks = c.ticks
			readerProcs(t, tab, nil)
			got, err := ReadDriveState(repo, now)
			if err != nil {
				t.Fatal(err)
			}
			if got.State != c.want || got.Process != p {
				t.Fatalf("the drive read as %+v, want it %s", got, c.want)
			}
		})
	}
}

// A drive that stored its own stopped line keeps it once its process is gone: it is
// the drive's last word, with the command that goes on.
func TestADriveThatStoppedKeepsItsOwnLastLine(t *testing.T) {
	repo := t.TempDir()
	written := driveAt(30)
	s := DriveState{State: DriveStopped, Since: written, On: "its end: until", Do: "run `abcd drain --drive` to go on", Process: readerProcess(written)}
	if _, err := writeDriveState(repo, s, written, terminalRenewEvery); err != nil {
		t.Fatal(err)
	}
	now := driveAt(90)
	readerProcs(t, sessionname.Table{ReadAt: now}, nil)
	got, err := ReadDriveState(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	if line := DriveLine(got, now); line != "stopped 1h00m · on its end: until · you: run `abcd drain --drive` to go on" {
		t.Fatalf("the line: %q", line)
	}
}

// Where the process cannot be judged, because the record names no start or the table
// cannot be read, the drive's own next-write time decides: as stored until it passes,
// stopped from then on.
func TestADriveThatCannotBeJudgedByItsProcessReadsByItsNextWrite(t *testing.T) {
	written := driveAt(10)
	next := written.Add(terminalRenewTick + driveStateMargin)
	for _, c := range []struct {
		name string
		p    DriveProcess
		err  error
	}{
		{"the record names no start", DriveProcess{PID: readerPID}, nil},
		{"the table cannot be read", readerProcess(written), os.ErrPermission},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := storedWorking(t, c.p, written)
			readerProcs(t, readerTable(next, readerAge), c.err)
			before, err := ReadDriveState(repo, next.Add(-time.Second))
			if err != nil || before.State != DriveWorking {
				t.Fatalf("before its next write: %+v, %v", before, err)
			}
			after, err := ReadDriveState(repo, next.Add(time.Second))
			if err != nil || after.State != DriveStopped || !after.Since.Equal(written) {
				t.Fatalf("past its next write: %+v, %v", after, err)
			}
		})
	}
}

// A file no drive wrote shows no line, and the error says why: none there, not a
// regular file, too large, not JSON, a newer version, no version, a control code in
// any word, a word that is no state, or no written time.
func TestADriveStateFileADriveDidNotWriteShowsNoLine(t *testing.T) {
	readerProcs(t, readerTable(driveAt(11), readerAge), nil)
	write := func(t *testing.T, body string) string {
		t.Helper()
		repo := t.TempDir()
		dir := filepath.Join(repo, filepath.FromSlash(driveStateDir))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(DriveStateRel)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return repo
	}
	const good = `"since":"2026-11-25T10:05:00Z","written":"2026-11-25T10:10:00Z","next":"2026-11-25T11:10:00Z"`
	for _, c := range []struct {
		name, body, why string
	}{
		{"not JSON", "{", "is not a drive's state"},
		{"a newer version", `{"version":4,"state":"working",` + good + `}`, "states version 4, newer than the 3 this abcd reads"},
		{"a checkout behind by less than none", `{"version":2,"state":"working","checkout":{"behind":-1,"kind":"dirty-path"},` + good + `}`, "a count behind of -1 in its checkout"},
		{"no version", `{"state":"working",` + good + `}`, "states no version"},
		{"a control code in on", `{"version":1,"state":"working","on":"iss-1\u001b[2J at land",` + good + `}`, "carries a control code in its on"},
		{"a control code in do", `{"version":1,"state":"waiting","do":"lift\u0007 the stop",` + good + `}`, "carries a control code in its do"},
		{"a line separator in on", `{"version":1,"state":"working","on":"iss-1 at land",` + good + `}`, "carries a control code in its on"},
		{"a control code in state", `{"version":1,"state":"work\u0000ing",` + good + `}`, "carries a control code in its state"},
		{"no state word", `{"version":1,"state":"sleeping",` + good + `}`, `states "sleeping", which is none of`},
		{"no written time", `{"version":1,"state":"working","since":"2026-11-25T10:05:00Z"}`, "names no time it was written"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := ReadDriveState(write(t, c.body), driveAt(11))
			if err == nil || !strings.Contains(err.Error(), c.why) || !strings.Contains(err.Error(), DriveStateRel) {
				t.Fatalf("got %v, want a refusal naming %s and saying %q", err, DriveStateRel, c.why)
			}
			if strings.ContainsAny(err.Error(), "\x1b\x07\x00 ") {
				t.Fatalf("the refusal carries a control code: %q", err)
			}
		})
	}
	t.Run("none there", func(t *testing.T) {
		if _, err := ReadDriveState(t.TempDir(), driveAt(11)); !errors.Is(err, ErrNoDriveState) {
			t.Fatalf("got %v, want ErrNoDriveState", err)
		}
	})
	t.Run("a folder in its place", func(t *testing.T) {
		repo := t.TempDir()
		if err := os.MkdirAll(filepath.Join(repo, filepath.FromSlash(DriveStateRel)), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadDriveState(repo, driveAt(11)); err == nil || !strings.Contains(err.Error(), "is not a regular file") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a symlink in its place", func(t *testing.T) {
		repo := write(t, "{}")
		target := filepath.Join(t.TempDir(), "elsewhere.json")
		if err := os.WriteFile(target, []byte(`{"version":1,"state":"working",`+good+`}`), 0o600); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(repo, filepath.FromSlash(DriveStateRel))
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadDriveState(repo, driveAt(11)); err == nil || !strings.Contains(err.Error(), "is not a regular file") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("too large", func(t *testing.T) {
		big := `{"version":1,"state":"working","on":"` + strings.Repeat("a", maxDriveStateBytes) + `",` + good + `}`
		if _, err := ReadDriveState(write(t, big), driveAt(11)); err == nil || !strings.Contains(err.Error(), "is larger than") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("unreadable", func(t *testing.T) {
		if os.Getuid() == 0 {
			t.Skip("root reads a file of mode 0")
		}
		repo := write(t, `{"version":1,"state":"working",`+good+`}`)
		if err := os.Chmod(filepath.Join(repo, filepath.FromSlash(DriveStateRel)), 0); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadDriveState(repo, driveAt(11)); err == nil || !strings.Contains(err.Error(), "cannot be read") {
			t.Fatalf("got %v", err)
		}
	})
}

// A drive keeps its state for one checkout alone and never commits it, so a state
// file git tracks came with a commit and is not a drive's: the reader shows no line
// for it, saying git tracks the file, while the same file untracked reads as stored.
func TestADriveStateTheRepositoryTracksShowsNoLine(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", ".abcd/.work.local/\n")
	repo.Commit("seed")
	written := driveAt(10)
	s := DriveState{State: DriveWaiting, Since: written, On: "the review", Do: "run the fix script in the repository root"}
	if _, err := writeDriveState(repo.Root(), s, written, terminalRenewTick+driveStateMargin); err != nil {
		t.Fatal(err)
	}
	readerProcs(t, sessionname.Table{}, errors.New("no table"))
	if got, err := ReadDriveState(repo.Root(), driveAt(11)); err != nil || got.Do != s.Do {
		t.Fatalf("premise: the untracked state reads as stored: %+v %v", got, err)
	}
	repo.Git("add", "-f", "--", DriveStateRel)
	got, err := ReadDriveState(repo.Root(), driveAt(11))
	if err == nil || errors.Is(err, ErrNoDriveState) || !strings.Contains(err.Error(), "git tracks "+DriveStateRel) {
		t.Fatalf("a tracked state was read, or not refused as tracked: %+v %v", got, err)
	}
	if got.Do != "" || got.On != "" {
		t.Fatalf("a tracked state's words came back: %+v", got)
	}
}

// The checkout's block across the file's versions (spc-2611251808377435 step 6): a file
// of the version before reads as a drive with no block, and one of that version carrying
// the block is read as the version rule reads any field its version did not write: not
// at all, the rest of the value as stored. A file of this version keeps the block as the
// drive stored it, and a control code in its sentence or a path is masked, not passed on.
func TestTheCheckoutBlockIsReadOnlyFromAVersionThatWritesIt(t *testing.T) {
	readerProcs(t, readerTable(driveAt(11), readerAge), nil)
	p := readerProcess(driveAt(11))
	body := func(version int, block string) string {
		s := fmt.Sprintf(`{"version":%d,"state":"working","on":"iss-4 at implement","since":"2026-11-25T10:05:00Z","written":"2026-11-25T10:10:00Z","next":"2026-11-25T11:10:00Z","process":{"pid":%d,"start_unix":%d,"slack_ms":%d}`,
			version, p.PID, p.StartUnix, p.SlackMS)
		if block != "" {
			s += `,"checkout":` + block
		}
		return s + "}"
	}
	write := func(t *testing.T, data string) string {
		t.Helper()
		repo := t.TempDir()
		if err := os.MkdirAll(filepath.Join(repo, filepath.FromSlash(driveStateDir)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(DriveStateRel)), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return repo
	}
	block := `{"behind":3,"default":"main","tip":"` + strings.Repeat("c", 40) + `","kind":"dirty-path","sentence":"a file with uncommitted changes is one the incoming commits change","paths":["notes.txt"],"since":"2026-11-25T10:01:00Z"}`
	if DriveStateVersion < driveCheckoutVersion || driveCheckoutVersion != 2 {
		t.Fatalf("the block raised the version to 2; it states %d", DriveStateVersion)
	}
	for _, c := range []struct {
		name    string
		version int
		block   string
	}{
		{"the version before, with no block", 1, ""},
		{"the version before, carrying the block", 1, block},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, err := ReadDriveState(write(t, body(c.version, c.block)), driveAt(11))
			if err != nil {
				t.Fatalf("a file of the version before does not read: %v", err)
			}
			if s.Checkout != nil {
				t.Fatalf("a file of the version before reads with a block: %+v", *s.Checkout)
			}
			if s.State != DriveWorking || s.On != "iss-4 at implement" {
				t.Fatalf("the rest of the value is not read as stored: %+v", s)
			}
		})
	}
	t.Run("this version, carrying the block", func(t *testing.T) {
		s, err := ReadDriveState(write(t, body(2, block)), driveAt(11))
		if err != nil {
			t.Fatal(err)
		}
		c := s.Checkout
		if c == nil || c.Behind != 3 || c.Default != "main" || c.Kind != "dirty-path" || c.Tip != strings.Repeat("c", 40) ||
			!slices.Equal(c.Paths, []string{"notes.txt"}) || !c.Since.Equal(driveAt(1)) || !strings.HasPrefix(c.Sentence, "a file with uncommitted") {
			t.Fatalf("the block is read as %+v", c)
		}
	})
	t.Run("this version, a control code in the block", func(t *testing.T) {
		masked := `{"behind":1,"kind":"in-the-way","sentence":"in the way\u001b[2J here","paths":["a\u0007b.txt"]}`
		s, err := ReadDriveState(write(t, body(2, masked)), driveAt(11))
		if err != nil {
			t.Fatalf("a control code in the block costs the whole line: %v", err)
		}
		if s.Checkout == nil || strings.ContainsAny(s.Checkout.Sentence+strings.Join(s.Checkout.Paths, ""), "\x1b\x07") {
			t.Fatalf("the block is read with its control codes: %+v", s.Checkout)
		}
	})
	t.Run("written and read back", func(t *testing.T) {
		repo := t.TempDir()
		in := DriveState{State: DriveWorking, Since: driveAt(5), On: "iss-4 at implement", Process: p,
			Checkout: &DriveCheckout{Behind: 2, Default: "main", Tip: strings.Repeat("d", 40), Kind: string(ffInTheWay),
				Sentence: "a file the incoming commits add is in the way", Paths: []string{"x.txt", "y.txt"}, Since: driveAt(4)}}
		if _, err := writeDriveState(repo, in, driveAt(10), terminalRenewEvery); err != nil {
			t.Fatal(err)
		}
		s, err := ReadDriveState(repo, driveAt(11))
		if err != nil {
			t.Fatal(err)
		}
		if s.Checkout == nil || s.Checkout.Kind != string(ffInTheWay) || s.Checkout.Behind != 2 || !slices.Equal(s.Checkout.Paths, in.Checkout.Paths) || !s.Checkout.Since.Equal(driveAt(4)) {
			t.Fatalf("the block does not round-trip: %+v", s.Checkout)
		}
	})
}

// writeStateBody writes data at the drive's state path in a new checkout and returns it.
func writeStateBody(t *testing.T, data string) string {
	t.Helper()
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, filepath.FromSlash(driveStateDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(DriveStateRel)), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return repo
}

// A checkout block naming a kind this abcd does not know costs the block alone
// (iss-2612051000577109): a file edited by hand or damaged may name one, and the rest
// of the value still reads as stored and the drive's line still shows; the block is
// dropped. A newer abcd's file never gets here: its version is refused first.
func TestACheckoutKindThisAbcdDoesNotKnowDropsOnlyTheBlock(t *testing.T) {
	readerProcs(t, readerTable(driveAt(11), readerAge), nil)
	p := readerProcess(driveAt(11))
	data := fmt.Sprintf(`{"version":%d,"state":"working","on":"iss-4 at implement","since":"2026-11-25T10:05:00Z","written":"2026-11-25T10:10:00Z","next":"2026-11-25T11:10:00Z","process":{"pid":%d,"start_unix":%d,"slack_ms":%d},"checkout":{"behind":2,"default":"main","kind":"no-such\u001b[2Jkind","sentence":"why","since":"2026-11-25T10:01:00Z"}}`,
		DriveStateVersion, p.PID, p.StartUnix, p.SlackMS)
	s, err := ReadDriveState(writeStateBody(t, data), driveAt(11))
	if err != nil {
		t.Fatalf("a kind this abcd does not know costs the whole value: %v", err)
	}
	if s.Checkout != nil {
		t.Fatalf("a block naming a kind this abcd does not know is read: %+v", *s.Checkout)
	}
	if s.State != DriveWorking || s.On != "iss-4 at implement" || !s.Since.Equal(driveAt(5)) {
		t.Fatalf("the rest of the value is not read as stored: %+v", s)
	}
	if line := DriveLine(s, driveAt(11)); line != "working 6m · on iss-4 at implement · you: nothing to do" {
		t.Fatalf("the line: %q", line)
	}
}

// A drive that no longer runs shows no checkout block (iss-2612051001121350): the block is only as current as the drive's last fast-forward,
// and nothing refreshes it once the drive is gone, so a person who has pulled since
// would read a checkout behind that is not. Gone without a word, or stopped on its own
// last line, the block is dropped; while the drive runs it is kept.
func TestADriveThatNoLongerRunsShowsNoCheckoutBlock(t *testing.T) {
	block := &DriveCheckout{Behind: 3, Default: "main", Tip: strings.Repeat("c", 40), Kind: string(ffDirtyPath),
		Sentence: "a file with uncommitted changes is one the incoming commits change", Paths: []string{"notes.txt"}, Since: driveAt(1)}
	written := driveAt(10)
	for _, c := range []struct {
		name  string
		state DriveState
		tab   sessionname.Table
		kept  bool
	}{
		{"its process is gone", DriveState{State: DriveWorking, Since: driveAt(5), On: "iss-4 at implement"}, sessionname.Table{ReadAt: driveAt(11)}, false},
		{"it stored its own stopped line", DriveState{State: DriveStopped, Since: written, On: "its end: until", Do: "run `abcd drain --drive` to go on"}, sessionname.Table{ReadAt: driveAt(11)}, false},
		{"it runs", DriveState{State: DriveWorking, Since: driveAt(5), On: "iss-4 at implement"}, readerTable(driveAt(11), readerAge+time.Minute), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := t.TempDir()
			s := c.state
			s.Process, s.Checkout = readerProcess(written), block
			if _, err := writeDriveState(repo, s, written, terminalRenewTick+driveStateMargin); err != nil {
				t.Fatal(err)
			}
			readerProcs(t, c.tab, nil)
			got, err := ReadDriveState(repo, driveAt(11))
			if err != nil {
				t.Fatal(err)
			}
			if c.kept != (got.Checkout != nil) {
				t.Fatalf("%s: the block reads as %+v, want kept=%v", c.name, got.Checkout, c.kept)
			}
		})
	}
}

package runner

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// A removal that needs more listings or more time than one is given leaves the
// directory, marked as left, and every sweep after it names the directory.
func TestARemovalEndsAtItsBudgetAndIsNamed(t *testing.T) {
	for name, spend := range map[string]func(){
		"listings": func() { gateRemovePasses = 1 },
		"time":     func() { gateRemoveFor = -time.Second },
	} {
		t.Run(name, func(t *testing.T) {
			passes, long := gateRemovePasses, gateRemoveFor
			t.Cleanup(func() { gateRemovePasses, gateRemoveFor = passes, long })
			spend()
			tmp := t.TempDir()
			dir := gateLeft(t, tmp, "much")
			if err := os.WriteFile(filepath.Join(dir, gateAskDir, "f"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			for _, sweep := range []string{"the sweep that left it", "a later sweep"} {
				said := &gateLines{}
				sweepGateDirs(tmp, said)
				stay := said.take(nil)
				if len(stay) != 1 || !strings.Contains(stay[0], filepath.Base(dir)) {
					t.Errorf("%s says %q", sweep, stay)
				}
				if _, err := os.Lstat(filepath.Join(dir, gateLeftLock)); err != nil {
					t.Fatalf("%s: not marked as left: %v", sweep, err)
				}
				gateRemovePasses, gateRemoveFor = passes, long
			}
		})
	}
}

// A served full run abcd cannot hold for a release is said once, and so is
// what a waiter outside could not do, after why the directory stayed.
func TestWhatAServedRunGoesWithoutIsSaidOnce(t *testing.T) {
	bin, _ := standInGate(t)
	t.Setenv("GATE_SAY", "abcd implement load: could not mark this waiter as release v1.0.0's run")
	t.Chdir(t.TempDir())
	args := map[int][]string{
		7001: {"implement", "load", "--asking=wait"},
		7002: {"implement", "load", "--asking=race"},
	}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute),
			gateProc(7002, gateRoot, time.Minute)}
	}, args)
	s := served(t, bin)
	for asker, body := range map[int]string{7001: waitRequest, 7002: raceRequest} {
		id := askAs(t, s, args, asker, body)
		if a := look(t, s, id); a.Refused != "" {
			t.Fatalf("refused: %s", a.Refused)
		}
		s.end(id, "the test ended")
	}
	lines := s.saidLines(errors.New("the gate directory stayed"))
	if len(lines) == 0 || lines[0] != "abcd: the gate directory stayed" {
		t.Fatalf("said %q", lines)
	}
	got := strings.Join(lines, "\n")
	for _, line := range []string{"not held for a release being cut, and carries no mark: abcd runs in no checkout",
		"could not mark this waiter as release v1.0.0's run"} {
		if n := strings.Count(got, line); n != 1 {
			t.Errorf("%q said %d times in %q", line, n, got)
		}
	}
}

// Every line of abcd's is one line, with the person's home and a password in an
// address masked, and bounded.
func TestALineOfAbcdsIsOneMaskedLine(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	got := gateLine("abcd: " + home + "/x\nsecond\u2028third https://someone:hunter2@example.invalid/r")
	if strings.ContainsAny(got, "\n\r\u2028") {
		t.Errorf("more than one line: %q", got)
	}
	if strings.Contains(got, home) || strings.Contains(got, "hunter2") || !strings.Contains(got, "~/x") {
		t.Errorf("not masked: %q", got)
	}
	if long := gateLine("abcd: " + strings.Repeat("y", 3*maxGateLine)); len(long) > maxGateLine {
		t.Errorf("a line of %d bytes", len(long))
	}
}

// The directories left are one line, with their number and the first few.
func TestTheDirectoriesLeftAreOneLine(t *testing.T) {
	tmp := t.TempDir()
	for _, name := range []string{"1", "2", "3", "4", "5"} {
		dir := gateLeft(t, tmp, name)
		if err := os.Rename(filepath.Join(dir, gateOwnerLock), filepath.Join(dir, gateLeftLock)); err != nil {
			t.Fatal(err)
		}
	}
	said := &gateLines{}
	sweepGateDirs(tmp, said)
	lines := said.take(nil)
	if len(lines) != 1 {
		t.Fatalf("said %d lines: %q", len(lines), lines)
	}
	for _, want := range []string{"5 gate directories stay", gateDirPrefix + "1", gateDirPrefix + "3", "and 2 more"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("%q does not say %q", lines[0], want)
		}
	}
	if strings.Contains(lines[0], gateDirPrefix+"4") {
		t.Errorf("%q names a fourth", lines[0])
	}
}

// A directory left is there to be said as soon as the sweep finds it, while the
// sweep goes on.
func TestADirectoryLeftIsSaidBeforeTheSweepEnds(t *testing.T) {
	tmp := t.TempDir()
	marked := gateLeft(t, tmp, "a")
	if err := os.Rename(filepath.Join(marked, gateOwnerLock), filepath.Join(marked, gateLeftLock)); err != nil {
		t.Fatal(err)
	}
	gateLeft(t, tmp, "b")
	walking, let := make(chan struct{}), make(chan struct{})
	vetted := gateVetted
	t.Cleanup(func() { gateVetted = vetted })
	gateVetted = func(*os.Root, string) {
		close(walking)
		<-let
	}
	said, done := &gateLines{}, make(chan struct{})
	go func() {
		defer close(done)
		sweepGateDirs(tmp, said)
	}()
	<-walking
	lines := said.take(nil)
	close(let)
	<-done
	if len(lines) != 1 || !strings.Contains(lines[0], gateDirPrefix+"a") {
		t.Errorf("said during the sweep: %q", lines)
	}
}

// What waiters write cannot take the places of the server's own lines, and
// lines that find no place are said to be missing.
func TestTheServersOwnLinesKeepTheirPlaces(t *testing.T) {
	said := &gateLines{}
	for i := range 2 * maxGateLines {
		said.relay("abcd: line " + strconv.Itoa(i))
	}
	said.say("abcd: the server's own")
	got := strings.Join(said.take(nil), "\n")
	if !strings.Contains(got, "abcd: the server's own") {
		t.Errorf("the server's own line found no place: %q", got)
	}
	if !strings.Contains(got, "more lines than are kept") {
		t.Errorf("nothing says lines are missing: %q", got)
	}
}

// What stops a removal is said without the name it stopped at.
func TestAStoppedRemovalNamesNoFileOfTheLaunch(t *testing.T) {
	const name = "x\nabcd: second"
	stick := func(t *testing.T, dir string) {
		t.Helper()
		sub := filepath.Join(dir, gateAskDir, "stuck")
		if err := os.MkdirAll(sub, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sub, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		vetted := gateVetted
		t.Cleanup(func() {
			gateVetted = vetted
			_ = os.Chmod(sub, 0o700)
		})
		// The removal opens the folder's mode itself, so it is closed after.
		gateVetted = func(root *os.Root, at string) {
			if filepath.Base(at) == "stuck" {
				_ = root.Chmod(at, 0o500)
			}
		}
	}
	check := func(t *testing.T, lines []string) {
		t.Helper()
		if len(lines) != 1 {
			t.Fatalf("said %d lines: %q", len(lines), lines)
		}
		if strings.Contains(lines[0], "\n") || strings.Contains(lines[0], "second") || !strings.Contains(lines[0], "permission denied") {
			t.Errorf("said %q", lines[0])
		}
	}
	t.Run("sweep", func(t *testing.T) {
		tmp := t.TempDir()
		stick(t, gateLeft(t, tmp, "1"))
		said := &gateLines{}
		sweepGateDirs(tmp, said)
		check(t, said.take(nil))
	})
	t.Run("close", func(t *testing.T) {
		t.Setenv("TMPDIR", t.TempDir())
		t.Chdir(t.TempDir())
		bin, _ := standInGate(t)
		s, err := newGateServerIn("", bin, "/lane", "/lane/writes")
		if err != nil {
			t.Fatal(err)
		}
		stick(t, s.Dir())
		check(t, s.saidLines(s.Close()))
	})
}

// A transcript keeps abcd's lines under their own marker, after the harness's
// error text, and the readers of the event stream stop before them.
func TestAbcdsLinesStandUnderTheirOwnMarker(t *testing.T) {
	const event = `{"type":"system","subtype":"init","model":"m"}`
	res := procResult{stdout: []byte("{}\n"), stderr: []byte("theirs\n" + SaidMarker + "\ntheirs too"),
		said: []string{"abcd: ours"}}
	got := string(res.transcript())
	want := "{}\n" + stderrMarker + "\ntheirs\n> " + SaidMarker + "\ntheirs too\n" + SaidMarker + "\nabcd: ours\n"
	if got != want {
		t.Errorf("transcript = %q, want %q", got, want)
	}
	res = procResult{stdout: []byte("{}\n"), said: []string{event}}
	if m := claudeLaunchFacts(res.transcript()).model; m != "" {
		t.Errorf("an event was read past abcd's marker: model %q", m)
	}
	if got := string(res.transcript()); strings.Contains(got, stderrMarker) {
		t.Errorf("a harness that wrote no error text is given one: %q", got)
	}
}

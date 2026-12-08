package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The drive's state carries the stop after the lane in hand (spc-2611251808081374 step
// 2): the file's version rose by one, the value names the ask's source and time, the
// reader takes it back and refuses one a drive did not write, and DriveLine says it.

// stopAt is 09:17 on the state tests' day.
var stopAt = time.Date(2026, 11, 25, 9, 17, 0, 0, time.UTC)

// The file's version rose by one, to 3, and a stored value carries the ask as written,
// which the reader takes back with its source and time.
func TestTheDriveStateCarriesTheStopAfterTheLane(t *testing.T) {
	if DriveStateVersion != 3 {
		t.Fatalf("the drive's state file is version %d, want 3", DriveStateVersion)
	}
	repo := t.TempDir()
	written := stopAt.Add(time.Minute)
	s := DriveState{State: DriveWorking, Since: stopAt.Add(-5 * time.Minute), On: "iss-4 at implement",
		StopAfter: &AfterLaneAsk{Source: AfterLaneKeys, At: stopAt}, Process: readerProcess(written)}
	if _, err := writeDriveState(repo, s, written, terminalRenewTick+driveStateMargin); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(DriveStateRel)))
	if err != nil {
		t.Fatal(err)
	}
	var head struct {
		Version   int `json:"version"`
		StopAfter struct {
			Source string    `json:"source"`
			At     time.Time `json:"at"`
		} `json:"stop_after"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		t.Fatal(err)
	}
	if head.Version != 3 || head.StopAfter.Source != "keys" || !head.StopAfter.At.Equal(stopAt) {
		t.Fatalf("the file as stored: %s", raw)
	}
	readerProcs(t, readerTable(written, readerAge), nil)
	got, err := ReadDriveState(repo, written)
	if err != nil {
		t.Fatal(err)
	}
	if got.StopAfter == nil || got.StopAfter.Source != AfterLaneKeys || !got.StopAfter.At.Equal(stopAt) {
		t.Fatalf("the ask read back as %+v", got.StopAfter)
	}
}

// The composed line names the ask's source and its time in the reader's zone, between
// what the drive is on and the act.
func TestTheDriveLineNamesTheStopAfterTheLane(t *testing.T) {
	now := stopAt.Add(3 * time.Minute)
	for _, c := range []struct {
		source AfterLaneSource
		want   string
	}{
		{AfterLaneKeys, "working 8m · on iss-4 at implement · stops after this lane, set at the keys 09:17 · you: nothing to do"},
		{AfterLaneInterrupt, "working 8m · on iss-4 at implement · stops after this lane, set by an interrupt 09:17 · you: nothing to do"},
		{AfterLaneApp, "working 8m · on iss-4 at implement · stops after this lane, set by the app 09:17 · you: nothing to do"},
	} {
		s := DriveState{State: DriveWorking, Since: stopAt.Add(-5 * time.Minute), On: "iss-4 at implement", StopAfter: &AfterLaneAsk{Source: c.source, At: stopAt}}
		if got := DriveLine(s, now); got != c.want {
			t.Errorf("the line for %s: %q, want %q", c.source, got, c.want)
		}
	}
	zone := time.FixedZone("plus two", 2*60*60)
	s := DriveState{State: DriveWorking, Since: stopAt, StopAfter: &AfterLaneAsk{Source: AfterLaneKeys, At: stopAt}}
	if got := DriveLine(s, now.In(zone)); !strings.Contains(got, "set at the keys 11:17") {
		t.Errorf("the time is not in the reader's zone: %q", got)
	}
	if got := DriveLine(DriveState{State: DriveWorking, Since: stopAt}, now); strings.Contains(got, "stops after") {
		t.Errorf("a line with no ask names one: %q", got)
	}
}

// A stored ask a drive did not write shows no line: a source outside the closed list, or
// no time. A file of an earlier version, written before the field, still reads, with no
// ask, whatever it carries there.
func TestAStoredStopAfterTheLaneADriveDidNotWriteShowsNoLine(t *testing.T) {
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
	for _, c := range []struct{ name, body, why string }{
		{"a source outside the list", `{"version":3,"state":"working","stop_after":{"source":"mouse","at":"2026-11-25T10:01:00Z"},` + good + `}`, "none of keys, interrupt or app"},
		{"a control code in the source", `{"version":3,"state":"working","stop_after":{"source":"keys\u001b[2J","at":"2026-11-25T10:01:00Z"},` + good + `}`, "none of keys, interrupt or app"},
		{"no time", `{"version":3,"state":"working","stop_after":{"source":"keys"},` + good + `}`, "names no time its stop after the lane was set"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := ReadDriveState(write(t, c.body), driveAt(11))
			if err == nil || !strings.Contains(err.Error(), c.why) || !strings.Contains(err.Error(), DriveStateRel) {
				t.Fatalf("got %v, want a refusal naming %s and saying %q", err, DriveStateRel, c.why)
			}
			if strings.ContainsAny(err.Error(), "\x1b") {
				t.Fatalf("the refusal carries a control code: %q", err)
			}
		})
	}
	t.Run("version 1", func(t *testing.T) {
		got, err := ReadDriveState(write(t, `{"version":1,"state":"working",`+good+`}`), driveAt(11))
		if err != nil || got.StopAfter != nil || got.State != DriveWorking {
			t.Fatalf("a version-1 file: %+v, %v", got, err)
		}
	})
	t.Run("version 2, carrying an ask", func(t *testing.T) {
		got, err := ReadDriveState(write(t, `{"version":2,"state":"working","stop_after":{"source":"mouse"},`+good+`}`), driveAt(11))
		if err != nil || got.StopAfter != nil || got.State != DriveWorking {
			t.Fatalf("a version-2 file: %+v, %v", got, err)
		}
	})
}

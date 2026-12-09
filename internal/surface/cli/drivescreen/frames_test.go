package drivescreen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The frames, the golden comparison and the models the stop question's and
// the board's tests draw with, and the state's reading of a stop after the
// lane.

// barFrames are the frames a row is drawn in at a width: the standard look
// under Unicode, high contrast, the ASCII glyphs, and colour off.
func barFrames(cols int) []Frame {
	return []Frame{
		{Cols: cols, Rows: 24, UTF8: true, Color: term.Ansi16},
		{Cols: cols, Rows: 24, UTF8: true, Color: term.Ansi16, Look: LookHighContrast},
		{Cols: cols, Rows: 24, Color: term.Ansi16},
		{Cols: cols, Rows: 24, UTF8: true},
	}
}

// compareGolden compares got with the golden file, rewriting it under -update.
func compareGolden(t *testing.T, golden, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update to write it)", err)
	}
	if got == string(want) {
		return
	}
	// ABCD_DRIVE_GOT names a folder that takes what was drawn, to be read
	// before it is put in the golden's place by hand.
	if dir := os.Getenv("ABCD_DRIVE_GOT"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(golden)), []byte(got), 0o600); err != nil {
			t.Errorf("writing what was drawn: %v", err)
		}
	}
	gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	for i := 0; i < max(len(gl), len(wl)); i++ {
		g, w := "", ""
		if i < len(gl) {
			g = gl[i]
		}
		if i < len(wl) {
			w = wl[i]
		}
		if g != w {
			t.Fatalf("%s line %d is\n%q\nwant\n%q", golden, i+1, g, w)
		}
	}
}

// The inline keys and the look (spc-2611251808081374 step 4, "The inline keys
// and the look"): the key bar holds `q stop` and `? help` always, `y yours`
// only while something is the person's, and `n stop now` and `k keep going`
// while a stop after the lane in hand is set; the help window's table holds
// those and the rest. The status bar says which issue the drive stops after
// while a stop after the lane is set, and names the look for two seconds
// after it changes.

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// stopModel is a drive with a lane in hand on an issue whose id is long
// enough to be shortened, and the stop after the lane set where set is.
func stopModel(set bool) *Model {
	at := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	m := &Model{}
	m.Apply(Event{At: at, Kind: KindJudged, Eligible: 4})
	m.Apply(Event{At: at, Kind: KindHandedBack, Issue: "iss-2612050900005555", Title: "theirs", Ask: "a decision"})
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-2612050900001234", Run: "run-2612050900009999", Lane: "lane-1", Title: "in hand"})
	s := State{Word: "working", Since: at, On: "iss-2612050900001234 implement", Written: at}
	if set {
		s.StopAfter = &StopAfter{Source: "keys", At: at.Add(time.Minute)}
	}
	m.Set(s)
	return m
}

// The state value carries the stop after the lane under the stored state's
// JSON name, and a state without one reads as none.
func TestStateReadsTheStopAfterTheLane(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"state":"working","stop_after":{"source":"keys","at":"2026-12-05T09:17:00Z"}}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.StopAfter == nil || s.StopAfter.Source != "keys" || !s.StopAfter.At.Equal(time.Date(2026, 12, 5, 9, 17, 0, 0, time.UTC)) {
		t.Errorf("the stop after the lane read as %+v", s.StopAfter)
	}
	var none State
	if err := json.Unmarshal([]byte(`{"state":"working"}`), &none); err != nil {
		t.Fatal(err)
	}
	if none.StopAfter != nil {
		t.Errorf("a state with no stop read as %+v", none.StopAfter)
	}
}

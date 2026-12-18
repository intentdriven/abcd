package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// asRead has a run's records hold one reading of the machine, whose figures are
// fixed, in place of the ones the test machine gave.
func asRead(t *testing.T, runDir string, cell string, values map[machineload.Metric]float64) {
	t.Helper()
	dir := filepath.Join(runDir, "load")
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 14, 15, 6, 0, 0, time.UTC)
	metrics := map[machineload.Metric]machineload.Entry{}
	for m, v := range values {
		v := v
		metrics[m] = machineload.Entry{Value: &v}
	}
	raw, err := json.Marshal(map[string]any{"schema_version": 1, "run": filepath.Base(runDir), "at": at, "metrics": metrics,
		"tries": []machineload.Try{{Task: "itd-2612130913387452", Cell: cell, Repeat: 1, StartedAt: at}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s.000000Z.json", at.Format("20060102T150405"))), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// d on a row of the Earlier list opens that run's details under the same header:
// the run, its work, builders, reviewer, tries and limit, each builder's results
// and the peaks of what was recorded, with a metric no reading was kept of as not
// recorded; ESC comes back to the same row. At 40 columns the grey part of a row
// goes on a line of its own.
func TestDOpensAnEarlierRunsDetailsAndEscapeComesBackToItsRow(t *testing.T) {
	w := newExperimentWorld(t)
	w.earlierRun(t, []string{typeUp}, nil)
	w.earlierRun(t, nil, []string{typeDown})
	_, runs := w.labs(t)
	for _, r := range runs {
		asRead(t, r, cellOfRun(t, r), map[machineload.Metric]float64{machineload.GPUUse: 99, machineload.GPUMemory: 61 << 30, machineload.FreeMemory: 45, machineload.Swap: 0})
	}
	for _, look := range []struct {
		name string
		cols int
		env  []string
	}{{"80", 80, nil}, {"40", 40, nil}, {"ascii", 80, []string{"NO_COLOR=1", "LANG=C"}}} {
		t.Run(look.name, func(t *testing.T) {
			s := w.start(t, look.cols, 70, look.env...)
			s.toEarlier()
			s.presses(typeDown, "d")
			s.at = s.pty.WaitFor(s.t, s.at, "Results", experimentWait)
			s.pictured("details-" + look.name)
			if n := s.screen().Wrapped(); n != 0 {
				t.Errorf("%d rows of the details run into the window's edge", n)
			}
			if look.name == "ascii" {
				for _, r := range strings.Join(s.screen().Rows(), "") {
					if r > 0x7e {
						t.Errorf("the plain-text screen holds %q", r)
					}
				}
			}
			s.presses(typeEsc)
			s.drawn()
			got := s.sees()
			// The list is drawn again with the cursor on the second row, the one
			// whose details were shown.
			rows := strings.Split(got, "\n")
			at := findRow(rows, "Which experiment")
			if at == 0 || len(rows) < at+3 || !strings.Contains(got, "details") ||
				strings.Contains(rows[at+1], "›") || strings.Contains(rows[at+1], ">") && look.name != "ascii" {
				t.Errorf("ESC does not come back to the list with the cursor on the second row:\n%s", got)
			}
			s.presses(typeEsc)
		})
	}
}

func findRow(rows []string, part string) int {
	for i, r := range rows {
		if strings.Contains(r, part) {
			return i
		}
	}
	return 0
}

// The details of a run one of whose tries never ran, and that recorded nothing
// of the machine: the count with no try, and every metric not recorded.
func TestTheDetailsOfARunWithATryThatNeverRanAndNoReadings(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toBuilders()
	s.presses(append(append([]string{}, localAndPriced...), typeEnter)...)
	s.asks(asksMetrics)
	s.presses(" ", typeDown, " ", typeDown, " ", typeDown, " ", typeDown, " ", typeDown, " ", typeDown, " ", typeDown, " ", typeEnter)
	s.fromTries()
	s.presses("y")
	s.exitsWith(0)
	_, runs := w.labs(t)
	if err := os.RemoveAll(filepath.Join(runs[0], "load")); err != nil {
		t.Fatal(err)
	}
	s = w.start(t, 80, 70)
	s.toEarlier()
	s.presses("d")
	s.at = s.pty.WaitFor(s.t, s.at, "Results", experimentWait)
	s.pictured("details-failed-80")
	got := s.sees()
	if !strings.Contains(got, "not run") || strings.Count(got, "not recorded") != 8 {
		t.Errorf("the details do not say a try did not run and that nothing was recorded:\n%s", got)
	}
}

// A run's text is masked on the details screen: a model's name, held by the
// run's records, with an escape sequence and a line separator in it.
func TestAnEarlierRunsTextIsDrawnMaskedOnTheDetailsScreen(t *testing.T) {
	w := newExperimentWorld(t)
	w.earlierRun(t, []string{typeUp}, nil)
	_, runs := w.labs(t)
	rec := filepath.Join(runs[0], "run.json")
	raw, err := os.ReadFile(rec)
	if err != nil {
		t.Fatal(err)
	}
	spoiled := strings.ReplaceAll(string(raw), `"openrouter/vendor/other"`, `"openrouter/vendor/\u001b[31moth er"`)
	if spoiled == string(raw) {
		spoiled = strings.ReplaceAll(string(raw), `"openrouter/vendor/other"`, `"openrouter/vendor/\u001b[31moth er"`)
	}
	if spoiled == string(raw) {
		t.Fatal("the run's record names no builder to spoil")
	}
	if err := os.WriteFile(rec, []byte(spoiled), 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.start(t, 80, 40)
	s.toEarlier()
	s.presses("d")
	// "Results" is a branch only the details screen has; "Builders" is also a
	// row of the step tree drawn while the details are read, so it would stop
	// the wait before the details were on the screen.
	s.at = s.pty.WaitFor(s.t, s.at, "Results", experimentWait)
	out := s.pty.Output()
	if strings.Contains(out, "\x1b[31moth") || strings.Contains(out, " ") {
		t.Errorf("an escape sequence or a line separator of the run's text reached the terminal:\n%q", out)
	}
	if got := s.sees(); !strings.Contains(got, "oth") {
		t.Errorf("the builder's name is not on the screen at all:\n%s", got)
	}
}

// cellOfRun is the cell of the first builder a run's record pins.
func cellOfRun(t *testing.T, runDir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(runDir, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rec struct {
		Cells []struct{ Cell, Role string }
	}
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	for _, c := range rec.Cells {
		if c.Role != "reviewer" {
			return c.Cell
		}
	}
	t.Fatal("no builder cell")
	return ""
}

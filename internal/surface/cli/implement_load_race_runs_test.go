package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement"
)

// TestTheWaitingLineNamesTheRaceRunsSetting (iss-2612050804534648): a race gate
// held by the account's own race runs filling load.race_runs names the
// setting and where it was set; at one race run the line reads as before.
func TestTheWaitingLineNamesTheRaceRunsSetting(t *testing.T) {
	res := implement.WaitResult{Gate: implement.GateRace, Still: []string{implement.WaitOnRaceRun}, RaceRuns: []int{70000, 71000},
		RaceRunsLimit: 2, RaceRunsSource: implement.SlotsMachine, RaceRunsFull: true}
	got := waitConditions(res)
	if want := "2 go test -race runs are live (pids 70000, 71000), and your account's race runs fill the 2 at once set as load.race_runs in "; !strings.Contains(got, want) {
		t.Fatalf("waiting line = %q; want it to contain %q", got, want)
	}
	res.RaceRunsSource = implement.SlotsEnv
	if got := waitConditions(res); !strings.Contains(got, "set by "+implement.RaceRunsEnv) {
		t.Fatalf("waiting line = %q; want it to name %s", got, implement.RaceRunsEnv)
	}
	res.RaceRunsFull, res.RaceRunsElsewhere = false, true
	if got := waitConditions(res); !strings.Contains(got, "another account's race run counts whatever load.race_runs says") {
		t.Fatalf("waiting line = %q; want it to say another account's race run counts", got)
	}
	one := implement.WaitResult{Gate: implement.GateRace, Still: []string{implement.WaitOnRaceRun}, RaceRuns: []int{70000}}
	if got := waitConditions(one); got != "a go test -race run is live (pid 70000)" {
		t.Fatalf("waiting line at one race run = %q; want it unchanged", got)
	}
}

// TestTheGaveUpLineNamesWhatChanged (iss-2612050806308979): a preflight's wait
// that gave up ends with a line starting `LOAD GATE: GAVE UP` naming what
// changed and that the run could not mint a receipt.
func TestTheGaveUpLineNamesWhatChanged(t *testing.T) {
	res := implement.WaitResult{Status: implement.WaitGaveUp, WaitedS: 45,
		GaveUp: "the checkout's HEAD moved from 111111111111 to 222222222222 since the run began"}
	var b strings.Builder
	renderLoadWait(&b, res)
	got := strings.TrimSpace(b.String())
	if !strings.HasPrefix(got, "LOAD GATE: GAVE UP") || !strings.Contains(got, "from 111111111111 to 222222222222") ||
		!strings.Contains(got, "could not mint a receipt") || strings.Count(got, "\n") != 0 {
		t.Fatalf("closing line = %q; want one line starting LOAD GATE: GAVE UP naming both heads and the receipt", got)
	}
}

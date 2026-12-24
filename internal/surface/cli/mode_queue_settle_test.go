package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func queueListing(t *testing.T) (steps, acts, handles []string) {
	t.Helper()
	var got struct {
		Steps   []string `json:"steps"`
		Acts    []string `json:"acts"`
		Handles []string `json:"handles"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	return got.Steps, got.Acts, got.Handles
}

func asAgent(t *testing.T) {
	t.Helper()
	asPerson(t)
	t.Setenv("CLAUDECODE", "1")
}

func queueThree(t *testing.T) []string {
	t.Helper()
	for _, s := range []string{"first", "second", "third"} {
		if _, err := runCLIErr(t, "mode", "queue", s); err != nil {
			t.Fatal(err)
		}
	}
	_, _, handles := queueListing(t)
	if len(handles) != 3 {
		t.Fatalf("handles = %v, want three", handles)
	}
	return handles
}

// TestModeQueueSettleByHandleKeepsTheStepAndNamesIt: --settle takes the
// handle the listing shows, marks that step settled, names it in its output,
// and the bare listing shows open steps only.
func TestModeQueueSettleByHandleKeepsTheStepAndNamesIt(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	h := queueThree(t)
	stdout, _, err := runSplit(t, "", "mode", "queue")
	if err != nil || !strings.Contains(stdout, h[1]+" second") {
		t.Fatalf("listing %q, err %v, want the handle beside each step", stdout, err)
	}
	stdout, _, err = runSplit(t, "", "mode", "queue", "--settle", h[1], "--by", "dcn-2612201900000001")
	if err != nil || !strings.Contains(stdout, "second") || !strings.Contains(stdout, h[1]) {
		t.Fatalf("settle output %q, err %v, want the settled step named", stdout, err)
	}
	steps, _, _ := queueListing(t)
	if strings.Join(steps, "|") != "first|third" {
		t.Errorf("open steps = %v, want first and third", steps)
	}
	var got struct {
		Count   int `json:"count"`
		Settled []struct {
			Step   string `json:"step"`
			By     string `json:"by"`
			Handle string `json:"handle"`
			From   string `json:"from"`
		} `json:"settled"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--settled", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 1 || got.Settled[0].Step != "second" || got.Settled[0].By != "dcn-2612201900000001" || got.Settled[0].Handle != h[1] || got.Settled[0].From == "" {
		t.Errorf("--settled --json = %+v", got)
	}
}

// TestModeQueueSettleRefusals: a position, an unknown handle, a settled
// step's handle, a blank --by and a --by with no --settle exit 2, writing
// nothing.
func TestModeQueueSettleRefusals(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	h := queueThree(t)
	cases := [][]string{
		{"mode", "queue", "--settle", "1", "--by", "why"},
		{"mode", "queue", "--settle", "ffffffff", "--by", "why"},
		{"mode", "queue", "--settle", h[0], "--by", "  "},
		{"mode", "queue", "--settle", h[0]},
		{"mode", "queue", "--by", "why"},
	}
	for _, c := range cases {
		if _, err := runCLIErr(t, c...); err == nil || exitCodeOf(err) != 2 {
			t.Errorf("%v: err = %v, want exit 2", c, err)
		}
	}
	if steps, _, _ := queueListing(t); len(steps) != 3 {
		t.Fatalf("open steps = %v, want all three untouched", steps)
	}
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "done"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "again"); err == nil || exitCodeOf(err) != 2 {
		t.Errorf("settling a settled step: err = %v, want exit 2", err)
	}
}

// TestModeQueueSettleOfAClassedStepIsRefusedToAnAgent: dcn-2612201925414700.
// An agent's session settling a step queued under an act exits 3 naming the
// act and writes nothing; the person's own terminal settles it.
func TestModeQueueSettleOfAClassedStepIsRefusedToAnAgent(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, true)
	asAgent(t)
	if _, err := runCLIErr(t, "mode", "queue", "approve the embargo close", "--act", "embargo-approve"); err != nil {
		t.Fatal(err)
	}
	_, _, h := queueListing(t)
	_, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "dcn-2612201900000001")
	if err == nil || exitCodeOf(err) != 3 || !strings.Contains(err.Error(), "embargo-approve") {
		t.Fatalf("err = %v, want exit 3 naming the act", err)
	}
	if steps, _, _ := queueListing(t); len(steps) != 1 {
		t.Fatalf("open steps = %v, want the classed step still open", steps)
	}
	asPersonAtTerminal(t)
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "approved at the desk"); err != nil {
		t.Fatalf("the person: %v", err)
	}
}

// TestSettledStepsStayVisibleToThePerson: bare abcd mode counts open steps
// only as queued and lists the settled ones under their own heading with
// settler and copy, and mode back prints them too.
func TestSettledStepsStayVisibleToThePerson(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	h := queueThree(t)
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[1], "--by", "dcn-2612201900000001"); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Away struct {
			Queued  int `json:"queued"`
			Steps   []struct{ Step string }
			Settled []struct {
				Step, By, From, Handle string
			} `json:"settled"`
		} `json:"away"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	if got.Away.Queued != 2 || len(got.Away.Steps) != 2 {
		t.Errorf("bare mode: queued %d, %d steps, want 2 and 2", got.Away.Queued, len(got.Away.Steps))
	}
	if len(got.Away.Settled) != 1 || got.Away.Settled[0].Step != "second" || got.Away.Settled[0].By == "" || got.Away.Settled[0].From == "" || got.Away.Settled[0].Handle != h[1] {
		t.Errorf("bare mode settled = %+v", got.Away.Settled)
	}
	stdout, _, err := runSplit(t, "", "mode", "--list")
	if err != nil || !strings.Contains(stdout, "second") || !strings.Contains(stdout, "dcn-2612201900000001") {
		t.Errorf("mode --list %q, err %v, want the settled step with its settler", stdout, err)
	}
	stdout, _, err = runSplit(t, "", "mode", "back")
	if err != nil || !strings.Contains(stdout, "queued: first") || !strings.Contains(stdout, "settled") || !strings.Contains(stdout, "second") || !strings.Contains(stdout, "dcn-2612201900000001") {
		t.Errorf("mode back %q, err %v, want queued and settled steps", stdout, err)
	}
}

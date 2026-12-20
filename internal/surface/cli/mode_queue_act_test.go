package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func autoQueueMode(t *testing.T, auto bool) {
	t.Helper()
	was := queueFacilitatorAuto
	queueFacilitatorAuto = func(string) bool { return auto }
	t.Cleanup(func() { queueFacilitatorAuto = was })
}

func awayForQueue(t *testing.T) string {
	t.Helper()
	root := awayCheckout(t)
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	return root
}

func queuedCount(t *testing.T) int {
	t.Helper()
	var got struct {
		Queued int `json:"queued"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	return got.Queued
}

// TestModeQueueUnderAutoRefusesAStepWithNoAct: iss-2612201903496156. Under
// facilitator.mode auto a step with no --act exits 2, names abcd decide and
// writes nothing.
func TestModeQueueUnderAutoRefusesAStepWithNoAct(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, true)
	_, err := runCLIErr(t, "mode", "queue", "pick the review round count")
	if err == nil || exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "abcd decide") || !strings.Contains(err.Error(), "nothing written") {
		t.Fatalf("err = %v, want exit 2 naming abcd decide", err)
	}
	if n := queuedCount(t); n != 0 {
		t.Errorf("%d steps queued, want none", n)
	}
}

// TestModeQueueUnderAutoTakesAValidActAndListsIt: a valid class is accepted
// and shown in the bare listing and --json.
func TestModeQueueUnderAutoTakesAValidActAndListsIt(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, true)
	if _, err := runCLIErr(t, "mode", "queue", "approve the embargo close", "--act", "embargo-approve"); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := runSplit(t, "", "mode", "queue")
	if err != nil || !strings.Contains(stdout, "[embargo-approve] approve the embargo close") {
		t.Fatalf("listing %q, err %v, want the class shown", stdout, err)
	}
	var got struct {
		Steps []string `json:"steps"`
		Acts  []string `json:"acts"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Acts) != 1 || got.Acts[0] != "embargo-approve" {
		t.Errorf("--json acts = %v", got.Acts)
	}
}

// TestModeQueueRefusesAnUnknownAct: an unknown class exits 2 naming the set,
// in either mode, and writes nothing.
func TestModeQueueRefusesAnUnknownAct(t *testing.T) {
	awayForQueue(t)
	for _, auto := range []bool{true, false} {
		autoQueueMode(t, auto)
		_, err := runCLIErr(t, "mode", "queue", "step", "--act", "design-choice")
		if err == nil || exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "release-signoff") {
			t.Fatalf("auto=%v: err = %v, want exit 2 naming the set", auto, err)
		}
	}
	if n := queuedCount(t); n != 0 {
		t.Errorf("%d steps queued, want none", n)
	}
}

// TestModeQueueOutsideAutoNeedsNoAct: outside auto --act stays optional.
func TestModeQueueOutsideAutoNeedsNoAct(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	if _, err := runCLIErr(t, "mode", "queue", "push feat/x"); err != nil {
		t.Fatalf("outside auto: %v", err)
	}
	if n := queuedCount(t); n != 1 {
		t.Errorf("%d steps queued, want one", n)
	}
}

func queueListing(t *testing.T) (steps, acts []string) {
	t.Helper()
	var got struct {
		Steps []string `json:"steps"`
		Acts  []string `json:"acts"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	return got.Steps, got.Acts
}

// TestModeQueueSettleKeepsTheStepAndListsOpenOnes: --settle marks the n-th
// open step settled, the bare listing numbers and shows open steps only,
// and --settled lists the settled ones with their settler.
func TestModeQueueSettleKeepsTheStepAndListsOpenOnes(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	for _, s := range []string{"first", "second", "third"} {
		if _, err := runCLIErr(t, "mode", "queue", s); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := runCLIErr(t, "mode", "queue", "--settle", "2", "--by", "dcn-2612201900000001"); err != nil {
		t.Fatal(err)
	}
	steps, _ := queueListing(t)
	if strings.Join(steps, "|") != "first|third" {
		t.Errorf("open steps = %v, want first and third", steps)
	}
	stdout, _, err := runSplit(t, "", "mode", "queue")
	if err != nil || !strings.Contains(stdout, "1. first") || !strings.Contains(stdout, "2. third") || strings.Contains(stdout, "second") {
		t.Errorf("listing %q, err %v, want open steps numbered", stdout, err)
	}
	var got struct {
		Count   int `json:"count"`
		Settled []struct {
			Step string `json:"step"`
			By   string `json:"by"`
		} `json:"settled"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--settled", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 1 || got.Settled[0].Step != "second" || got.Settled[0].By != "dcn-2612201900000001" {
		t.Errorf("--settled --json = %+v", got)
	}
	stdout, _, err = runSplit(t, "", "mode", "queue", "--settled")
	if err != nil || !strings.Contains(stdout, "second") || !strings.Contains(stdout, "dcn-2612201900000001") {
		t.Errorf("--settled listing %q, err %v", stdout, err)
	}
}

// TestModeQueueSettleRefusals: an index out of range, one for a step already
// settled, a blank --by and a --by with no --settle exit 2, writing nothing.
func TestModeQueueSettleRefusals(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	if _, err := runCLIErr(t, "mode", "queue", "only"); err != nil {
		t.Fatal(err)
	}
	cases := [][]string{
		{"mode", "queue", "--settle", "2", "--by", "why"},
		{"mode", "queue", "--settle", "0", "--by", "why"},
		{"mode", "queue", "--settle", "1", "--by", "  "},
		{"mode", "queue", "--settle", "1"},
		{"mode", "queue", "--by", "why"},
	}
	for _, c := range cases {
		if _, err := runCLIErr(t, c...); err == nil || exitCodeOf(err) != 2 {
			t.Errorf("%v: err = %v, want exit 2", c, err)
		}
	}
	if steps, _ := queueListing(t); len(steps) != 1 {
		t.Fatalf("open steps = %v, want the one step untouched", steps)
	}
	if _, err := runCLIErr(t, "mode", "queue", "--settle", "1", "--by", "done"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLIErr(t, "mode", "queue", "--settle", "1", "--by", "again"); err == nil || exitCodeOf(err) != 2 {
		t.Errorf("settling a settled step: err = %v, want exit 2", err)
	}
}

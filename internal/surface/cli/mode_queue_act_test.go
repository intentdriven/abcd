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
	if err != nil || !strings.Contains(stdout, "[embargo-approve] approve the embargo") {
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

// TestModeQueueUnderAutoTakesAMatterWithItsReason: asked-for and critical
// are queued, and a critical step naming no harm exits 2 and writes nothing.
func TestModeQueueUnderAutoTakesAMatterWithItsReason(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, true)
	_, err := runCLIErr(t, "mode", "queue", "the storage format changes today", "--act", "critical")
	if err == nil || exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "names the harm") {
		t.Fatalf("err = %v, want exit 2 asking for the harm", err)
	}
	for class, step := range map[string]string{
		"asked-for": "you asked about the storage format",
		"critical":  "the harm is lost work on every run",
	} {
		if _, err := runCLIErr(t, "mode", "queue", step, "--act", class); err != nil {
			t.Fatal(err)
		}
	}
	if n := queuedCount(t); n != 2 {
		t.Errorf("%d steps queued, want 2", n)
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

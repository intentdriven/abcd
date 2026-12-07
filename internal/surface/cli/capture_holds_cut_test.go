package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestCaptureSaysAMajorRecordHoldsTheNextCut is iss-2612060937498377: a
// major or critical capture says, at the write, that it holds the next
// release cut until it is fixed, wontfixed or deferred, on stderr and as
// holds_cut in --json; a minor one says nothing of the kind.
func TestCaptureSaysAMajorRecordHoldsTheNextCut(t *testing.T) {
	captureLedgerRepo(t)
	out := string(runCLI(t, "capture", "a consequential observation to describe", "--severity", "major"))
	for _, want := range []string{"holds the next release cut", "capture defer"} {
		if !strings.Contains(out, want) {
			t.Fatalf("a major capture does not say %q:\n%s", want, out)
		}
	}
	var res struct {
		HoldsCut bool `json:"holds_cut"`
	}
	if err := json.Unmarshal(runCLI(t, "capture", "a critical observation to describe", "--severity", "critical", "--json"), &res); err != nil || !res.HoldsCut {
		t.Fatalf("--json does not carry holds_cut: %v %+v", err, res)
	}
	if minor := string(runCLI(t, "capture", "a small observation to describe")); strings.Contains(minor, "holds the next release cut") {
		t.Fatalf("a minor capture said it holds the cut:\n%s", minor)
	}
}

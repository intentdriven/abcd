package lint_test

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lint"
)

// A receipt records how many checkers the cross-check expected and how many
// returned, when the return says (iss-2612311744393573). A return without the
// counts writes a receipt without them, and unequal counts are refused.
func TestWriteReceiptsRecordsTheCheckerCounts(t *testing.T) {
	r, roll := releaseFixture(t)
	counted := func(counts string) []byte {
		return []byte(strings.Replace(string(writeReturn(`[]`)), `"findings"`, `"checkers":`+counts+`,"findings"`, 1))
	}

	for name, counts := range map[string]string{
		"fewer returned":   `{"expected":57,"returned":56}`,
		"more returned":    `{"expected":57,"returned":58}`,
		"nothing expected": `{"expected":0,"returned":0}`,
		"an empty object":  `{}`,
	} {
		req := lint.ReceiptWriteRequest{Returns: bothReturns(writeReturn(`[]`), counted(counts)), Now: writeNow}
		if _, err := lint.PlanReceiptWrite(r.Root(), req, carryCutOutputs); err == nil || !strings.Contains(err.Error(), "checkers") {
			t.Errorf("%s: want a refusal naming checkers, got %v", name, err)
		}
	}

	w := planWrite(t, r, lint.ReceiptWriteRequest{Returns: bothReturns(writeReturn(`[]`), counted(`{"expected":57,"returned":57}`))})
	done, err := lint.WriteReceipts(r.Root(), w)
	if err != nil || !done.Written {
		t.Fatalf("WriteReceipts = %+v, %v", done, err)
	}
	dir := ".abcd/work/reviews/" + roll + "/"
	got := readCarried(t, r, dir+crossGate+".json")
	counts, _ := got["checkers"].(map[string]any)
	if counts["expected"] != float64(57) || counts["returned"] != float64(57) {
		t.Errorf("checkers = %v, want 57 expected and returned", got["checkers"])
	}
	if docs := readCarried(t, r, dir+docsGate+".json"); docs["checkers"] != nil {
		t.Errorf("a return with no counts writes a receipt with none, got %v", docs["checkers"])
	}
}

// Where the manifest names its checkers, the cross-check's return must count
// them all for its tier.
func TestPlanReceiptWriteHoldsTheCheckerCountToTheManifest(t *testing.T) {
	r, _ := promptFixture(t, `{"schemaVersion":2,"briefDocs":["a.md","b.md"],"surfaces":[{"name":"s"}]}`+"\n")
	counted := func(tier, counts string) []byte {
		s := strings.Replace(string(writeReturn(`[]`)), `"tier":"full"`, `"tier":"`+tier+`"`, 1)
		if counts != "" {
			s = strings.Replace(s, `"findings"`, `"checkers":`+counts+`,"findings"`, 1)
		}
		return []byte(s)
	}
	refused := func(cross []byte) bool {
		w := planWrite(t, r, lint.ReceiptWriteRequest{Returns: bothReturns(writeReturn(`[]`), cross)})
		for _, p := range w.Problems {
			if strings.Contains(p.Message, "checkers") {
				return true
			}
		}
		return false
	}
	for _, tc := range []struct {
		tier, counts string
		want         bool
	}{
		{"full", "", true},
		{"full", `{"expected":1,"returned":1}`, true},
		{"full", `{"expected":3,"returned":3}`, false},
		{"shallow", `{"expected":3,"returned":3}`, true},
		{"shallow", `{"expected":1,"returned":1}`, false},
	} {
		if got := refused(counted(tc.tier, tc.counts)); got != tc.want {
			t.Errorf("%s %q: refused over checkers = %v, want %v", tc.tier, tc.counts, got, tc.want)
		}
	}
}

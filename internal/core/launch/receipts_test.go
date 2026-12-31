package launch

import (
	"strings"
	"testing"
)

// gateNamed finds one gate row by name, or fails.
func gateNamed(t *testing.T, gates []GateSummary, name string) GateSummary {
	t.Helper()
	for _, g := range gates {
		if g.Name == name {
			return g
		}
	}
	t.Fatalf("no %q row in the gates list; got %v", name, gateNames(gates))
	return GateSummary{}
}

func gateNames(gates []GateSummary) []string {
	out := make([]string, 0, len(gates))
	for _, g := range gates {
		out = append(out, g.Name)
	}
	return out
}

// TestReceiptGateRowIsAlwaysPresent is the loud-staging guarantee that the
// v0.6.2 release failure turned into a requirement.
//
// The preview used to list five gates and omit receipt_gate, so it answered
// cleanly — bundle sized, scan clean, smoke ok — while the gate that actually
// refused the release went unmentioned. An absent row reads as "no such gate",
// which is the one thing it is not: the gate is fully implemented and armed at
// release time. The row must therefore be present in every state, including the
// state where nothing was measured at all.
//
// Each state also answers whether the sign-off of the cut may be asked
// (iss-2612281624101979), and only one that the check passed says it may.
func TestReceiptGateRowIsAlwaysPresent(t *testing.T) {
	const commit = "abcdef1234567890"
	both := []string{"docs-currency-reviewer", "iss35-brief-surface-crosscheck"}
	cases := []struct {
		name string
		pre  *ReceiptPreflight
		want []string // substrings the detail must carry
		may  bool     // whether it says the sign-off may be asked
	}{
		{"not measured", nil, []string{"not measured", "sign-off waits"}, false},
		{"unreadable", &ReceiptPreflight{Unreadable: "receipts directory unreadable"},
			[]string{"cannot read", "sign-off waits"}, false},
		{"owed", &ReceiptPreflight{Commit: commit, Required: both, Owed: both[:1]},
			[]string{"sign-off waits", "owed for abcdef1", both[0]}, false},
		{"refused with no review named", &ReceiptPreflight{Commit: commit, Required: both},
			[]string{"sign-off waits", "`abcd launch receipts` refuses"}, false},
		{"an armed workflow listing no review fails closed", &ReceiptPreflight{Commit: commit},
			[]string{"sign-off waits", "`abcd launch receipts` refuses"}, false},
		{"refused before a commit was derived", &ReceiptPreflight{Required: both},
			[]string{"sign-off waits", "`abcd launch receipts` refuses this checkout"}, false},
		{"already tagged", &ReceiptPreflight{Commit: commit, Required: both, Pass: true, Tagged: "1.0.0"},
			[]string{"sign-off waits", "v1.0.0 is already tagged", both[0], both[1]}, false},
		{"passing", &ReceiptPreflight{Commit: commit, Required: both, Pass: true},
			[]string{"sign-off may be asked", "abcdef1", both[0], both[1]}, true},
		{"none required", &ReceiptPreflight{Pass: true},
			[]string{"requires no semantic receipt"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := receiptGate(tc.pre)
			if g.Name != "semantic-receipts" {
				t.Errorf("Name = %q, want semantic-receipts", g.Name)
			}
			if g.Status != "host-run" {
				t.Errorf("Status = %q, want host-run — the preview runs no review", g.Status)
			}
			for _, want := range tc.want {
				if !strings.Contains(g.Detail, want) {
					t.Errorf("Detail = %q, want it to contain %q", g.Detail, want)
				}
			}
			if got := strings.Contains(g.Detail, "may be asked"); got != tc.may {
				t.Errorf("Detail = %q, says the sign-off may be asked = %v, want %v", g.Detail, got, tc.may)
			}
			if !strings.Contains(g.Detail, "release-gate/README.md") {
				t.Errorf("Detail = %q must point at the runbook in every state", g.Detail)
			}
		})
	}
}

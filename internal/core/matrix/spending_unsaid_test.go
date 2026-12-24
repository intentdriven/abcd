package matrix

import (
	"testing"

	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// What a call whose harness reports its cost at its end is counted at, after a
// try of it was ended: at all it held where it may have spent without saying,
// and at what it is known to have spent where its provider was down before its
// model did anything.
func TestWhatAnEndedTryIsCountedAt(t *testing.T) {
	down := &runner.Failure{Reason: runner.ReasonUnparsable, Seen: &runner.HarnessSeen{Retrying: true}}
	silent := &runner.Failure{Reason: runner.ReasonUnparsable}
	for name, tc := range map[string]struct {
		ended *runner.Failure
		// cost is what a later try reports, 0 for none.
		cost, want float64
		unsaid     bool
	}{
		"its provider was down and no try followed":      {ended: down},
		"its provider was down and the next try told":    {ended: down, cost: 3, want: 3},
		"it may have worked, with its model not seen to": {ended: silent, want: 10, unsaid: true},
	} {
		b := testBudget(10)
		var got spending
		b.keep = func(_, stage string, s spending) error {
			if stage == "spent" {
				got = s
			}
			return nil
		}
		f := fly(t, b, atItsEnd)
		f.tried(tc.ended)
		var cost *oracle.Cost
		if tc.cost > 0 {
			f.m.Report(runner.SpendReport{Cost: tc.cost})
			cost = &oracle.Cost{Amount: tc.cost, Unit: "usd"}
		}
		if err := f.settle(cost, tc.cost > 0); err != nil {
			t.Fatal(err)
		}
		if got.Spent == nil || !sameSum(*got.Spent, tc.want) || got.Unsaid != tc.unsaid {
			t.Errorf("%s: counted %+v; want %v spent, unsaid %v", name, got, tc.want, tc.unsaid)
		}
	}
}

package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestBuildStartTextSaysWhatTheEligibleRowAddsAboutTheLedger is
// iss-2611211905250368: a build of an issue that starts says, in its text,
// what the eligible row adds about the ledger it was judged from (that the
// checkout is behind origin, or that origin could not be read), straight
// after the run's head, and a start with no eligible row (an intent's) prints
// no ledger line. The row's wording is not matched on: its Detail is printed
// whole.
func TestBuildStartTextSaysWhatTheEligibleRowAddsAboutTheLedger(t *testing.T) {
	const clause = "this checkout is 3 commit(s) behind origin/main, and its own ledger does not hold iss-2611211905250368 open"
	detail := "iss-2611211905250368 is eligible under the repository's drain rule; " + clause
	res := loop.StartResult{
		RunID: "run-1",
		State: ".abcd/.work.local/implement/run-1/state.json",
		Checks: []loop.CheckRow{
			{Name: loop.CheckBudget, OK: true, Detail: "no runner reports a quota"},
			{Name: loop.CheckEligible, OK: true, Detail: detail + "\x1b[31m"},
		},
	}
	var b bytes.Buffer
	renderStartText(&b, "iss-2611211905250368", res)
	out := b.String()
	if !strings.Contains(out, "  ledger:  "+detail) {
		t.Fatalf("the start's text does not carry the eligible row's clause %q:\n%s", clause, out)
	}
	if strings.Contains(out, "\x1b") {
		t.Fatalf("the ledger line is not sanitised:\n%q", out)
	}
	if head, ledger := strings.Index(out, "  state:   "), strings.Index(out, "  ledger:  "); head < 0 || ledger < head {
		t.Fatalf("the ledger line does not follow the run's head:\n%s", out)
	}

	res.Checks = res.Checks[:1]
	b.Reset()
	renderStartText(&b, "itd-2611211905250368", res)
	if out := b.String(); strings.Contains(out, "ledger:") {
		t.Fatalf("a start with no eligible row prints a ledger line:\n%s", out)
	}
}

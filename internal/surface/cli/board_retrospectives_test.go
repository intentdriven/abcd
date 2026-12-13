package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// TestTheBoardNamesEachRetrospectiveOwed (iss-2612130843545293): both views
// name each release whose retrospective is owed, newest first, with the
// command that opens the newest, and the full board carries the row; a board
// with none owed says nothing of them.
func TestTheBoardNamesEachRetrospectiveOwed(t *testing.T) {
	st, b := productBoard()
	b.Retrospectives = []string{"v0.19.0", "v0.18.1", "v0.18.0", "v0.17.0"}
	for name, m := range map[string]summary.Model{"product": productSummary(st, b), "facilitator": facilitatorSummary(st, b)} {
		got := strings.Join(summary.Render(m, summary.Frame{Width: 100, Mode: term.Mono}), "\n")
		for _, want := range []string{"4 retrospectives owed: v0.19.0, v0.18.1, v0.18.0 and 1 more", "abcd reflect v0.19.0"} {
			if !strings.Contains(got, want) {
				t.Errorf("%s board does not say %q:\n%s", name, want, got)
			}
		}
	}
	r := retrospectivesRow(b.Retrospectives)
	if r == nil || !strings.Contains(r.Text, "v0.19.0, v0.18.1, v0.18.0 and 1 more") || !strings.Contains(r.Text, "abcd reflect v0.19.0") {
		t.Fatalf("row = %+v", r)
	}
	b.Retrospectives = []string{"v0.18.1"}
	if got := strings.Join(summary.Render(productSummary(st, b), summary.Frame{Width: 100, Mode: term.Mono}), "\n"); !strings.Contains(got, "Retrospective owed: v0.18.1") {
		t.Errorf("one owed:\n%s", got)
	}
	b.Retrospectives = nil
	if got := strings.Join(summary.Render(productSummary(st, b), summary.Frame{Width: 100, Mode: term.Mono}), "\n"); strings.Contains(got, "etrospective") {
		t.Errorf("none owed, yet the board says:\n%s", got)
	}
	if retrospectivesRow(nil) != nil {
		t.Error("a row with none owed")
	}
}

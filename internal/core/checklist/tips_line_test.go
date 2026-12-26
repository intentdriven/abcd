package checklist_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// tips_line_test.go — the sentence on passed-over drop tips beside an added line
// (iss-2612241552008275).

// TestALineAfterTheListNeverTakesTheTipsSentence.
func TestALineAfterTheListNeverTakesTheTipsSentence(t *testing.T) {
	c := listAt("00")
	for i := range 6 {
		c.Items = append(c.Items, entry(fmt.Sprintf("entry-%d", i), fmt.Sprintf("Entry %d", i), checklist.Done))
	}
	res := checklist.Result{Checklist: c, Source: checklist.FromFile, TipsPassedOver: true, Reason: "Read one."}
	line := "The checklist files differed on entry-0.\n"
	for budget := range len(checklist.Render(res, 1<<20)) + len(line) + 1 {
		alone := checklist.Render(res, budget)
		with, _ := checklist.RenderWith(res, budget, line)
		if strings.Contains(alone, checklist.TipsPassedOverLine) && !strings.Contains(with, checklist.TipsPassedOverLine) {
			t.Fatalf("within %d bytes the added line takes the sentence:\n%q\ninstead of\n%q", budget, with, alone)
		}
	}
}

package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestSettledFullExitsTwo: a settle settled.json has no room for is refused
// at exit 2, the verb's refusal code, saying nothing was written.
func TestSettledFullExitsTwo(t *testing.T) {
	err := awayRefusal("queue", fmt.Errorf("%w: settled.json would hold too much", autonomy.ErrSettledFull))
	if exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "settled.json") || !strings.Contains(err.Error(), "nothing written") {
		t.Errorf("refusal = %v (exit %d), want exit 2 naming settled.json", err, exitCodeOf(err))
	}
}

// TestEverySettledStepIsListedPastTheQueueBudget: settling and queueing past
// the queue's budget lets no settled step go: bare abcd mode counts every
// one, and its --json, --list, queue --settled, each --json form, and mode
// back's --json carry the words of every settled step.
func TestEverySettledStepIsListedPastTheQueueBudget(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	const settled = 40
	for n := 0; n < settled; n++ {
		word := fmt.Sprintf("keepword-%03d", n)
		if _, err := runCLIErr(t, "mode", "queue", word+" "+strings.Repeat("w ", 230)); err != nil {
			t.Fatal(err)
		}
		steps, _, handles := queueListing(t)
		h := ""
		for i, s := range steps {
			if strings.HasPrefix(s, word+" ") {
				h = handles[i]
			}
		}
		if h == "" {
			t.Fatalf("step %d is not listed open", n)
		}
		if _, err := runCLIErr(t, "mode", "queue", "--settle", h, "--by", "superseded by a later step"); err != nil {
			t.Fatalf("settling step %d: %v", n, err)
		}
	}
	for n := settled; n < settled+10; n++ {
		if _, err := runCLIErr(t, "mode", "queue", fmt.Sprintf("openword-%03d %s", n, strings.Repeat("w ", 230))); err != nil {
			break
		}
	}
	// Bare abcd mode at a terminal is a summary: it counts the settled steps
	// kept, and its --json and --list carry their words.
	if stdout, _, err := runSplit(t, "", "mode"); err != nil || !strings.Contains(stdout, fmt.Sprintf("%d settled steps kept", settled)) {
		t.Errorf("mode: %q, err %v, want %d settled steps kept", stdout, err, settled)
	}
	for _, args := range [][]string{
		{"mode", "--json"}, {"mode", "--list"}, {"mode", "--list", "--json"},
		{"mode", "queue", "--settled"}, {"mode", "queue", "--settled", "--json"},
	} {
		stdout, _, err := runSplit(t, "", args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		for n := 0; n < settled; n++ {
			if !strings.Contains(stdout, fmt.Sprintf("keepword-%03d", n)) {
				t.Errorf("%v lacks settled step %d", args, n)
				break
			}
		}
	}
	stdout, _, err := runSplit(t, "", "mode", "back", "--json")
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; n < settled; n++ {
		if !strings.Contains(stdout, fmt.Sprintf("keepword-%03d", n)) {
			t.Errorf("mode back --json lacks settled step %d", n)
			break
		}
	}
}

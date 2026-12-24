package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
)

// The full plan says that usage credits, where they are on, are billed for work
// past the subscription plan's limit: on `?` before the yes, and in the log of
// a drive started with --yes (iss-2612240537541421).
func TestDriveFullPlanSaysUsageCreditsAreBilledPastTheLimit(t *testing.T) {
	const want = "credits: where usage credits are switched on in the provider's account (Settings > Usage), " +
		"work past the subscription plan's limit is billed to them; switch them off, or cap them with " +
		"the monthly spend limit there, before an unattended drive"
	oneSpaced := func(s string) string { return strings.Join(strings.Fields(s), " ") }

	t.Run("asked", func(t *testing.T) {
		w := newDriveWorld(t)
		w.passWalls(t)
		withTerminal(t)
		pinDriveWindow(t, 80)
		out, err := runCLIPipedStdin(t, "?\nn\n", "drain", "--drive")
		if err != nil {
			t.Fatalf("a no is no failure: %v\n%s", err, out)
		}
		_, plan, _ := strings.Cut(driveEscape.ReplaceAllString(string(out), ""), drivescreen.Question)
		if !strings.Contains(oneSpaced(plan), want) {
			t.Errorf("the full plan does not say %q:\n%s", want, plan)
		}
	})

	t.Run("scripted", func(t *testing.T) {
		w := newDriveWorld(t)
		w.passWalls(t)
		out, err := runCLIPipedStdin(t, "", "drain", "--drive", "--yes")
		if err != nil || w.terminalCalls != 1 {
			t.Fatalf("drive: %v, %d calls\n%s", err, w.terminalCalls, out)
		}
		logged := strings.Join(driveLogLines(t, w.repo), "\n")
		if !strings.Contains(oneSpaced(logged), want) {
			t.Errorf("the log's plan does not say %q:\n%s", want, logged)
		}
	})
}

// The help of `abcd drain` says the same where it says that a drive runs on a
// subscription (iss-2612240537541421).
func TestDrainHelpSaysUsageCreditsAreBilledPastTheLimit(t *testing.T) {
	const want = "Where usage credits are switched on in the provider's account (Settings > Usage), " +
		"work past the subscription plan's limit is billed to them; switch them off, or cap them with " +
		"the monthly spend limit there, before an unattended drive."
	asJSON := false
	out := strings.Join(strings.Fields(newDrainCommand(&asJSON).Long), " ")
	if !strings.Contains(out, want) {
		t.Errorf("the help does not say %q:\n%s", want, out)
	}
}

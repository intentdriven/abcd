package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
)

// The full plan says that usage credits, where they are on, are billed for work
// past the subscription plan's limit: on `?` before the yes, and in the log of
// a drive started with --yes (iss-2612240537541421).
func TestDriveFullPlanSaysUsageCreditsAreBilledPastTheLimit(t *testing.T) {
	const want = "credits: where usage credits are switched on in the provider's account (Settings > Usage), " +
		"work the plan does not cover, such as work past its limit, is billed to them; " +
		"switch them off or cap them there, or ask whoever manages the account"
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
		"work the plan does not cover, such as work past its limit, is billed to them; switch them off " +
		"or cap them there, or ask whoever manages the account, before an unattended drive."
	asJSON := false
	out := strings.Join(strings.Fields(newDrainCommand(&asJSON).Long), " ")
	if !strings.Contains(out, want) {
		t.Errorf("the help does not say %q:\n%s", want, out)
	}
}

// The short start says that usage credits may be billed: before the question,
// and under --yes, which shows the start and asks nothing, at 50 columns, at 80
// and in plain output (iss-2612240537541421).
func TestDriveStartSaysUsageCreditsMayBeBilled(t *testing.T) {
	// startLines are the lines the start printed, from its title to the row
	// or question end names, the empty ones left out.
	startLines := func(t *testing.T, out, end string) []string {
		t.Helper()
		var lines []string
		for _, l := range strings.Split(driveEscape.ReplaceAllString(out, ""), "\n") {
			if strings.TrimSpace(l) == "" {
				continue
			}
			lines = append(lines, l)
			if strings.Contains(l, end) {
				return lines
			}
		}
		t.Fatalf("no line holds %q:\n%s", end, out)
		return nil
	}
	says := func(t *testing.T, lines []string) {
		t.Helper()
		if len(lines) > 7 {
			t.Errorf("the start is %d lines:\n%s", len(lines), strings.Join(lines, "\n"))
		}
		for _, l := range lines {
			if strings.Contains(l, " Credits ") && strings.Contains(l, " may be billed ") &&
				strings.HasSuffix(strings.TrimRight(l, " "), " past plan limit") {
				return
			}
		}
		t.Errorf("the start does not say that usage credits may be billed:\n%s", strings.Join(lines, "\n"))
	}
	for _, cols := range []int{0, 50, 80} {
		t.Run(fmt.Sprintf("asked, %d columns", cols), func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			withTerminal(t)
			if cols > 0 {
				pinDriveWindow(t, cols)
			}
			out, err := runCLIPipedStdin(t, "n\n", "drain", "--drive")
			if err != nil {
				t.Fatalf("a no is no failure: %v\n%s", err, out)
			}
			says(t, startLines(t, string(out), "Start?"))
			// The answer is typed here, where `?` shows the full plan, and the
			// question says so.
			const question = "Start? y start, ? plan, anything else cancels"
			if !strings.Contains(driveEscape.ReplaceAllString(string(out), ""), question) {
				t.Errorf("the question does not read %q:\n%s", question, out)
			}
		})
		t.Run(fmt.Sprintf("scripted, %d columns", cols), func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			if cols > 0 {
				driveTerminalEnv(t, false)
				pinDriveWindow(t, cols)
			}
			out, err := runCLIPipedStdin(t, "", "drain", "--drive", "--yes")
			if err != nil || w.terminalCalls != 1 {
				t.Fatalf("drive: %v, %d calls\n%s", err, w.terminalCalls, out)
			}
			says(t, startLines(t, string(out), " Credits "))
		})
	}
}

// A drive with no plan, a re-executed one, whose log cannot be opened prints the
// credits line, once through its tries (iss-2612240537541421).
func TestDriveWithNoPlanAndNoLogPrintsTheCreditsLineOnce(t *testing.T) {
	w := goBackWorld(t)
	w.recordTerminal(t)
	failingStarts(1)
	logs := filepath.Join(w.repo, ".abcd", ".work.local", "logs")
	if err := os.MkdirAll(filepath.Dir(logs), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logs, []byte("not a folder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := Run(resumeArgs(), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	said := strings.Join(strings.Fields(out.String()+errb.String()), " ")
	if !strings.Contains(said, driveLogUnopened) || !strings.Contains(said, "trying again in") {
		t.Fatalf("the drive did not try again with no log:\n%s%s", out.String(), errb.String())
	}
	const want = "credits: where usage credits are switched on in the provider's account (Settings > Usage), " +
		"work the plan does not cover, such as work past its limit, is billed to them; " +
		"switch them off or cap them there, or ask whoever manages the account"
	if n := strings.Count(said, want); n != 1 {
		t.Errorf("the credits line is said %d times, want once:\n%s%s", n, out.String(), errb.String())
	}
}

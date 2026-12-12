package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
)

// TestTheConsentNamesTheReviewPair: a drive's start names the reviewers
// before it asks to start, and no model; the full plan, on `?` and in the
// log, names the reviewers it will run, each class with its model and effort,
// and the judge with its status (itd-2611101419006280 decision 8;
// itd-2611141610192096 decision 4). With nothing configured that is one
// reviewer per role, at the research class, and no second reviewer
// (iss-2612021707229946).
func TestTheConsentNamesTheReviewPair(t *testing.T) {
	models := []string{"ruthless-reviewer and security-reviewer: research (anthropic/claude-fable-5, effort high);",
		"judge top (anthropic/claude-opus-5-5, effort high), waiting"}
	// reviewLine is the full plan's review line in text, or "".
	reviewLine := func(text string) string {
		for _, l := range strings.Split(text, "\n") {
			if strings.HasPrefix(l, "  review:") {
				return l
			}
		}
		return ""
	}
	// namesTheReviewers fails unless line names main's one class per role and
	// the judge, and no second reviewer.
	namesTheReviewers := func(t *testing.T, where, line, text string) {
		t.Helper()
		for _, want := range models {
			if !strings.Contains(line, want) {
				t.Fatalf("the %s's review line names %q:\n%s", where, want, text)
			}
		}
		if strings.Contains(line, "default (") {
			t.Fatalf("the %s names no second reviewer:\n%s", where, text)
		}
	}
	t.Run("asked", func(t *testing.T) {
		w := newDriveWorld(t)
		w.passWalls(t)
		w.twoProfiles(t)
		withTerminal(t)
		out, err := runCLIPipedStdin(t, "?\nn\n", "drain", "--drive", "--profile", "beta")
		if err != nil {
			t.Fatalf("a no is no failure: %v\n%s", err, out)
		}
		text := string(out)
		start, plan, asked := strings.Cut(text, drivescreen.Question)
		if !asked {
			t.Fatalf("the question was not asked:\n%s", text)
		}
		if !strings.Contains(spaced(start), "Review 2 reviewers ruthless and security reviewers") {
			t.Fatalf("before the question the start names both reviewers:\n%s", text)
		}
		if strings.Contains(start, "anthropic/") || strings.Contains(start, "effort") {
			t.Fatalf("the start names no model before the question:\n%s", text)
		}
		namesTheReviewers(t, "full plan", reviewLine(plan), text)
	})
	t.Run("logged", func(t *testing.T) {
		w := newDriveWorld(t)
		w.passWalls(t)
		w.twoProfiles(t)
		var out, errb strings.Builder
		if code := Run([]string{"drain", "--drive", "--yes", "--profile", "beta"}, &out, &errb); code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
		}
		logged := strings.Join(driveLogLines(t, w.repo), "\n")
		namesTheReviewers(t, "log", reviewLine(logged), logged)
	})
}

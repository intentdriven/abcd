package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestTheAutoTriageGrantLeavesOutAReportFromOutside
// (adr-2612241302351648, rules 1 and 5): wherever abcd tells an agent that
// auto gives it the triage verdict, the same text says a report from outside
// the project is left to the person.
func TestTheAutoTriageGrantLeavesOutAReportFromOutside(t *testing.T) {
	said := func(args ...string) string {
		t.Helper()
		so, se, err := runSplit(t, "", args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, se)
		}
		return so
	}
	page := func(name string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(repoRootFromTest(t), "commands", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for name, text := range map[string]string{
		"the away route on auto": autonomy.QuestionRoute(true),
		// The command's own --help is flag phrases and says nothing of auto;
		// its full account is where the grant is told.
		"the triage account":      said("explain", "embargo", "triage"),
		"the refusal's account":   said("explain", "embargo/not-on-auto"),
		"the embargo page":        page("embargo.md"),
		"the mode page":           page("mode.md"),
		"the guard page's reason": page("guard.md"),
	} {
		if !strings.Contains(strings.Join(strings.Fields(text), " "), "from outside the project") {
			t.Errorf("%s does not leave out a report from outside the project", name)
		}
	}
	// The embargo page tells no session to open such a report.
	if folded := strings.Join(strings.Fields(page("embargo.md")), " "); !strings.Contains(folded, "Open neither the advisory nor its private record") {
		t.Error("the embargo page does not keep a session from opening an outsider's report")
	}
}

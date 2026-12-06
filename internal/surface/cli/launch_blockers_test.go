package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestLaunchDryRunListsTheCutsBlockers is iss-2612060937498377: the dry run
// lists, by id, every finding the findings gate would refuse the next cut on,
// read against the latest release tag whether or not the cut itself can be
// read, and says none when there are none.
func TestLaunchDryRunListsTheCutsBlockers(t *testing.T) {
	issue := func(id, severity string) string {
		return "---\nid: \"" + id + "\"\nseverity: \"" + severity + "\"\n---\n# " + id + "\n"
	}
	repo := gittest.NewRepo(t)
	repo.Write(".abcd/work/issues/open/iss-1-standing.md", issue("iss-1", "major"))
	repo.Commit("the released state")
	repo.Git("tag", "v0.1.0")

	b, why := cutBlockers(repo.Root())
	if why != "" || b.Tag != "v0.1.0" || len(b.Unfixed)+len(b.Deleted)+len(b.Uncommitted) != 0 {
		t.Fatalf("a clean cycle: %+v (%s)", b, why)
	}
	if line := blockerLine(&b, why); !strings.Contains(line, "none") {
		t.Fatalf("a clean cycle does not say none:\n%s", line)
	}

	repo.Write(".abcd/work/issues/open/iss-2-new.md", issue("iss-2", "critical"))
	repo.Write(".abcd/work/issues/open/iss-3-small.md", issue("iss-3", "minor"))
	repo.Commit("this cycle's findings")
	repo.Write(".abcd/work/issues/open/iss-4-loose.md", issue("iss-4", "minor"))
	b, why = cutBlockers(repo.Root())
	if why != "" || len(b.Unfixed) != 1 || b.Unfixed[0] != "iss-2" || len(b.Uncommitted) != 1 {
		t.Fatalf("blockers: %+v (%s)", b, why)
	}
	line := blockerLine(&b, why)
	for _, want := range []string{"iss-2", "iss-4", "v0.1.0"} {
		if !strings.Contains(line, want) {
			t.Errorf("the blockers line does not name %q:\n%s", want, line)
		}
	}
	if strings.Contains(line, "iss-3") || strings.Contains(line, "iss-1") {
		t.Errorf("the blockers line names a finding that holds nothing:\n%s", line)
	}
	rows := strings.Join(blockerRows(&b, why), "\n")
	if !strings.Contains(rows, "iss-2 unfixed") || !strings.Contains(rows, "iss-4 uncommitted") {
		t.Errorf("--show blockers does not list each blocker by id and kind:\n%s", rows)
	}
	m := launchSummary(launchPreview{Blockers: &b})
	var sum bytes.Buffer
	writeSummary(&sum, m, false)
	if !strings.Contains(sum.String(), "cut blocker") || m.Run.Command != launchShowCmd("blockers") {
		t.Errorf("the dry run's summary neither counts the cut blockers nor runs their list:\n%s\nrun: %q", sum.String(), m.Run.Command)
	}
}

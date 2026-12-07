package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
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
	// The summary says none too, as a fact of its own, since the tag
	// (dcn-2612061724299393).
	zero := launchSummary(launchPreview{Blockers: &b})
	if !slices.ContainsFunc(zero.Facts, func(f summary.Fact) bool {
		return f.Noun == "cut blockers" && f.Count == 0 && f.Mark == summary.MarkPositive && f.Sub == "since v0.1.0"
	}) {
		t.Errorf("a clean cycle's summary has no zero cut blockers fact since the tag: %+v", zero.Facts)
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

	// The Run line's order: a refused cut comes before the blockers, and the
	// blockers before stale markers (dcn-2612061724299393).
	stale := lint.ReferenceAudit{StaleMarkers: []lint.StaleMarker{{File: "docs/x.md", Line: 1}}}
	refusedCut := &release.Cut{Refusals: []release.Refusal{{Reason: "a refusal"}}, References: stale}
	if got := launchSummary(launchPreview{Blockers: &b, Cut: refusedCut}).Run.Command; got != launchShowCmd("cut") {
		t.Errorf("with a refused cut and blockers the summary runs %q, want the cut's list", got)
	}
	readyCut := &release.Cut{Ready: true, References: stale}
	if got := launchSummary(launchPreview{Blockers: &b, Cut: readyCut}).Run.Command; got != launchShowCmd("blockers") {
		t.Errorf("with blockers and stale markers the summary runs %q, want the blockers' list", got)
	}
}

// TestTheBlockersLineReadsEachIDAsOne is dcn-2612061724500044: a ledger file
// whose name holds the line's separators is listed as one quoted id, never as
// several, while a plain id stays bare.
func TestTheBlockersLineReadsEachIDAsOne(t *testing.T) {
	b := cutBlockerList{Tag: "v0.1.0", Unfixed: []string{"iss-2"}, Uncommitted: []string{"iss-5, iss-6; deleted iss"}}
	line := blockerLine(&b, "")
	if !strings.Contains(line, `unfixed iss-2;`) {
		t.Errorf("a plain id is not drawn bare:\n%s", line)
	}
	if !strings.Contains(line, `uncommitted "iss-5, iss-6; deleted iss"`) {
		t.Errorf("an id holding the separators is not drawn as one quoted id:\n%s", line)
	}
}

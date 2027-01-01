package lifeboat

import (
	"path/filepath"
	"strings"
	"testing"
)

// The probe says how many incoming decisions carry a review mark.
func TestEmbarkProbeCountsReviewedDecisions(t *testing.T) {
	source := embarkableSourceFixture(t)
	mustWrite(t, filepath.Join(source, ".abcd", "work", "decisions", "dcn-2609150000000002-marked.md"),
		[]byte("---\nschema_version: 1\nid: dcn-2609150000000002\nslug: marked\ndate: 2026-09-15\nreviewed_by: \"the person\"\nreviewed_at: 2026-09-16T00:00:00Z\n---\n2026-09-15: kept.\n"))
	plan, err := EmbarkProbe(packSource(t, source), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if plan.ReviewedDecisions != 1 || !strings.Contains(plan.Render(), "1 carrying a review mark") {
		t.Errorf("ReviewedDecisions = %d, render:\n%s", plan.ReviewedDecisions, plan.Render())
	}
}

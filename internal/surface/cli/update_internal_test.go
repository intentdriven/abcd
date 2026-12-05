package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/update"
)

// TestRefusalReportRedactsHomeInTargetPath pins that the dispatch-refusal
// receipt redacts a home-rooted target path at construction. The refusal is a
// success-shaped envelope the CLI error-surface scrub never touches, and its
// detail is already ~-redacted in core — an unredacted target_path beside it
// would hand back the very home root the detail hides (iss-2608220142158516).
func TestRefusalReportRedactsHomeInTargetPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home dir resolvable")
	}
	abs := filepath.Join(home, ".local", "bin", "abcd")
	tgt := ahoy.UpdateTarget{Path: abs, Kind: ahoy.UpdateTargetPluginRoot}
	r := update.Plan(tgt)
	if r == nil {
		t.Fatal("expected a plan refusal for a plugin-root target")
	}
	rep := refusalReport(tgt, r)
	if strings.Contains(rep.TargetPath, home) {
		t.Errorf("refusal receipt leaked the absolute home root: %q", rep.TargetPath)
	}
	if !strings.Contains(rep.TargetPath, "~") {
		t.Errorf("TargetPath = %q, want the ~-redacted path", rep.TargetPath)
	}
	if rep.Action != update.ActionRefused || rep.Refusal == nil {
		t.Errorf("receipt shape = %+v, want a refused action carrying the refusal", rep)
	}
}

// TestUpdateWrapKeepsACodeSpanWhole pins that the update output's wrap never
// breaks inside a code span, paired by the tree's one rule: a run closes at
// the next run of exactly its length, so a two-backtick span holding single
// backticks is one span, which a count of backticks per word splits.
func TestUpdateWrapKeepsACodeSpanWhole(t *testing.T) {
	for _, span := range []string{"`abcd update --check`", "``git log `x` -n``"} {
		lines := updateWrap("then run "+span+" in the checkout to see it", 12)
		found := false
		for _, l := range lines {
			if strings.Contains(l, span) {
				found = true
			}
		}
		if !found {
			t.Errorf("updateWrap split %s: %q", span, lines)
		}
	}
}

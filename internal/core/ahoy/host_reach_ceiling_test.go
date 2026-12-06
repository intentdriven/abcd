package ahoy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// shippedHostReachCeilings is hostReachCeilings as the package ships them,
// read by TestMain before any test runs.
var shippedHostReachCeilings []string

// TestHostReachWalkStopsAtATestCeiling: as shipped, the walk above a project
// asks every folder up to the file-system root. A ceiling a test sets
// (HostReachBelowTempForTest) stops it: a file in the ceiling or above it is
// not named, and one in a folder below it still is.
func TestHostReachWalkStopsAtATestCeiling(t *testing.T) {
	if len(shippedHostReachCeilings) != 0 {
		t.Fatalf("as shipped, the walk above a project stops at %q; it must ask every folder up to the root", shippedHostReachCeilings)
	}
	base := resolvePath(t.TempDir())
	ceiling := filepath.Join(base, "ceiling")
	repo := filepath.Join(ceiling, "below", "proj")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Each file is matched as a warning shows it, the home folder as ~.
	var above, at, below string
	for _, f := range []struct {
		shown *string
		path  string
	}{
		{&above, filepath.Join(base, "CLAUDE.md")},
		{&at, filepath.Join(ceiling, "CLAUDE.md")},
		{&below, filepath.Join(ceiling, "below", "CLAUDE.md")},
	} {
		placeFile(t, f.path, 0o644)
		*f.shown = fsutil.RedactHome(f.path) + ":"
	}
	named := func() string {
		var all []string
		for _, g := range detectHostReach(repo) {
			all = append(all, g.Detail)
		}
		return strings.Join(all, "\n")
	}
	if got := named(); !strings.Contains(got, above) || !strings.Contains(got, at) || !strings.Contains(got, below) {
		t.Fatalf("with no ceiling, the walk did not name all three files:\n%s", got)
	}
	prev := hostReachCeilings
	hostReachCeilings = []string{ceiling}
	t.Cleanup(func() { hostReachCeilings = prev })
	got := named()
	if strings.Contains(got, above) || strings.Contains(got, at) {
		t.Errorf("the walk named a file at or above its ceiling:\n%s", got)
	}
	if !strings.Contains(got, below) {
		t.Errorf("the walk did not name the file below its ceiling:\n%s", got)
	}
}

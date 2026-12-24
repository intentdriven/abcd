package changelog

import (
	"slices"
	"testing"
)

// TestEachDatedReleaseStopsWhenToldTo: the scan hands over the dated headings in
// file order, whatever the line endings and with no newline at the end, and goes
// no further once its caller answers false.
func TestEachDatedReleaseStopsWhenToldTo(t *testing.T) {
	log := []byte("# Changelog\n\n## [Unreleased]\n\n## [1.2.0] - 2026-01-03\r\n\n- A change.\n## [v1.1.0] - 2026-01-02\n## [1.0.0] - 2026-01-01")
	all := []DatedRelease{{"1.2.0", "2026-01-03"}, {"1.1.0", "2026-01-02"}, {"1.0.0", "2026-01-01"}}
	var seen []DatedRelease
	EachDatedRelease(log, func(r DatedRelease) bool {
		seen = append(seen, r)
		return true
	})
	if !slices.Equal(seen, all) {
		t.Fatalf("the dated releases = %v; want %v", seen, all)
	}
	seen = nil
	EachDatedRelease(log, func(r DatedRelease) bool {
		seen = append(seen, r)
		return len(seen) < 2
	})
	if !slices.Equal(seen, all[:2]) {
		t.Fatalf("a scan told to stop at the second saw %v; want %v", seen, all[:2])
	}
}

package lifeboat

import (
	"fmt"
	"testing"
)

// Two matches that overlap, neither holding the other, leave no part of either.
func TestMaskedCoversOverlappingMatches(t *testing.T) {
	m := PlanManifest{Files: []PlannedFile{{Path: "a/0001-north-wind-farm.md"}}}.Masked([]string{"north-wind", "wind-farm"})
	if got := m.Files[0].Path; got != "a/0001-***.md" {
		t.Errorf("path = %q, want a/0001-***.md", got)
	}
}

// The list of matched text is prepared once, not once for each path. The count
// is of allocations, which preparing it per path would raise with the paths.
func TestMaskedPreparesTheMatchesOnce(t *testing.T) {
	const paths = 1000
	var m PlanManifest
	for i := range paths {
		m.Files = append(m.Files, PlannedFile{Path: fmt.Sprintf("docs/adrs/%04d.md", i)})
	}
	var matched []string
	for i := range 3000 {
		matched = append(matched, fmt.Sprintf("word-%d", i%3))
	}
	if n := testing.AllocsPerRun(1, func() { m.Masked(matched) }); n > paths/10 {
		t.Errorf("%v allocations for %d paths, want a number that does not grow with them", n, paths)
	}
}

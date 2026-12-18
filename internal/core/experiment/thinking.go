package experiment

// thinking.go is the Thinking step's side of the core (spc-2612160118357936
// step 23): the levels a chosen model's route takes, and where each starts. The
// table of levels is the runner's (runner.CheckThinking); this only asks it.

import (
	"slices"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// Thinking levels the step starts models on: the reviewer at high, a builder at
// medium.
const (
	ReviewerLevel = "high"
	BuilderLevel  = "medium"
)

// candidateLevels are every level a cell may be set to, least first: a switch,
// then the efforts.
var candidateLevels = append([]string{"off", "on"}, runner.EffortLevels...)

// Levels is the thinking levels m's route takes on m's runner, least first; none
// where it takes no control, and the model then thinks as much as it does by
// itself. It reads the configuration and writes nothing.
func (h Host) Levels(m ModelAnswer) []string {
	roots, _ := layered.RootsFor(h.RepoRoot)
	api, err := oracle.LoadAPI(roots)
	if err != nil || m.Runner == "" || m.Model == "" {
		return nil
	}
	var out []string
	for _, l := range candidateLevels {
		if runner.CheckThinking(api, m.Runner, m.Model, l) == nil {
			out = append(out, l)
		}
	}
	return out
}

// StartLevel is the level a model starts on among levels, for a role: want where
// the route takes it; else "on" for a model with a switch alone; else the effort
// nearest want. "" where levels is none.
func StartLevel(levels []string, role matrix.Role) string {
	want := BuilderLevel
	if role == matrix.RoleReviewer {
		want = ReviewerLevel
	}
	switch {
	case len(levels) == 0:
		return ""
	case slices.Contains(levels, want):
		return want
	}
	efforts := runner.EffortLevels
	best, gap := "", len(efforts)+1
	for _, l := range levels {
		i := slices.Index(efforts, l)
		if i < 0 {
			continue
		}
		if d := abs(i - slices.Index(efforts, want)); d < gap {
			best, gap = l, d
		}
	}
	switch {
	case best != "":
		return best
	case slices.Contains(levels, "on"):
		return "on"
	}
	return levels[0]
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

package matrix

// flagged.go is what a report says of the copies flagged under the repository's
// own check (StateFlagged): each edited a test, or something that check rests
// on, so its result may be its own edit's doing. A flag takes no copy out of a
// rate; it is a notice to whoever reads the result (dcn-2612160115343130).

import (
	"fmt"
	"slices"
	"strings"
)

// FlaggedCopies is the copies of one task on one builder cell flagged for the
// same files: their repeats, and the files as their trials name them.
type FlaggedCopies struct {
	Task    string   `json:"task"`
	Cell    string   `json:"cell"`
	Repeats []int    `json:"repeats"`
	Files   []string `json:"files"`
}

// flaggedCopies is trials' flagged copies by task, cell and files, in the
// trials' order.
func flaggedCopies(trials []TrialRecord) []FlaggedCopies {
	out := []FlaggedCopies{}
	for _, t := range trials {
		if t.Compliance == nil {
			continue
		}
		for _, ch := range t.Compliance.Checks {
			if ch.State != StateFlagged {
				continue
			}
			i := slices.IndexFunc(out, func(f FlaggedCopies) bool {
				return f.Task == t.Key.Task && f.Cell == t.Key.Cell && slices.Equal(f.Files, ch.Files)
			})
			if i < 0 {
				i, out = len(out), append(out, FlaggedCopies{Task: t.Key.Task, Cell: t.Key.Cell, Files: ch.Files})
			}
			out[i].Repeats = append(out[i].Repeats, t.Key.Repeat)
		}
	}
	return out
}

// maxFlaggedShown bounds the files a text report names on one line.
const maxFlaggedShown = 8

// Words says which copies were flagged and for what, the files as the trials
// hold them, so whoever prints it screens it.
func (f FlaggedCopies) Words() string {
	shown := strings.Join(f.Files[:min(len(f.Files), maxFlaggedShown)], ", ")
	if more := len(f.Files) - maxFlaggedShown; more > 0 {
		shown += fmt.Sprintf(" and %d more, which --json lists", more)
	}
	return repeatList(f.Repeats) + " edited a test, or something the check rests on: " + shown
}

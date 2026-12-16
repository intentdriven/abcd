package matrix

// cutshort.go is what a report says of the copies something apart from their
// model ended once the model had begun (dcn-2612161359197988). Such a copy is in
// no rate, since what ended it was not its model; and since it might have gone
// either way, its cell is drawn unranked until the copy is made again.

import (
	"fmt"
	"slices"
)

// CutShortCopies is the copies of one task on one builder cell that ended alike
// with their model at work and not by its failure: their repeats, and why.
type CutShortCopies struct {
	Task    string `json:"task"`
	Cell    string `json:"cell"`
	Repeats []int  `json:"repeats"`
	Reason  string `json:"reason"`
}

// cutShort reports whether the copy did not run though its model had begun.
func (t TrialRecord) cutShort() bool { return !t.Attempted() && t.began() }

// cutShortCopies is trials' copies that were cut short, by task, cell and
// reason, in the trials' order.
func cutShortCopies(trials []TrialRecord) []CutShortCopies {
	out := []CutShortCopies{}
	for _, t := range trials {
		if !t.cutShort() {
			continue
		}
		i := slices.IndexFunc(out, func(c CutShortCopies) bool {
			return c.Task == t.Key.Task && c.Cell == t.Key.Cell && c.Reason == t.Reason
		})
		if i < 0 {
			i, out = len(out), append(out, CutShortCopies{Task: t.Key.Task, Cell: t.Key.Cell, Reason: t.Reason})
		}
		out[i].Repeats = append(out[i].Repeats, t.Key.Repeat)
	}
	for _, c := range out {
		slices.Sort(c.Repeats)
	}
	return out
}

// CutShortOf is the repeats of task on cell that were cut short, in order: where
// there are any, the cell is unranked on task.
func (r Report) CutShortOf(task, cell string) []int { return cutShortOf(r.CutShort, task, cell) }

func cutShortOf(all []CutShortCopies, task, cell string) []int {
	var out []int
	for _, c := range all {
		if c.Task == task && c.Cell == cell {
			out = append(out, c.Repeats...)
		}
	}
	slices.Sort(out)
	return out
}

// Unranked says of a cell's copies rs that were cut short why it is not ranked.
func Unranked(rs []int) string {
	return fmt.Sprintf("not ranked until %s, ended by something apart from the model once it had begun, is made again", repeatList(rs))
}

// unrank takes the ranking out of cmp where either cell has a copy of task that
// was cut short: its figures stand, over the copies that count.
func (b *reportBuilder) unrank(task string, cmp *Comparison) {
	for _, cell := range []string{cmp.A, cmp.B} {
		rs := cutShortOf(b.cutShort, task, cell)
		if len(rs) == 0 {
			continue
		}
		why := cell + " is " + Unranked(rs)
		if cmp.Ranked {
			cmp.Note = why
		} else {
			cmp.Note += "; " + why
		}
		cmp.Ranked, cmp.Ahead = false, ""
	}
}

// unrankModels takes a model with a copy of task cut short out of the order the
// ratings give: it is separable from none, and none from it.
func (b *reportBuilder) unrankModels(task string, ratings []BTRating) {
	for i := range ratings {
		if len(cutShortOf(b.cutShort, task, ratings[i].Model)) > 0 {
			ratings[i].Unranked, ratings[i].SeparableFrom = true, []string{}
		}
		ratings[i].SeparableFrom = slices.DeleteFunc(ratings[i].SeparableFrom, func(m string) bool {
			return len(cutShortOf(b.cutShort, task, m)) > 0
		})
		ratings[i].Separable = len(ratings[i].SeparableFrom) > 0
	}
}

// cutShortLimits names every copy that was cut short, whatever its task's kind,
// why, and what makes it again: abcd launches a copy once.
func (b *reportBuilder) cutShortLimits() {
	for _, c := range b.cutShort {
		which := repeatList(c.Repeats)
		b.limit("%d copies of %s on %s (%s) did not run: %s; their model had begun and something apart from it ended them, so they are in no rate, "+
			"review or judging, and %s is not ranked on %s until they are made again", len(c.Repeats), c.Task, c.Cell, which, c.Reason, c.Cell, c.Task)
		if b.decl.Experiment != nil {
			b.improve("make the copies of %s on %s (%s) again in a new experiment, once what ended them is put right, so the cell is ranked", c.Task, c.Cell, which)
			continue
		}
		b.improve("make the copies of %s on %s (%s) again with abcd lab matrix rerun, once what ended them is put right, so the cell is ranked", c.Task, c.Cell, which)
	}
}

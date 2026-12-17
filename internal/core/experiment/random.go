package experiment

// random.go is the Random pick (spc-2612160118357936 step 19): which sizes are
// ready and how many of each, and the draw the plan is made from. The draw is
// the front door's to make once, when the plan is shown, and it is recorded
// with the run as its tasks.

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

// Sizes are the sizes an item is, smallest first.
var Sizes = []Size{SizeSmall, SizeMedium, SizeLarge}

// Ready reports whether the row can be drawn: the lab takes it and it has a
// size, since a draw is made among sizes.
func (w WorkRow) Ready() bool { return w.Reason == "" && w.Size != "" }

// ReadyBySize is how many items of each size rows holds that can be drawn; a
// size with none is not in it.
func ReadyBySize(rows []WorkRow) map[Size]int {
	out := map[Size]int{}
	for _, w := range rows {
		if w.Ready() {
			out[w.Size]++
		}
	}
	return out
}

// randomIndex is a test's seam: a number from 0 to n-1.
var randomIndex = rand.IntN

// Draw takes count items at random from the ready ones of rows that are of one
// of sizes, each once, and gives them in the rows' order. Asking for more than
// there are is refused, so a plan never holds a short draw.
func Draw(rows []WorkRow, sizes []Size, count int) ([]Item, error) {
	if count < 1 {
		return nil, errors.New("a draw takes at least one item")
	}
	var from []Item
	for _, w := range rows {
		if w.Ready() && slices.Contains(sizes, w.Size) {
			from = append(from, w.Item)
		}
	}
	if count > len(from) {
		return nil, fmt.Errorf("%d items are ready of the sizes chosen, and %d were asked for", len(from), count)
	}
	// A partial shuffle: each place from the front takes one of those left.
	order := make([]int, len(from))
	for i := range order {
		order[i] = i
	}
	for i := 0; i < count; i++ {
		j := i + randomIndex(len(order)-i)
		order[i], order[j] = order[j], order[i]
	}
	taken := order[:count]
	slices.Sort(taken)
	out := make([]Item, 0, count)
	for _, i := range taken {
		out = append(out, from[i])
	}
	return out, nil
}

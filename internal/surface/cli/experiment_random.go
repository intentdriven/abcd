package cli

// experiment_random.go is the Random pick's screens (itd-2612141509467149,
// spc-2612160118357936 step 19): the sizes it may take from, how many, and the
// draw made once when the plan is shown. The draw itself is the core's.

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
)

// pickWords is each answer of the Pick step: its label and its note.
var pickWords = map[experiment.Pick]struct{ label, note string }{
	experiment.PickRandom: {"Random", "you choose the sizes and how many"},
	experiment.PickRepeat: {"Repeat", "previous experiment with new models"},
	experiment.PickManual: {"Manual", "select the ones to build"},
}

// sizeWords is each size the Sizes step lists: its label and what it means.
var sizeWords = []struct {
	size         experiment.Size
	label, means string
}{
	{experiment.SizeSmall, "Small", "a few files"},
	{experiment.SizeMedium, "Medium", "a package or two"},
	{experiment.SizeLarge, "Large", "across packages"},
}

// counts are the numbers the How many step offers, and usualCount the one it
// starts on.
var counts = []int{1, 2, 3, 5}

const usualCount = 3

// dot is what stands between a note's parts: a middle dot, or a bar where the
// terminal has no Unicode.
func (x *experimentScreens) dot() string {
	if summaryFrame(x.cmd.OutOrStdout(), false).ASCII {
		return " | "
	}
	return " · "
}

// pickRows are the rows of the Pick step, those that cannot be taken grey with
// the reason: each way to pick that is built, in the order the design gives.
func (x *experimentScreens) pickRows(build experiment.Build) []ask.MultiOption {
	row := func(p experiment.Pick) ask.MultiOption {
		w := pickWords[p]
		return ask.MultiOption{Value: string(p), Label: w.label, Note: w.note}
	}
	noCheck := "no " + matrix.ExperimentCheckKey + " is committed to score a try by"
	random, repeat, manual := row(experiment.PickRandom), row(experiment.PickRepeat), row(experiment.PickManual)
	if len(x.earlier) == 0 {
		repeat.Note, repeat.Blocked = "no earlier experiment is recorded in this repository's labs", true
	}
	if !x.scored {
		random.Note, random.Blocked = noCheck, true
		manual.Note, manual.Blocked = noCheck, true
	} else if len(experiment.ReadyBySize(x.offered(build))) == 0 {
		random.Note, random.Blocked = "no ready item has a size to pick by", true
	}
	return []ask.MultiOption{random, repeat, manual}
}

// askCount asks how many items to draw: the numbers up to what is ready of the
// sizes ticked, and none above it.
func (x *experimentScreens) askCount(step string, build experiment.Build) error {
	ready := 0
	for size, n := range experiment.ReadyBySize(x.offered(build)) {
		if slices.Contains(x.answer[expSizes].chosen, string(size)) {
			ready += n
		}
	}
	var rows []ask.MultiOption
	at := ""
	for _, n := range counts {
		if n > ready {
			break
		}
		noun := "items"
		if n == 1 {
			noun = "item"
		}
		rows = append(rows, ask.MultiOption{Value: fmt.Sprint(n), Label: fmt.Sprint(n), Note: fmt.Sprintf("%d %s, picked at random", n, noun)})
		if n <= usualCount {
			at = fmt.Sprint(n)
		}
	}
	// What was chosen when more was ready is no answer where less is.
	if was, ok := x.answer[step]; ok && !slices.ContainsFunc(rows, func(r ask.MultiOption) bool { return len(was.chosen) > 0 && r.Value == was.chosen[0] }) {
		delete(x.answer, step)
	}
	return x.list(step, ask.List{Kind: ask.PickOne, Title: "How many should it pick?", Opts: rows, At: at})
}

// drawing is a draw and what it was made from.
type drawing struct {
	from  string
	items []experiment.Item
}

// draw is the items the Random pick takes. It is made once for what it was made
// from: the build, the sizes and the number. Going back to change any of them
// draws again; going back and forward with them as they were does not.
func (x *experimentScreens) draw(build experiment.Build) ([]experiment.Item, error) {
	sizes := x.answer[expSizes].chosen
	count, _ := strconv.Atoi(x.first(expCount))
	from := fmt.Sprintf("%s|%s|%d|%s", build, strings.Join(sizes, ","), count, x.commit)
	if x.drawn.from == from && x.drawn.items != nil {
		return x.drawn.items, nil
	}
	var chosen []experiment.Size
	for _, s := range sizes {
		chosen = append(chosen, experiment.Size(s))
	}
	items, err := experiment.Draw(x.offered(build), chosen, count)
	if err != nil {
		return nil, err
	}
	x.drawn = drawing{from: from, items: items}
	return items, nil
}

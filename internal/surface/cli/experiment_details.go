package cli

// experiment_details.go is the details screen of an earlier run
// (itd-2612141509467149, spc-2612160118357936 step 21): d on the Earlier list
// opens it under the same header, ESC goes back to the same row. What a run was
// is the core's (core/experiment.Details); every text in it is a record's or a
// model's, and is masked here.

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// showDetails reads the details of e and shows them, until ESC goes back.
func (x *experimentScreens) showDetails(step string, e experiment.EarlierRun) error {
	var d experiment.Details
	if err := x.wait(step, func() (notes []string, err error) {
		d, err = x.host.Details(x.ctx, e)
		return nil, err
	}); err != nil {
		return err
	}
	if err := x.terminal(step).PutLines(x.detailLines(e, d)); err != nil && !errors.Is(err, ask.ErrBack) {
		return err
	}
	return nil
}

// detailCell is one field of a row of the details tree: text, and how it is
// drawn.
type detailCell struct {
	text string
	role term.Role
	// plain says the text is drawn in the terminal's own look.
	plain bool
	// paint, where set, draws the text itself (a count in its colour).
	paint func(string) string
}

func plainCell(text string) detailCell {
	return detailCell{text: termsafe.SanitizeLine(text), plain: true}
}
func greyCell(text string) detailCell {
	return detailCell{text: termsafe.SanitizeLine(text), role: term.RoleHint}
}

// detailBranch is a labelled branch of the tree and its rows.
type detailBranch struct {
	label string
	rows  [][]detailCell
}

// detailLines is the screen's lines: the run's label in bold, and its tree.
func (x *experimentScreens) detailLines(e experiment.EarlierRun, d experiment.Details) []string {
	f := summaryFrame(x.cmd.OutOrStdout(), false)
	m := f.Mode
	cols, _ := term.Size(x.in, os.Getenv)
	width := max(cols-1, 20)
	mid, last, down := "├─", "└─", "│"
	if f.ASCII {
		mid, last, down = "|-", "`-", "|"
	}
	const labelW = 11
	room := max(width-2-textwidth.Columns(mid)-1-labelW, 10)

	var asBuilders []matrix.BuilderFindings
	for _, b := range d.Builders {
		asBuilders = append(asBuilders, matrix.BuilderFindings{Model: b})
	}
	builderName := builderNames(asBuilders)

	reviewer := plainCell("no reviews")
	if d.Reviewer != "" {
		reviewer = plainCell(ownName(d.Reviewer))
	}
	tries := fmt.Sprintf("%s each", triesLabel(d.Tries))
	limit := "no limit recorded"
	if d.LimitMinutes > 0 {
		limit = "up to " + minutesWords(d.LimitMinutes)
	}
	branches := []detailBranch{
		{"Run", [][]detailCell{{plainCell(d.Run), greyCell(dateTime(d.Started))}}},
	}
	work := detailBranch{label: "Work"}
	for _, w := range d.Work {
		if w.Title != "" {
			work.rows = append(work.rows, []detailCell{plainCell(w.Title), greyCell(w.ID)})
		} else {
			work.rows = append(work.rows, []detailCell{plainCell(w.ID)})
		}
	}
	builders := detailBranch{label: "Builders"}
	for _, n := range builderName {
		builders.rows = append(builders.rows, []detailCell{plainCell(n)})
	}
	branches = append(branches, work, builders, detailBranch{"Reviewer", [][]detailCell{{reviewer}}},
		detailBranch{"Tries", [][]detailCell{{plainCell(tries), greyCell(limit)}}})

	results := detailBranch{label: "Results"}
	if d.Unread != "" && len(d.Results) == 0 {
		results.rows = [][]detailCell{{greyCell("not read: " + inertReason(d.Unread))}}
	}
	resultNames := builderNames(resultFindings(d.Results))
	for i, r := range d.Results {
		bf := matrix.BuilderFindings{Passed: r.Passed, Tried: r.Tried}
		grey := "(no try ran)"
		var notes []string
		if r.MedianMinutes != nil {
			notes = append(notes, fmt.Sprintf("median %d min", max(int(*r.MedianMinutes+0.5), 1)))
		}
		if r.NotRun > 0 {
			notes = append(notes, fmt.Sprintf("%d not run", r.NotRun))
		}
		if len(notes) > 0 {
			grey = "(" + strings.Join(notes, ", ") + ")"
		}
		results.rows = append(results.rows, []detailCell{plainCell(resultNames[i]),
			{text: passedOf(bf), paint: func(s string) string { return paintPassed(m, bf) }}, greyCell(grey)})
	}
	branches = append(branches, results)
	metrics := detailBranch{label: "Metrics"}
	for _, mt := range d.Metrics {
		label := metricWords[mt.Metric].label
		if mt.Metric == matrix.MetricFreeMemory {
			label = "lowest free memory"
		}
		value := greyCell("not recorded")
		if mt.Recorded {
			value = plainCell(metricValue(mt.Metric, mt.Value))
		}
		metrics.rows = append(metrics.rows, []detailCell{plainCell(label), value})
	}
	if len(metrics.rows) == 0 {
		metrics.rows = [][]detailCell{{greyCell("not recorded")}}
	}
	branches = append(branches, metrics)

	// One column for every branch: the second field of each row starts at the
	// same place, the third where the counts end.
	first, second := 0, 0
	for _, b := range branches {
		for _, r := range b.rows {
			if len(r) > 1 {
				first = max(first, textwidth.Columns(r[0].text))
			}
			if len(r) > 2 {
				second = max(second, textwidth.Columns(r[1].text))
			}
		}
	}
	first = min(first, room-6)
	draw := func(c detailCell, text string) string {
		switch {
		case c.paint != nil:
			return c.paint(text)
		case c.plain:
			return text
		}
		return m.Paint(c.role, text)
	}
	lines := []string{"  " + m.Paint(term.RoleTitle, label(e))}
	if d.Unread != "" && len(d.Results) > 0 {
		lines = append(lines, "  "+m.Paint(term.RoleHint, "not all read: "+inertReason(d.Unread)))
	}
	for i, b := range branches {
		br, cont := mid, down+" "
		if i == len(branches)-1 {
			br, cont = last, "  "
		}
		lead := func(first bool) string {
			text := cont + " " + strings.Repeat(" ", labelW)
			if first {
				text = br + " " + b.label + strings.Repeat(" ", max(labelW-textwidth.Columns(b.label), 1))
			}
			return "  " + m.Paint(term.RoleHint, text)
		}
		started := false
		put := func(s string) {
			lines = append(lines, lead(!started)+s)
			started = true
		}
		// A branch whose rows do not all fit on a line each puts every row's
		// fields on lines of their own, so its rows read alike.
		fits := func(r []detailCell) bool {
			if len(r) == 1 {
				return textwidth.Columns(r[0].text) <= room
			}
			width := first + 3 + textwidth.Columns(r[1].text)
			if len(r) > 2 {
				width = first + 3 + second + 3 + textwidth.Columns(r[2].text)
			}
			return textwidth.Columns(r[0].text) <= first && width <= room
		}
		stacked := slices.ContainsFunc(b.rows, func(r []detailCell) bool { return !fits(r) })
		for _, r := range b.rows {
			if len(r) > 1 && !stacked {
				row := draw(r[0], r[0].text) + strings.Repeat(" ", first-textwidth.Columns(r[0].text)+3) + draw(r[1], r[1].text)
				if len(r) > 2 {
					row += strings.Repeat(" ", second-textwidth.Columns(r[1].text)+3) + draw(r[2], r[2].text)
				}
				put(row)
				continue
			}
			for i, c := range r {
				indent, w := "", room
				if i > 0 {
					indent, w = "  ", room-2
				}
				for _, p := range textwidth.Break(c.text, w) {
					put(indent + draw(c, p))
				}
			}
		}
	}
	return lines
}

// label is the run's row of the Earlier list, as the details are headed.
func label(e experiment.EarlierRun) string { return termsafe.SanitizeLine(earlierLabel(e)) }

// dateTime is when a run ran, as the details say it: 14 Dec 15:06.
func dateTime(t time.Time) string { return dayWords(t) + " " + t.Local().Format("15:04") }

// ownName is a model's own name, without the provider's.
func ownName(model string) string {
	if _, name, ok := strings.Cut(model, "/"); ok {
		return name
	}
	return model
}

// resultFindings are results as the builders' rows, to name them as the end
// screen does.
func resultFindings(results []experiment.DetailResult) []matrix.BuilderFindings {
	var out []matrix.BuilderFindings
	for _, r := range results {
		out = append(out, matrix.BuilderFindings{Model: r.Model})
	}
	return out
}

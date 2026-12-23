package cli

// experiment_end.go draws what an experiment found, between the run's end and
// the line that reads it back (itd-2612141509467149, "Endings"): a row for each
// builder, why a try is not in its count, and what the comparison cannot say.
// The figures are the core's (matrix.ReadFindings); a reason and a file's name
// are a runner's or a model's words, and are masked here.

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// maxFilesNamed is how many of the files a builder's tries edited its row names.
const maxFilesNamed = 5

// findingsLines is found as the end screen draws it in a window of cols columns.
func findingsLines(f summary.Frame, cols int, found matrix.Findings) []string {
	e := endScreen{f: f, width: max(cols-1, 20), sep: " · "}
	if f.ASCII {
		e.sep = " | "
	}
	names, nameW, countW := builderNames(found.Builders), 0, 0
	for i, b := range found.Builders {
		nameW = max(nameW, textwidth.Columns(names[i]))
		countW = max(countW, len(passedOf(b)))
	}
	nameW = min(nameW, max(e.width-2-between-countW, 10))
	for i, b := range found.Builders {
		e.builder(names[i], nameW, countW, b, found)
	}
	// What the cap kept from running or from being read is said once, here, and
	// on no builder's own lines.
	if found.CapReached {
		e.grey(2, "the spending cap was reached"+cappedTries(found.Builders))
	}
	if found.HeldCalls > 0 {
		e.grey(2, countedWords(found.HeldCalls, found.HeldUSD))
	}
	if found.CheckOutput != "" {
		e.grey(2, "what the check printed on each try is kept in check-output/ under")
		e.grey(4, found.CheckOutput)
	}
	switch {
	case !found.Reviewed:
		e.grey(2, "no reviews: no reviewer can run here")
	case found.Read == 0:
		e.grey(2, "nothing could be reviewed")
	}
	if found.SelfReviewed {
		_, own, ok := strings.Cut(found.Reviewer, "/")
		if !ok {
			own = found.Reviewer
		}
		e.grey(2, inertReason(own)+" reviewed its own tries")
	}
	if !found.Ranked {
		e.grey(2, "too few tries to rank the builders")
	}
	if found.LoadLost != "" {
		e.grey(2, "some readings of the machine are missing: "+inertReason(found.LoadLost))
	}
	return e.out
}

// countedWords says what the calls that ended without saying their cost are
// counted at.
func countedWords(calls int, usd float64) string {
	if calls == 1 {
		return fmt.Sprintf("1 try or review ended without saying what it cost and is counted at $%.2f of the cap", usd)
	}
	return fmt.Sprintf("%d tries and reviews ended without saying what they cost and are counted at $%.2f of the cap", calls, usd)
}

// between is the columns between a row's parts.
const between = 3

// endScreen gathers the lines, each short of the window's edge.
type endScreen struct {
	f     summary.Frame
	width int
	sep   string
	out   []string
}

// grey adds text in grey, at columns in and wrapped under itself.
func (e *endScreen) grey(at int, text string) {
	for _, ln := range textwidth.Wrap(text, e.width-at) {
		for _, piece := range textwidth.Break(ln, e.width-at) {
			e.out = append(e.out, strings.Repeat(" ", at)+e.f.Mode.Paint(term.RoleHint, piece))
		}
	}
}

// builder adds b's row: its name, its count coloured, and the rest in grey, on
// lines of its own where the row would not fit. Under it stand the reasons.
func (e *endScreen) builder(name string, nameW, countW int, b matrix.BuilderFindings, found matrix.Findings) {
	pieces := textwidth.Break(name, nameW)
	for _, p := range pieces[:len(pieces)-1] {
		e.out = append(e.out, "  "+p)
	}
	last, count := pieces[len(pieces)-1], passedOf(b)
	row := "  " + last + strings.Repeat(" ", nameW-textwidth.Columns(last)+between) + paintPassed(e.f.Mode, b)
	notes := builderNotes(b, found)
	if rest := "(" + strings.Join(notes, e.sep) + ")"; len(notes) == 0 {
		e.out = append(e.out, row)
	} else if 2+nameW+between+countW+between+textwidth.Columns(rest) <= e.width {
		e.out = append(e.out, row+strings.Repeat(" ", countW-len(count)+between)+e.f.Mode.Paint(term.RoleHint, rest))
	} else {
		e.out = append(e.out, row)
		e.grey(4, rest)
	}
	e.reasons("failed", b.Failed, false)
	e.reasons("not run", b.NotRun, found.CapReached)
	e.reasons("set aside", b.SetAside, found.CapReached)
	if files := editedNames(b.Edited); len(files) > 0 {
		more := ""
		if n := len(files) - maxFilesNamed; n > 0 {
			files, more = files[:maxFilesNamed], fmt.Sprintf(" and %d more", n)
		}
		e.grey(4, "edited: "+strings.Join(files, ", ")+more)
	}
	if found.Reviewed {
		e.reasons("not reviewed", unreviewedTries(b), found.CapReached)
	}
}

// reasons adds why the tries of notes are what, the ones of one reason together.
func (e *endScreen) reasons(what string, notes []matrix.TryNote, capReached bool) {
	var order []string
	tries := map[string]int{}
	for _, n := range notes {
		if capReached && n.Capped {
			continue
		}
		why := inertReason(n.Reason)
		if tries[why]++; tries[why] == 1 {
			order = append(order, why)
		}
	}
	for _, why := range order {
		e.grey(4, fmt.Sprintf("%d %s: %s", tries[why], what, why))
	}
}

// inertReason is a reason as a person reads it: one line, masked, with no home
// path.
func inertReason(why string) string {
	if why = termsafe.SanitizeLine(fsutil.RedactHome(scrubPaths(errors.New(why)))); why == "" {
		return "no reason is recorded"
	}
	return why
}

// builderNames is what each builder is called: its model's own name, or the
// whole route where two would be called the same.
func builderNames(builders []matrix.BuilderFindings) []string {
	own := func(b matrix.BuilderFindings) string {
		if _, name, ok := strings.Cut(b.Model, "/"); ok {
			return name
		}
		return b.Model
	}
	var out []string
	for i, b := range builders {
		name := own(b)
		if slices.ContainsFunc(slices.Concat(builders[:i], builders[i+1:]), func(o matrix.BuilderFindings) bool { return own(o) == name }) {
			name = b.Model
		}
		out = append(out, inertReason(name))
	}
	return out
}

// passedOf is b's tries passed of those tried.
func passedOf(b matrix.BuilderFindings) string { return fmt.Sprintf("%d/%d", b.Passed, b.Tried) }

// paintPassed colours b's count: green where every try passed, orange where
// some failed, red where none passed. With no try there is nothing to colour.
func paintPassed(m term.ColorMode, b matrix.BuilderFindings) string {
	s := passedOf(b)
	switch {
	case b.Tried == 0:
		return s
	case b.Passed == b.Tried:
		return m.Paint(term.RolePositive, s)
	case b.Passed == 0:
		return m.Paint(term.RoleDanger, s)
	}
	return m.Paint(term.RoleMixed, s)
}

// builderNotes is the grey part of b's row, a note each.
func builderNotes(b matrix.BuilderFindings, found matrix.Findings) []string {
	var out []string
	if b.MedianMinutes != nil {
		out = append(out, fmt.Sprintf("median %d min", max(int(*b.MedianMinutes+0.5), 1)))
	}
	if b.Read > 0 {
		out = append(out, fmt.Sprintf("no defect found in %d", b.NoDefect))
	}
	some := func(n int, what string) {
		if n > 0 {
			out = append(out, fmt.Sprintf("%d %s", n, what))
		}
	}
	tests := 0
	for _, t := range b.Edited {
		if t.EditedTest {
			tests++
		}
	}
	if tests == 1 {
		some(tests, "edited an existing test")
	} else {
		some(tests, "edited existing tests")
	}
	some(len(b.Edited)-tests, "edited a file the check rests on")
	some(len(b.NotRun), "not run")
	some(len(b.SetAside), "set aside")
	if found.Reviewed {
		some(len(unreviewedTries(b)), "not reviewed")
	}
	if peaks := peakNotes(b); len(peaks) > 0 {
		out = append(out, strings.Join(peaks, ", "))
	}
	return out
}

// peakNotes is the machine's load while b, a local builder, worked: the memory
// its model filled and the least left beside it, or where neither was recorded,
// the first two metrics that were. The report holds the rest. A builder that
// ran elsewhere put no load on this machine, so it has none.
func peakNotes(b matrix.BuilderFindings) []string {
	if !b.Local {
		return nil
	}
	note := func(of []matrix.Metric) (out []string) {
		for _, m := range of {
			p, ok := b.Peaks[m]
			if !ok || len(out) == 2 {
				continue
			}
			which := "peak "
			if m == matrix.MetricFreeMemory {
				which = "lowest "
			}
			out = append(out, which+metricWords[m].label+" "+metricValue(m, p.Value))
		}
		return out
	}
	if out := note([]matrix.Metric{matrix.MetricGPUMemory, matrix.MetricFreeMemory}); len(out) > 0 {
		return out
	}
	return note([]matrix.Metric{matrix.MetricGPUUse, matrix.MetricServerMemory, matrix.MetricSwap, matrix.MetricCPULoad,
		matrix.MetricTokensPerSecond, matrix.MetricPowerDraw})
}

// metricValue is a metric's value in its unit, in whole numbers but for the
// processor's load, which is a load average and small.
func metricValue(m matrix.Metric, v float64) string {
	switch m {
	case matrix.MetricGPUUse, matrix.MetricFreeMemory:
		return fmt.Sprintf("%.0f%%", v)
	case matrix.MetricGPUMemory, matrix.MetricServerMemory, matrix.MetricSwap:
		return fmt.Sprintf("%.0f GB", v/(1<<30))
	case matrix.MetricCPULoad:
		return fmt.Sprintf("%.1f", v)
	case matrix.MetricPowerDraw:
		return fmt.Sprintf("%.0f W", v)
	}
	return fmt.Sprintf("%.0f", v)
}

// unreviewedTries is b's tries that count and no reviewer read.
func unreviewedTries(b matrix.BuilderFindings) []matrix.TryNote {
	return slices.Concat(b.Unread, b.NothingToRead)
}

// editedNames is the files of notes, each once.
func editedNames(notes []matrix.TryNote) []string {
	var out []string
	for _, n := range notes {
		for _, file := range n.Files {
			if file = inertReason(file); !slices.Contains(out, file) {
				out = append(out, file)
			}
		}
	}
	return out
}

// cappedTries is what the spending cap kept from happening, as the line that
// says it was reached goes on, "" where no try or review names it.
func cappedTries(builders []matrix.BuilderFindings) string {
	count := func(notes []matrix.TryNote) (n int) {
		for _, t := range notes {
			if t.Capped {
				n++
			}
		}
		return n
	}
	notRun, unread := 0, 0
	for _, b := range builders {
		notRun, unread = notRun+count(b.NotRun), unread+count(b.Unread)
	}
	tries := func(n int) string {
		if n == 1 {
			return "1 try"
		}
		return fmt.Sprintf("%d tries", n)
	}
	was := "were"
	if unread == 1 {
		was = "was"
	}
	switch {
	case notRun > 0 && unread > 0:
		return fmt.Sprintf(": %s did not run and %d %s not reviewed", tries(notRun), unread, was)
	case notRun > 0:
		return ": " + tries(notRun) + " did not run"
	case unread > 0:
		return fmt.Sprintf(": %s %s not reviewed", tries(unread), was)
	}
	return ""
}

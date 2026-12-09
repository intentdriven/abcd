package drivescreen

// outcome.go is an issue's outcome as the two lines a terminal leaves in the
// scrollback above the region (spc-2611251805244246 step 6, "The model, the
// outcomes and the plain lines"; criterion 2). The first is the mark and the
// title; the second starts beneath the title's first letter and says what
// became of the issue. Outcome lines carry no id (dcn-2612021739040334).
//
// Each line is cut at the right to one column less than the window. Where the
// window is narrow, a landing's second line gives up its retry count, then its
// time, before it is cut. A landing's, a set-aside's and a pass-over's second
// line is dim; a hand-back's and a hold's say, after the drive's own word for
// it, what is asked of the person, and what a person must read to act is
// never dim. The high-contrast look dims
// nothing (Frame.Paint).

import (
	"fmt"
	"strconv"
	"strings"
)

// Outcome is r's outcome as its two lines in f. In plain output they are the
// plain lines (PlainOutcome), unstyled and whole.
func (f Frame) Outcome(r *Run) []Line {
	if f.Plain() {
		var out []Line
		for _, s := range f.PlainOutcome(r) {
			out = append(out, Line{{s, Style{}}})
		}
		return out
	}
	room := f.Room()
	lead := append(f.MarkSpans(r.Mark()), Span{" ", Style{}})
	first := f.squeeze(lead, Span{r.Name(), Style{}}, nil, room)
	indent := Span{strings.Repeat(" ", f.Width(lead)), Style{}}
	style, whats := Dim, []string{outcomeWhat(r)}
	switch r.Outcome {
	case OutcomeLanded, OutcomeMerged:
		whats = landedWhats(r)
	case OutcomeHandedBack, OutcomeHeld:
		style = Style{}
	}
	for _, w := range whats {
		if second := (Line{indent, {w, style}}); f.Width(second) <= room {
			return []Line{first, f.FitLine(second, room)}
		}
	}
	return []Line{first, f.squeeze(Line{indent}, Span{whats[len(whats)-1], style}, nil, room)}
}

// landedWhats are a landing's second line, longest first: with its pull
// request, its time and its retries; without the retries; without the time.
// The first is the plain line's (outcomeWhat).
func landedWhats(r *Run) []string {
	pr := ""
	if r.PR != 0 {
		pr = fmt.Sprintf("PR #%d: ", r.PR)
	}
	took := "landed in " + Elapsed(r.Took())
	full := took
	switch n := r.Retries(); {
	case n == 1:
		full += ", 1 retry"
	case n > 1:
		full += ", " + strconv.Itoa(n) + " retries"
	}
	return []string{pr + full, pr + took, pr + "landed"}
}

// cutLeast is the fewest columns a cut text keeps before a part after it is
// shed: the title before the lane, an activity before its age.
const cutLeast = 12

// squeeze is before, mid and a tail in width columns, mid cut first: the
// first of tails (longest first) that leaves mid cutLeast columns, or all of
// mid where it is narrower, is taken, and mid is cut to the room left; where
// none does, the line with the last tail is cut at the right. No tails is one
// empty tail.
func (f Frame) squeeze(before Line, mid Span, tails []Line, width int) Line {
	if len(tails) == 0 {
		tails = []Line{nil}
	}
	midW := f.Columns(f.Mask(mid.Text))
	for _, tail := range tails {
		left := width - f.Width(before) - f.Width(tail)
		if left >= 0 && left >= min(cutLeast, midW) {
			l := append(append(Line{}, before...), Span{f.Cut(mid.Text, left), mid.Style})
			return f.FitLine(append(l, tail...), width)
		}
	}
	l := append(append(Line{}, before...), mid)
	return f.FitLine(append(l, tails[len(tails)-1]...), width)
}

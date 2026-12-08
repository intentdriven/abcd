package drivescreen

// closing.go is the closing summary (spc-2611251805244246 step 7; criterion
// 5d), written once after the drive ends, below its last region:
//
//	✓ stopped after 4h53m
//	  5 landed, 3 handed back, 1 set aside
//	  ✓ The board cuts a long title mid-word
//	    PR #1811: landed in 28m, 1 retry
//	yours, to decide or to fix:
//	  ! iss-2611301204110007
//	    handed back: decide what the filter keeps, then queue the issue
//	    again
//	    abcd decide "<what the filter keeps>"
//
// The state and how long the drive ran; the counts; every issue as its
// outcome's two lines, each cut to the row at a terminal; then every issue
// that is the person's with its mark and whole id, what is asked wrapped at
// word breaks and never cut (a word wider than the row is broken across
// lines, so nothing of it is lost), and the command whole on a line of its
// own. A command is never cut or broken, even where it is wider than the row:
// the summary is written after the region is closed, into the scrollback,
// where the terminal wraps a long line and a copy of it joins the rows again.
// So a caller writes these lines as they are and never through the live
// writer, which cuts every line to the row.
//
// In plain output nothing is cut or wrapped, the marks are the ASCII ones with
// their words, and no line carries a style, so painting them in any frame
// writes no escape byte.

import (
	"fmt"
	"strings"
)

// Closing is the closing summary of m in f, as lines.
func (f Frame) Closing(m *Model) []Line {
	plain := f.Plain()
	if plain {
		f = plainFrame(f)
	}
	var out []Line
	// Every span is masked as it is added, so no text an issue or an agent
	// wrote reaches a line unmasked, cut or not.
	add := func(l Line) {
		for i := range l {
			l[i].Text = f.Mask(l[i].Text)
			if plain {
				l[i].Style = Style{}
			}
		}
		out = append(out, l)
	}
	cut := func(l Line) Line {
		if plain {
			return l
		}
		return f.FitLine(l, f.Room())
	}

	s := m.State
	if !m.HasState {
		s = State{Word: "stopped"}
	}
	head := Line{{f.Glyph(s.Mark()), s.Mark().Style()}, {" " + strings.TrimSpace(f.Mask(s.Word)) + " after " + Elapsed(m.Last.Sub(m.Start)), Bold}}
	if act := strings.TrimSpace(f.Mask(s.Do)); act != "" {
		head = append(head, Span{f.Sep() + "you: " + act, Magenta})
	}
	add(cut(head))
	add(cut(Line{{"  " + closingCounts(m), Style{}}}))

	// Every issue is its outcome's two lines as the scrollback holds them
	// (Frame.Outcome), two columns in: the same name, the same second line,
	// and at a terminal the same shedding of the retries and then the time.
	inner := f
	if !plain {
		inner.Cols = max(0, f.Cols-2)
		if inner.Plain() {
			// Too narrow to fit two columns in: the lines are cut to the row.
			inner = f
		}
	}
	for _, r := range m.Runs {
		for _, l := range inner.Outcome(r) {
			add(cut(append(Line{{"  ", Style{}}}, l...)))
		}
	}

	yours := m.Yours()
	if len(yours) == 0 {
		return out
	}
	add(cut(Line{{"yours, to decide or to fix:", Bold.And(Magenta)}}))
	for _, r := range yours {
		lead := append(Line{{"  ", Style{}}}, f.MarkSpans(MarkYours)...)
		lead = append(lead, Span{" ", Style{}})
		// The whole id stands on its line: an id is never cut.
		add(append(lead, Span{r.Issue, Bold}))
		indent := strings.Repeat(" ", f.Width(lead))
		// The drive's own word leads what is asked, as on the outcome's
		// second line, so text the drive did not write never stands alone
		// where it could pass for the drive's.
		for _, l := range f.closingWrap(outcomeWhat(r), f.Room()-len(indent), plain) {
			add(Line{{indent + l, Style{}}})
		}
		if r.Command != "" {
			add(Line{{indent + r.Command, Bold}})
		}
	}
	return out
}

// closingWrap is s wrapped at word breaks into lines of at most width
// columns, a word wider than that broken across lines; in plain output, or
// where the row has no room, s is one line.
func (f Frame) closingWrap(s string, width int, plain bool) []string {
	if plain || width < 1 {
		return []string{f.Mask(s)}
	}
	var out []string
	for _, l := range f.Wrap(s, width) {
		for f.Columns(l) > width {
			head, _ := f.take(l, width)
			if head == "" {
				// A rune wider than the room alone: it stands, as no cut
				// can hold it.
				head = string([]rune(l)[:1])
			}
			out = append(out, head)
			l = l[len(head):]
		}
		out = append(out, l)
	}
	return out
}

// closingCounts is what became of the issues the drive took, the counts that
// are not none, or that it took nothing.
func closingCounts(m *Model) string {
	var landed, back, held, aside, passed, inHand int
	for _, r := range m.Runs {
		switch r.Outcome {
		case OutcomeLanded, OutcomeMerged:
			landed++
		case OutcomeHandedBack:
			back++
		case OutcomeHeld:
			held++
		case OutcomeSetAside:
			aside++
		case OutcomePassedOver:
			passed++
		default:
			inHand++
		}
	}
	var parts []string
	for _, c := range []struct {
		n    int
		what string
	}{{landed, "landed"}, {back, "handed back"}, {held, "held"}, {aside, "set aside"}, {passed, "passed over"}, {inHand, "left in hand"}} {
		if c.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", c.n, c.what))
		}
	}
	if len(parts) == 0 {
		return "nothing taken"
	}
	return strings.Join(parts, ", ")
}

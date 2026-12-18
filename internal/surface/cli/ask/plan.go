package ask

import (
	"strings"

	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// PlanRow is one row of a plan to say yes to: what it is, its value, and a
// grey word on the value. Its text may come from anywhere: the drawing masks it.
type PlanRow struct{ Label, Value, Note string }

// PutPlan asks title on the terminal under Above, with the plan the answer is
// to beneath it, and erases both once it ends. Only y or Y is the yes, which
// returns nil; ESC is ErrBack and Ctrl-C ErrInterrupted, and every other key
// does nothing. yes is what the y does, for the key line.
func (t Terminal) PutPlan(title string, rows []PlanRow, yes string) error {
	out, err := t.run(&planState{title: title, rows: rows, yes: yes})
	switch {
	case err != nil:
		return err
	case out == Interrupted:
		return ErrInterrupted
	case out == Back:
		return ErrBack
	}
	return nil
}

// planState is a plan on screen, apart from the terminal.
type planState struct {
	title string
	rows  []PlanRow
	yes   string
	note  string // what is said of a y that was not used
}

func (s *planState) takes() pace { return oneKey }

func yesKey(k Key) bool { return k.Kind == KeyRune && (k.Rune == 'y' || k.Rune == 'Y') }

// dropped notes that a y came too early or with other keys.
func (s *planState) dropped(keys, acts []Key) {
	for _, k := range keys {
		if yesKey(k) {
			s.note = droppedNote
		}
	}
}

// Apply takes one key.
func (s *planState) Apply(k Key) Outcome {
	switch {
	case k.Kind == KeyInterrupt:
		return Interrupted
	case k.Kind == KeySuspend:
		return Suspended
	case k.Kind == KeyEscape:
		return Back
	case yesKey(k):
		return Done
	}
	return Pending
}

func (s *planState) leaves(Outcome, Frame) ([]string, bool) { return nil, false }

// draw is the title in bold, the plan as a connected tree whose branches,
// labels and notes are grey and whose values are plain, and the key line. A
// value wider than its place is broken under itself and never cut, since the
// yes is to all of it.
func (s *planState) draw(f Frame, _, _ int) []string {
	width := max(f.Width-1, 1)
	mid, last, down := "├─ ", "└─ ", "│  "
	if f.ASCII {
		mid, last, down = "|- ", "`- ", "|  "
	}
	const labels = 10
	room := width - indent - textwidth.Columns(mid) - labels
	out := []string{}
	for _, ln := range wrapWhole(s.title, width-indent) {
		out = append(out, paintLine(f.Mode, run{"", strings.Repeat(" ", indent)}, run{boldLook, ln}))
	}
	for i, r := range s.rows {
		branch, under := mid, down
		if i == len(s.rows)-1 {
			branch, under = last, "   "
		}
		label := branch + r.Label + strings.Repeat(" ", max(labels-textwidth.Columns(r.Label), 1))
		line := func(runs ...run) {
			out = append(out, paintLine(f.Mode, append([]run{{"", strings.Repeat(" ", indent)}, {greyLook, label}}, runs...)...))
			label = under + strings.Repeat(" ", labels)
		}
		value, note := termsafe.SanitizeLine(r.Value), termsafe.SanitizeLine(r.Note)
		pieces := textwidth.Break(value, room)
		for j, p := range pieces {
			if j == len(pieces)-1 && note != "" && textwidth.Columns(p)+1+textwidth.Columns(note) <= room {
				line(run{"", p + " "}, run{greyLook, note})
				note = ""
				continue
			}
			line(run{"", p})
		}
		if note != "" {
			for _, ln := range wrapWhole(note, room) {
				line(run{greyLook, ln})
			}
		}
	}
	if s.note != "" {
		out = append(out, "  "+s.note)
	}
	return append(append(out, ""), keyLines(f.Mode, width, "ESC", "back", "y", s.yes)...)
}

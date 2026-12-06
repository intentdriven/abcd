package cli

import (
	"strings"

	"github.com/intentdriven/abcd/internal/textwidth"
)

// helpWidth is the widest a verb's --help line is drawn: the classic terminal
// width, so the help a bare group verb no longer prints stays readable where
// it is still asked for. The lab measured a help page at 242 columns, its
// widest line the global --json flag's description (Design labs, CLI output,
// F-17).
const helpWidth = 80

// wrapHelp folds every line of a verb's help wider than helpWidth at a word,
// each continuation indented to where the line's text starts: under an entry's
// description for a command-list or flag line (a name, two or more spaces,
// then the text), and under the line's own indent otherwise. A line within the
// width is left as it is, and a word wider than the room is never split. The
// lines under an Examples: heading are left whole whatever their width: each
// is a command to copy, and folded it would no longer run, as the summary
// renderer draws a command whole past its table.
func wrapHelp(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	examples := false
	for _, l := range lines {
		if l != "" && !strings.HasPrefix(l, " ") {
			examples = l == "Examples:"
		}
		if examples {
			out = append(out, l)
			continue
		}
		out = append(out, wrapHelpLine(l, helpWidth)...)
	}
	return strings.Join(out, "\n")
}

// wrapProse folds a verb's sentence or long help within helpWidth. A block of
// plain prose (lines between empty lines, none indented and none a list item)
// with a line wider than the width is reflowed whole, so a fold never leaves
// one word stranded on a line of its own; any other block folds line by line
// as wrapHelp does. A block within the width is left exactly as written.
func wrapProse(s string) string {
	blocks := strings.Split(s, "\n\n")
	for i, b := range blocks {
		lines := strings.Split(b, "\n")
		wide, plain := false, true
		for _, l := range lines {
			wide = wide || textwidth.Columns(l) > helpWidth
			t := strings.TrimLeft(l, " ")
			plain = plain && t == l && !listItem(t)
		}
		switch {
		case !wide:
		case plain:
			blocks[i] = strings.Join(wrapHelpLine(strings.Join(strings.Fields(b), " "), helpWidth), "\n")
		default:
			blocks[i] = wrapHelp(b)
		}
	}
	return strings.Join(blocks, "\n\n")
}

// listItem reports whether a line opens a list item: a dash, a star or a
// number and a point, then a space.
func listItem(l string) bool {
	if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ") {
		return true
	}
	d := strings.TrimLeft(l, "0123456789")
	return len(d) < len(l) && strings.HasPrefix(d, ". ")
}

// wrapHelpLine folds one line within width.
func wrapHelpLine(l string, width int) []string {
	if textwidth.Columns(l) <= width {
		return []string{l}
	}
	lead := len(l) - len(strings.TrimLeft(l, " "))
	hang := helpHang(l, lead, width)
	var out []string
	line := l[:hang]
	rest := strings.Fields(l[hang:])
	pad := strings.Repeat(" ", hang)
	started := false
	for _, w := range rest {
		switch {
		case !started:
			line += w
			started = true
		case textwidth.Columns(line)+1+textwidth.Columns(w) <= width:
			line += " " + w
		default:
			out = append(out, line)
			line = pad + w
		}
	}
	return append(out, line)
}

// helpHang is the column a folded line's continuations start at: past the
// first gap of two or more spaces after the line's first word, when the text
// after it starts within the first half of the width (a command-list or flag
// entry), and the line's own indent otherwise.
func helpHang(l string, lead, width int) int {
	body := l[lead:]
	if i := strings.Index(body, "  "); i > 0 {
		j := i
		for j < len(body) && body[j] == ' ' {
			j++
		}
		if j < len(body) && lead+j <= width/2 {
			return lead + j
		}
	}
	return lead
}

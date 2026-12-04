package board

import (
	"strings"

	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// InUse is the copy of abcd answering, as the board draws it under its label
// (dcn-2612041812481804): its version and what it is, whether the copies on
// this computer differ, and the commands that remove the copies abcd does not
// keep (a project-scope plugin copy, dcn-2612041814302005), printed and never
// run. The front door reads it from internal/core/copies.
type InUse struct {
	// Version is "v0.18.1", or "dev <commit>" for a build from source.
	Version string `json:"version"`
	// What is the copy: "plugin, user scope", "binary on the command path".
	What string `json:"what"`
	// Differ: the copies on this computer stand at more than one version.
	Differ bool `json:"differ"`
	// Gaps are host commands that remove a copy abcd does not keep.
	Gaps []string `json:"gaps,omitempty"`
}

// inUseMeasure is the approved CLI style's measure for these lines.
const inUseMeasure = 52

// greySGR is the grey of a context sub-line, the sixteen-colour bright black.
const greySGR = 90

// inUseLines draws the copy in use: one fact line, then for differing copies
// the warning and the one command that levels them in grey, then each gap and
// its command. Text lines are fitted to 52 columns; markdown is whole.
func inUseLines(u *InUse, f Frame) []string {
	if u == nil || u.Version == "" {
		return nil
	}
	sym := symbolsFor(f)
	fact := termsafe.Sanitize("abcd " + u.Version + " · " + u.What)
	if f.ASCII && f.Form == Text {
		fact = termsafe.Sanitize("abcd " + u.Version + " - " + u.What)
	}
	if f.Form == Markdown {
		out := []string{"- " + termsafe.Sanitize("abcd "+u.Version+" ("+u.What+")")}
		if u.Differ {
			out = append(out, "- ! Plugin copies differ: run `abcd update`")
		}
		for _, g := range u.Gaps {
			out = append(out, "- ! A second plugin copy: remove it with `"+termsafe.Sanitize(g)+"`")
		}
		return out
	}
	fit := func(s string, indent int) string { return textwidth.Fit(s, inUseMeasure-indent, sym.ellipsis) }
	out := []string{fit(fact, 0)}
	if u.Differ {
		out = append(out, "! Plugin copies differ", "  "+sgr(f, greySGR, fit("abcd update", 2)))
	}
	for _, g := range u.Gaps {
		out = append(out, "! A second plugin copy")
		// A command is never cut: it is laid over grey lines at its spaces.
		for _, l := range wordWrap(termsafe.Sanitize(g), inUseMeasure-2) {
			out = append(out, "  "+sgr(f, greySGR, l))
		}
	}
	return out
}

// wordWrap lays s over lines of at most width columns, breaking at spaces; a
// word longer than width stands alone on its line.
func wordWrap(s string, width int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		switch {
		case cur == "":
			cur = w
		case textwidth.Columns(cur)+1+textwidth.Columns(w) <= width:
			cur += " " + w
		default:
			lines = append(lines, cur)
			cur = w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

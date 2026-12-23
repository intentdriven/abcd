package cli

// copies_render.go draws the copies of abcd on this computer
// (itd-2611251834407931) in the approved CLI style: an empty line, the title,
// an empty line, facts that lead with their number or version, grey
// sub-lines for context, no line over 52 columns. It is kept apart from every
// other render so it can move onto the shared renderer when that lands.

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// copiesMeasure is the style's measure.
const copiesMeasure = 52

// copiesView is the copies as `ahoy --json` carries them: the inventory, each
// copy with its step, the copies abcd does not keep and, while the copies
// behind wait for a held release, that release, with no step on a copy that
// waits for it.
type copiesView struct {
	copies.Inventory
	Gaps []copies.Gap `json:"gaps,omitempty"`
	Held *copies.Held `json:"held,omitempty"`
	// notice is what the list says of copies that differ, nil when they agree.
	notice *copies.Notice
}

// readCopiesView takes the inventory for cwd and, only when a plugin copy
// differs, reads the host's help for its step.
func readCopiesView(cwd string) *copiesView {
	inv := ahoy.Copies(cwd)
	help := copies.HostHelp{}
	if copies.NeedsHelp(inv) {
		help = ahoy.HostHelp(cwd)
	}
	v := &copiesView{Inventory: copies.WithSteps(inv, help), Gaps: copies.Gaps(inv)}
	if n, ok := copiesNotice(inv); ok {
		v.notice, v.Held = &n, n.Held
		if n.Held != nil {
			v.Inventory = copies.WithoutHeldSteps(v.Inventory)
		}
	}
	return v
}

// renderCopies draws the view. grey paints the sub-lines.
func renderCopies(w io.Writer, v *copiesView, grey bool) {
	if v == nil {
		return
	}
	sub := func(s string) {
		for _, l := range copiesWrap(termsafe.Sanitize(s), copiesMeasure-2) {
			if grey {
				l = "\x1b[90m" + l + "\x1b[39m"
			}
			fmt.Fprintln(w, "  "+l)
		}
	}
	// cmd draws a command whole on its grey line, never broken, so it can be
	// copied in one.
	cmd := func(s string) {
		l := termsafe.Sanitize(s)
		if grey {
			l = "\x1b[90m" + l + "\x1b[39m"
		}
		fmt.Fprintln(w, "  "+l)
	}
	fact := func(s string) {
		fmt.Fprintln(w, textwidth.Fit(termsafe.Sanitize(s), copiesMeasure, "…"))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Copies of abcd")
	fmt.Fprintln(w)
	n := len(v.Copies)
	switch v.Verdict {
	case copies.Agree:
		fact(fmt.Sprintf("%d %s · they agree at %s", n, copiesPlural(n, "copy", "copies"), v.Version))
	case copies.Differ:
		fact(fmt.Sprintf("%d %s · they differ", n, copiesPlural(n, "copy", "copies")))
	default:
		fact(fmt.Sprintf("%d %s · no version read", n, copiesPlural(n, "copy", "copies")))
	}
	for _, c := range v.Copies {
		fact(copyLine(c))
		if c.Unread != "" {
			sub(c.Unread)
		}
		if c.BinaryVersion != "" {
			sub("its binary is " + c.BinaryVersion + ", so the copy differs from itself")
		}
		if !c.Release && c.Unread == "" {
			sub("a build from source, left out of the comparison")
		}
		if c.Orphaned {
			sub("the host marked its folder orphaned")
		}
		if c.Declared {
			sub("enabled by the project's committed settings")
		}
	}
	if v.OtherProjects > 0 {
		fact(fmt.Sprintf("%d %s for other projects", v.OtherProjects, copiesPlural(v.OtherProjects, "copy", "copies")))
	}
	// The copies that differ, said once: the copy behind, the one step that
	// levels every copy, or what they wait for, and its notes
	// (dcn-2612071545079102). Each copy's own step stays in --json.
	if nt := v.notice; nt != nil {
		fact("! " + nt.Lead)
		for _, c := range nt.Context {
			sub(c)
		}
		if nt.Step != "" {
			cmd(nt.Step)
		}
		for _, l := range nt.Notes {
			sub(l)
		}
	}
	for _, g := range v.Gaps {
		fact("! A second plugin copy")
		cmd(g.Command)
		if g.Dir != "" {
			sub("run in " + g.Dir + "; abcd keeps one copy, at user scope")
		}
	}
	for _, p := range v.Partial {
		fact("! Partial")
		sub(p)
	}
	fact("No release was looked for")
	if v.HostRecord != "" {
		sub("read from " + v.HostRecord + " only")
	}
}

// copiesWrap lays s over lines of at most width columns at its spaces; a word
// longer than width stands alone.
func copiesWrap(s string, width int) []string {
	var lines []string
	cur := ""
	for _, word := range strings.Fields(s) {
		switch {
		case cur == "":
			cur = word
		case textwidth.Columns(cur)+1+textwidth.Columns(word) <= width:
			cur += " " + word
		default:
			lines = append(lines, cur)
			cur = word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// copiesPlural picks the word for n.
func copiesPlural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// greyFor reports whether w is a terminal that takes colour.
func greyFor(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && isTTY(f) && os.Getenv("NO_COLOR") == ""
}

// copyLine is one copy as every list draws it: its version (a build's commit,
// or unread), what it is, and the mark on the one answering.
func copyLine(c copies.Copy) string {
	parts := []string{}
	switch {
	case c.Version != "":
		parts = append(parts, c.Version)
	case c.Commit != "":
		parts = append(parts, "dev "+c.Commit)
	case !c.Release:
		parts = append(parts, "dev")
	default:
		parts = append(parts, "unread")
	}
	parts = append(parts, c.What)
	if c.Answering {
		parts = append(parts, "answering")
	}
	return strings.Join(parts, " · ")
}

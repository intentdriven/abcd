package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/textwidth"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// roothelp.go — iss-2612071542595793: the plain `abcd --help` is drawn in the
// CLI output style. It opens with the title block (`abcd` and a grey `help`),
// then one line on what abcd is, the usage, the person's groups with one
// short phrase per verb (surface.PhraseFor), the flags with one short phrase
// each (rootFlagPhrases), and the two lines that lead to the long text: a
// verb's own --help, and `abcd --help --agent`, which keeps every verb's whole
// sentence, the root's long prose and the flags' whole help (renderRootHelp).
// Every line keeps to the window and to summary.MaxWidth; a phrase too long
// for a narrow window is cut with an ellipsis, never wrapped.

// The two lines that close the plain help, each a label and the command that
// shows the long text.
var rootHelpLeads = []struct{ label, command string }{
	{"One verb", "abcd <verb> --help"},
	{"Every verb", "abcd --help --agent"},
}

// rootFlagPhrases is each root flag's short phrase in the plain help. The
// flag's own usage, which `abcd --help --agent` prints, stays its whole help;
// TestEveryListedVerbAndFlagHasAPhrase fails on a root flag with no phrase.
var rootFlagPhrases = map[string]string{
	"agent":    "With --help, list every verb",
	"edit":     "Open a record id's file",
	"format":   "Board form: text or markdown",
	"help":     "This help",
	"json":     "Machine-readable JSON",
	"list":     "Board items, one row each",
	"no-color": "Draw without colour",
	"version":  "Version, install mode, vintage",
	"view":     "Board view: product or facilitator",
}

// helpPhrase is the phrase the plain help lists cmd with.
func helpPhrase(cmd *cobra.Command) (string, bool) {
	return surface.PhraseFor(cmd.CommandPath())
}

// rootFlagNames is the root's visible local flags, sorted by name as cobra
// lists them.
func rootFlagNames(root *cobra.Command) []string {
	var out []string
	root.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if !f.Hidden {
			out = append(out, f.Name)
		}
	})
	sort.Strings(out)
	return out
}

// renderPlainRootHelp writes the plain `abcd --help` in frame f.
func renderPlainRootHelp(w io.Writer, root *cobra.Command, f summary.Frame) {
	width := summary.MaxWidth
	if f.Width > 0 {
		width = min(f.Width, summary.MaxWidth)
	}
	ellipsis := "…"
	if f.ASCII {
		ellipsis = "..."
	}
	fit := func(s string, limit int) string { return textwidth.Fit(s, max(limit, 0), ellipsis) }
	paint := f.Mode.Paint

	type row struct{ name, phrase string }
	groups := map[string][]row{}
	for _, sub := range root.Commands() {
		if !listed(sub) || helpBlock(sub) != blockPeople {
			continue
		}
		phrase, ok := helpPhrase(sub)
		if !ok {
			phrase = sub.Short
		}
		groups[sub.GroupID] = append(groups[sub.GroupID], row{sub.Name(), phrase})
	}
	var flags []row
	for _, name := range rootFlagNames(root) {
		label := "--" + name
		if fl := root.LocalFlags().Lookup(name); fl.Shorthand != "" {
			label = "-" + fl.Shorthand + ", " + label
		}
		phrase, ok := rootFlagPhrases[name]
		if !ok {
			phrase = root.LocalFlags().Lookup(name).Usage
		}
		flags = append(flags, row{label, phrase})
	}
	// One name column for the verbs and the flags, so every phrase starts in
	// the same column.
	col := 0
	for _, rows := range groups {
		for _, r := range rows {
			col = max(col, textwidth.Columns(r.name))
		}
	}
	for _, r := range flags {
		col = max(col, textwidth.Columns(r.name))
	}
	const indent = "    "
	entry := func(r row) string {
		lead := indent + fmt.Sprintf("%-*s", col, r.name) + "  "
		return lead + fit(r.phrase, width-textwidth.Columns(lead))
	}
	heading := func(s string) string { return "  " + paint(term.RoleTitle, s) }

	var out []string
	out = append(out, summary.Render(summary.Model{Title: summary.Title{Name: root.Name(), Mode: "help"}}, f)...)
	if about, _, _ := strings.Cut(strings.TrimSpace(root.Long), "\n"); about != "" {
		out = append(out, "  "+fit(about, width-2), "")
	}
	out = append(out, heading("Usage"),
		indent+root.UseLine(),
		indent+root.CommandPath()+" <verb> [flags]",
		"")
	for _, g := range helpPeopleGroups {
		rows := groups[g.ID]
		if len(rows) == 0 {
			continue
		}
		out = append(out, heading(strings.TrimSuffix(g.Title, ":")))
		for _, r := range rows {
			out = append(out, entry(r))
		}
		out = append(out, "")
	}
	if len(flags) > 0 {
		out = append(out, heading("Flags"))
		for _, r := range flags {
			out = append(out, entry(r))
		}
		out = append(out, "")
	}
	// The leads' commands sit in the phrases' column; a command is drawn
	// whole, since one cut short does not run.
	for _, l := range rootHelpLeads {
		out = append(out, "  "+fmt.Sprintf("%-*s", col+len(indent)-2, l.label)+"  "+paint(term.RoleCommand, l.command))
	}
	for _, l := range out {
		fmt.Fprintln(w, l)
	}
}

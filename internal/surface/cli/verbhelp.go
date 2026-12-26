package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/textwidth"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// verbhelp.go — a verb's own `abcd <verb> --help` (and `abcd help <verb>`) in
// the CLI output style the root help keeps (roothelp.go): the title block
// (`abcd <path>` and a grey `help`), one short phrase on what the command does,
// its usage, its sub-commands with a phrase each, its flags with a short
// phrase each, and one Run line naming `abcd explain <path>`, which carries
// the command's whole sentence, its long help and every flag's whole help.
// No line runs past verbHelpWidth columns, nor past a narrower window: a
// phrase is cut at a word with an ellipsis and a usage line is broken at its
// bracketed groups, never wrapped by a terminal.

// verbHelpWidth is the widest a verb's help is drawn, whatever the window.
const verbHelpWidth = 80

// verbHelpNameCap is the widest the name column grows; a longer flag or
// sub-command name pushes only its own phrase along.
const verbHelpNameCap = 28

// commonFlagPhrases is the short phrase of each flag nearly every command
// takes, the same phrase the root help gives it (rootFlagPhrases).
var commonFlagPhrases = map[string]string{
	"help":     rootFlagPhrases["help"],
	"json":     rootFlagPhrases["json"],
	"no-color": rootFlagPhrases["no-color"],
}

// verbPhrase is the one line a command's help opens with: the manifest's
// phrase where it declares one, else the command's sentence up to its colon
// (what it does, without what it writes or refuses).
func verbPhrase(cmd *cobra.Command) string {
	if p, ok := helpPhrase(cmd); ok {
		return p
	}
	s := strings.TrimSpace(cmd.Short)
	if before, _, ok := strings.Cut(s, ":"); ok {
		s = before
	}
	return strings.TrimSuffix(s, ".")
}

// personFlagPhrases are the hand-written phrases of the flags whose usage
// says who may use them or what risk they take past its first clause, keyed
// "<command path> --<flag>": the first-clause cut would drop exactly that.
// TestPersonFlagPhrasesNameRealFlags holds every key to a flag of the tree.
var personFlagPhrases = map[string]string{
	"abcd build --take-over":         "Move your own reservation here; never another person's",
	"abcd decide --reviewed":         "Mark a decision reviewed; the person's own act",
	"abcd decide --keep":             "With --reviewed, keep the earlier rule; the person's own act",
	"abcd drain --take-over":         "Move your own reservations here; never another person's",
	"abcd embargo close --approve":   "The text's digest; the person's yes, bar what auto grants",
	"abcd embargo publish --approve": "The plan's digest; the person's yes, bar what auto grants",
	"abcd land --approve":            "Record the facilitator's approval; the person's own act",
	"abcd launch ship --allow-dirty": "Cut from an uncommitted tree, waiving that gate alone",
	"abcd update news --seen":        "Record that the person read the news; only once shown",
}

// flagPhrase is a flag's short phrase on the command at path: the common one,
// a hand-written one (personFlagPhrases), else the first clause of its usage,
// cut at the first "; ", " (", ": " or " — ", its first letter capitalised. A
// cut that would leave one word ("refuse (exit 1) unless…", "remove: the ids
// to drop…") reads past that separator instead.
func flagPhrase(path string, f *pflag.Flag) string {
	if p, ok := commonFlagPhrases[f.Name]; ok {
		return p
	}
	if p, ok := personFlagPhrases[path+" --"+f.Name]; ok {
		return p
	}
	s := strings.TrimSpace(f.Usage)
	// "with --restart: the line…" names when the flag applies; the phrase
	// is what follows.
	if lead, rest, ok := strings.Cut(s, ": "); ok && strings.HasPrefix(lead, "with ") && rest != "" {
		s = rest
	}
	for _, sep := range []string{"; ", " (", ": ", " — "} {
		i := strings.Index(s, sep)
		if i <= 0 {
			continue
		}
		if !strings.Contains(s[:i], " ") {
			switch sep {
			case " (":
				if j := strings.Index(s[i:], ") "); j > 0 {
					s = s[:i] + " " + s[i+j+2:]
					continue
				}
			case ": ":
				s = s[:i] + " " + s[i+2:]
				continue
			}
		}
		s = s[:i]
	}
	s = strings.TrimRight(s, ".,;:")
	if s == "" {
		return ""
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

// fitAtWord is s within limit columns: whole when it fits, else cut at the
// last word that leaves room for the ellipsis, or cut mid-word when no word
// does.
func fitAtWord(s string, limit int, ellipsis string) string {
	if limit <= 0 {
		return ""
	}
	if textwidth.Columns(s) <= limit {
		return s
	}
	room := limit - textwidth.Columns(ellipsis)
	out := ""
	for _, w := range strings.Fields(s) {
		next := w
		if out != "" {
			next = out + " " + w
		}
		if textwidth.Columns(next) > room {
			break
		}
		out = next
	}
	if out == "" {
		return textwidth.Fit(s, limit, ellipsis)
	}
	return strings.TrimRight(out, ",;:") + ellipsis
}

// usageGroups splits a usage line at its spaces outside brackets, so each
// piece is a word or one whole bracketed group.
func usageGroups(s string) []string {
	var out []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '[', '<', '(', '{':
			depth++
		case ']', '>', ')', '}':
			depth--
		case ' ':
			if depth == 0 {
				if i > start {
					out = append(out, s[start:i])
				}
				start = i + 1
			}
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// usageLines lays a usage line out within width: whole when it fits, else
// broken between its groups onto continuation lines indented under the
// command's first operand, and a group too wide alone broken at its spaces.
func usageLines(use, lead string, width int) []string {
	if textwidth.Columns(lead+use) <= width {
		return []string{lead + use}
	}
	hang := lead + "  "
	var out []string
	line := lead
	add := func(piece string) {
		switch {
		case line == lead || line == hang:
			line += piece
		case textwidth.Columns(line)+1+textwidth.Columns(piece) <= width:
			line += " " + piece
		default:
			out = append(out, line)
			line = hang + piece
		}
	}
	for _, g := range usageGroups(use) {
		if textwidth.Columns(hang+g) <= width {
			add(g)
			continue
		}
		for _, w := range strings.Fields(g) {
			add(w)
		}
	}
	return append(out, line)
}

// renderPlainVerbHelp writes cmd's own help in frame f.
func renderPlainVerbHelp(w io.Writer, cmd *cobra.Command, f summary.Frame) {
	width := verbHelpWidth
	if f.Width > 0 {
		width = min(f.Width, verbHelpWidth)
	}
	ellipsis := "…"
	if f.ASCII {
		ellipsis = "..."
	}
	paint := f.Mode.Paint
	type row struct{ name, phrase string }

	var subs []row
	for _, sub := range cmd.Commands() {
		if sub.IsAvailableCommand() {
			subs = append(subs, row{sub.Name(), verbPhrase(sub)})
		}
	}
	var flags []row
	addFlags := func(set *pflag.FlagSet) {
		set.VisitAll(func(fl *pflag.Flag) {
			if fl.Hidden {
				return
			}
			label := "--" + fl.Name
			if fl.Shorthand != "" {
				label = "-" + fl.Shorthand + ", " + label
			}
			flags = append(flags, row{label, flagPhrase(cmd.CommandPath(), fl)})
		})
	}
	addFlags(cmd.LocalFlags())
	addFlags(cmd.InheritedFlags())

	col := 0
	for _, r := range append(append([]row(nil), subs...), flags...) {
		if n := textwidth.Columns(r.name); n <= verbHelpNameCap {
			col = max(col, n)
		}
	}
	const indent = "    "
	entry := func(r row) string {
		lead := indent + fmt.Sprintf("%-*s", col, r.name) + "  "
		if textwidth.Columns(lead) > width {
			return textwidth.Fit(indent+r.name, width, ellipsis)
		}
		return lead + fitAtWord(r.phrase, width-textwidth.Columns(lead), ellipsis)
	}
	heading := func(s string) string { return "  " + paint(term.RoleTitle, s) }

	out := summary.Render(summary.Model{Title: summary.Title{Name: cmd.CommandPath(), Mode: "help"}}, f)
	if p := verbPhrase(cmd); p != "" {
		out = append(out, "  "+fitAtWord(p, width-2, ellipsis), "")
	}
	if cmd.Runnable() || cmd.HasAvailableSubCommands() {
		out = append(out, heading("Usage"))
		if cmd.Runnable() {
			out = append(out, usageLines(cmd.UseLine(), indent, width)...)
		}
		if cmd.HasAvailableSubCommands() {
			out = append(out, usageLines(cmd.CommandPath()+" <command> [flags]", indent, width)...)
		}
		out = append(out, "")
	}
	if len(subs) > 0 {
		out = append(out, heading("Commands"))
		for _, r := range subs {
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
	// cobra's own help and completion verbs have no facts for explain to
	// answer from, so their help ends at the flags.
	words := strings.Fields(cmd.CommandPath())[1:]
	if words[0] != "help" && words[0] != "completion" {
		out = append(out, "  "+paint(term.RoleTitle, "Run")+" "+paint(term.RoleCommand, "abcd explain "+strings.Join(words, " ")))
	} else if len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	for _, l := range out {
		fmt.Fprintln(w, l)
	}
}

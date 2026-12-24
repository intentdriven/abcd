package board

import (
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// InUse is the copy of abcd answering, as the board draws it near its top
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
	// Behind is the warning when they differ, the copy behind in plain words
	// ("User-scope plugin behind: v0.18.1"); Context names each copy behind
	// when there are several; Step is the one command that levels every
	// copy; Notes are the lines under it (dcn-2612071545079102). With Behind
	// empty, a difference is drawn as "Plugin copies differ" and abcd update.
	Behind  string   `json:"behind,omitempty"`
	Context []string `json:"context,omitempty"`
	Step    string   `json:"step,omitempty"`
	Notes   []string `json:"notes,omitempty"`
	// Held is the release the copies behind wait for, set while abcd update
	// holds it for its plugin catalogue: Step is then empty, and Notes say so.
	Held *copies.Held `json:"held,omitempty"`
	// Gaps are host commands that remove a copy abcd does not keep.
	Gaps []string `json:"gaps,omitempty"`
}

// inUseMeasure is the approved CLI style's measure for these lines.
const inUseMeasure = 52

// greySGR is the grey of a context sub-line, the sixteen-colour bright black.
const greySGR = 90

// differLines is the differing copies' warning, its context, its step and
// its notes, with the warning as it stood when no notice was set.
func (u *InUse) differLines() (lead string, context []string, step string, notes []string) {
	if u.Behind == "" {
		return "Plugin copies differ", nil, "abcd update", nil
	}
	return u.Behind, u.Context, u.Step, u.Notes
}

// inUseLines draws the copy in use: one fact line, then for differing copies
// the warning naming the copy behind, the one command that levels them and
// its notes in grey, then each gap and its command. Every line is laid at indent, which nests them under the
// facilitator's heading as its rows are, in either form; text lines are
// fitted to 52 columns with that indent, and markdown is whole.
func inUseLines(u *InUse, f Frame, indent string) []string {
	if u == nil || u.Version == "" {
		return nil
	}
	sym := symbolsFor(f)
	fact := termsafe.Sanitize("abcd " + u.Version + " · " + u.What)
	if f.ASCII && f.Form == Text {
		fact = termsafe.Sanitize("abcd " + u.Version + " - " + u.What)
	}
	if f.Form == Markdown {
		out := []string{indent + "- " + termsafe.Sanitize("abcd "+u.Version+" ("+u.What+")")}
		if u.Differ {
			lead, context, step, notes := u.differLines()
			out = append(out, indent+"- ! "+termsafe.Sanitize(lead))
			for _, c := range context {
				out = append(out, indent+"  - "+termsafe.Sanitize(c))
			}
			if step != "" {
				out = append(out, indent+"  - `"+termsafe.Sanitize(step)+"`")
			}
			for _, n := range notes {
				out = append(out, indent+"  - "+termsafe.Sanitize(n))
			}
		}
		for _, g := range u.Gaps {
			out = append(out, indent+"- ! A second plugin copy: remove it with `"+termsafe.Sanitize(g)+"`")
		}
		return out
	}
	n := len(indent)
	fit := func(s string, more int) string { return textwidth.Fit(s, inUseMeasure-n-more, sym.ellipsis) }
	out := []string{indent + fit(fact, 0)}
	if u.Differ {
		lead, context, step, notes := u.differLines()
		out = append(out, indent+"! "+fit(termsafe.Sanitize(lead), 2))
		for _, c := range context {
			out = append(out, indent+"  "+sgr(f, greySGR, fit(termsafe.Sanitize(c), 2)))
		}
		if step != "" {
			// The step is a command: whole on its grey line.
			out = append(out, indent+"  "+sgr(f, greySGR, termsafe.Sanitize(step)))
		}
		for _, n := range notes {
			out = append(out, indent+"  "+sgr(f, greySGR, fit(termsafe.Sanitize(n), 2)))
		}
	}
	for _, g := range u.Gaps {
		out = append(out, indent+"! A second plugin copy")
		// A command is never cut or broken: it stands whole on its grey line,
		// past the measure if it must, so it can be copied in one.
		out = append(out, indent+"  "+sgr(f, greySGR, termsafe.Sanitize(g)))
	}
	return out
}

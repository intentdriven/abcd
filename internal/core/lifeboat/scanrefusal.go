package lifeboat

import (
	"fmt"
	"slices"
	"strings"
)

// MaxListedMatches is how many matches a refusal names; its total counts all.
const MaxListedMatches = 50

// ScanMatch is one hard-fail finding of the secret scan: where it is and what
// kind it is, never the text that matched.
type ScanMatch struct {
	// Path is the source file a verbatim copy was read from, and otherwise the
	// lifeboat path of what would be written.
	Path string `json:"path"`
	Line int    `json:"line,omitempty"`
	Kind string `json:"kind"`
	// InName says the match is in the file's name, which Path shows with the
	// matched text masked, and then there is no line.
	InName bool `json:"in_name,omitempty"`
	// Unmarked says the line is counted without the abcd marker block the pack
	// strips from a copy.
	Unmarked bool `json:"line_without_marker_block,omitempty"`
}

// MatchError is the refusal a SecretScan returns for hard-fail findings.
type MatchError struct {
	Total   int
	Matches []ScanMatch // the first MaxListedMatches
	// Composed says that at least one match, listed or not, is in text the pack
	// composes, which no file of the source holds as written.
	Composed bool
	// Named says that at least one match is in a file's name.
	Named bool
	// Matched is the text of every match, held only to keep it out of the paths
	// a message shows.
	Matched []string
}

// MaskMatched replaces each matched text in s, the longest first, so that one
// match beginning another leaves no part of it.
func MaskMatched(s string, matched []string) string {
	longest := slices.Clone(matched)
	slices.SortStableFunc(longest, func(a, b string) int { return len(b) - len(a) })
	for _, m := range longest {
		if m != "" {
			s = strings.ReplaceAll(s, m, "***")
		}
	}
	return s
}

func (e *MatchError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d hard-fail secret(s) in planned content; each is named by file, line and kind, and the matched text is not shown", e.Total)
	e.list(&b)
	b.WriteString("\n" + e.Advice())
	return b.String()
}

// Advice is what a person does about the matches, said alike by the pack's
// refusal and the plan.
func (e *MatchError) Advice() string {
	advice := "Fix each at its source, never in the lifeboat."
	if e.Composed {
		advice += " A match under brief/, graveyard/, coverage.* or rescue/spine.md is in text the pack composes: fix the record it quotes." +
			" A branch name there is one of this checkout's local branches: rename or delete the branch, or pack from a fresh clone, which carries only the branch it checks out." +
			" A commit subject or a path there comes from git history, which abcd does not rewrite."
	}
	if e.Named {
		advice += " A match in a file's name is shown masked: rename the file, with the slug inside it and the links to it, to a name without that text."
	}
	return advice
}

func (e *MatchError) list(b *strings.Builder) {
	for _, m := range e.Matches {
		switch {
		case m.InName:
			fmt.Fprintf(b, "\n  %s (%s, in the file's name)", sanitize(m.Path), sanitize(m.Kind))
		case m.Unmarked:
			fmt.Fprintf(b, "\n  %s:%d (%s; the line is counted without abcd's marker block)", sanitize(m.Path), m.Line, sanitize(m.Kind))
		default:
			fmt.Fprintf(b, "\n  %s:%d (%s)", sanitize(m.Path), m.Line, sanitize(m.Kind))
		}
	}
	if more := e.Total - len(e.Matches); more > 0 {
		fmt.Fprintf(b, "\n  and %d more", more)
	}
}

// ComposedPath reports whether a lifeboat path holds text the pack composes,
// rather than a copy of a source file.
func ComposedPath(p string) bool {
	return strings.HasPrefix(p, "brief/") || strings.HasPrefix(p, "coverage.") ||
		strings.HasPrefix(p, "graveyard/archaeology") || strings.HasPrefix(p, "graveyard/abandoned") ||
		p == "rescue/spine.md" || p == ProvenanceName
}

// PlanScan is what `disembark plan` says of the scan pack would run.
type PlanScan struct {
	// Ran is false when the planned bytes were not scanned; Reason says why.
	Ran     bool        `json:"ran"`
	Reason  string      `json:"reason,omitempty"`
	Total   int         `json:"total"`
	Matches []ScanMatch `json:"matches,omitempty"`
	// Advice is what to do about the matches, as the pack's refusal says it.
	Advice string `json:"advice,omitempty"`
	// Matched is the text to mask in the plan's own paths, never printed.
	Matched []string `json:"-"`
}

// Render is the plan's closing lines on the scan.
func (s PlanScan) Render() string {
	switch {
	case !s.Ran:
		return fmt.Sprintf("\nsecret scan: did not run, so this plan does not say whether pack would refuse: %s\n", sanitize(s.Reason))
	case s.Total == 0:
		return "\nsecret scan: nothing the pack would refuse\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\nsecret scan: pack would refuse, on %d hard-fail finding(s):", s.Total)
	(&MatchError{Total: s.Total, Matches: s.Matches}).list(&b)
	b.WriteString("\n" + s.Advice + "\n")
	return b.String()
}

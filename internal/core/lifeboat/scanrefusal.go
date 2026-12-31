package lifeboat

import (
	"fmt"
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
	Line int    `json:"line"`
	Kind string `json:"kind"`
}

// MatchError is the refusal a SecretScan returns for hard-fail findings.
type MatchError struct {
	Total   int
	Matches []ScanMatch // the first MaxListedMatches
	// Composed says that at least one match, listed or not, is in text the pack
	// composes, which no file of the source holds as written.
	Composed bool
}

func (e *MatchError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d hard-fail secret(s) in planned content; each is named by file, line and kind, and the matched text is not shown", e.Total)
	e.list(&b)
	b.WriteString("\nFix each at its source, never in the lifeboat.")
	if e.Composed {
		b.WriteString(" A match under brief/, graveyard/, coverage.* or rescue/spine.md is in text the pack composes: fix the record it quotes." +
			" A branch name there is one of this checkout's local branches: rename or delete the branch, or pack from a fresh clone, which carries only the branch it checks out." +
			" A commit subject or a path there comes from git history, which abcd does not rewrite.")
	}
	return b.String()
}

func (e *MatchError) list(b *strings.Builder) {
	for _, m := range e.Matches {
		fmt.Fprintf(b, "\n  %s:%d (%s)", sanitize(m.Path), m.Line, sanitize(m.Kind))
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
	b.WriteString("\n")
	return b.String()
}

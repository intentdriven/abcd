package cli

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/reading"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// readingSummary is bare `abcd reading` in the summary layout: the
// assembler's version and schema as the title's mode, without the charter's
// hash (--json's assembler_version carries it whole); a warning naming each
// interrupted ingest and each leftover stage, the two told apart, since one
// is rolled back and the other is not; then the table's rows, the
// definitions that resolved and the runs staged, each one number. The
// definitions, the staged runs and the positions by name are --json's: the
// verb takes no operand (TestNoOperatorSurfaceSetsARegime), so no --list.
func readingSummary(s reading.Status) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd reading", Mode: readingMode(s)}}
	m.Warnings = readingWarnings(s)
	m.Facts = []summary.Fact{
		{Count: s.IncludeRows, Noun: nounFor(s.IncludeRows, "include row", "include rows"), Sub: "across " + countOf(len(s.Positions), "position")},
		{Count: s.ExclusionRows, Noun: nounFor(s.ExclusionRows, "exclusion row", "exclusion rows"), Sub: "a manifest carries its position's"},
		{Count: len(s.Definitions), Noun: nounFor(len(s.Definitions), "definition", "definitions"), Sub: "resolved under " + reading.DefinitionsDir + "/"},
		{Count: len(s.StagedRuns), Noun: nounFor(len(s.StagedRuns), "run staged", "runs staged"), Sub: "awaiting a reading"},
	}
	m.Body = []summary.Line{{Lead: "Charter", Text: termsafe.Sanitize(s.CharterPath), Whole: true}}
	switch {
	case len(s.StagedRuns) > 0:
		m.Run.Command = "abcd reading ingest --reading-json <file>"
	default:
		m.Run.Command = "abcd explain reading assemble"
	}
	return m
}

// readingMode is the title's grey mode: the assembler's version before the
// charter's hash, and the schema.
func readingMode(s reading.Status) string {
	version, _, _ := strings.Cut(s.AssemblerVersion, "+")
	return "assembler " + termsafe.Sanitize(version) + " · schema " + summary.Count(s.SchemaVersion)
}

// readingWarnings names each run an operator has to hear about: an
// interrupted ingest, whose records sit in the ledger with no commit marker
// and are rolled back by the next ingest that validates, and a leftover
// stage, a run that committed whose stage alone the next ingest clears.
func readingWarnings(s reading.Status) []summary.Warning {
	var ws []summary.Warning
	for _, id := range s.OrphanedIngests {
		ws = append(ws, summary.Warning{Text: "interrupted: " + termsafe.Sanitize(id), Sub: "no commit marker; next ingest rolls it back"})
	}
	for _, id := range s.LeftoverStages {
		ws = append(ws, summary.Warning{Text: "leftover stage: " + termsafe.Sanitize(id), Sub: "committed; next ingest clears the stage"})
	}
	return ws
}

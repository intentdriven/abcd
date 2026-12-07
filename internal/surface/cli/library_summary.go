package cli

import (
	"strings"

	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// librarySummary is bare `abcd library` in the summary layout: a warning for
// each thing to act on (a store that cannot be read, a corpus with a remote,
// a corpus problem, memory drift, a contradiction, a quotation budget
// overrun), then the corpus's sources by class and its ledger lines, and the
// memory store's pages by class, each one number. The ledgers by
// repository, the problems by key, the last ingest, the contradictions and
// the quotation-budget headroom are behind --list. A class label or a line
// read from the store is the repository's text, sanitised.
func librarySummary(st libraryStatus) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd library"}, Warnings: libraryWarnings(st, "abcd library --list")}
	if c := st.Corpus; c != nil {
		m.Facts = append(m.Facts, summary.Fact{Count: c.Confidential + c.Public, Noun: nounFor(c.Confidential+c.Public, "source", "sources"),
			Groups: largestFirst([]summary.Group{{Label: "Confidential", Count: c.Confidential}, {Label: "Public", Count: c.Public}})})
		lines := 0
		for _, l := range c.Ledgers {
			lines += l.Lines
		}
		m.Facts = append(m.Facts, summary.Fact{Count: lines, Noun: nounFor(lines, "ledger line", "ledger lines"),
			Sub: "across " + summary.Count(len(c.Ledgers)) + " " + nounFor(len(c.Ledgers), "repository", "repositories")})
	}
	if ms := st.Memory; ms != nil {
		var groups []summary.Group
		for _, c := range ms.ByClass {
			groups = append(groups, summary.Group{Label: termsafe.Sanitize(c.Class), Count: c.Count})
		}
		m.Facts = append(m.Facts, summary.Fact{Count: ms.Pages, Noun: nounFor(ms.Pages, "memory page", "memory pages"), Groups: groups})
	}
	m.Run.Command = "abcd library --list"
	return m
}

// largestFirst is groups sorted by count, largest first, ties in their order.
func largestFirst(gs []summary.Group) []summary.Group {
	if len(gs) == 2 && gs[1].Count > gs[0].Count {
		gs[0], gs[1] = gs[1], gs[0]
	}
	return gs
}

// libraryWarnings is one short warning per thing the reader acts on, each
// with the command that clears it beneath, or list, the command that shows
// it, when set.
func libraryWarnings(st libraryStatus, list string) []summary.Warning {
	var ws []summary.Warning
	if st.Corpus == nil {
		ws = append(ws, libraryNoteWarning("Sources corpus", st.CorpusNote))
	}
	if st.Memory == nil {
		ws = append(ws, libraryNoteWarning("Memory store", st.MemoryNote))
	}
	if c := st.Corpus; c != nil {
		if c.Remotes > 0 {
			ws = append(ws, summary.Warning{Text: "The corpus has a remote; remove it", Sub: "documents never leave this machine"})
		}
		if n := len(c.Problems); n > 0 {
			ws = append(ws, summary.Warning{Text: countOf(n, "corpus problem"), Sub: list})
		}
	}
	if ms := st.Memory; ms != nil {
		for _, d := range ms.Drift {
			text, cmd := libraryDrift(d)
			ws = append(ws, summary.Warning{Text: text, Sub: cmd})
		}
		if n := len(ms.Contradictions); n > 0 {
			ws = append(ws, summary.Warning{Text: countOf(n, "contradiction"), Sub: list})
		}
		for _, h := range ms.Headroom {
			if strings.Contains(h, "over by") {
				ws = append(ws, summary.Warning{Text: "Quotation budget over", Sub: list})
				break
			}
		}
	}
	return ws
}

// libraryNoteWarning is a store that could not be read: the store named,
// absent or unreadable, the note's reason beneath it, and, where the note
// names the command that creates the store, that command in the reason's
// place.
func libraryNoteWarning(store, note string) summary.Warning {
	if strings.Contains(note, "`abcd library init`") {
		return summary.Warning{Text: store + ": none", Sub: "abcd library init"}
	}
	_, why, ok := strings.Cut(note, ": ")
	if !ok {
		why = note
	}
	text := store + " unreadable"
	if strings.HasPrefix(note, "no ") {
		text = store + ": none here"
	}
	return summary.Warning{Text: text, Sub: termsafe.Sanitize(why)}
}

// libraryDrift splits one of the memory store's drift sentences ("the index
// is stale — run `abcd library ingest` to rebuild it") into the few words a
// warning says and the command that heals it; a sentence of another shape is
// said whole. --json carries the sentence.
func libraryDrift(line string) (text, cmd string) {
	const lead = " — run "
	at := strings.Index(line, lead)
	if at <= 0 {
		return termsafe.Sanitize(line), ""
	}
	span, ok := termsafe.PairCodeSpan(line, at+len(lead))
	if !ok {
		return termsafe.Sanitize(line), ""
	}
	what := strings.TrimPrefix(line[:at], "the ")
	if what == "" {
		return termsafe.Sanitize(line), ""
	}
	return termsafe.Sanitize(strings.ToUpper(what[:1]) + what[1:]), termsafe.Sanitize(span.Raw(line))
}

// libraryRowsSummary is `abcd library --list`: the warnings, one row per
// corpus ledger and per corpus problem, then the corpus's directory and the
// memory store's classes, last ingest, contradictions and quotation-budget
// headroom.
func libraryRowsSummary(st libraryStatus) summary.Model {
	safe := termsafe.Sanitize
	m := summary.Model{Title: summary.Title{Name: "abcd library", Mode: "list"}, Warnings: libraryWarnings(st, "")}
	if st.Corpus == nil {
		m.Body = append(m.Body, summary.Line{Lead: "corpus", Text: safe(st.CorpusNote)})
	}
	if c := st.Corpus; c != nil {
		for _, l := range c.Ledgers {
			m.Rows = append(m.Rows, summary.Row{ID: safe(l.Repo), Kind: "ledger", Text: countOf(l.Lines, "line")})
		}
		for _, p := range c.Problems {
			m.Rows = append(m.Rows, summary.Row{ID: safe(p.Key), Kind: "problem", Text: safe(p.Reason)})
		}
		m.Body = append(m.Body, summary.Line{Lead: "corpus", Text: safe(c.Dir), Whole: true})
	}
	if st.Memory == nil {
		m.Body = append(m.Body, summary.Line{Lead: "memory", Text: safe(st.MemoryNote)})
	}
	if ms := st.Memory; ms != nil {
		for _, c := range ms.ByClass {
			m.Body = append(m.Body, summary.Line{Lead: safe(c.Class), Text: countOf(c.Count, "page")})
		}
		if ms.LastIngest != "" {
			m.Body = append(m.Body, summary.Line{Lead: "last ingest", Text: safe(ms.LastIngest)})
		}
		for _, c := range ms.Contradictions {
			m.Body = append(m.Body, summary.Line{Lead: "contradiction", Text: safe(strings.TrimPrefix(c, "- "))})
		}
		for _, h := range ms.Headroom {
			if row, ok := libraryHeadroomRow(h); ok {
				m.Rows = append(m.Rows, row)
				continue
			}
			m.Body = append(m.Body, libraryHeadroomLine(h))
		}
	}
	return m
}

// libraryHeadroomHeader opens the memory store's quotation-budget lines.
const libraryHeadroomHeader = "Quotation-budget headroom:"

// libraryHeadroomRow is one source's quotation-budget headroom as a row: its
// key, and the headroom ("warn +5%, block +10%"); false for the header line.
func libraryHeadroomRow(h string) (summary.Row, bool) {
	h = strings.TrimSpace(h)
	if strings.HasPrefix(h, libraryHeadroomHeader) {
		return summary.Row{}, false
	}
	key, rest, ok := strings.Cut(h, ": ")
	if !ok {
		return summary.Row{}, false
	}
	return summary.Row{ID: termsafe.Sanitize(key), Kind: "headroom", Text: termsafe.Sanitize(rest)}, true
}

// libraryHeadroomLine is the quotation-budget header as a body line: its
// state ("coverage index stale") with the command that heals it beneath.
func libraryHeadroomLine(h string) summary.Line {
	h = strings.TrimSpace(h)
	if rest, ok := strings.CutPrefix(h, libraryHeadroomHeader); ok {
		rest = strings.TrimSpace(rest)
		if rest == "" {
			return summary.Line{Text: "Quotation-budget headroom"}
		}
		text, cmd := libraryDrift(rest)
		return summary.Line{Lead: "headroom", Text: text, Sub: cmd}
	}
	return summary.Line{Text: termsafe.Sanitize(h)}
}

package cli

// banlist_summary.go draws `abcd banlist` as a summary (the CLI output style
// of 4 Dec 2026): bare, the layers' entries counted, the private layer's
// faults as short warnings and its reach as one; `abcd banlist list` and its
// --private and --public, each layer's store and its entries, the private
// ones by key and line only. No private pattern is ever drawn: the model is
// built from keys and line numbers, which is all the private report carries.
// --json is each report, unchanged.

import (
	"github.com/intentdriven/abcd/internal/core/banlist"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// banlistLayers is what a banlist summary draws: the private layer when
// Private is set (and the layer a linked worktree inherits, when there is
// one), the public layer when Public is set.
type banlistLayers struct {
	Private   *banlist.PrivateReport
	Inherited *banlist.InheritedReport
	Public    *banlist.PublicReport
}

// banlistReach is the private layer's reach (banlist.PrivateReachNote) in a
// few words: CI cannot enforce it, and a hook covers only the commits git
// runs one for, on the machines that opted in.
var banlistReach = summary.Warning{Text: "CI cannot enforce the private layer", Sub: "only hooked commits on opted-in machines"}

// banlistLines is a count of store lines as a warning's opening words, or,
// listing, the one line's number: "2 private lines" or "Private line 3".
func banlistLines(layer string, lines []int, listing bool, i int) string {
	if listing {
		return capitalise(layer) + " line " + summary.Count(lines[i])
	}
	return summary.Count(len(lines)) + " " + layer + " " + nounFor(len(lines), "line", "lines")
}

// capitalise is s with its first byte upper-cased, for an ASCII word.
func capitalise(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}

// banlistLineWarnings is one warning per store line the guard cannot use or
// may read differently from how it was written: counted bare, one per line
// listing, so the line numbers are behind `list`.
func banlistLineWarnings(layer string, malformed, inert []int, listing bool, blockedSub, inertSub string) []summary.Warning {
	var out []summary.Warning
	add := func(lines []int, verbOne, verbMany, sub string) {
		if len(lines) == 0 {
			return
		}
		n := 1
		if listing {
			n = len(lines)
		}
		for i := range n {
			verb := verbMany
			if listing || len(lines) == 1 {
				verb = verbOne
			}
			out = append(out, summary.Warning{Text: banlistLines(layer, lines, listing, i) + " " + verb, Sub: sub})
		}
	}
	add(malformed, "blocks every commit", "block every commit", blockedSub)
	add(inert, "may match differently", "may match differently", inertSub)
	return out
}

// banlistWarnings is every fault of the layers drawn, worst first, then the
// private layer's reach, which is always said where that layer is drawn.
func banlistWarnings(l banlistLayers, listing bool) []summary.Warning {
	var out []summary.Warning
	fix := "abcd banlist list --private"
	if listing {
		fix = ""
	}
	if p := l.Private; p != nil {
		out = append(out, banlistLineWarnings("private", p.Malformed, nil, listing, fix, "")...)
	}
	if h := l.Inherited; h != nil {
		out = append(out, banlistLineWarnings("inherited", h.Private.Malformed, nil, listing, "fix it in the primary checkout", "")...)
	}
	if p := l.Private; p != nil {
		switch {
		case !p.Present:
			out = append(out, summary.Warning{Text: "Private layer inactive", Sub: "nothing is checked on this machine"})
		default:
			if p.NotIgnored {
				out = append(out, summary.Warning{Text: "Private store not gitignored", Sub: banlist.PrivateDirRelPath + "/ belongs in .gitignore"})
			}
			if p.IgnoreUnanswerable {
				out = append(out, summary.Warning{Text: "Git cannot say the store is ignored", Sub: "restore git's answer before relying on it"})
			}
			if !p.Keyed && len(p.Entries) > 0 {
				out = append(out, summary.Warning{Text: "Private store in legacy format", Sub: "add and remove refuse until migrated"})
			}
		}
		out = append(out, banlistLineWarnings("private", nil, p.Inert, listing, "", fix)...)
	}
	if h := l.Inherited; h != nil {
		out = append(out, banlistLineWarnings("inherited", nil, h.Private.Inert, listing, "", "check it against the guard's grep")...)
	}
	if l.Private != nil {
		out = append(out, banlistReach)
	}
	return out
}

// banlistSummary is bare `abcd banlist`: the private keys, the inherited
// ones in a linked worktree, and the public entries by severity, counted.
func banlistSummary(rep banlist.Report) summary.Model {
	l := banlistLayers{Private: &rep.Private, Inherited: rep.Inherited, Public: &rep.Public}
	m := summary.Model{Title: summary.Title{Name: "abcd banlist"}, Warnings: banlistWarnings(l, false)}
	n := len(rep.Private.Entries)
	m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: nounFor(n, "private key", "private keys")})
	if h := rep.Inherited; h != nil {
		n := len(h.Private.Entries)
		m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: nounFor(n, "inherited key", "inherited keys"), Sub: "from the primary checkout"})
	}
	n = len(rep.Public.Entries)
	pub := summary.Fact{Count: n, Noun: nounFor(n, "public entry", "public entries"), Sub: "enforced in CI"}
	if !rep.Public.Present {
		pub.Sub = "no docs-lint config"
	}
	var order []string
	bySeverity := map[string]int{}
	for _, e := range rep.Public.Entries {
		sev := termsafe.Sanitize(e.Severity)
		if bySeverity[sev] == 0 {
			order = append(order, sev)
		}
		bySeverity[sev]++
	}
	for _, sev := range order {
		pub.Groups = append(pub.Groups, summary.Group{Label: capitalise(sev), Count: bySeverity[sev]})
	}
	pub.Groups = largestFirst(pub.Groups)
	m.Facts = append(m.Facts, pub)
	m.Run.Command = "abcd banlist list"
	return m
}

// banlistRowsSummary is `abcd banlist list`, scoped by mode ("list",
// "private" or "public") to the layers l carries: each layer's store whole,
// then its entries, a private one as its key and its line, a public one as
// its id, severity and owner with its pattern whole beneath, since committed
// config is reviewable config. The inherited store is named relative to the
// primary checkout, and that checkout is not named at all: its directory name
// is often the very string its own store bans (a project codename is the
// commonest entry there is), and no pattern value may reach output.
func banlistRowsSummary(l banlistLayers, mode string) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd banlist", Mode: mode}, Warnings: banlistWarnings(l, true)}
	section := func(lines ...summary.Line) {
		if len(m.Body) > 0 {
			m.Body = append(m.Body, summary.Line{})
		}
		m.Body = append(m.Body, lines...)
	}
	keys := func(es []banlist.Entry) []summary.Line {
		if len(es) == 0 {
			return []summary.Line{{Text: "No entries"}}
		}
		var out []summary.Line
		for _, e := range es {
			out = append(out, summary.Line{Lead: termsafe.Sanitize(e.Key), Text: "line " + summary.Count(e.Line)})
		}
		return out
	}
	if p := l.Private; p != nil {
		section(append([]summary.Line{{Lead: "Private", Text: p.Path, Whole: true}}, keys(p.Entries)...)...)
	}
	if h := l.Inherited; h != nil {
		head := summary.Line{Lead: "Inherited", Text: termsafe.Sanitize(h.Private.Path), Whole: true, Sub: "enforced here, edited in the primary checkout"}
		section(append([]summary.Line{head}, keys(h.Private.Entries)...)...)
	}
	if p := l.Public; p != nil {
		lines := []summary.Line{{Lead: "Public", Text: p.Path, Whole: true, Sub: "enforced in CI"}}
		switch {
		case !p.Present:
			lines = append(lines, summary.Line{Text: "No docs-lint config"})
		case len(p.Entries) == 0:
			lines = append(lines, summary.Line{Text: "No entries"})
		}
		for _, e := range p.Entries {
			owner := "hand-curated"
			if e.Managed {
				owner = "verb-managed"
			}
			lines = append(lines,
				summary.Line{Lead: termsafe.Sanitize(e.ID), Text: termsafe.Sanitize(e.Severity) + " · " + owner},
				summary.Line{Text: termsafe.Sanitize(e.Pattern), Whole: true})
		}
		section(lines...)
	}
	return m
}

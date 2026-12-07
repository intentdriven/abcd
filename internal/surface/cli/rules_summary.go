package cli

// rules_summary.go draws `abcd rules` and `abcd rules <DOMAIN>` as summaries
// (Design labs, CLI output) for a person at a terminal: the domains counted
// active and dormant, the overrides counted by layer, and a tree of the
// domains, each with its rule count; one domain's view is its rule count and
// each rule's first line. The listing the summaries replace is the one an
// agent reads: the hook's shortened domain tells it to run `abcd rules
// <DOMAIN>` for the rest, through a tool whose stdout is not a terminal. So
// off a terminal, and on one with --full, the verb prints rules.RenderListing
// byte for byte, as it always has; --json is unchanged either way.

import (
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// rulesFullFlag prints the whole listing, every rule's full text, on a
// terminal too: the form an agent and a pipe always get.
const rulesFullFlag = "full"

// rulesDrawSummary reports whether `abcd rules` draws its summary on w: on a
// terminal, unless --full asked for the listing.
func rulesDrawSummary(w io.Writer, full bool) bool { return !full && bannerTTY(w) }

// ruleTexts is the rules of d a listing shows, those sent with a prompt then
// those the guard carries, each one that holds any text.
func ruleTexts(d rules.ResolvedDomain) (sent, checked []string) {
	for _, r := range d.Rules {
		if strings.TrimSpace(r) != "" {
			sent = append(sent, r)
		}
	}
	for _, r := range d.Checked {
		if strings.TrimSpace(r) != "" {
			checked = append(checked, r)
		}
	}
	return sent, checked
}

// ruleCount is how many rules d holds, sent and carried by the guard.
func ruleCount(d rules.ResolvedDomain) int {
	sent, checked := ruleTexts(d)
	return len(sent) + len(checked)
}

// guardLead is the lead a rule the shell guard generates opens with ("Refused
// by the guard (git-push-force): "): who acts on it and its entry id, which the
// domain's tree already says and the full listing keeps.
var guardLead = regexp.MustCompile(`^[A-Z][a-z]+ by the guard \([^)]*\)[^:]*:\s+`)

// ruleFirstLine is a rule's first line, its bold markers and a guard rule's
// lead dropped: the short form a person scans, the renderer cutting it to the
// width.
func ruleFirstLine(r string) string {
	r = strings.TrimSpace(r)
	if i := strings.IndexByte(r, '\n'); i >= 0 {
		r = r[:i]
	}
	r = guardLead.ReplaceAllString(r, "")
	return strings.TrimSpace(strings.ReplaceAll(r, "**", ""))
}

// domainTree is ds as tree rows, each domain with its rule count, largest
// first, a tie in the order given (by name).
func domainTree(ds []rules.ResolvedDomain) []summary.Group {
	out := make([]summary.Group, 0, len(ds))
	for _, d := range ds {
		out = append(out, summary.Group{Label: d.Name, Count: ruleCount(d)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

// rulesSummary is bare `abcd rules` at a terminal. all is every domain the set
// holds, dormant ones included, in name order; killedBy names the files that
// set the kill switch, empty when it is not set.
func rulesSummary(all []rules.ResolvedDomain, killedBy string) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd rules"}}
	if killedBy != "" {
		m.Warnings = []summary.Warning{{Text: "Rules switched off", Sub: "Kill switch in " + killedBy}}
		return m
	}
	var active, dormant []rules.ResolvedDomain
	var repo, user int
	for _, d := range all {
		if d.State == rules.StateDormant {
			dormant = append(dormant, d)
		} else {
			active = append(active, d)
		}
		switch d.Source {
		case rules.SourceRepo:
			repo++
		case rules.SourceUser:
			user++
		}
	}
	m.Headlines = []summary.Headline{
		{Mark: summary.MarkPositive, Label: "Active", Count: len(active), Groups: domainTree(active)},
		{Label: "Dormant", Count: len(dormant), Groups: domainTree(dormant)},
		{Label: "Repo overrides", Count: repo},
		{Label: "User overrides", Count: user},
	}
	m.Run.Command = "abcd rules <DOMAIN>"
	return m
}

// rulesDomainSummary is `abcd rules <DOMAIN>` at a terminal: the domain's
// rule count, split by who carries them when the guard carries any, and each
// rule's first line, numbered, in the listing's order; the full text is one
// flag away.
func rulesDomainSummary(d rules.ResolvedDomain) summary.Model {
	mode := []string{d.Name}
	if d.State == rules.StateDormant {
		mode = append(mode, "dormant")
	}
	if d.Source == rules.SourceRepo || d.Source == rules.SourceUser {
		mode = append(mode, d.Source+" override")
	}
	m := summary.Model{Title: summary.Title{Name: "abcd rules", Mode: strings.Join(mode, " · ")}}
	sent, checked := ruleTexts(d)
	n := len(sent) + len(checked)
	fact := summary.Fact{Count: n, Noun: nounFor(n, "rule", "rules")}
	if len(checked) > 0 {
		fact.Groups = []summary.Group{
			{Label: "Sent ahead", Count: len(sent)},
			{Label: "Carried by the guard", Count: len(checked)},
		}
	}
	m.Facts = []summary.Fact{fact}
	for i, r := range append(sent, checked...) {
		m.Rows = append(m.Rows, summary.Row{ID: summary.Count(i + 1), Text: ruleFirstLine(r)})
	}
	if n > 0 {
		m.Run.Command = "abcd rules " + d.Name + " --" + rulesFullFlag
	}
	return m
}

package cli

// decide_summary.go draws bare `abcd decide` as a summary (Design labs, CLI
// output): the decisions counted over a tree by period, the ADRs counted, the
// newest decision with its date in grey, and `abcd decide --list`, the rows,
// as the next move. --json is the listing, unchanged.

import (
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// decideNow is the instant the periods are judged at; tests fix it.
var decideNow = time.Now

// decidePeriods counts the decisions by period, newest first: this week
// (from Monday), the rest of this month and last month each by its name, and
// earlier. Its dates are the records' own ISO dates; one that does not parse
// is earlier.
func decidePeriods(ds []decisions.Decision, now time.Time) []summary.Group {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	weekStart := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	lastMonth := monthStart.AddDate(0, -1, 0)
	var week, month, last, earlier int
	for _, d := range ds {
		t, err := time.Parse(time.DateOnly, d.Date)
		switch {
		case err != nil:
			earlier++
		case !t.Before(weekStart):
			week++
		case !t.Before(monthStart):
			month++
		case !t.Before(lastMonth):
			last++
		default:
			earlier++
		}
	}
	return []summary.Group{
		{Label: "This week", Count: week},
		{Label: monthStart.Month().String(), Count: month},
		{Label: lastMonth.Month().String(), Count: last},
		{Label: "Earlier", Count: earlier},
	}
}

// decisionText is a decision's body without the date it opens with.
func decisionText(d decisions.Decision) string {
	t := strings.TrimSpace(termsafe.Sanitize(d.Text))
	t = strings.TrimPrefix(t, d.Date)
	t = strings.TrimLeft(t, " —–-:")
	if i := strings.IndexByte(t, '\n'); i >= 0 {
		t = t[:i]
	}
	return strings.TrimSpace(t)
}

// shortDate is an ISO date as "4 Dec", with its year when it is not now's;
// one that does not parse is drawn as written.
func shortDate(iso string, now time.Time) string {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return termsafe.Sanitize(iso)
	}
	if t.Year() != now.Year() {
		return t.Format("2 Jan 2006")
	}
	return t.Format("2 Jan")
}

// decideSummary is bare `abcd decide`. ds is newest first, as the listing
// reads it; adrs is the store's ADR count.
func decideSummary(ds []decisions.Decision, adrs int, now time.Time) summary.Model {
	m := summary.Model{
		Title: summary.Title{Name: "abcd decide"},
		Facts: []summary.Fact{
			{Count: len(ds), Noun: nounFor(len(ds), "decision", "decisions"), Groups: decidePeriods(ds, now)},
			{Count: adrs, Noun: nounFor(adrs, "ADR", "ADRs")},
		},
	}
	// The decisions the person's review kept: each one withdrawn, its earlier
	// rule standing (iss-2612162232239900).
	if kept := keptCount(ds); kept > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: kept, Noun: nounFor(kept, "decision kept", "decisions kept"), Sub: "Earlier rules stand"})
	}
	if len(ds) == 0 {
		m.Run.Command = `abcd decide "<text>" --no-rule-text`
		return m
	}
	sub := shortDate(ds[0].Date, now) + " · newest"
	if v := ds[0].Verdict; v != "" {
		sub += " · " + v
	}
	m.Body = []summary.Line{{Text: decisionText(ds[0]), Sub: sub}}
	m.Run.Command = "abcd decide --list"
	return m
}

// keptCount is how many of ds the person's review answered keep.
func keptCount(ds []decisions.Decision) int {
	n := 0
	for _, d := range ds {
		if d.Verdict == decisions.VerdictKept {
			n++
		}
	}
	return n
}

// decideListCap is how many rows `abcd decide --list` shows, newest first;
// --all shows every one.
const decideListCap = 20

// decideRowsSummary is `abcd decide --list`: the decisions counted, then one
// row per decision, newest first, its id and its text, the newest
// decideListCap of them unless all, with `abcd decide --list --all` as the
// command for the rest; the frozen log, where one exists, named beneath as
// the earlier history the rows do not hold.
func decideRowsSummary(l decisions.Listing, all bool) summary.Model {
	mode := "list"
	if all {
		mode = "list all"
	}
	m := summary.Model{Title: summary.Title{Name: "abcd decide", Mode: mode}}
	n := len(l.Decisions)
	fact := summary.Fact{Count: n, Noun: nounFor(n, "decision", "decisions")}
	shown := l.Decisions
	if !all && n > decideListCap {
		shown = shown[:decideListCap]
		fact.Sub = "Newest " + summary.Count(decideListCap) + " shown"
		m.Run.Command = "abcd decide --list --all"
	}
	m.Facts = []summary.Fact{fact}
	for _, d := range shown {
		row := summary.Row{ID: d.ID, Text: decisionText(d)}
		if d.Verdict != "" {
			row.Tail = "[" + d.Verdict + "]"
		}
		m.Rows = append(m.Rows, row)
	}
	if l.Frozen != "" {
		m.Body = []summary.Line{{Text: "Earlier history", Sub: termsafe.Sanitize(l.Frozen)}}
	}
	if n == 0 {
		m.Run.Command = `abcd decide "<text>" --no-rule-text`
	}
	return m
}

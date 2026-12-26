package cli

// checklist_summary.go draws bare `abcd checklist` as a summary (the CLI
// output style of 4 Dec 2026): the open items and the closed ones counted by
// state, the items whose next look has passed and then the oldest working
// ones, a few ids at most, and `abcd checklist --list` as the next move. The
// rows are behind --list and --state, every field of one item behind `show`,
// and --json is the listing, unchanged. `abcd checklist render`, the text a
// session's context is given, is checklist.Render and is not drawn here.

import (
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// checklistNow is the instant a next look is judged passed at; tests fix it.
var checklistNow = time.Now

// checklistNoteworthy caps the items the summary names under its counts.
const checklistNoteworthy = 3

// checklistWarnings is the reader's notice as a short warning, with the
// command whose payload carries its reason in full: a file read that was not
// clean (the last good copy shown, nothing to show for a reason other than a
// checklist never written, or a file merged or passed over).
func checklistWarnings(res checklist.Result) []summary.Warning {
	switch {
	case res.Source == checklist.FromLastGood:
		return []summary.Warning{{Text: "Showing the last good copy", Sub: "abcd checklist --json"}}
	case res.Source == checklist.FromNothing && !checklistNeverWritten(res):
		return []summary.Warning{{Text: "No checklist to show", Sub: "abcd checklist --json"}}
	case len(res.Untold.IDs) > 0:
		return []summary.Warning{{Text: "Two checklist files differed", Sub: "abcd checklist --json"}}
	case res.Untold.Differed() != "":
		return []summary.Warning{{Text: "Something kept beside the checklist is still to be read", Sub: "abcd checklist --json"}}
	case res.Warn:
		return []summary.Warning{{Text: "A checklist file was merged or passed over", Sub: "abcd checklist --json"}}
	}
	return nil
}

// checklistNeverWritten reports whether the reader found no checklist because
// none was ever written, which is no fault. A sentence about kept files may
// follow the reason, so it is judged without that one.
func checklistNeverWritten(res checklist.Result) bool {
	read, _ := res.Apart()
	return read.Source == checklist.FromNothing && read.Reason == "No checklist has been written in this working copy yet."
}

// checklistSummary is bare `abcd checklist`.
func checklistSummary(res checklist.Result, now time.Time) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd checklist"}, Warnings: checklistNotices(res)}
	items := res.Checklist.Items
	if res.Source == checklist.FromNothing {
		items = nil
	}
	count := map[checklist.State]int{}
	for _, it := range items {
		count[it.State]++
	}
	open := count[checklist.Working] + count[checklist.Waiting]
	closed := count[checklist.Done] + count[checklist.Dropped]
	m.Facts = []summary.Fact{{
		Count: open, Noun: nounFor(open, "open item", "open items"),
		Groups: largestFirst([]summary.Group{
			{Label: "Working", Count: count[checklist.Working], Sub: "abcd checklist --state working"},
			{Label: "Waiting", Count: count[checklist.Waiting], Sub: "abcd checklist --state waiting"},
		}),
	}}
	if closed > 0 {
		m.Facts = append(m.Facts, summary.Fact{
			Count: closed, Noun: nounFor(closed, "closed item", "closed items"),
			Groups: largestFirst([]summary.Group{
				{Label: "Done", Count: count[checklist.Done]},
				{Label: "Dropped", Count: count[checklist.Dropped]},
			}),
		})
	}
	m.Body = checklistNoteworthyLines(items, now)
	// An empty checklist names no command: add's own output is not yet drawn
	// through the summary renderer, and a summary names only a command whose
	// output is (TestSummaryNamedCommands).
	if len(items) > 0 {
		m.Run.Command = "abcd checklist --list"
	}
	return m
}

// largestFirst is gs ordered by count, largest first, ties in the order
// given.
func largestFirst(gs []summary.Group) []summary.Group {
	out := slices.Clone(gs)
	slices.SortStableFunc(out, func(a, b summary.Group) int { return b.Count - a.Count })
	return out
}

// checklistNoteworthyLines names a few open items by id under a heading
// each: first those whose next look has passed, in the file's order, then
// the oldest working ones, the file's order being the order they were added
// in. An id is a slug of its item's title, so it says what the item is.
func checklistNoteworthyLines(items []checklist.Item, now time.Time) []summary.Line {
	var due, oldest []summary.Line
	named := map[int]bool{}
	for i, it := range items {
		if len(due) == checklistNoteworthy {
			break
		}
		if it.State != checklist.Working && it.State != checklist.Waiting {
			continue
		}
		if t, err := time.Parse(time.RFC3339, it.NextLook); err == nil && t.Before(now) {
			named[i] = true
			due = append(due, summary.Line{Text: it.ID})
		}
	}
	for i, it := range items {
		if len(due)+len(oldest) == checklistNoteworthy {
			break
		}
		if it.State == checklist.Working && !named[i] {
			oldest = append(oldest, summary.Line{Text: it.ID})
		}
	}
	var out []summary.Line
	if len(due) > 0 {
		out = append(append(out, summary.Line{Lead: "Look overdue"}), due...)
	}
	if len(oldest) > 0 {
		if len(out) > 0 {
			out = append(out, summary.Line{})
		}
		out = append(append(out, summary.Line{Lead: "Oldest working"}), oldest...)
	}
	return out
}

// checklistRowsSummary is `abcd checklist --list`, and with a state
// `--state <state>`: one row per item in the file's order, its id and, in
// the whole list, its state. An id is a slug of its item's title, cut short
// enough to type; the title and every other field are `abcd checklist show
// <id>`'s, a title beside an id at 52 columns being cut to a word or two.
func checklistRowsSummary(res checklist.Result, state string) summary.Model {
	mode := "list"
	if state != "" {
		mode = state
	}
	m := summary.Model{Title: summary.Title{Name: "abcd checklist", Mode: mode}, Warnings: checklistNotices(res)}
	if res.Source != checklist.FromNothing {
		for _, it := range res.Checklist.Items {
			if state != "" && string(it.State) != state {
				continue
			}
			row := summary.Row{ID: it.ID}
			if state == "" {
				row.Kind = string(it.State)
			}
			m.Rows = append(m.Rows, row)
		}
	}
	if len(m.Rows) == 0 {
		noun := "items"
		if state != "" {
			noun = state + " items"
		}
		m.Facts = []summary.Fact{{Count: 0, Noun: noun}}
		m.Run.Command = "abcd checklist"
		return m
	}
	return m
}

// checklistNotices is checklistWarnings, and a warning of its own for drop tips
// that were passed over, which a list read clean would not otherwise show.
func checklistNotices(res checklist.Result) []summary.Warning {
	out := checklistWarnings(res)
	if res.TipsPassedOver {
		out = append(out, summary.Warning{Text: "Drop tips passed over", Sub: "abcd checklist --json"})
	}
	return out
}

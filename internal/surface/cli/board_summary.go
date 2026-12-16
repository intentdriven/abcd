package cli

// board_summary.go draws the bare board's text form, its form not named, as a
// summary (Design labs, CLI output), in either view. The product thinker's
// view (`abcd`): what is building, grouped into issues and intents rather
// than one row each, what is ready with the next one up in grey, what is
// parked, the facilitator mode with where it is set, the copy of abcd in use,
// and `abcd --list` as the command to run; no record id and no other command
// (spc-2610031844142274). The facilitator's view (`abcd --view facilitator`):
// the same counts, then the model roles, a count line for each thing waiting
// on someone (peers, worktrees to clear, the inbox, dependency bumps,
// findings owed), each doubt as a short warning, and the build of the next
// intent up as the command to run. `--list` draws the items themselves, one
// row each. The markdown form, `--format text` and --json are as they were.

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/board"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/record"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/reviews"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// layerWords is where a setting is set, as the board's grey line says it.
var layerWords = map[string]string{
	"repo":    "set by the project",
	"machine": "set on this machine",
	"home":    "set in another account's home",
	"bundled": "abcd's default",
	"flag":    "set by a flag",
}

// tableWords is whose routing table a model role comes from.
var tableWords = map[string]string{
	"repo":    "from the project's table",
	"machine": "from this machine's table",
	"bundled": "from abcd's defaults",
	"flag":    "from a flag",
}

// staleReviews counts the dated review folders past the threshold, and the
// command that re-runs them when every one is a consistency review.
func staleReviews(b *reviews.Board) (int, string) {
	if b == nil {
		return 0, ""
	}
	n, consistency := 0, true
	for _, r := range b.Rows {
		if r.Kind == reviews.KindReceipt || !r.Stale {
			continue
		}
		n++
		consistency = consistency && strings.HasSuffix(r.Scope, "consistency")
	}
	if n > 0 && consistency {
		return n, "abcd intent consistency"
	}
	return n, ""
}

// rolesSource is the grey line under the model roles: whose table the rows
// come from, or that they come from several.
func rolesSource(rows []oracle.BoardRow) string {
	winner := ""
	for i, r := range rows {
		if i > 0 && r.Winner != winner {
			return "from several tables"
		}
		winner = r.Winner
	}
	if w, ok := tableWords[winner]; ok {
		return w
	}
	return ""
}

// boardItems is what the board's summaries count, read from the status
// block: each record in a lane once, the head of the pick order, every
// intent ready to build (the head first, then Next in pick order) and how
// many are parked.
type boardItems struct {
	building []statusblock.Row
	head     *statusblock.Row
	ready    []statusblock.Row
	parked   int
}

// itemsOf reads the board's items from s; a nil block counts nothing.
func itemsOf(s *statusblock.Block) boardItems {
	var it boardItems
	if s == nil {
		return it
	}
	seen := map[string]bool{}
	for i, r := range s.Now {
		switch {
		case r.Lane != nil:
			// A run works several lanes at once, each its own Now row; the
			// record is building once.
			if !seen[r.ID] {
				seen[r.ID] = true
				it.building = append(it.building, r)
			}
		case r.NextUp:
			it.head = &s.Now[i]
			it.ready = append(it.ready, r)
		}
	}
	it.ready = append(it.ready, s.Next...)
	it.parked = len(s.Later)
	return it
}

// itemTitle is a row's title as a summary draws it: masked, and a run's
// issue without the "issue: " the status block prefixes, since the row's
// kind or group already says so.
func itemTitle(r statusblock.Row) string {
	return termsafe.SanitizeLine(strings.TrimPrefix(r.Title, "issue: "))
}

// buildingGroups is what is building, grouped by kind, largest first: the
// issues being fixed and the intents being built, never a row each.
func buildingGroups(rows []statusblock.Row) []summary.Group {
	issues := 0
	for _, r := range rows {
		if r.Kind == statusblock.KindIssue {
			issues++
		}
	}
	gs := []summary.Group{{Label: "Issues", Count: issues}, {Label: "Intents", Count: len(rows) - issues}}
	if gs[1].Count > gs[0].Count {
		gs[0], gs[1] = gs[1], gs[0]
	}
	return gs
}

// driveSub is the drive's state as a grey line under building: its word and
// its until alone, no record id and no command (dcn-2611280725169564).
func driveSub(d *driveShown) string {
	if d == nil {
		return ""
	}
	s := "drive " + termsafe.SanitizeLine(d.State.State)
	if d.until != "" {
		s += " until " + termsafe.SanitizeLine(d.until)
	}
	return s
}

// itemFacts are the counts both views open with: building, grouped by kind
// with the drive's state beneath; ready to build with the next one up
// beneath; parked.
func itemFacts(it boardItems, d *driveShown) []summary.Fact {
	next := ""
	if it.head != nil {
		next = "next: " + itemTitle(*it.head)
	}
	return []summary.Fact{
		{Mark: summary.MarkActive, Count: len(it.building), Noun: "building", Sub: driveSub(d), Groups: buildingGroups(it.building)},
		{Mark: summary.MarkPositive, Count: len(it.ready), Noun: "ready to build", Sub: next},
		{Mark: summary.MarkNegative, Count: it.parked, Noun: "parked"},
	}
}

// boardWarnings are the doubts both views share, each a few words with the
// command that clears it where one does: no repository or no record, then
// the view's own (more), then a facilitator mode or a readiness not read.
func boardWarnings(st core.StatusInfo, b boardOutput, more ...summary.Warning) []summary.Warning {
	var out []summary.Warning
	switch {
	case !st.IsGitRepo:
		out = append(out, summary.Warning{Text: "Not a git repository"})
	case !st.HasRecord:
		out = append(out, summary.Warning{Text: "No abcd record here", Sub: "abcd ahoy install"})
	}
	out = append(out, more...)
	// A retrospective owed is the product thinker's to answer, so both
	// views name it until it is written (iss-2612130843545293).
	out = append(out, retrospectivesWarning(b.Retrospectives)...)
	if f := b.Facilitator; f != nil && f.Error != "" {
		out = append(out, summary.Warning{Text: "Facilitator mode not read"})
	}
	if st.HasRecord && b.Status == nil {
		out = append(out, summary.Warning{Text: "Readiness not read"})
	}
	return out
}

// facilitatorFact is the facilitator mode as the approved mock draws it: the
// mode as the key, and where it is set on its grey line beneath; nothing when
// it was not read, which a warning says.
func facilitatorFact(f *boardFacilitator) (summary.Fact, bool) {
	if f == nil || f.Mode == "" {
		return summary.Fact{}, false
	}
	return summary.Fact{Value: termsafe.Sanitize(f.Mode), Noun: "facilitator", Sub: layerWords[f.Layer]}, true
}

// productSummary is the product thinker's board for st and the board's
// members b: no record id and no command but the one that lists the items.
func productSummary(st core.StatusInfo, b boardOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd", Mode: "product"}, Warnings: boardWarnings(st, b)}
	it := itemsOf(b.Status)
	if b.Status != nil {
		m.Facts = itemFacts(it, b.Drive)
	}
	if f, ok := facilitatorFact(b.Facilitator); ok {
		m.Facts = append(m.Facts, f)
	}
	inUseSummary(&m, b.InUse)
	if len(it.building)+len(it.ready) > 0 {
		m.Run.Command = "abcd --list"
	}
	return m
}

// facilitatorSummary is the facilitator's board for st and the board's
// members b.
func facilitatorSummary(st core.StatusInfo, b boardOutput) summary.Model {
	// A review out of date is the facilitator's doubt alone.
	var stale []summary.Warning
	if n, sub := staleReviews(b.Reviews); n > 0 {
		stale = append(stale, summary.Warning{Text: summaryCount(n, "review") + " out of date", Sub: sub})
	}
	if b.Reviews != nil && b.Reviews.Docs != nil {
		for _, p := range b.Reviews.Docs.OwedPins() {
			if p.Reviewed == "" {
				// No receipt to carry from: the review runs in full.
				stale = append(stale, summary.Warning{Text: "Docs review owed in full before the cut"})
				continue
			}
			stale = append(stale, summary.Warning{Text: "Docs review owed before the cut", Sub: carryCommand(p.Reviewed)})
		}
	}
	m := summary.Model{Title: summary.Title{Name: "abcd", Mode: "facilitator"}, Warnings: boardWarnings(st, b, stale...)}

	if s := b.Status; s != nil {
		it := itemsOf(s)
		m.Facts = append(m.Facts, itemFacts(it, b.Drive)...)
		// The head's id goes into a command a person runs, so only an id of
		// the intent id's form is offered.
		if it.head != nil && recordid.ValidIntentID(it.head.ID) {
			m.Run.Command = "abcd build " + it.head.ID
		}
	}
	if len(b.Oracle) > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: len(b.Oracle), Noun: "model roles", Sub: rolesSource(b.Oracle)})
	}
	if f, ok := facilitatorFact(b.Facilitator); ok {
		m.Facts = append(m.Facts, f)
	}
	if p := b.Peers; p != nil && p.IDs > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: p.IDs, Noun: "records differ at peers", Sub: "abcd peers"})
	}
	if w := b.Worktrees; w != nil && w.Reclaimable > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: w.Reclaimable, Noun: "worktrees to clear", Sub: "abcd ahoy worktree prune"})
	}
	if w := b.Worktrees; w != nil && w.Fenced > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: w.Fenced, Noun: "in a fenced launch", Sub: "abcd ahoy worktree list"})
	}
	if t := b.Inbox; t != nil && t.Reports > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: t.Reports, Noun: "reports in the inbox", Sub: "abcd inbox"})
	}
	if f := b.Bumps; f != nil && len(f.Branches) > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: len(f.Branches), Noun: "dependency bumps wait", Sub: "abcd launch reland"})
	}
	if f := b.Findings; f != nil && f.Open > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: f.Open, Noun: "findings owed", Sub: "abcd capture owed"})
	}
	inUseSummary(&m, b.InUse)
	return m
}

// boardListSummary is `abcd --list`, in either view: one item each, every
// record in a lane first, then every intent ready to build in pick order,
// an empty line between the two. An item is its title, cut at a word to the
// width, with its id (the thing acted on) and its state on the grey line
// beneath. The Run line opens the first item's record; the parked are
// counted on the board, and --json lists them.
func boardListSummary(b boardOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd", Mode: "list"}}
	it := itemsOf(b.Status)
	item := func(r statusblock.Row, state string) summary.Line {
		id := termsafe.SanitizeLine(r.ID)
		if t := itemTitle(r); t != "" {
			return summary.Line{Text: t, Sub: id + " · " + state}
		}
		// A record with no title is drawn by its id.
		return summary.Line{Text: id, Sub: state}
	}
	for _, r := range it.building {
		m.Body = append(m.Body, item(r, "building"))
	}
	if len(it.building) > 0 && len(it.ready) > 0 {
		m.Body = append(m.Body, summary.Line{})
	}
	for _, r := range it.ready {
		state := "ready"
		if r.NextUp {
			state = "next"
		}
		m.Body = append(m.Body, item(r, state))
	}
	first := append(append([]statusblock.Row{}, it.building...), it.ready...)
	if len(first) == 0 {
		m.Facts = itemFacts(it, nil)
		return m
	}
	// The id goes into a command a person runs, so only an id of a record's
	// form is offered.
	if id := first[0].ID; record.IDRe.MatchString(id) {
		m.Run.Command = "abcd " + id
	}
	return m
}

// inUseSummary adds the copy of abcd answering (dcn-2612041812481804) to a
// board's summary: ahead of every other warning, copies that differ with the
// command that levels them and each copy abcd does not keep with the host
// command that removes it, printed and never run, as the copies reader words
// them; and as the last fact the copy's version as its key, with what the
// copy is on the grey line beneath. A build from source is named dev,
// without its commit: the commit is --json's (in_use.version). Nothing when
// no copy answering was found.
func inUseSummary(m *summary.Model, u *board.InUse) {
	if u == nil || u.Version == "" {
		return
	}
	var first []summary.Warning
	if u.Differ {
		w := summary.Warning{Text: "Plugin copies differ", Sub: "abcd update"}
		if u.Behind != "" {
			w = summary.Warning{Text: termsafe.SanitizeLine(u.Behind)}
			// The notice's one step is always abcd update (copies.LevelCommand),
			// named here as the literal the summary audit reads.
			if u.Step != "" {
				w.Sub = "abcd update"
			}
			for _, c := range u.Context {
				w.Context = append(w.Context, termsafe.SanitizeLine(c))
			}
			for _, n := range u.Notes {
				w.Notes = append(w.Notes, termsafe.SanitizeLine(n))
			}
		}
		first = append(first, w)
	}
	for _, g := range u.Gaps {
		first = append(first, summary.Warning{Text: "A second plugin copy", Sub: termsafe.SanitizeLine(g)})
	}
	m.Warnings = append(first, m.Warnings...)
	version := u.Version
	if strings.HasPrefix(version, "dev ") {
		version = "dev"
	}
	m.Facts = append(m.Facts, summary.Fact{Value: termsafe.SanitizeLine(version), Noun: "in use", Sub: termsafe.SanitizeLine(u.What)})
}

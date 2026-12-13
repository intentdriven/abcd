package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/board"
	"github.com/intentdriven/abcd/internal/core/reviews"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// reviewsStore names the per-repository tree in the checkout-root refusal.
const reviewsStore = "the reviews tree"

// boardReviews composes the board's reviews member (itd-28): one row per
// folder under .abcd/work/reviews/, with the commits the default branch has
// moved since its pin. It is nil outside a checkout, when the tree holds no
// folder, and when the tree cannot be read (said on stderr): the board itself
// never fails on the reviews tree.
func boardReviews(cwd string, stderr io.Writer) *reviews.Board {
	root, err := gitutil.CheckoutRoot(cwd, reviewsStore)
	if err != nil {
		return nil
	}
	b, err := reviews.Staleness(root)
	if err != nil {
		fmt.Fprintf(stderr, "abcd: the reviews lines are omitted — %s\n", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		return nil
	}
	if len(b.Rows) == 0 {
		return nil
	}
	switch d, err := reviews.DocsReviewOwed(root, ""); {
	case err != nil:
		fmt.Fprintf(stderr, "abcd: whether the docs review is owed is omitted — %s\n", wholeField(summaryFrame(stderr, true), fsutil.RedactHome(err.Error())))
	case d.Armed:
		b.Docs = &d
	}
	return &b
}

// docsOwedLines are the reviews row's lines for the docs reviews owed on the
// default branch (iss-2612130843507901), one per commit the owed reviews
// last read, none when no review is owed.
func docsOwedLines(b *reviews.Board) []string {
	if b.Docs == nil {
		return nil
	}
	var out []string
	for _, p := range b.Docs.OwedPins() {
		out = append(out, "docs review owed: "+docsOwedText(p, b.Docs.Ref)+"  !")
	}
	return out
}

// docsOwedText says which docs gates' reviews are owed against the commit
// they last read, how many commits on ref since then touched the docs, and
// the command that starts them; the board and the cut's report share it.
func docsOwedText(p reviews.OwedPin, ref string) string {
	whose, them := "their reviews", "them"
	if len(p.Gates) == 1 {
		whose, them = "its review", "it"
	}
	gates := strings.Join(p.Gates, ", ")
	if p.Reviewed == "" {
		// No receipt the branch reaches: there is nothing to carry from.
		return gates + " — no committed receipt this branch reaches; review " + them + " in full before the cut"
	}
	// A count of none says nothing: a late docs fix that landed with the
	// reviewed branch's own merge touches no first-parent commit.
	count := ""
	if p.Merges > 0 {
		count = fmt.Sprintf(" (%s on %s touched them)", countOf(p.Merges, "commit"), ref)
	}
	return fmt.Sprintf("%s — the brief, commands or docs changed since %s, which %s read%s; run %s",
		gates, p.Reviewed[:7], whose, count, carryCommand(p.Reviewed))
}

// carryCommand is the command that starts the docs reviews owed since pin,
// the commit they last read: the receipts carry, which names what each
// reviewer reads again (reviews.OwedPin.Command).
func carryCommand(pin string) string { return "abcd launch receipts --carry " + pin }

// reviewsRow is the reviews row of the facilitator's view: the heading, one line per dated review,
// stalest first — the commits since its pin, the pin's short sha, the folder,
// and a `!` after a row past the threshold — and one line for the release
// receipts. A receipt gates the release it names and is never re-run, and
// RD002 keeps every one, so each release adds a receipt that stays past the
// threshold for good: listed a row apiece they would grow the bare board by a
// flagged row per release, each asking for a re-run nobody makes. The line
// says how many there are, how far behind the oldest release it gated is, and
// how many pins this history no longer holds; --json carries every receipt as
// a row.
func reviewsRow(b *reviews.Board) *board.Row {
	if b == nil {
		return nil
	}
	var dated []reviews.Row
	receipts, unreachable, oldest := 0, 0, -1
	for _, r := range b.Rows {
		if r.Kind != reviews.KindReceipt {
			dated = append(dated, r)
			continue
		}
		receipts++
		switch {
		case r.CommitsSince == nil:
			unreachable++
		case *r.CommitsSince > oldest:
			oldest = *r.CommitsSince
		}
	}
	stale := 0
	for _, r := range dated {
		if r.Stale {
			stale++
		}
	}
	ref := termsafe.Sanitize(b.DefaultRef)
	heading := fmt.Sprintf("%s, %d past %d commits since the pin on %s",
		countOf(len(dated), "review folder"), stale, b.Threshold, ref)
	if stale > 0 {
		heading += " — re-run those marked !"
	}
	row := &board.Row{Label: "reviews", Text: heading}
	for _, r := range dated {
		flag, since, pin := "", "—", "unpinned"
		if r.Stale {
			flag = "  !"
		}
		if r.CommitsSince != nil {
			since = strconv.Itoa(*r.CommitsSince)
		}
		if r.ReviewOfCommit != "" {
			pin = r.ReviewOfCommit[:7]
		}
		what := r.Folder
		if r.State == reviews.StateUnreachable {
			what += " (pin not in this history)"
		}
		// Every row begins at column four, as the receipts line below it
		// does, and a stale row carries its mark at the end
		// (iss-2610031207397996).
		row.Items = append(row.Items, fmt.Sprintf("%-5s  %-8s  %s%s", since, pin, termsafe.Sanitize(what), flag))
	}
	for _, line := range docsOwedLines(b) {
		row.Items = append(row.Items, termsafe.Sanitize(line))
	}
	if receipts == 0 {
		return row
	}
	line := "receipts: " + countOf(receipts, "release receipt")
	var facts []string
	if oldest >= 0 {
		which := "the oldest release gated is"
		if receipts == 1 {
			which = "the release it gated is"
		}
		facts = append(facts, fmt.Sprintf("%s %d commits behind %s", which, oldest, ref))
	}
	if unreachable > 0 {
		facts = append(facts, fmt.Sprintf("%d with a pin not in this history", unreachable))
	}
	if len(facts) > 0 {
		line += " — " + strings.Join(facts, ", ")
	}
	row.Items = append(row.Items, line+"; a receipt is not re-run, and --json lists each")
	return row
}

package cli

// record_summary.go draws `abcd <id>` as a summary (Design labs, CLI output,
// rule 17): the record's text cut at a word, then its link, then its state
// with the reservation in grey, then the next move as the Run line. --json is
// the description, unchanged.
//
// The link is `Open on GitHub ↗` to the file on origin's default branch when
// that branch, as last fetched, holds it (record.WebLink); otherwise `Open in
// editor ↗`. A terminal draws either as an OSC 8 hyperlink. The local link is
// a file:// URL with `abcd <id> --edit` in grey beneath it, rather than a
// custom x-abcd-open: scheme: a terminal hands an unknown scheme to the
// operating system, which opens it only through a handler registered with it
// (a macOS application bundle declaring the scheme, a Linux .desktop entry),
// and a single binary on PATH registers none, so a click on such a link does
// nothing at all, silently. A file:// link always opens, though in the viewer
// the system picks, so the command that opens the person's own editor
// (record_open.go) is printed beneath it.

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/record"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// recordLink is where a record view's link points: the web address of its file
// on origin's default branch, or "" for a file only this checkout holds,
// whose absolute path is then given.
type recordLink struct {
	web, abs string
}

// datedText matches the date a decision's text opens with, which the record
// view leaves off: the record's id already carries it.
var datedText = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}\s*[—–-]\s*`)

// moveCommand matches the command a next move names in backquotes.
var moveCommand = regexp.MustCompile("`(abcd [^`]+)`")

// runOf is the command a record's first next move names, up to its first
// flag, placeholder or quoted operand ("abcd capture promote iss-1"): the
// command the record view's Run line names. A move that names no command has
// none.
func runOf(moves []string) string {
	if len(moves) == 0 {
		return ""
	}
	m := moveCommand.FindStringSubmatch(moves[0])
	if m == nil {
		return ""
	}
	var keep []string
	for _, f := range strings.Fields(m[1]) {
		if strings.HasPrefix(f, "--") || strings.ContainsAny(f, `<"'…`) {
			break
		}
		keep = append(keep, f)
	}
	return strings.Join(keep, " ")
}

// stateWord is a record's status as its state line leads with it: the folder
// or bucket, capitalised, a bucket's plural made one ("drafts" → "Draft").
func stateWordOf(status string) string {
	switch status {
	case "drafts":
		return "Draft"
	case "disciplines":
		return "Discipline"
	}
	return titleWord(termsafe.Sanitize(status))
}

// reservationLine is the grey line under a record's state: whether it is
// reserved, by whom, from the reservation as last fetched; "" for a record
// with nothing to show (a family not reserved, or no origin), and for a view
// nothing here fetched, which the warning says instead.
func reservationLine(l *claim.Line) string {
	if l == nil || l.State == claim.LineUnknown {
		return ""
	}
	switch l.State {
	case claim.LineNone, claim.StateReleased:
		return "not reserved"
	case claim.StateUnreadable:
		return "reservation unreadable"
	}
	who := termsafe.Sanitize(l.Holder)
	switch l.Copy {
	case claim.LineThisCopy:
		return "reserved here"
	case claim.LineAnotherCopy:
		return "reserved by your other copy"
	}
	if who == "" {
		return "reserved"
	}
	return "reserved by " + who
}

// recordSummary is `abcd <id>`'s text form.
func recordSummary(d record.Description, link recordLink) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd", Mode: d.ID}}
	if d.Reservation != nil && d.Reservation.State == claim.LineUnknown {
		m.Warnings = []summary.Warning{{Text: "Reservations not fetched", Sub: "abcd peers"}}
	}
	m.Body = []summary.Line{{Text: datedText.ReplaceAllString(termsafe.Sanitize(d.Title), "")}}
	if link.web != "" {
		m.Body = append(m.Body, summary.Line{Text: "Open on GitHub ↗", Link: link.web})
	} else {
		u := url.URL{Scheme: "file", Path: filepath.ToSlash(link.abs)}
		m.Body = append(m.Body, summary.Line{Text: "Open in editor ↗", Link: u.String(), Sub: "abcd " + d.ID + " --edit"})
	}
	// The state, and beside it an issue's severity or a held intent's hold,
	// whose reason is --json's (links.held) and whose lift is the Run line.
	beside := termsafe.Sanitize(d.Severity)
	if d.Links["held"] != "" {
		beside = "held"
	}
	m.Body = append(m.Body, summary.Line{}, summary.Line{Lead: stateWordOf(d.Status), Text: beside, Sub: reservationLine(d.Reservation)})
	m.Run.Command = runOf(d.NextMoves)
	return m
}

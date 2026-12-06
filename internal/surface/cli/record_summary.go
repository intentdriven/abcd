package cli

// record_summary.go draws `abcd <id>` as a summary (Design labs, CLI output,
// rule 17): the record's text cut at a word, then its link, then its state
// with the reservation in grey, then the next command as the Run line. --json
// is the description, unchanged.
//
// The link is `Open on GitHub ↗` to the file on origin's default branch when
// that branch, as last fetched, holds it (record.WebLink); a terminal draws it
// as an OSC 8 hyperlink, and a pipe gets the URL whole on a grey line. A
// record only this checkout holds gets no link: its repo-relative path, whole,
// with `abcd <id> --edit` in grey beneath it, the command that opens the file
// in the person's own editor (record_open.go). A file:// link would put the
// checkout's absolute path, the home folder's name in it, into the stream.
//
// The Run line is the description's NextCommand, which core builds from
// abcd's own verb and a well-formed id alone; nothing here reads a command out
// of a next move's prose, where a record's own text can come first.

import (
	"regexp"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/record"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// datedText matches the date a decision's text opens with, which the record
// view leaves off: the record's id already carries it.
var datedText = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}\s*[—–-]\s*`)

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

// recordSummary is `abcd <id>`'s text form; web is the file's address on
// origin's default branch, or "" for a record only this checkout holds.
func recordSummary(d record.Description, web string) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd", Mode: d.ID}}
	if d.Reservation != nil && d.Reservation.State == claim.LineUnknown {
		m.Warnings = []summary.Warning{{Text: "Reservations not fetched", Sub: "abcd peers"}}
	}
	m.Body = []summary.Line{{Text: datedText.ReplaceAllString(termsafe.Sanitize(d.Title), "")}}
	if web != "" {
		m.Body = append(m.Body, summary.Line{Text: "Open on GitHub ↗", Link: web})
	} else {
		m.Body = append(m.Body, summary.Line{Text: d.Path, Whole: true, Sub: "abcd " + d.ID + " --edit"})
	}
	// The state, and beside it an issue's severity or a held intent's hold.
	// Lifting a hold is the person's call, so its reason (links.held) and its
	// lift are --json's, and the Run line stays empty.
	beside := termsafe.Sanitize(d.Severity)
	if d.Links["held"] != "" {
		beside = "held"
	}
	m.Body = append(m.Body, summary.Line{}, summary.Line{Lead: stateWordOf(d.Status), Text: beside, Sub: reservationLine(d.Reservation)})
	m.Run.Command = d.NextCommand
	return m
}

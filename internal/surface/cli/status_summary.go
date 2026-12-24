package cli

// status_summary.go draws `abcd status` as a summary (internal/surface/cli/
// summary): a short warning for each thing not read or unknown, then one fact
// per count (announcements, releases being cut, reservations held and spent),
// the detail behind `--list`, the previous listing, and --json the whole
// document.

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// statusListCmd is the command that lists every announcement and reservation.
const statusListCmd = "abcd status --list"

// nounFor is noun for one and its plural form for any other count: the noun
// a fact line draws after its count.
func nounFor(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// statusSummary is the status's plain render as a summary model: its
// warnings, then a fact for the announcements standing, the releases being
// cut, the reservations held and those spent, and, only when there are any,
// unreadable reservations, doubtful status branches and lapsed release cuts;
// the last fact carries the command that lists them. With no origin there is
// nothing to count, and one warning says so.
func statusSummary(out statusOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd status"}}
	if !out.View.Origin {
		m.Warnings = []summary.Warning{{Text: "No remote named origin"}}
		return m
	}
	m.Warnings = statusWarnings(out)
	held, spent, unreadable := 0, 0, 0
	for _, r := range out.Reservations {
		switch r.State {
		case claim.StateLive:
			held++
		case claim.StateUnreadable:
			unreadable++
		default:
			spent++
		}
	}
	m.Facts = []summary.Fact{
		{Count: len(out.Announcements), Noun: nounFor(len(out.Announcements), "announcement", "announcements")},
		{Count: len(out.ReleaseHolds), Noun: nounFor(len(out.ReleaseHolds), "release being cut", "releases being cut")},
		{Count: held, Noun: nounFor(held, "reservation held", "reservations held")},
		{Count: spent, Noun: nounFor(spent, "reservation spent", "reservations spent")},
	}
	for _, f := range []summary.Fact{
		{Count: unreadable, Noun: nounFor(unreadable, "reservation unreadable", "reservations unreadable")},
		{Count: len(out.Doubtful), Noun: nounFor(len(out.Doubtful), "doubtful status branch", "doubtful status branches")},
		{Count: len(out.LapsedReleases), Noun: nounFor(len(out.LapsedReleases), "lapsed release cut", "lapsed release cuts")},
	} {
		if f.Count > 0 {
			m.Facts = append(m.Facts, f)
		}
	}
	if len(out.Announcements)+len(out.ReleaseHolds)+len(out.Reservations)+len(out.Doubtful)+len(out.LapsedReleases) > 0 {
		m.Facts[len(m.Facts)-1].Sub = statusListCmd
	}
	return m
}

// statusWarnings are the status's doubts in their short form, each with the
// command that clears it where one does; the whole wording of each stays in
// --list and --json. A reservations fetch that failed is the failed fetch's
// own warning; anything that leaves announcements out (status branches past
// what one read takes, their names not read, a fetch of them that failed) is
// one warning.
func statusWarnings(out statusOutput) []summary.Warning {
	var w []summary.Warning
	add := func(text, sub string) { w = append(w, summary.Warning{Text: text, Sub: sub}) }
	switch {
	case out.FetchError != "":
		add("Fetch failed", "abcd status")
	case out.StatusView.AgeSeconds == nil:
		add("Never fetched", "abcd status")
	}
	if out.LocalTierMissing {
		add("No local tier", "abcd ahoy install")
	}
	if out.ReadError != "" {
		add("Status not read", "")
	}
	switch {
	case out.ScheduledFailure != nil:
		add("Scheduled CI failed", "")
	case out.ScheduledDoubt != nil && out.ScheduledDoubt.Kind == claim.ScheduledEndedWithoutVerdict:
		add("CI gave no verdict", "")
	case out.ScheduledDoubt != nil && out.ScheduledDoubt.Kind == claim.ScheduledNoVerdict:
		add("CI verdict stale", "")
	case out.ScheduledDoubt != nil && out.ScheduledDoubt.Kind == claim.ScheduledInvalidName:
		add("CI name invalid", "")
	case out.ScheduledDoubt != nil || out.ScheduledUnread != "":
		add("CI state unknown", "")
	}
	if out.PinOwed != nil {
		// With the release: without one the verb takes the newest dated, which
		// may still be being cut.
		add("Plugin catalogue behind", "abcd launch pin --tag "+out.PinOwed.Release)
	}
	statusUnread := false
	for _, u := range out.Unread {
		statusUnread = statusUnread || !strings.HasPrefix(u, "reservations ")
	}
	switch {
	case statusUnread || out.BranchesNotRead > 0 || out.NotRead > 0 || out.BranchesLeft > 0:
		add("Announcements unread", "abcd status")
	case out.UnreadNames == nil || *out.UnreadNames > 0:
		add("Announcements unread", "")
	}
	if out.NotDropped != "" {
		add("Old copies kept", "")
	}
	if out.SendersUnchecked != "" {
		add("Senders unchecked", "")
	}
	if out.DerivedUnchecked != "" {
		add("Records unchecked", "")
	}
	if c := out.Ceiling; c != nil && c.Warning != "" {
		add("Near your ceiling", "")
	}
	return w
}

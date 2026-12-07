package cli

import (
	"cmp"
	"slices"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// implementSummary is bare `abcd implement` in the summary layout: the
// window's division mode as the title's mode, the sessions that joined by
// role, and the claims by whether each lease holds. The rows (each session,
// each claim's record, lane and lease) are behind --list; the run state's
// directory is --json's dir.
func implementSummary(st implementStatusOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd implement", Mode: implementWindowMode(st.Window)}}
	roles := map[implement.Role]int{}
	for _, s := range st.Sessions {
		roles[s.Role]++
	}
	sessions := []summary.Group{{Label: "First", Count: roles[implement.RoleFirst]}, {Label: "Second", Count: roles[implement.RoleSecond]}}
	live, lapsed, unreadable := 0, 0, 0
	for _, c := range st.Claims {
		switch {
		case c.Unreadable:
			unreadable++
		case c.Live:
			live++
		default:
			lapsed++
		}
	}
	claims := []summary.Group{{Label: "Lease holds", Count: live}, {Label: "Lapsed", Count: lapsed}, {Label: "Unreadable", Count: unreadable}}
	slices.SortStableFunc(claims, func(a, b summary.Group) int { return cmp.Compare(b.Count, a.Count) })
	m.Facts = []summary.Fact{
		{Count: len(st.Sessions), Noun: nounFor(len(st.Sessions), "session", "sessions"), Groups: sessions},
		{Count: len(st.Claims), Noun: nounFor(len(st.Claims), "claim", "claims"), Groups: claims},
	}
	if len(st.Sessions) > 0 || len(st.Claims) > 0 {
		m.Run.Command = "abcd implement --list"
	}
	return m
}

// implementWindowMode is the title's grey mode: the window's division mode,
// or that no window is open.
func implementWindowMode(w *implement.WindowState) string {
	if w == nil {
		return "no window"
	}
	return termsafe.Sanitize(string(w.Mode))
}

// implementRowsSummary is `abcd implement --list`: one row per claim, its
// record, whether its lease holds, its lane and session, and when the lease
// ends beneath; then the window and each session.
func implementRowsSummary(st implementStatusOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd implement", Mode: implementWindowMode(st.Window) + " · list"}}
	for _, c := range st.Claims {
		if c.Unreadable {
			m.Rows = append(m.Rows, summary.Row{ID: termsafe.Sanitize(c.Record), Kind: "unreadable", Text: "unreadable claim file",
				Sub: "holds until " + modeWhen(c.ExpiresAt)})
			continue
		}
		kind := "live"
		if !c.Live {
			kind = "lapsed"
		}
		m.Rows = append(m.Rows, summary.Row{ID: termsafe.Sanitize(c.Record), Kind: kind,
			Text: "lane " + termsafe.Sanitize(c.Lane) + " · " + termsafe.Sanitize(c.Session), Sub: "until " + modeWhen(c.ExpiresAt)})
	}
	if w := st.Window; w != nil {
		m.Body = append(m.Body, summary.Line{Lead: "Window", Text: termsafe.Sanitize(string(w.Mode)),
			Sub: "since " + modeWhen(w.Since) + " · set by " + termsafe.Sanitize(w.SetBy)})
	}
	for _, s := range st.Sessions {
		l := summary.Line{Lead: string(s.Role), Text: termsafe.Sanitize(s.Session)}
		if s.Ceiling > 0 {
			l.Sub = "agent ceiling " + summary.Count(s.Ceiling)
		}
		m.Body = append(m.Body, l)
	}
	if len(st.Sessions) == 0 && len(st.Claims) == 0 {
		m.Facts = []summary.Fact{{Count: 0, Noun: "sessions"}, {Count: 0, Noun: "claims"}}
	}
	return m
}

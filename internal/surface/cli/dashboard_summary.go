package cli

import (
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/surface/dashboard"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// dashboardSummary is bare `abcd dashboard` (and `abcd dashboard status`) in
// the summary layout: that it is not running, or that it runs and since when,
// as the title's mode;
// where to open it; how many devices opened it in this run; and the command
// to run next. The devices, each by name and person, are behind --list.
// Device and person names come from Tailscale and are sanitised.
func dashboardSummary(st dashboard.Status) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd dashboard"}}
	if !st.Running {
		m.Body = []summary.Line{{Text: "Not running"}}
		if st.Stale {
			m.Warnings = []summary.Warning{{Text: "Stale run file", Sub: "abcd dashboard stop"}}
		}
		m.Run.Command = "abcd dashboard start"
		return m
	}
	m.Title.Mode = "running"
	if st.Since != nil {
		m.Title.Mode += " since " + modeWhen(*st.Since)
	}
	if !st.OwnerKnown {
		m.Warnings = []summary.Warning{{Text: "Owner not read at start"}}
	}
	n := len(st.Devices)
	m.Facts = []summary.Fact{{Count: n, Noun: nounFor(n, "device", "devices"), Sub: "opened it in this run"}}
	m.Body = []summary.Line{{Text: termsafe.Sanitize(st.URL), Whole: true}}
	if n > 0 {
		m.Run.Command = "abcd dashboard --list"
	}
	return m
}

// dashboardRowsSummary is `abcd dashboard --list`: the addresses it listens
// on, then one row per device that opened it in this run, in the order they
// first did, its person and login, the owner's marked, and when it last did.
func dashboardRowsSummary(st dashboard.Status) summary.Model {
	m := dashboardSummary(st)
	m.Run = summary.Run{}
	if !st.Running {
		m.Title.Mode = "list"
		return m
	}
	m.Title.Mode = "running · list"
	if st.Since != nil {
		m.Body[0].Sub = "since " + modeWhen(*st.Since)
	}
	m.Facts = nil
	for _, d := range st.Devices {
		who := termsafe.Sanitize(d.Login)
		if d.Person != "" {
			who = termsafe.Sanitize(d.Person) + " (" + who + ")"
		}
		kind := ""
		if d.Owner {
			kind = "owner"
		}
		m.Rows = append(m.Rows, summary.Row{ID: termsafe.Sanitize(d.Device), Kind: kind,
			Text: who, Sub: "last " + modeWhen(d.Last)})
	}
	if len(st.Devices) == 0 {
		m.Facts = []summary.Fact{{Count: 0, Noun: "devices", Sub: "opened it in this run"}}
	}
	for _, a := range st.Addrs {
		m.Body = append(m.Body, summary.Line{Lead: "listening on", Text: termsafe.Sanitize(a), Whole: true})
	}
	m.Body = append(m.Body, summary.Line{Text: "Remove a device", Sub: "from your Tailscale network"})
	return m
}

package cli

import (
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// outageSummary is bare `abcd implement outage` for a person at a terminal:
// what is down and since when, the probes, the next one due (or the give-up),
// and the moves waiting on the connection, one tree row each. now places a
// time on the reader's clock. It names no command: the probe and the
// acknowledgement are the driving session's moves, not a reader's. What
// noticed the outage, every service it took down and the probes one by one
// are --json's.
func outageSummary(o *implement.Outage, now time.Time) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd implement outage"}}
	if o == nil {
		m.Facts = []summary.Fact{{Value: "No", Noun: "outage", Sub: "nothing to wait on"}}
		return m
	}
	down := strings.Join(o.Down, " and ")
	if down == "" {
		down = "nothing"
	}
	m.Facts = []summary.Fact{{Value: down, Noun: "down", Sub: "since " + drainClock(o.StartedAt, now)}}
	probes := summary.Fact{Count: len(o.Probes), Noun: nounFor(len(o.Probes), "probe", "probes")}
	if n := o.Failures(); n > 0 {
		probes.Sub = countOf(n, "failed probe")
	}
	m.Facts = append(m.Facts, probes)
	if o.Status == implement.OutageGaveUp {
		m.Warnings = []summary.Warning{{Text: "The run gave up and stopped"}}
		if o.GaveUpAt != nil {
			m.Warnings[0].Context = []string{"at " + drainClock(*o.GaveUpAt, now)}
		}
		if o.NotifyPending {
			m.Warnings[0].Notes = []string{"notification pending"}
		}
	} else {
		next := summary.Fact{Value: drainClock(o.NextProbeAt, now), Noun: "next probe"}
		switch {
		case o.Lease != nil:
			next.Sub = "a session is probing"
		case o.HourlySince != nil:
			next.Sub = "hourly"
		}
		m.Facts = append(m.Facts, next)
	}
	if groups := outageMoveGroups(o); len(groups) > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: len(groups), Noun: nounFor(len(groups), "move waiting", "moves waiting"), Groups: groups})
	}
	return m
}

// outageMoveGroups is the tree under the moves waiting on the connection: one
// row per move the lanes were making when they lost it, counting the reports
// that name it, the most reported first and a tie in the order first
// reported.
func outageMoveGroups(o *implement.Outage) []summary.Group {
	counts := map[string]int{}
	for _, r := range o.Reports {
		counts[r.What]++
	}
	var groups []summary.Group
	for _, what := range o.Retried() {
		groups = append(groups, summary.Group{Label: what, Count: counts[what]})
	}
	slices.SortStableFunc(groups, func(a, b summary.Group) int { return b.Count - a.Count })
	return groups
}

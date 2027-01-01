package cli

import (
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// drainFullFlag is the bare move's detail flag: the move is made as without
// it, and its text is the whole of what the move read and did (renderDrainMove)
// with the session's warnings in full on stderr, instead of the summary.
const drainFullFlag = "full"

// drainFullCmd is the command a row or the Run line names for that detail.
const drainFullCmd = "abcd drain --" + drainFullFlag

// The commands that clear a hand-back, which name the summary's tree rows.
const (
	drainInterviewCmd = "abcd intent interview <id>"
	drainLookCmd      = "abcd <id>"
	drainDecisionCmd  = `abcd decide --adr "<title>"`
	drainRemedyCmd    = "abcd capture remedy <id>"
	drainDiscardCmd   = "abcd implement step --discard <lane>"
	drainStartCmd     = "abcd start"
)

// drainOffProfileWarning is the off-profile warning in a summary's few words.
const drainOffProfileWarning = "Session off a profile"

// drainMoveFacts caps the fact lines saying what one move did: the summary
// says the one or two that matter most, and --full says every one.
const drainMoveFacts = 2

// drainHandBackRow is one row of the hand-back tree, named by the command that
// clears it, in the order a tie between rows is broken in.
type drainHandBackRow struct {
	label   string
	command string
}

// drainHandBackRows are the rows a hand-back can fall under, by what clears it:
// an intent an earlier release's drain promoted is planned; a user-visible
// change is a person's, or the technical facilitator's on auto, to look at,
// what to look at written on the issue as its handed_back: line, and the
// drain mints nothing for it (dcn-2612161143490004, dcn-2612161203110730); a trust rule takes a
// decision record; a design finding or a second package takes a reviewed build,
// which is not held to one package; a lane out of fix rounds and one whose
// pull request was closed unmerged take a rewritten remedy, which re-admits
// the issue; a stuck lane is discarded; an issue
// whose found_at names no file has no command, its record's field being the
// fix; any other kind is in the detail.
var drainHandBackRows = []drainHandBackRow{
	{label: "Intents to plan", command: drainInterviewCmd},
	{label: "To look at", command: drainLookCmd},
	{label: "Needs a decision", command: drainDecisionCmd},
	{label: "Needs a build", command: drainBuildCmd},
	{label: "Remedy to rewrite", command: drainRemedyCmd},
	{label: "Stuck lanes", command: drainDiscardCmd},
	{label: "No file named"},
	{label: "Other", command: drainFullCmd},
}

// drainHandBackRowOf is the row (an index into drainHandBackRows) one
// hand-back counts under.
func drainHandBackRowOf(r loop.DrainRoute) int {
	switch {
	case r.Route == loop.RoutePromoted:
		return 0
	case r.Kind == claim.HandBackUserVisible:
		return 1
	case r.Route == loop.RouteDecisionRecord, r.Kind == claim.HandBackTrustRule:
		return 2
	case r.Kind == claim.HandBackDesignFinding, r.Kind == claim.HandBackSecondPackage:
		return 3
	case r.Kind == claim.HandBackUnachievable, r.Kind == claim.HandBackClosed:
		return 4
	case r.Kind == claim.HandBackStuck:
		return 5
	case r.From == loop.DrainFromReservation:
		return 6
	}
	return 7
}

// drainHandBackGroups is the hand-back tree: one row per command that clears
// a hand-back, largest first, a row counting nothing left out.
func drainHandBackGroups(handBacks []loop.DrainRoute) []summary.Group {
	counts := make([]int, len(drainHandBackRows))
	for _, r := range handBacks {
		counts[drainHandBackRowOf(r)]++
	}
	order := make([]int, 0, len(counts))
	for i, n := range counts {
		if n > 0 {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return counts[b] - counts[a] })
	groups := make([]summary.Group, 0, len(order))
	for _, i := range order {
		groups = append(groups, summary.Group{Label: drainHandBackRows[i].label, Count: counts[i], Sub: drainHandBackRows[i].command})
	}
	return groups
}

// drainMoveSummary is the bare move's plain text as a summary model: the title
// with the move made in grey, the session's warnings in a few words, what the
// move did in one or two facts, the drain's pull requests and hand-backs so
// far, the hand-backs broken into one row per command that clears them, and
// the one command to run next. offProfile is whether the session reads as off
// a profile while the away mode holds; now places a time the drain waits until.
func drainMoveSummary(res loop.DrainResult, offProfile bool, now time.Time) summary.Model {
	m := summary.Model{
		Title:    summary.Title{Name: "abcd drain", Mode: drainMoveMode(res)},
		Warnings: drainMoveWarnings(res, offProfile),
		Facts:    drainMoveFactLines(res, now),
	}
	groups := drainHandBackGroups(res.HandBacks)
	if res.Counts.PullRequests > 0 || len(res.HandBacks) > 0 {
		m.Headlines = []summary.Headline{
			{Mark: summary.MarkPositive, Label: "Pull requests", Count: res.Counts.PullRequests},
			{Mark: summary.MarkNegative, Label: "Handed back", Count: len(res.HandBacks), Groups: groups},
		}
	}
	m.Run = drainMoveRun(res, groups, now)
	return m
}

// drainMoveMode is the move the title names in grey: the drain ended, waits on
// origin, awaits a judgement, opened a lane, waits, or made one move.
func drainMoveMode(res loop.DrainResult) string {
	switch {
	case res.Stopped != "":
		return "ended"
	case res.OriginWait != nil:
		return "waiting on origin"
	case res.Start != nil:
		return "lane opened"
	case res.Judging != nil && !res.Judging.FencedEnd:
		return "judgement asked"
	case res.WaitingUntil != nil, res.NextEligibleAt != nil:
		return "waiting"
	}
	return "one move"
}

// drainMoveWarnings are the move's warnings in their short form: the session
// read as off a profile while the away mode holds (the whole line is behind
// --full and on stderr with --json), and a rule loosening abcd's floors (said
// in full on stderr whatever the mode, ruling H11).
func drainMoveWarnings(res loop.DrainResult, offProfile bool) []summary.Warning {
	var out []summary.Warning
	if offProfile {
		out = append(out, summary.Warning{Text: drainOffProfileWarning, Sub: drainStartCmd})
	}
	if len(res.Loosened) > 0 {
		out = append(out, summary.Warning{Text: "The rule loosens " + strings.Join(res.Loosened, ", ")})
	}
	return out
}

// drainMoveFactLines say what the move did, the one or two that matter most:
// the drain's end, a lane opened, a judgement taken (on another issue than
// the lane opened), hand-backs routed, lanes
// finished, a judgement awaited, the lanes in work, pull requests waiting and
// issues passed over; with none of them, that nothing is due and until when.
func drainMoveFactLines(res loop.DrainResult, now time.Time) []summary.Fact {
	var facts []summary.Fact
	if why := drainEndedWhy(res.Stopped); why != "" {
		facts = append(facts, summary.Fact{Value: "Drain", Noun: "ended", Sub: why})
	}
	if res.Start != nil && res.Lane != nil {
		facts = append(facts, summary.Fact{Count: 1, Noun: "lane opened", Sub: res.Lane.Issue})
	}
	if res.Judged != nil && (res.Lane == nil || res.Start == nil || res.Judged.Issue != res.Lane.Issue) {
		facts = append(facts, summary.Fact{Count: 1, Noun: "judgement taken", Sub: res.Judged.Issue})
	}
	if n := len(res.Routed); n > 0 {
		facts = append(facts, summary.Fact{Count: n, Noun: nounFor(n, "hand-back", "hand-backs"), Sub: "routed this move"})
	}
	if n := len(res.Finished); n > 0 {
		facts = append(facts, summary.Fact{Count: n, Noun: nounFor(n, "lane", "lanes") + " finished", Sub: "merged"})
	}
	if res.Judging != nil {
		facts = append(facts, summary.Fact{Count: 1, Noun: "judgement awaited", Sub: res.Judging.Issue})
	}
	if res.Start == nil && res.InWork.Count > 0 {
		f := summary.Fact{Count: res.InWork.Count, Noun: nounFor(res.InWork.Count, "lane", "lanes") + " in work"}
		if res.Lane != nil {
			f.Sub = res.Lane.Issue
		}
		facts = append(facts, f)
	}
	if n := len(res.Parked); n > 0 {
		facts = append(facts, summary.Fact{Count: n, Noun: nounFor(n, "pull request", "pull requests") + " waiting"})
	}
	if n := len(res.Passed); n > 0 {
		facts = append(facts, summary.Fact{Count: n, Noun: "passed over", Sub: drainFullCmd})
	}
	if len(facts) == 0 {
		facts = append(facts, drainNothingDue(res, now))
	}
	if len(facts) > drainMoveFacts {
		facts = facts[:drainMoveFacts]
	}
	return facts
}

// drainEndedWhy is why the drain ended, in a few words; "" while it runs.
func drainEndedWhy(stopped string) string {
	switch stopped {
	case "":
		return ""
	case loop.DrainStoppedCap:
		return "the cap is reached"
	case loop.DrainStoppedEmpty:
		return "nothing eligible is left"
	case loop.DrainStoppedOutage:
		return "the connection was lost"
	case loop.DrainStoppedOrigin:
		return "origin could not be read"
	}
	return stopped
}

// drainNothingDue is the fact of a move that did nothing: what it waits on
// and until when.
func drainNothingDue(res loop.DrainResult, now time.Time) summary.Fact {
	switch {
	case res.OriginWait != nil:
		return summary.Fact{Value: "Nothing", Noun: "planned", Sub: "origin unread"}
	case res.WaitingUntil != nil && res.Waiting == loop.DrainWaitCap:
		return summary.Fact{Value: "Nothing", Noun: "opened", Sub: "you hold your cap of reservations"}
	case res.WaitingUntil != nil && res.Waiting == loop.DrainWaitReview:
		return summary.Fact{Value: "Nothing", Noun: "opened", Sub: "a connected review waits"}
	case res.WaitingUntil != nil:
		return summary.Fact{Value: "Nothing", Noun: "opened", Sub: "the rest is held by others"}
	case res.NextEligibleAt != nil:
		return summary.Fact{Value: "Nothing", Noun: "due", Sub: "until " + drainClock(*res.NextEligibleAt, now)}
	}
	return summary.Fact{Value: "Nothing", Noun: "to do"}
}

// drainMoveRun is the one command to run next: the host's answer to the
// judgement awaited; once the drain has ended, the outage shown, the largest
// hand-back row's command or the dry run; a lane in work driven a step; and
// otherwise the next move, at the time it is due when the drain waits.
func drainMoveRun(res loop.DrainResult, groups []summary.Group, now time.Time) summary.Run {
	switch {
	case res.Judging != nil && res.Judging.FencedEnd:
		return summary.Run{Command: "abcd drain"}
	case res.Judging != nil:
		return summary.Run{Command: "abcd drain --judgement " + res.Judging.Answer}
	case res.Stopped == loop.DrainStoppedOutage:
		return summary.Run{Command: "abcd implement outage"}
	case res.Stopped == loop.DrainStoppedEmpty && len(groups) > 0 && groups[0].Sub != "":
		return summary.Run{Command: groups[0].Sub}
	case res.Stopped == loop.DrainStoppedEmpty:
		return summary.Run{Command: "abcd drain --dry-run"}
	case res.Stopped != "":
		return summary.Run{Command: "abcd drain"}
	}
	if at := drainNextAt(res); at != nil {
		return summary.Run{Command: "abcd drain", Sub: "at " + drainClock(*at, now)}
	}
	if res.Lane != nil && res.Lane.Outcome == loop.DrainLaneInProgress && res.Lane.RunID != "" {
		return summary.Run{Command: "abcd implement step --run " + res.Lane.RunID}
	}
	return summary.Run{Command: "abcd drain"}
}

// drainNextAt is when a waiting drain looks again: origin's next probe, the
// end of a wait at the cap or on held work, or the next window.
func drainNextAt(res loop.DrainResult) *time.Time {
	switch {
	case res.OriginWait != nil:
		return &res.OriginWait.NextProbeAt
	case res.WaitingUntil != nil:
		return res.WaitingUntil
	}
	return res.NextEligibleAt
}

// drainClock is t on the local clock as a reader of the summary places it:
// the time alone on today's date, else the day and the time.
func drainClock(t, now time.Time) string {
	t = t.In(now.Location())
	if y, m, d := t.Date(); y == now.Year() && m == now.Month() && d == now.Day() {
		return t.Format("15:04")
	}
	return t.Format("Mon 2 Jan 15:04")
}

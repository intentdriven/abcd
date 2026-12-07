package cli

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labDrainMove is a move over a drain the size of the one the person ran on
// 7 Dec 2026: 189 lanes opened, 120 of them pull requests, 61 hand-backs and
// 560 issues the rule hands back, with this move opening one more lane and
// the session reading as off a profile.
func labDrainMove() loop.DrainResult {
	res := loop.DrainResult{State: ".abcd/.work.local/run/drain.json", Rule: "dcn-1", Order: "by category, then severity"}
	for i := range 189 {
		l := loop.DrainLane{Issue: fmt.Sprintf("iss-26120712%08d", i), RunID: fmt.Sprintf("run-26120712%08d", i), Outcome: loop.DrainLaneHandedBack}
		if i < 120 {
			l.Outcome, l.PR = loop.DrainLanePullRequest, 1000+i
		}
		res.Lanes = append(res.Lanes, l)
	}
	last := res.Lanes[188]
	last.Outcome = loop.DrainLaneInProgress
	res.Lanes[188] = last
	res.Lane = &last
	res.Start = &loop.StartResult{}
	add := func(n int, r loop.DrainRoute) {
		for range n {
			res.HandBacks = append(res.HandBacks, r)
		}
	}
	add(22, loop.DrainRoute{From: "lane", Kind: claim.HandBackUserVisible, Route: loop.RoutePromoted})
	add(14, loop.DrainRoute{From: "lane", Kind: claim.HandBackTrustRule, Route: loop.RouteDecisionRecord})
	add(9, loop.DrainRoute{From: "lane", Kind: claim.HandBackDesignFinding, Route: loop.RouteHome})
	add(3, loop.DrainRoute{From: "lane", Kind: claim.HandBackSecondPackage, Route: loop.RouteHome})
	add(6, loop.DrainRoute{From: "lane", Kind: claim.HandBackUnachievable, Route: loop.RouteHome})
	add(2, loop.DrainRoute{From: "lane", Kind: claim.HandBackClosed, Route: loop.RouteHome})
	add(3, loop.DrainRoute{From: "lane", Kind: claim.HandBackStuck, Route: loop.RouteHome})
	add(2, loop.DrainRoute{From: loop.DrainFromReservation, Kind: "no-found-at", Route: loop.RouteHome})
	for range 560 {
		res.Flags = append(res.Flags, loop.DrainRoute{From: "field", Kind: string(capture.RuleCategory), Route: loop.RouteRule})
	}
	res.Counts = loop.DrainCounts{LanesOpened: 189, InProgress: 1, PullRequests: 120, LanesHandedBack: 68, RuleFlags: 560}
	res.InWork = loop.LanesInWork{Count: 1, Limit: 1}
	return res
}

// drainNow is the clock the move summaries are read at.
var drainNow = time.Date(2026, 12, 7, 9, 30, 0, 0, time.Local)

// TestDrainMoveSummaryIsTheApprovedStyle: a move over a drain the size of the
// person's draws the approved layout at 52 columns: the move in grey beside
// the title, the off-profile warning in a few words with the command that
// clears it, what the move did, the pull requests and hand-backs so far, the
// hand-backs broken into one row per command that clears them, largest first,
// and the step that drives the lane opened. No lane row, no flag and no prose.
func TestDrainMoveSummaryIsTheApprovedStyle(t *testing.T) {
	got := summary.Render(drainMoveSummary(labDrainMove(), true, drainNow), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "the move at 52 columns", got, []string{
		"",
		"  abcd drain lane opened",
		"",
		"  ! Session off a profile",
		"    abcd start",
		"",
		"  1 lane opened",
		"  iss-2612071200000188",
		"",
		"  ✓ Pull requests  120",
		"  ✗ Handed back     61",
		"     ├─ Intents to plan      22",
		"     │  abcd intent interview <id>",
		"     ├─ Needs a decision     14",
		`     │  abcd decide --adr "<title>"`,
		"     ├─ Needs a build        12",
		"     │  abcd build <id>",
		"     ├─ Remedy to rewrite     8",
		"     │  abcd capture remedy <id>",
		"     ├─ Stuck lanes           3",
		"     │  abcd implement step --discard <lane>",
		"     └─ No file named         2",
		"",
		"  Run abcd implement step --run run-2612071200000188",
	})
	if w := widest(got); w > 52 {
		t.Errorf("a line at 52 columns is %d wide", w)
	}
}

// TestDrainMoveSummaryAtFortyColumns: a window of 40 columns narrows the
// table, every line within it.
func TestDrainMoveSummaryAtFortyColumns(t *testing.T) {
	got := summary.Render(drainMoveSummary(labDrainMove(), true, drainNow), summary.Frame{Width: 40, Mode: term.Mono})
	sameLines(t, "the tree at 40 columns", got[9:13], []string{
		"  ✓ Pull requests  120",
		"  ✗ Handed back     61",
		"     ├─ Intents to plan      22",
		"     │  abcd intent interview <id>",
	})
	if w := widest(got); w > 52 {
		t.Errorf("a line at 40 columns is %d wide:\n%s", w, strings.Join(got, "\n"))
	}
	for _, l := range got {
		if w := len([]rune(l)); w > 40 && !strings.Contains(l, "abcd ") {
			t.Errorf("a line that is no command is %d wide at 40 columns: %q", w, l)
		}
	}
}

// TestDrainMoveSummaryInColour: in colour the title, the warning, the
// headlines and the Run line are painted through the palette.
func TestDrainMoveSummaryInColour(t *testing.T) {
	got := strings.Join(summary.Render(drainMoveSummary(labDrainMove(), true, drainNow), summary.Frame{Width: 52, Mode: term.Ansi16}), "\n")
	p := term.Ansi16
	for _, want := range []string{
		"  " + p.Paint(term.RoleTitle, "abcd drain") + " " + p.Paint(term.RoleMode, "lane opened"),
		"  " + p.Paint(term.RoleWarningMark, "!") + " " + p.Paint(term.RoleWarning, "Session off a profile"),
		"  " + p.Paint(term.RolePositive, "✓ Pull requests") + "  " + p.Paint(term.RoleCount, "120"),
		"  " + p.Paint(term.RoleNegative, "✗ Handed back") + "     " + p.Paint(term.RoleCount, "61"),
		"  " + p.Paint(term.RoleTitle, "Run") + " " + p.Paint(term.RoleRun, "abcd implement step --run run-2612071200000188"),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the move in colour lacks %q:\n%s", want, got)
		}
	}
}

// TestDrainMoveSummaryWaits: a move with nothing due says so and until when,
// and runs the drain again at that time; a judgement awaited runs the host's
// answer; an ended drain says why and names the largest row's command; and a
// first move with nothing so far draws no headline.
func TestDrainMoveSummaryWaits(t *testing.T) {
	res := labDrainMove()
	res.Start, res.Lane, res.InWork = nil, nil, loop.LanesInWork{Limit: 1}
	at := drainNow.Add(35 * time.Minute)
	res.NextEligibleAt = &at
	m := drainMoveSummary(res, false, drainNow)
	if m.Title.Mode != "waiting" || len(m.Warnings) != 0 || len(m.Facts) != 1 ||
		m.Facts[0].Value+" "+m.Facts[0].Noun+"|"+m.Facts[0].Sub != "Nothing due|until 10:05" ||
		m.Run != (summary.Run{Command: "abcd drain", Sub: "at 10:05"}) {
		t.Errorf("a paused move: %+v", m)
	}
	tomorrow := drainNow.Add(24 * time.Hour)
	if got := drainClock(tomorrow, drainNow); got != "Tue 8 Dec 09:30" {
		t.Errorf("a time on another day: %q", got)
	}

	res = labDrainMove()
	res.Start, res.Lane = nil, nil
	res.Judging = &loop.DrainJudging{Issue: "iss-7", Answer: ".abcd/.work.local/run/drain-judgement.json"}
	m = drainMoveSummary(res, false, drainNow)
	if m.Title.Mode != "judgement asked" || m.Run.Command != "abcd drain --judgement .abcd/.work.local/run/drain-judgement.json" {
		t.Errorf("a judgement awaited: %+v", m)
	}

	res = labDrainMove()
	res.Start, res.Lane, res.Stopped = nil, nil, loop.DrainStoppedEmpty
	m = drainMoveSummary(res, false, drainNow)
	if m.Title.Mode != "ended" || m.Facts[0].Sub != "nothing eligible is left" || m.Run.Command != drainInterviewCmd {
		t.Errorf("an ended drain: %+v", m)
	}
	res.Stopped = loop.DrainStoppedOutage
	if m := drainMoveSummary(res, false, drainNow); m.Run.Command != "abcd implement outage" {
		t.Errorf("a drain ended on an outage: %+v", m.Run)
	}

	if m := drainMoveSummary(loop.DrainResult{}, false, drainNow); len(m.Headlines) != 0 || m.Run.Command != "abcd drain" {
		t.Errorf("a first move with nothing so far: %+v", m)
	}
}

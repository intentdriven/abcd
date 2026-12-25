package drivescreen

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The start (spc-2611251805244246, "The start, the header and the log";
// criteria 1 and 5b): at most seven lines, none wrapping at 50 columns, the
// full plan on `?`, the header after the yes and the log's path once.

// endAt is the end the tests' plans name: 14:30 UTC, 15:30 on a machine an
// hour east.
var endAt = time.Date(2026, 12, 9, 14, 30, 0, 0, time.UTC).In(time.FixedZone("here", 3600))

// longestPlan is a plan with the longest values a drive can give the start:
// a cap of three digits, runs of five, an end under --until and a profile
// name of 64 characters.
func longestPlan() Plan {
	return Plan{
		Cap:       999,
		Runs:      99999,
		End:       time.Date(2026, 12, 9, 23, 59, 59, 0, time.UTC),
		EndSource: "--until",
		Runner:    "claude",
		Profile:   strings.Repeat("p", 60) + "-end",
		Reviewers: []string{"ruthless-reviewer", "security-reviewer"},
		Rows:      planRows(),
	}
}

// planRows are labelled lines of the full plan with long values, one for
// each label the drive's start holds.
func planRows() []Row {
	return []Row{
		{"cap", "999 lane(s) in all, across the drains this drive works (--max)"},
		{"estimate", "about 99999 agent run(s) if nothing fails; retries through failures and short probes of a limit add to it"},
		{"bound", "ends at 2026-12-09T23:59:59Z, --until; waits through limits and outages until then; a time, not a limit on what it spends"},
		{"drain", "in progress, began 2026-11-30T09:00:00Z (2 days ago), last moved 2026-12-02T06:00:00Z (3 hours ago), 2 lanes opened, pace 120/0 minutes with 2 sub-agents, a cap of 5 lanes"},
		{"default", "origin could not be asked which branch is its default, so no repository figure for drive.until_days was read"},
		{"restart", "a reboot, a logout or a crash ends the drive, and nothing starts it again; to carry on to the same end, type abcd drain --drive --until 2026-12-09T23:59:59Z --profile second"},
		{"holds", "1 lane in work; 10 reservations per person (default), as this checkout last fetched them"},
		{"review", "ruthless-reviewer and security-reviewer: research (vendor/model-a, effort high) and default (vendor/model-b, effort high); judge top (vendor/model-c, effort high)"},
		{"runner", "claude"},
		{"route", "the subscription logged in there, on the separate login <the abcd home>/profiles/second"},
		{"profile", "second, a separate login and settings on this one account; a stage's shell reads what this account can"},
		{"gates", "a change to the Makefile, scripts/ or the hooks is not a drive's: it needs a person's own session"},
		{"first", "one short live launch checks the tools, the guard and the shell, on the same subscription"},
		{"settings", "this machine's runner settings, provider blocks and denylist are read now and hold until the drive ends"},
		{"updates", "a harness update during the run carries on only where the new file has the same signing team"},
		{"releases", "asks the release origin about once an hour, at a lane boundary (--no-self-update turns it off)"},
		{"others", "any other drive on this profile ends when this one moves to a new release, whatever flags it has"},
	}
}

// shortPlan is a plan with everyday values.
func shortPlan() Plan {
	return Plan{Cap: 8, Runs: 40, End: endAt, EndSource: "default", Runner: "claude", Profile: "second",
		Reviewers: []string{"ruthless-reviewer", "security-reviewer"}}
}

// startStrings are the start's lines as text.
func startStrings(p Plan, f Frame) []string {
	var out []string
	for _, l := range StartLines(p, f) {
		out = append(out, l.text())
	}
	return out
}

// planRow is one row of the plan's tree as text.
func planRow(branch, label, value, why string) string {
	return fmt.Sprintf("  %s %-7s  %-18s %s", branch, label, value, why)
}

// The start is the plan as a tree under the command: a grey label, the value,
// and why in grey, one row each, and the question a bold Start? with its keys.
func TestStartLinesAreThePlanAsATree(t *testing.T) {
	p := shortPlan()
	f := Frame{Cols: 80, UTF8: true, Color: term.Ansi16}
	got := startStrings(p, f)
	want := []string{
		"  abcd drain --drive",
		planRow("├─", "Lanes", "up to 8", "about 40 agent runs"),
		planRow("├─", "Ends", "Wed 9 Dec 15:30", "default"),
		planRow("├─", "Runs on", "claude", "login second"),
		planRow("├─", "Review", "2 reviewers", "ruthless and security reviewers"),
		planRow("└─", "Credits", "may be billed", "past plan limit"),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the start reads:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	ls := StartLines(p, f)
	if ls[0][1].Style != Bold || ls[1][1].Style != Grey || ls[1][2].Style != Grey || ls[1][3].Style != (Style{}) || ls[1][4].Style != Grey {
		t.Errorf("the start's styles are %+v and %+v", ls[0], ls[1])
	}
	p.Cap, p.Runs = 0, 1
	if got := startStrings(p, f)[1]; got != planRow("├─", "Lanes", "no cap", "about 1 agent run a lane") {
		t.Errorf("with no cap the lanes line reads a lane's runs: %q", got)
	}
	q := LaunchKeys(f)
	if q.text() != "  ESC cancel   y start   ? plan" || q[1].Style != KeyStyle || q[3].Style != Grey {
		t.Errorf("the question reads %q", q.text())
	}
}

// Each header a drive draws names the abcd that runs, grey after the command
// at a terminal and as text in plain output (iss-2612111525367881).
func TestTheDrivesHeadersNameTheAbcdThatRuns(t *testing.T) {
	f := Frame{Cols: 80, UTF8: true}
	p := shortPlan()
	p.Version = "main@3296db9 dogfood"
	head := StartLines(p, f)[0]
	if head.text() != "  abcd drain --drive  main@3296db9 dogfood" || head[1].Style != Bold || head[len(head)-1].Style != Grey {
		t.Errorf("the start's title reads %q, %+v", head.text(), head)
	}
	if got := PlanLines(p, Frame{})[0]; got != "abcd drain --drive  main@3296db9 dogfood - works through this repository's issues with no further input:" {
		t.Errorf("the plain plan's heading reads %q", got)
	}
	if got := PlanLines(p, f)[0]; !strings.HasPrefix(got, "abcd drain --drive main@3296db9 dogfood · works through") {
		t.Errorf("the plan's heading reads %q", got)
	}
	at := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	if got := HeaderLine(Frame{}, "v0.18.3", 9, at); !strings.HasPrefix(got, "abcd drain --drive  v0.18.3 - 9 eligible") {
		t.Errorf("the plain header reads %q", got)
	}
	h := BoardHead{Version: "v0.18.3"}
	if got := f.headLines(mockModel(false, false), h, "")[0]; got.text() != "  abcd drain  v0.18.3" || got[len(got)-1].Style != Grey {
		t.Errorf("the board's title reads %q", got.text())
	}
	if got := f.HelpLines(h)[0].text(); got != "  abcd drain  v0.18.3" {
		t.Errorf("the help's title reads %q", got)
	}
}

// TestTheStartsEndIsLocalAtATerminalAndUTCInPlainOutput: the end reads against
// the clock in the room; plain output gives the instant with its zone.
func TestTheStartsEndIsLocalAtATerminalAndUTCInPlainOutput(t *testing.T) {
	if got := startStrings(shortPlan(), Frame{Cols: 50, UTF8: true})[2]; !strings.Contains(got, "Wed 9 Dec 15:30") {
		t.Errorf("at a terminal the end reads %q", got)
	}
	if got := startStrings(shortPlan(), Frame{})[2]; !strings.Contains(got, "2026-12-09T14:30:00Z") {
		t.Errorf("in plain output the end reads %q", got)
	}
	if got := startStrings(shortPlan(), Frame{Cols: 50, UTF8: true, Look: LookPlain})[2]; !strings.Contains(got, "2026-12-09T14:30:00Z") {
		t.Errorf("in the plain look the end reads %q", got)
	}
}

// TestInANarrowTerminalTheStartsEndAndTheHeaderReadOneClock: from 20 to 49
// columns the start is written whole, and its end still reads on the room's
// clock, as the header after the yes does, never in UTC beside a local header.
func TestInANarrowTerminalTheStartsEndAndTheHeaderReadOneClock(t *testing.T) {
	for _, cols := range []int{MinWidth, 30, 49} {
		f := Frame{Cols: cols, UTF8: true}
		if got := startStrings(shortPlan(), f)[2]; !strings.Contains(got, "Wed 9 Dec 15:30") {
			t.Errorf("at %d columns the end reads %q", cols, got)
		}
		if got := HeaderLine(f, "", 3, endAt); cols == 49 && !strings.HasSuffix(got, "started 15:30") {
			t.Errorf("at %d columns the header reads %q", cols, got)
		}
		if got := f.Clock(endAt); got != "15:30" {
			t.Errorf("at %d columns the header's clock reads %q", cols, got)
		}
	}
}

// TestBelowFiftyColumnsTheStartAndTheLogsPathAreWhole: in a window narrower
// than 50 nothing the yes covers is cut, the estimate, the end and "a lane"
// among it, and nor is where the log is: the lines are whole, as in plain
// output, and the terminal wraps them.
func TestBelowFiftyColumnsTheStartAndTheLogsPathAreWhole(t *testing.T) {
	const rel = ".abcd/.work.local/logs/drain-drive-20261112T080000Z.log"
	for _, width := range []int{22, 30, 49} {
		for _, c := range []struct {
			cap, runs int
			lanes     string
		}{{0, 1, "about 1 agent run a lane"}, {8, 40, "about 40 agent runs"}} {
			p := shortPlan()
			p.Cap, p.Runs = c.cap, c.runs
			text := strings.Join(startStrings(p, Frame{Cols: width, UTF8: true}), "\n")
			// The end reads on the room's clock at any terminal, as the
			// header after the yes does.
			for _, fact := range []string{c.lanes, "Wed 9 Dec 15:30", "login second", "ruthless and security reviewers"} {
				if !strings.Contains(text, fact) {
					t.Errorf("width %d: the start does not hold %q whole:\n%s", width, fact, text)
				}
			}
			if strings.Contains(text, "…") {
				t.Errorf("width %d: the start is cut:\n%s", width, text)
			}
		}
		if got := LogLines(Frame{Cols: width, UTF8: true}, rel); len(got) != 1 || got[0] != "log "+rel {
			t.Errorf("width %d: the log's path is not one whole line: %q", width, got)
		}
	}
}

func TestInPlainOutputTheStartIsUncut(t *testing.T) {
	p := longestPlan()
	lines := startStrings(p, Frame{UTF8: true})
	if len(lines) != 6 {
		t.Fatalf("plain output's start is %d lines", len(lines))
	}
	if !strings.Contains(lines[3], p.Profile) {
		t.Errorf("plain output keeps the profile whole: %q", lines[3])
	}
	if cut := startStrings(p, Frame{Cols: 50, UTF8: true})[3]; strings.Contains(cut, p.Profile) || !strings.HasSuffix(cut, "…") {
		t.Errorf("at a terminal the profile is cut: %q", cut)
	}
	if cut := startStrings(p, Frame{Cols: 50})[3]; !strings.HasSuffix(cut, "...") {
		t.Errorf("under the ASCII glyphs the cut ends on the ASCII ellipsis: %q", cut)
	}
}

func TestTheStartMasksItsFreeText(t *testing.T) {
	p := longestPlan()
	p.Profile = "second\x1b[2J"
	p.Reviewers = []string{"ruthless-reviewer\x1b[5A"}
	p.Rows = append(p.Rows, Row{"route\x1b]0;x\a", "a route\x1b[31m in red"})
	for _, f := range []Frame{{}, {Cols: 50, UTF8: true}, {Cols: 80}} {
		lines := append(startStrings(p, f), PlanLines(p, f)...)
		lines = append(lines, LogLines(f, ".abcd/.work.local/logs/\x1b[2Jx.log")...)
		for _, l := range lines {
			if r, ok := controlFree(l); !ok {
				t.Errorf("frame %+v: a line carries %U: %q", f, r, l)
			}
		}
	}
}

func TestPlanLinesHoldEveryLabelAndNoLineOverTheWindow(t *testing.T) {
	p := longestPlan()
	for _, width := range []int{50, 80, 120} {
		f := Frame{Cols: width, UTF8: true}
		lines := PlanLines(p, f)
		text := strings.Join(lines, "\n")
		for _, r := range p.Rows {
			if !strings.Contains("\n"+text, "\n  "+r.Label+":") {
				t.Errorf("width %d: the plan has no %q line:\n%s", width, r.Label, text)
			}
		}
		for _, l := range lines {
			if f.Columns(l) >= width {
				t.Errorf("width %d: a line of %d columns: %q", width, f.Columns(l), l)
			}
		}
		// Wrapped at word breaks: the words are the plain plan's words, none split.
		if got, want := strings.Fields(text), strings.Fields(strings.Join(PlanLines(p, Frame{UTF8: true}), "\n")); strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("width %d: the wrapped plan's words are not the plan's:\n%s", width, text)
		}
	}
}

// TestAWordWiderThanThePlansRoomIsBrokenNotLost: a word longer than the room
// (a path, a long profile name) is broken across lines at the window, so no
// line runs past it and every character of the word is still there.
func TestAWordWiderThanThePlansRoomIsBrokenNotLost(t *testing.T) {
	long := strings.Repeat("abcdefghij", 12)
	p := Plan{Rows: []Row{{"route", "the login at /" + long + " and after"}}}
	for _, f := range []Frame{{Cols: 50, UTF8: true}, {Cols: 50}, {Cols: 21}} {
		lines := PlanLines(p, f)
		for _, l := range lines {
			if f.Columns(l) >= f.Cols {
				t.Errorf("width %d: a line of %d columns: %q", f.Cols, f.Columns(l), l)
			}
		}
		joined := strings.ReplaceAll(strings.Join(lines[1:], ""), " ", "")
		if !strings.Contains(joined, "/"+long+"andafter") {
			t.Errorf("width %d: the long word is not kept whole across its lines:\n%s", f.Cols, strings.Join(lines, "\n"))
		}
	}
}

func TestPlanLinesInPlainOutputAreTheLabelledLinesWhole(t *testing.T) {
	lines := PlanLines(Plan{Rows: []Row{{"cap", "none: the drive opens lanes until its end time"}, {"runner", "claude"}, {"settings", "read now"}}}, Frame{})
	want := []string{
		"abcd drain --drive works through this repository's issues with no further input:",
		"  cap:      none: the drive opens lanes until its end time",
		"  runner:   claude",
		"  settings: read now",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("the plain plan reads:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

// TestAnASCIIFrameStartWritesNoByteAboveASCII: under a locale that is not
// UTF-8 nothing of the start, the plan, the header or the log's path carries a
// byte past ASCII, a foreign label of the plan included.
func TestAnASCIIFrameStartWritesNoByteAboveASCII(t *testing.T) {
	const foreign = "Zoë\u2019s «route» 東京"
	p := longestPlan()
	p.Profile, p.Runner, p.EndSource, p.Reviewers = foreign, foreign, foreign, []string{foreign}
	p.Rows = append(p.Rows, Row{"route", foreign}, Row{foreign, "a label past ASCII"})
	for _, f := range []Frame{{Cols: 80}, {Cols: 50}, {Cols: 30}, {}} {
		lines := append(startStrings(p, f), PlanLines(p, f)...)
		lines = append(lines, HeaderLine(f, "", 9, endAt))
		lines = append(lines, LogLines(f, ".abcd/.work.local/logs/"+foreign+".log")...)
		for _, l := range lines {
			for i := 0; i < len(l); i++ {
				if l[i] >= 0x80 {
					t.Errorf("frame %+v: a byte past ASCII in %q", f, l)
					break
				}
			}
		}
	}
}

func TestTheStartHeaderNamesTheEligibleIssuesAndTheClock(t *testing.T) {
	at := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC).In(time.FixedZone("here", 3600))
	for _, c := range []struct {
		f      Frame
		issues int
		want   string
	}{
		{Frame{Cols: 50, UTF8: true}, 9, "abcd drain --drive · 9 eligible · started 09:00"},
		{Frame{Cols: 80}, 1, "abcd drain --drive - 1 eligible - started 09:00"},
		{Frame{UTF8: true}, 9, "abcd drain --drive - 9 eligible - started 2026-12-02T08:00:00Z"},
		{Frame{Cols: 80, UTF8: true}, 0, "abcd drain --drive · 0 eligible · started 09:00"},
		{Frame{Cols: 80, UTF8: true}, -1, "abcd drain --drive · started 09:00"},
	} {
		if got := HeaderLine(c.f, "", c.issues, at); got != c.want {
			t.Errorf("frame %+v, %d issues: the header reads %q, want %q", c.f, c.issues, got, c.want)
		}
	}
	f := Frame{Cols: 30, UTF8: true}
	if got := HeaderLine(f, "", 99999, at); f.Columns(got) >= 30 {
		t.Errorf("at 30 columns the header is %d columns: %q", f.Columns(got), got)
	}
}

func TestLogLinesAreTwoAtFiftyColumnsAndOneAtEighty(t *testing.T) {
	const rel = ".abcd/.work.local/logs/drain-drive-20261112T080000Z.log"
	f := Frame{Cols: 50, UTF8: true}
	got := LogLines(f, rel)
	want := []string{"log .abcd/.work.local/logs/", "    drain-drive-20261112T080000Z.log"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("at 50 columns the path reads:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, l := range got {
		if f.Columns(l) >= 50 {
			t.Errorf("a line of %d columns: %q", f.Columns(l), l)
		}
	}
	// A numbered log, -001 to -099, still fits the two lines at 50.
	if got := LogLines(f, ".abcd/.work.local/logs/drain-drive-20261112T080000Z-099.log"); len(got) != 2 || f.Columns(got[1]) >= 50 {
		t.Errorf("a numbered log at 50 columns: %q", got)
	}
	if got := LogLines(Frame{Cols: 80, UTF8: true}, rel); len(got) != 1 || got[0] != "log "+rel {
		t.Errorf("at 80 columns the path is one line: %q", got)
	}
	if got := LogLines(Frame{}, rel); len(got) != 1 || got[0] != "log "+rel {
		t.Errorf("plain output says the path in one line: %q", got)
	}
}

// TestTheHeaderSaysTheCountIsOfTheEligible: the count after the yes is of the
// eligible issues, below the ledger's open count, and the header says so
// (iss-2612071554256792).
func TestTheHeaderSaysTheCountIsOfTheEligible(t *testing.T) {
	at := time.Date(2026, 12, 7, 15, 50, 0, 0, time.UTC).In(time.FixedZone("here", 0))
	got := HeaderLine(Frame{Cols: 80, UTF8: true}, "", 988, at)
	if want := "abcd drain --drive · 988 eligible · started 15:50"; got != want {
		t.Errorf("the header reads %q, want %q", got, want)
	}
}

// The start says, before the yes, that usage credits may be billed, in a label
// and a value that are whole at 50 columns, at 80 and in plain output, and the
// start stays at most seven lines, the question among them
// (iss-2612240537541421).
func TestTheStartNamesUsageCredits(t *testing.T) {
	for _, f := range []Frame{{Cols: 50, UTF8: true}, {Cols: 50}, {Cols: 80, UTF8: true}, {UTF8: true}} {
		for _, p := range []Plan{shortPlan(), longestPlan()} {
			lines := startStrings(p, f)
			if len(lines)+1 > 7 {
				t.Errorf("frame %+v: the start and its question are %d lines", f, len(lines)+1)
			}
			text := strings.Join(lines, "\n")
			for _, want := range []string{" Credits ", " may be billed ", " past plan limit"} {
				if !strings.Contains(text, want) {
					t.Errorf("frame %+v: the start does not hold %q:\n%s", f, want, text)
				}
			}
		}
	}
}

package drivescreen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The screens of the approved terminal mock of the live drive screen (the 11
// Dec round), drawn by the package from a drive shaped like the mock's and
// kept painted under testdata/screens, one file a screen, so each can be laid
// beside the mock's own output, colours and all. -update writes them.

// mockAt is the mock's clock: 10:41 on 11 Dec.
var mockAt = time.Date(2026, 12, 11, 10, 41, 0, 0, time.UTC)

// mockFrame is an 80 by 24 terminal of sixteen colours.
var mockFrame = Frame{Cols: 80, Rows: 24, UTF8: true, Color: term.Ansi16}

// mockClock is hh:mm:ss on the mock's day.
func mockClock(h, m, s int) time.Time { return time.Date(2026, 12, 11, h, m, s, 0, time.UTC) }

// mockHead is the drive the mock's title names.
func mockHead(prior int) BoardHead {
	return BoardHead{Start: mockClock(10, 29, 0), Lanes: prior, Since: time.Date(2026, 12, 7, 22, 7, 0, 0, time.UTC),
		Resume:    "abcd drain --drive --until 2026-12-14T15:50:27Z --profile drive",
		Login:     Step{Done: true, Took: 3 * time.Second, Note: "claude answered on login drive"},
		History:   Step{Done: true, Took: time.Second, Note: "26 lanes since 7 Dec"},
		Reviewers: []string{"ruthless-reviewer", "security-reviewer"}, Version: mockVersion}
}

const mockIssue = "iss-2610262032111048"

// mockVersion is the abcd the mock names on its title lines.
const mockVersion = "v0.18.3"

// mockLane is the mock's lane 1, at its implement's second round, or failed
// at its third validate where failed is set.
func mockLane(m *Model, failed bool) {
	ev := func(at time.Time, e Event) {
		e.At, e.Issue, e.Run, e.Lane = at, mockIssue, "run-2612111031001048", "lane-1"
		m.Apply(e)
	}
	ev(mockClock(10, 31, 0), Event{Kind: KindOpened, Title: "The mental model says a standalone intent ships as one spec; itd-2609 says otherwise"})
	ev(mockClock(10, 31, 2), Event{Kind: KindStageStarted, Stage: "worktree", Round: 1})
	ev(mockClock(10, 31, 14), Event{Kind: KindStageDone, Stage: "worktree", Round: 1})
	ev(mockClock(10, 31, 14), Event{Kind: KindStageStarted, Stage: "brief", Round: 1})
	ev(mockClock(10, 32, 2), Event{Kind: KindStageDone, Stage: "brief", Round: 1})
	ev(mockClock(10, 32, 2), Event{Kind: KindStageStarted, Stage: "implement", Round: 1})
	ev(mockClock(10, 35, 11), Event{Kind: KindStageDone, Stage: "implement", Round: 1})
	ev(mockClock(10, 35, 11), Event{Kind: KindStageStarted, Stage: "validate", Round: 1})
	ev(mockClock(10, 36, 5), Event{Kind: KindRoundFailed, Stage: "validate", Round: 1})
	ev(mockClock(10, 36, 30), Event{Kind: KindStageStarted, Stage: "implement", Round: 2})
	ev(mockClock(10, 39, 0), Event{Kind: KindActivity, Stage: "implement", Activity: "edited a file"})
	for _, s := range []int{0, 20, 40} {
		ev(mockClock(10, 40, s), Event{Kind: KindActivity, Stage: "implement", Activity: "ran a command"})
	}
	ev(mockClock(10, 41, 0), Event{Kind: KindActivity, Stage: "implement", Activity: "ran a command"})
	if !failed {
		return
	}
	ev(mockClock(10, 41, 30), Event{Kind: KindStageDone, Stage: "implement", Round: 2})
	ev(mockClock(10, 41, 30), Event{Kind: KindStageStarted, Stage: "implement", Round: 3})
	ev(mockClock(10, 41, 30), Event{Kind: KindStageDone, Stage: "implement", Round: 3})
	ev(mockClock(10, 41, 30), Event{Kind: KindStageStarted, Stage: "validate", Round: 3})
	ev(mockClock(10, 52, 0), Event{Kind: KindRoundFailed, Stage: "validate", Round: 3})
	ev(mockClock(10, 52, 0), Event{Kind: KindSetAside, Cause: "validate failed three rounds; handed back for a person"})
}

// mockLandFail is the mock's lane whose pull request opened and whose merge
// queue failed: implement in two rounds, validate, the landing's review, the
// pull request, then the queue dropping it at 14:02. Where reviewFail is set
// the landing's review is the mock's instead: the ruthless reviewer ships and
// the security reviewer asks for two fixes at 13:58.
func mockLandFail(reviewFail bool) *Model {
	m := &Model{}
	m.Apply(Event{At: mockClock(10, 29, 30), Kind: KindJudged, Eligible: 984})
	ev := func(h, mi, s int, e Event) {
		e.At, e.Issue, e.Run, e.Lane = mockClock(h, mi, s), mockIssue, "run-2612111031001048", "lane-1"
		m.Apply(e)
	}
	ev(10, 31, 0, Event{Kind: KindOpened, Title: "The mental model says a standalone intent ships as one spec; itd-2609 says otherwise"})
	ev(10, 31, 2, Event{Kind: KindStageStarted, Stage: "worktree", Round: 1})
	ev(10, 31, 14, Event{Kind: KindStageDone, Stage: "worktree", Round: 1})
	ev(10, 31, 14, Event{Kind: KindStageStarted, Stage: "brief", Round: 1})
	ev(10, 32, 2, Event{Kind: KindStageDone, Stage: "brief", Round: 1})
	ev(10, 32, 2, Event{Kind: KindStageStarted, Stage: "implement", Round: 1})
	ev(11, 20, 2, Event{Kind: KindStageDone, Stage: "implement", Round: 1})
	ev(11, 20, 2, Event{Kind: KindStageStarted, Stage: "validate", Round: 1})
	ev(11, 20, 2, Event{Kind: KindRoundFailed, Stage: "validate", Round: 1})
	ev(11, 20, 2, Event{Kind: KindStageStarted, Stage: "implement", Round: 2})
	ev(12, 10, 2, Event{Kind: KindStageDone, Stage: "implement", Round: 2})
	ev(12, 10, 2, Event{Kind: KindStageStarted, Stage: "validate", Round: 2})
	ev(12, 18, 2, Event{Kind: KindStageDone, Stage: "validate", Round: 2})
	ev(12, 18, 2, Event{Kind: KindNote, Stage: "land", Landing: LandingReview})
	if reviewFail {
		ev(13, 40, 0, Event{Kind: KindStageStarted, Stage: "validate", Round: 3, Role: "ruthless-reviewer", Landing: LandingReview})
		ev(13, 40, 0, Event{Kind: KindStageStarted, Stage: "validate", Round: 3, Role: "security-reviewer", Landing: LandingReview})
		ev(13, 52, 0, Event{Kind: KindVerdict, Stage: "validate", Round: 3, Role: "ruthless-reviewer", Landing: LandingReview, Cause: "SHIP", Passed: true})
		ev(13, 58, 0, Event{Kind: KindVerdict, Stage: "validate", Round: 3, Role: "security-reviewer", Landing: LandingReview, Cause: "FIX FIRST",
			Findings: []string{"security-reviewer: a.go:3", "security-reviewer: b.go:9"}})
		ev(13, 58, 0, Event{Kind: KindRoundFailed, Stage: "validate", Round: 3, Role: "security-reviewer", Landing: LandingReview})
		return m
	}
	ev(12, 18, 2, Event{Kind: KindStageStarted, Stage: "validate", Round: 3, Role: "ruthless-reviewer", Landing: LandingReview})
	ev(12, 18, 2, Event{Kind: KindStageStarted, Stage: "validate", Round: 3, Role: "security-reviewer", Landing: LandingReview})
	ev(12, 30, 2, Event{Kind: KindVerdict, Stage: "validate", Round: 3, Role: "ruthless-reviewer", Landing: LandingReview, Cause: "SHIP", Passed: true})
	ev(12, 32, 2, Event{Kind: KindVerdict, Stage: "validate", Round: 3, Role: "security-reviewer", Landing: LandingReview, Cause: "APPROVE", Passed: true})
	ev(12, 32, 2, Event{Kind: KindStageDone, Stage: "validate", Round: 3, Landing: LandingReview})
	ev(12, 33, 2, Event{Kind: KindNote, Stage: "land", Landing: LandingOpen, PR: 2081})
	ev(12, 33, 30, Event{Kind: KindNote, Stage: "land", Landing: LandingQueued, PR: 2081})
	ev(14, 2, 0, Event{Kind: KindNote, Landing: LandingDropped, PR: 2081, Cause: "ubuntu suite"})
	return m
}

// mockModel is the mock's drive: 984 eligible and lane 1, and where three is
// set the lanes that landed and failed beside it.
func mockModel(three, failed bool) *Model {
	m := &Model{}
	m.Apply(Event{At: mockClock(10, 29, 30), Kind: KindJudged, Eligible: 984})
	if three {
		for _, l := range []struct {
			id        string
			open, end time.Time
			kind      Kind
		}{
			{"iss-2611060809535371", mockClock(9, 54, 0), mockClock(10, 12, 0), KindSetAside},
			{"iss-2610111014218303", mockClock(9, 59, 0), mockClock(10, 31, 0), KindLanded},
		} {
			m.Apply(Event{At: l.open, Kind: KindOpened, Issue: l.id, Run: "run-" + l.id[4:], Lane: "lane-2"})
			m.Apply(Event{At: l.end, Kind: l.kind, Issue: l.id, Run: "run-" + l.id[4:], PR: 2040, Cause: "reviewer failed 3 times"})
		}
	}
	mockLane(m, failed)
	return m
}

// mockLog are drive log lines like the mock's.
func mockLog() []string {
	return []string{
		"2026-12-11T10:31:02Z abcd drain --drive: lane-1 made the worktree run-2612111031001048-lane-1",
		"2026-12-11T10:31:14Z abcd drain --drive: lane-1 wrote the brief (spec, 3 criteria)",
		"2026-12-11T10:32:02Z abcd drain --drive: lane-1 implement started round 1",
		"2026-12-11T10:34:40Z abcd drain --drive: lane-1 edited a file",
		"2026-12-11T10:35:11Z abcd drain --drive: lane-1 ran a command",
		"2026-12-11T10:36:05Z abcd drain --drive: lane-1 validate found 2 findings (record-lint)",
		"2026-12-11T10:36:30Z abcd drain --drive: lane-1 implement started round 2",
		"2026-12-11T10:41:00Z abcd drain --drive: lane-1 ran a command",
	}
}

// mockScreens are the mock's screens drawn by the package, by the mock's
// names for them.
func mockScreens() map[string][]Line {
	plan := Plan{Runs: 5, End: time.Date(2026, 12, 14, 15, 50, 27, 0, time.UTC), EndSource: "--until", Runner: "claude", Profile: "drive",
		Reviewers: []string{"ruthless-reviewer", "security-reviewer"}, Version: mockVersion}
	f := mockFrame
	blank := []Line{{}}
	cat := func(parts ...[]Line) []Line {
		var out []Line
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	out := map[string][]Line{}
	out["launch"] = cat(blank, StartLines(plan, f), blank, []Line{LaunchKeys(f)}, blank)
	starting := &Model{Candidates: 984}
	starting.Set(State{Word: "working", Since: mockAt, Written: mockAt})
	out["starting"] = cat(blank, StartLines(plan, f), blank, f.StartingLines(starting, mockHead(26), mockAt, 8), blank)

	var b Board
	m3 := mockModel(true, false)
	out["lanes"] = cat(blank, b.Lines(f, m3, mockHead(23), mockAt, 8), blank)
	m1 := mockModel(false, false)
	out["lanes1"] = cat(blank, b.Lines(f, m1, mockHead(25), mockAt, 8), blank)
	b.Key(m1, "RET", mockAt)
	out["run"] = cat(blank, b.Lines(f, m1, mockHead(25), mockAt, 8), blank)
	b.Key(m1, "q", mockAt)
	out["quit"] = cat(blank, b.Lines(f, m1, mockHead(25), mockAt, 8), blank)
	b.Key(m1, "n", mockAt.Add(time.Second))
	b.Key(m1, "l", mockAt)
	b.ShowLog([]string{"run 1048", "lane 1", mockIssue}, mockLog())
	out["log"] = cat(blank, b.Lines(f, m1, mockHead(25), mockAt, 8), blank)
	var bf Board
	mf := mockModel(false, true)
	bf.Key(mf, "RET", mockClock(10, 53, 0))
	out["fail"] = cat(blank, bf.Lines(f, mf, mockHead(25), mockClock(10, 53, 0), 8), blank)
	var bl Board
	ml := mockLandFail(false)
	bl.Key(ml, "RET", mockClock(14, 3, 0))
	out["landfail"] = cat(blank, bl.Lines(f, ml, mockHead(25), mockClock(14, 3, 0), 8), blank)
	var br Board
	mr := mockLandFail(true)
	br.Key(mr, "RET", mockClock(13, 59, 0))
	out["reviewfail"] = cat(blank, br.Lines(f, mr, mockHead(25), mockClock(13, 59, 0), 8), blank)
	return out
}

// TestTheMockScreensEqualTheirFiles: each screen, painted, equals its file
// under testdata/screens.
func TestTheMockScreensEqualTheirFiles(t *testing.T) {
	for name, ls := range mockScreens() {
		var b strings.Builder
		for _, l := range ls {
			b.WriteString(mockFrame.Paint(l) + "\n")
		}
		path := filepath.Join("testdata", "screens", name+".ansi")
		if *update {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run with -update to write it)", err)
		}
		if b.String() != string(want) {
			t.Errorf("the %s screen is\n%s\nwant\n%s", name, b.String(), want)
		}
		for _, l := range ls {
			if w := mockFrame.Width(l); w >= 80 {
				t.Errorf("the %s screen has a line of %d columns: %q", name, w, l.text())
			}
		}
	}
}

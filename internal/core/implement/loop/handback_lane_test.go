package loop

import (
	"strings"
	"testing"
)

// A lane handed back as stuck or closed is said in the drive's own words
// (iss-2612092210544262): the hand-back's line names what stopped the lane and
// why, its head and where the failure's output is, and the ask names the act
// that is the person's, taking the lane up again or discarding it, in one of
// the drive's own wordings. The discard command the hand-back's home names is
// a host session's, and stays out of both; the run's record keeps it.

// stuckHead is the head the stuck lane's preflight failed at.
const stuckHead = "69c3e36af0571234567890abcdef1234567890ab"

// stuckLaneMove writes evRun with its one lane handed back as hb after the
// refusal refused, and returns the move that routes the hand-back.
func stuckLaneMove(t *testing.T, root string, hb HandBack, refused *LaneRefused) DrainResult {
	t.Helper()
	putRun(t, root, State{RunID: evRun, Key: evHanded, Driver: DriverHost, CreatedAt: driveAt(0), UpdatedAt: driveAt(40),
		Lanes:  []Lane{{ID: "lane-1", Key: evHanded, Stage: StageHandedBack, HeadSHA: stuckHead, Refused: refused, HandBack: &hb}},
		Record: []Entry{{At: driveAt(40), Lane: "lane-1", Stage: string(StageHandedBack), Note: handBackSummary(evHanded, hb)}}})
	return DrainResult{
		Routed: []DrainRoute{{Issue: evHanded, From: "lane", Kind: hb.Kind, Route: RouteHome, Home: hb.Home, Reason: hb.Reason,
			Wrote: "nothing: a flag in this summary"}},
		Lanes: []DrainLane{{Issue: evHanded, RunID: evRun, Outcome: DrainLaneHandedBack}},
	}
}

// stuckHome is the home a stuck or closed hand-back names: a host session's
// discard command.
func stuckHome() string {
	return "a person: the issue stays open, and the lane's run " + evRun + " keeps its worktree and branch until `abcd implement step --run " +
		evRun + " --discard lane-1` discards them"
}

// handedBackSaid is the hand-back's sentence and ask from a drive that hands
// typed events, and the line one that hands only lines says, after move.
func handedBackSaid(t *testing.T, move func(root string) DrainResult) (e DriveEvent, line string) {
	t.Helper()
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.sayMove(move(d.tm.repoRoot))
	e = d.one(t, EventHandedBack)
	p := newEventDrive(t, stateRoot(t, 60, 3), false)
	p.tm.sayMove(move(p.tm.repoRoot))
	for _, l := range p.lines {
		if strings.HasPrefix(l, "handed back: ") {
			line = l
		}
	}
	return e, line
}

// TestAStuckHandBackSaysWhyItStuckAndAsksForTheLane: tonight's lane, whose
// preflight failed three times in the drive's own checkout, is handed back
// with a line naming the preflight, the three failures, the head and the
// drive's log, and an ask to take the lane up again or discard it; neither
// names the host session's discard command, nor stands in for it with the
// host session's placeholder.
func TestAStuckHandBackSaysWhyItStuckAndAsksForTheLane(t *testing.T) {
	hb := HandBack{Kind: HandBackStuck, Home: stuckHome(),
		Reason: "its step was refused the same way 3 times in a row at land, the bound (bundled): its preflight failed: exit status 2"}
	refused := &LaneRefused{Stage: string(StageLand), Reason: "its preflight failed: exit status 2", Count: 3, Since: driveAt(10), Last: driveAt(38)}
	e, line := handedBackSaid(t, func(root string) DrainResult { return stuckLaneMove(t, root, hb, refused) })
	for _, said := range []string{e.Sentence, line} {
		for _, want := range []string{"its preflight failed 3 times in a row", shortSHA(stuckHead), "exit status 2", "the drive's log"} {
			if !strings.Contains(said, want) {
				t.Errorf("the hand-back's line does not name %q: %q", want, said)
			}
		}
		if hostCommand(said) || strings.Contains(said, hostReason) {
			t.Errorf("the hand-back's line names, or stands in for, a host session's command: %q", said)
		}
	}
	if !DriveAsk(e.Ask) || e.Ask == askHome || !strings.Contains(e.Ask, "take its lane up again") ||
		!strings.Contains(e.Ask, "discard it") || !strings.Contains(e.Ask, "preflight") || hostCommand(e.Ask) {
		t.Errorf("the ask is not the drive's own, naming the person's act and the preflight: %q", e.Ask)
	}
	if !e.Host || !hostCommand(e.Detail) || e.Command != "abcd "+evHanded || !e.Acts {
		t.Errorf("the host session's words are the event's detail, and the command the issue's: %+v", e)
	}
}

// TestAStuckOrClosedHandBackSaysItsOwnWordsForAnyReason: a lane stuck on a
// refusal that cannot change, one stuck on a refusal whose reason names a
// host session's command, one stuck with no refusal on its lane, and one whose
// pull request was closed each say what stopped them in the drive's words and
// ask for the lane, never the host session's command or its placeholder.
func TestAStuckOrClosedHandBackSaysItsOwnWordsForAnyReason(t *testing.T) {
	cases := []struct {
		name    string
		hb      HandBack
		refused *LaneRefused
		says    []string
		asks    string
	}{
		{name: "cannot change", hb: HandBack{Kind: HandBackStuck, Home: stuckHome(), Reason: "its step was refused at land in a way that cannot change"},
			refused: &LaneRefused{Stage: string(StageLand), Check: "fence", Reason: "the issue is not open at the lane's base", Count: 1,
				Final: "the issue is finished", Since: driveAt(10), Last: driveAt(10)},
			says: []string{"cannot change", "the issue is finished", "the issue is not open at the lane's base", "land (fence)"}, asks: "cannot change"},
		{name: "a host session's reason", hb: HandBack{Kind: HandBackStuck, Home: stuckHome(), Reason: "refused"},
			refused: &LaneRefused{Stage: string(StageImplement), Reason: "hand the receipt back with `abcd implement receipt r.json`", Count: 3,
				Since: driveAt(10), Last: driveAt(30)},
			says: []string{"refused 3 times in a row at implement"}, asks: "refused"},
		{name: "no refusal", hb: HandBack{Kind: HandBackStuck, Home: stuckHome(), Reason: "no reviewer of another model could be started"},
			says: []string{"no reviewer of another model could be started"}, asks: "could not go on"},
		{name: "closed", hb: HandBack{Kind: HandBackClosed, Home: stuckHome(), Reason: "pull request #12 was closed without merging"},
			says: []string{"pull request #12 was closed without merging"}, asks: "closed"},
	}
	asks := map[string]bool{}
	for _, c := range cases {
		e, line := handedBackSaid(t, func(root string) DrainResult { return stuckLaneMove(t, root, c.hb, c.refused) })
		for _, said := range []string{e.Sentence, line} {
			for _, want := range c.says {
				if !strings.Contains(said, want) {
					t.Errorf("%s: the hand-back's line does not name %q: %q", c.name, want, said)
				}
			}
			if hostCommand(said) || strings.Contains(said, hostReason) {
				t.Errorf("%s: the hand-back's line names, or stands in for, a host session's command: %q", c.name, said)
			}
		}
		if !DriveAsk(e.Ask) || !strings.Contains(e.Ask, "take its lane up again") || !strings.Contains(e.Ask, c.asks) || hostCommand(e.Ask) {
			t.Errorf("%s: the ask is not the drive's own, naming the person's act: %q", c.name, e.Ask)
		}
		asks[e.Ask] = true
	}
	if len(asks) != len(cases) {
		t.Errorf("each way a lane stops asks in its own words: %v", asks)
	}
}

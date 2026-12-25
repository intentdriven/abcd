package loop

import (
	"strings"
	"testing"
)

// A lane handed back as stuck or closed is said in the drive's own words
// (iss-2612092210544262): the hand-back's line names what stopped the lane and
// why, its head and where the failure's output is, and the ask, in one of the
// drive's own wordings, says how it stopped and the acts that are the
// person's. A handed-back lane is never resumed (drain_readmit.go), so where
// the issue is still the person's those acts are finishing its work by hand,
// changing the issue's record so a drain opens a new lane, or discarding the
// run; where it is finished or with someone else, discarding the run alone.
// The discard command the hand-back's home names is a host session's, and
// stays out of both; the run's record keeps it.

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

// stuckBy is the hand-back handBackStuck makes of a lane that refused as
// refused, its reason composed by stuckReason under the bundled bounds, so a
// case reads the reason the loop writes.
func stuckBy(t *testing.T, refused LaneRefused) HandBack {
	t.Helper()
	run := State{RunID: evRun, Key: evHanded, Lanes: []Lane{{ID: "lane-1", Key: evHanded, Stage: StageLand, Refused: &refused}}}
	why := stuckReason(run, stuckBounds{refusals: PaceValue{Value: BundledStuckRefusals, Layer: "bundled", Origin: "bundled"},
		minutes: PaceValue{Value: BundledStuckMinutes, Layer: "bundled", Origin: "bundled"}})
	if why == "" {
		t.Fatalf("the refusal does not make the lane stuck: %+v", refused)
	}
	return HandBack{Kind: HandBackStuck, Home: stuckHome(), Reason: why}
}

// wantLaneActs fails unless ask is a drive ask offering the acts a person has
// on a handed-back lane, which is never resumed (drain_readmit.go): finishing
// its work by hand, changing the issue's record so a drain opens a new lane,
// or discarding the run; and names no host session's command.
func wantLaneActs(t *testing.T, name, ask string) {
	t.Helper()
	for _, act := range []string{"finish its work by hand in the worktree and branch its run keeps",
		"change the issue's record on origin's default branch so a drain judges it afresh and opens a new lane", "or discard the run"} {
		if !strings.Contains(ask, act) {
			t.Errorf("%s: the ask does not offer %q: %q", name, act, ask)
		}
	}
	if !DriveAsk(ask) || strings.Contains(ask, "up again") || hostCommand(ask) {
		t.Errorf("%s: the ask is not the drive's own, or offers a resumption no verb makes: %q", name, ask)
	}
}

// wantDiscardOnly fails unless ask is a drive ask whose one act is the
// discard of the run: the issue is finished or with someone else, so
// finishing its work or changing its record is not the person's to do.
func wantDiscardOnly(t *testing.T, name, ask string) {
	t.Helper()
	if !DriveAsk(ask) || !strings.Contains(ask, "discard the run") || strings.Contains(ask, "finish its work") ||
		strings.Contains(ask, "change the issue's record") || strings.Contains(ask, "up again") || hostCommand(ask) {
		t.Errorf("%s: the ask is not the drive's own with the discard as its one act: %q", name, ask)
	}
}

// droppedHome is the home dropRun writes on a lane whose issue is with whose,
// a host session's discard command among it.
func droppedHome(whose string) string {
	return whose + "; the run " + evRun + " keeps its worktree and branch abcd/" + evHanded + "-lane-1, until `abcd implement step --run " +
		evRun + " --discard lane-1` discards them"
}

// TestAStuckHandBackSaysWhyItStuckAndAsksThePersonsActs: tonight's lane, whose
// preflight failed three times in the drive's own checkout, is handed back
// with a line naming the preflight, the count the record holds, the head and
// the drive's log, and an ask naming the preflight and the acts a person has;
// neither names the host session's discard command, nor stands in for it with
// the host session's placeholder.
func TestAStuckHandBackSaysWhyItStuckAndAsksThePersonsActs(t *testing.T) {
	refused := LaneRefused{Stage: string(StageLand), Check: preflightCheck, Reason: "its preflight failed: exit status 2", Count: 3, Since: driveAt(10), Last: driveAt(38)}
	hb := stuckBy(t, refused)
	e, line := handedBackSaid(t, func(root string) DrainResult { return stuckLaneMove(t, root, hb, &refused) })
	for _, said := range []string{e.Sentence, line} {
		for _, want := range []string{"it was stopped at its preflight 3 times in a row at land", shortSHA(stuckHead), "the last: \"its preflight failed: exit status 2\"", "the drive's log"} {
			if !strings.Contains(said, want) {
				t.Errorf("the hand-back's line does not name %q: %q", want, said)
			}
		}
		if hostCommand(said) || strings.Contains(said, hostReason) {
			t.Errorf("the hand-back's line names, or stands in for, a host session's command: %q", said)
		}
	}
	wantLaneActs(t, "the preflight", e.Ask)
	if e.Ask == askHome || !strings.Contains(e.Ask, "preflight") {
		t.Errorf("the ask does not name the preflight: %q", e.Ask)
	}
	if !e.Host || !hostCommand(e.Detail) || e.Command != "abcd "+evHanded || !e.Acts {
		t.Errorf("the host session's words are the event's detail, and the command the issue's: %+v", e)
	}
}

// TestAStuckOrClosedHandBackSaysItsOwnWordsForAnyReason: each way a lane is
// handed back as stuck or closed says what stopped it in the drive's words,
// from the record, and asks the acts a person has in a wording of its own: a
// preflight that cannot pass and another refusal that cannot change, a hold
// waited on past the minutes bound, refusals of changing kinds past the
// minutes bound (said by their minutes and the last refusal, never as a count
// of one), the same refusal past the count bound whose reason names a host
// session's command, a lane with no refusal, one keeping a stale refusal that
// is not why its hand-back was made (a peer's reservation), and a closed pull
// request.
func TestAStuckOrClosedHandBackSaysItsOwnWordsForAnyReason(t *testing.T) {
	type stuckCase struct {
		name    string
		hb      HandBack
		refused *LaneRefused
		says    []string
		never   []string
		asks    string
		// discardOnly is a lane whose issue is finished or with someone
		// else: the discard is the person's one act.
		discardOnly bool
	}
	stuck := func(name string, r LaneRefused, says, never []string, asks string) stuckCase {
		return stuckCase{name: name, hb: stuckBy(t, r), refused: &r, says: says, never: never, asks: asks}
	}
	elsewhere := func(c stuckCase) stuckCase { c.discardOnly = true; return c }
	stale := &LaneRefused{Stage: string(StageLand), Reason: "its preflight failed: exit status 2", Count: 1, Since: driveAt(10), Last: driveAt(10)}
	peer := "the reservation on " + evHanded + " is held by quinn until 2026-12-10T01:00:00Z"
	cases := []stuckCase{
		// The refusals and the finals landfix-1209 writes for a landing's
		// preflight that cannot pass (preflightfix.go there): its fix rounds
		// spent, or its records commit failed or left to a person. Each is
		// still the person's issue, so each asks the full acts.
		stuck("a preflight that cannot pass", LaneRefused{Stage: string(StageLand),
			Reason: "the preflight failed at the landing head 69c3e36af057, and the landing has opened 2 fix round(s) already, the most it opens",
			Count:  1, Final: "its preflight failed at the landing head after 2 fix round(s)", Since: driveAt(10), Last: driveAt(10)},
			[]string{"its preflight failed at the landing head after 2 fix round(s)", "cannot change", "the most it opens", shortSHA(stuckHead)},
			[]string{"in a row", "the drive's log"}, "its preflight failed in a way that cannot change"),
		stuck("a preflight whose records round did not pass", LaneRefused{Stage: string(StageLand),
			Reason: "the preflight failed at the landing head 69c3e36af057, and its records round did not pass; a fix round's fresh round would not hear of it",
			Count:  1, Final: "its preflight failed at a landing head whose records round did not pass", Since: driveAt(10), Last: driveAt(10)},
			[]string{"its preflight failed at a landing head whose records round did not pass", "cannot change"},
			[]string{"in a row", "the drive's log"}, "its preflight failed in a way that cannot change"),
		stuck("a preflight whose records commit went to a person", LaneRefused{Stage: string(StageLand),
			Reason: "the preflight failed at the landing head 69c3e36af057, and its records commit went to a person before any round: its merge was left to a person; a fix round's fresh round would not hear of it",
			Count:  1, Final: "its preflight failed at a landing head whose records commit went to a person", Since: driveAt(10), Last: driveAt(10)},
			[]string{"its preflight failed at a landing head whose records commit went to a person", "cannot change"},
			[]string{"in a row", "the drive's log"}, "its preflight failed in a way that cannot change"),
		stuck("cannot change", LaneRefused{Stage: string(StageLand), Check: "fence", Reason: "the issue is not open at the lane's base", Count: 1,
			Final: "the issue is finished", Since: driveAt(10), Last: driveAt(10)},
			[]string{"cannot change (\"the issue is finished\"): \"the issue is not open at the lane's base\"", "land (fence)"}, nil,
			"its step was refused in a way that cannot change"),
		stuck("a hold waited on", LaneRefused{Stage: string(StageValidate), Reason: "held by quinn until 2026-12-10T01:00:00Z", Count: 0,
			Since: driveAt(10), Last: driveAt(10 + 75)},
			[]string{"it waited at validate for 75 minutes on another holder's hold", ": \"held by quinn until 2026-12-10T01:00:00Z\""}, nil, "it waited too long on another holder's hold"),
		stuck("refusals past the minutes bound", LaneRefused{Stage: string(StageLand), Check: preflightCheck, Reason: "its preflight failed: exit status 2", Count: 1,
			Since: driveAt(10), Last: driveAt(10 + 65)},
			[]string{"its step was refused at land (preflight) for 65 minutes", "the last refusal: \"its preflight failed: exit status 2\"",
				"is in the drive's log, where the drive kept one"},
			[]string{"1 time", "kept failing", "in a row"}, "its step kept being refused past the time bound"),
		stuck("a check after a passed preflight", LaneRefused{Stage: string(StageLand), Check: preflightCheck,
			Reason: "its preflight passed, and the check of the drive's pinned binaries stopped the lane: a binary changed",
			Count:  3, Since: driveAt(10), Last: driveAt(38)},
			[]string{"it was stopped at its preflight 3 times in a row at land, the last: ", "a binary changed"},
			[]string{"preflight failed", "did not pass", "the same way"}, "it kept being stopped at its preflight"),
		// A state written before the label: known by its words.
		stuck("a preflight refusal with no label", LaneRefused{Stage: string(StageLand), Reason: "its preflight failed: exit status 2", Count: 3,
			Since: driveAt(10), Last: driveAt(38)},
			[]string{"it was stopped at its preflight 3 times in a row at land"}, []string{"the same way"}, "it kept being stopped at its preflight"),
		stuck("a host session's reason", LaneRefused{Stage: string(StageImplement), Reason: "hand the receipt back with `abcd implement receipt r.json`",
			Count: 3, Since: driveAt(10), Last: driveAt(30)},
			[]string{"refused the same way 3 times in a row at implement"}, nil, "its step kept being refused the same way"),
		{name: "no refusal", hb: HandBack{Kind: HandBackStuck, Home: stuckHome(), Reason: "no reviewer of another model could be started"},
			says: []string{"it could not go on: \"no reviewer of another model could be started\""}, asks: "it could not go on"},
		{name: "a stale refusal, the issue with a peer", hb: HandBack{Kind: HandBackStuck, Home: droppedHome("the peer who holds it"), Reason: peer},
			refused: stale, says: []string{peer}, never: []string{"preflight", "in a row", "the drive's log"},
			asks: "its issue is no longer this lane's to work on", discardOnly: true},
		{name: "the issue finished", hb: HandBack{Kind: HandBackStuck, Home: droppedHome("no one: the issue has finished on the default branch"),
			Reason: "the reservation on " + evHanded + " was released: " + evHanded + " is finished on origin's default branch"},
			says: []string{"is finished on origin's default branch"}, asks: "its issue is no longer this lane's to work on", discardOnly: true},
		elsewhere(stuck("a final naming the issue finished", LaneRefused{Stage: string(StageLand), Check: "fence",
			Reason: "the reservation on " + evHanded + " was released: " + evHanded + " is finished on origin's default branch",
			Count:  1, Final: notThisLanes(evHanded + " is finished on origin's default branch"),
			Since: driveAt(10), Last: driveAt(10)},
			[]string{"is finished on origin's default branch", "cannot change"}, nil, "its issue is no longer this lane's to work on")),
		{name: "closed", hb: HandBack{Kind: HandBackClosed, Home: stuckHome(), Reason: "pull request #12 was closed without merging"},
			says: []string{"pull request #12 was closed without merging"}, asks: "its pull request was closed unmerged"},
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
			for _, not := range c.never {
				if strings.Contains(said, not) {
					t.Errorf("%s: the hand-back's line names %q, which is not why it stopped: %q", c.name, not, said)
				}
			}
			if hostCommand(said) || strings.Contains(said, hostReason) {
				t.Errorf("%s: the hand-back's line names, or stands in for, a host session's command: %q", c.name, said)
			}
		}
		if c.discardOnly {
			wantDiscardOnly(t, c.name, e.Ask)
		} else {
			wantLaneActs(t, c.name, e.Ask)
		}
		if !strings.HasPrefix(e.Ask, c.asks) {
			t.Errorf("%s: the ask does not say how the lane stopped (%q): %q", c.name, c.asks, e.Ask)
		}
		asks[e.Ask] = true
	}
	if len(asks) != len(cases)-5 {
		t.Errorf("each way a lane stops asks in its own words, a preflight that cannot pass as one, an issue finished or with someone else as one: %d asks, %v", len(asks), asks)
	}
}

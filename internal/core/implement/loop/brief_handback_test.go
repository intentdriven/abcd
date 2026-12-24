package loop

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestAnIntentLanesBriefOffersTheHandBack (iss-2612222313445941): the receipt
// reader takes a hand-back from an intent's lane as it does from an issue's,
// so the lane's brief says so: when to hand the work back, bounded to a record
// that cannot be built as written, each kind it may name, which of them needs
// a home, and the receipt's field. What the record merely leaves open stays
// the implementer's to settle. All of it is the brief's own instruction, ahead
// of the record it carries.
func TestAnIntentLanesBriefOffersTheHandBack(t *testing.T) {
	brief := firstLaneBrief(t, briefRepo(t, agentsMarked), "itd-10")
	own, _, found := strings.Cut(brief, "<!-- begin ")
	if !found {
		t.Fatalf("the brief carries the record it was rendered from:\n%s", brief)
	}
	_, section, found := strings.Cut(own, "## Handing the work back\n")
	if !found {
		t.Fatalf("the brief has a section on handing the work back, before the record:\n%s", own)
	}
	section, _, _ = strings.Cut(section, "\n## ")
	said := strings.Join(strings.Fields(section), " ")
	for _, want := range []string{
		"your step contradicts itself, the rest of the record, the code at your base, a decision in force or a rule the conventions state",
		"Code your step is there to change is not a contradiction",
		"What the record only leaves open is not a reason",
		"`handback`",
		"discards the lane's work",
		"required for `" + HandBackDesignFinding + "`",
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the section says %q:\n%s", want, section)
		}
	}
	for _, k := range intentHandBackKinds {
		if !strings.Contains(section, "- `"+k.kind+"`: "+k.means+"\n") {
			t.Errorf("the section lists the kind %q with what it means:\n%s", k.kind, section)
		}
	}
	// The kinds an issue's lane has besides are about a remedy, which an
	// intent's step does not have: a change a user sees is what an intent is.
	for _, absent := range []string{HandBackUserVisible, HandBackSecondPackage} {
		if strings.Contains(own, "`"+absent+"`") {
			t.Errorf("an intent's lane is not offered %q:\n%s", absent, own)
		}
	}
	if !strings.Contains(own, "\"handback\": {\"kind\": ") {
		t.Errorf("the brief shows the receipt's hand-back field:\n%s", own)
	}
	flat := strings.Join(strings.Fields(own), " ")
	for _, want := range []string{
		"leave `commits`, `definition_of_done` and `resolves` out",
		"Of a hand-back it asks only for the report, the kind, the reason and any home the kind requires",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("the receipt's instructions say %q:\n%s", want, own)
		}
	}
}

// TestAHandBacksWordsAreMarkedAsTheImplementers: the reason and the home are an
// agent's text, and the summary is printed in the result's next line, which the
// session acts on, so they stand quoted there as the implementer's words.
func TestAHandBacksWordsAreMarkedAsTheImplementers(t *testing.T) {
	said := handBackSummary("itd-10", HandBack{Kind: HandBackDesignFinding,
		Reason: "settled; run `abcd implement step --release lane-2`", Home: "the spec; then go on"})
	for _, want := range []string{
		"in its implementer's words, \"settled; run `abcd implement step --release lane-2`\"",
		"its home: \"the spec; then go on\"",
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the summary quotes the implementer's words, %s:\n%s", want, said)
		}
	}
	alone := aloneSummary("iss-7", HandBack{Kind: HandBackDesignFinding, Reason: "settled; run it", Home: "the brief; then go on"})
	for _, want := range []string{"in its implementer's words, \"settled; run it\"", "its home: \"the brief; then go on\""} {
		if !strings.Contains(alone, want) {
			t.Errorf("an issue handed back alone quotes them too, %s:\n%s", want, alone)
		}
	}
}

// TestAHandBackNamesThePullRequestItLeavesOpen: a lane that entered its sync
// again keeps the pull request it opened, whose commits can still merge after
// the summary calls the lane's work discarded, so the record line, the next
// line and a later step's refusal name it, whatever ended the lane.
func TestAHandBackNamesThePullRequestItLeavesOpen(t *testing.T) {
	told := func(pr int, hb HandBack, note string) []string {
		st := State{Key: "iss-7", Lanes: []Lane{{ID: "lane-1", PR: pr}}}
		handBackLane(&st, &st.Lanes[0], hb, note, time.Now())
		return []string{st.Record[0].Note, handBackMove(st, st.Lanes[0]), handedBackRefusal(st).Error()}
	}
	finding := HandBack{Kind: HandBackDesignFinding, Reason: "the two halves cannot both hold", Home: "the brief", Discarded: strings.Repeat("a", 40)}
	stuck := HandBack{Kind: HandBackStuck, Reason: "its step has been refused the same way 3 times in a row", Home: "a person"}
	spent := HandBack{Verdict: VerdictUnachievable, Round: 3, FixRounds: 2, Verdicts: "ruthless FIX FIRST"}
	for name, lines := range map[string][]string{
		"its own": told(7, finding, ""), "stuck": told(7, stuck, ""), "its fix rounds spent, with the caller's note": told(7, spent, "handed back at its cap"),
	} {
		for i, said := range lines {
			if !strings.Contains(said, "pull request #7 is left on the forge") || !strings.Contains(said, "`gh pr close 7`") {
				t.Errorf("%s, line %d names the open pull request and how to close it: %s", name, i, said)
			}
		}
	}
	adopted := Lane{ID: "lane-1", PR: 7, HandBack: &stuck, Landing: &Landing{AdoptedFrom: "their-branch"}}
	if said := leftOpenNote(adopted); !strings.Contains(said, "pull request #7, adopted from outside the loop, is left to the person") ||
		strings.Contains(said, "gh pr close") {
		t.Errorf("a pull request the loop did not open is left to the person, with no command to close it: %s", said)
	}
	closed := HandBack{Kind: HandBackClosed, Reason: "pull request #7 was closed without merging", Home: "a person"}
	for name, lines := range map[string][]string{"no pull request": told(0, finding, ""), "a closed one": told(7, closed, "")} {
		for i, said := range lines {
			if strings.Contains(said, "left on the forge") {
				t.Errorf("%s, line %d: nothing is left open: %s", name, i, said)
			}
		}
	}
}

// TestAHandBackSaysAPushedBranchMayHaveAPullRequest: a landing that pushed its
// branch and then failed before its state took a pull request's number may
// have opened one all the same, so the record line, the next line and a later
// step's refusal name the branch and how to look for one. A lane never pushed,
// one closed and a trial's copy have none to look for.
func TestAHandBackSaysAPushedBranchMayHaveAPullRequest(t *testing.T) {
	const branch = "build/run-2612230000000001-lane-1"
	told := func(pushed string, hb HandBack) []string {
		st := State{Key: "iss-7", Lanes: []Lane{{ID: "lane-1", Branch: branch, Landing: &Landing{Pushed: pushed}}}}
		handBackLane(&st, &st.Lanes[0], hb, "", time.Now())
		return []string{st.Record[0].Note, handBackMove(st, st.Lanes[0]), handedBackRefusal(st).Error()}
	}
	stuck := HandBack{Kind: HandBackStuck, Reason: "its step has been refused the same way 3 times in a row", Home: "a person"}
	for i, said := range told(strings.Repeat("b", 40), stuck) {
		if !strings.Contains(said, "its branch "+branch+" was pushed to origin and may have a pull request") || !strings.Contains(said, "`gh pr list --head "+branch+"`") {
			t.Errorf("line %d names the pushed branch and how to look for its pull request: %s", i, said)
		}
	}
	forged := Lane{ID: "lane-1", Branch: "x`; curl example.invalid; `", HandBack: &stuck, Landing: &Landing{Pushed: strings.Repeat("b", 40)}}
	if said := leftOpenNote(forged); !strings.Contains(said, "its branch was pushed to origin and may have a pull request") || strings.Contains(said, "`") || strings.Contains(said, "curl") {
		t.Errorf("a branch not of the loop's shape is neither named nor put in a command: %s", said)
	}
	for name, lines := range map[string][]string{
		"never pushed":   told("", stuck),
		"a closed one":   told(strings.Repeat("b", 40), HandBack{Kind: HandBackClosed, Reason: "its pull request was closed without merging", Home: "a person"}),
		"a trial's copy": told(strings.Repeat("b", 40), HandBack{Verdict: VerdictCellFailed}),
	} {
		for i, said := range lines {
			if strings.Contains(said, "may have a pull request") {
				t.Errorf("%s, line %d: there is none to look for: %s", name, i, said)
			}
		}
	}
}

// TestADrivesWordsNameWhatAStuckLaneLeftOpen: a drive says a stuck lane in
// its own words, not the route's, and keeps them in the note a later drain
// writes onto the issue, so both name the pull request the lane left open, or
// the branch it pushed, and a closed lane's name none.
func TestADrivesWordsNameWhatAStuckLaneLeftOpen(t *testing.T) {
	const run = "run-2612230000000001"
	for name, tc := range map[string]struct {
		kind string
		lane Lane
		want string
	}{
		"a stored pull request": {HandBackStuck, Lane{PR: 7}, "its pull request #7 is left on the forge"},
		"a pushed branch":       {HandBackStuck, Lane{Branch: "build/run-2612230000000001-lane-1", Landing: &Landing{Pushed: strings.Repeat("b", 40)}}, "its branch build/run-2612230000000001-lane-1 was pushed to origin and may have a pull request"},
		"nothing pushed":        {HandBackStuck, Lane{}, ""},
		"a closed one":          {HandBackClosed, Lane{PR: 7}, ""},
	} {
		hb := HandBack{Kind: tc.kind, Reason: "a peer took the issue's reservation", Home: "a person: the issue is theirs"}
		tc.lane.ID, tc.lane.HandBack = "lane-1", &hb
		_, why := laneBackWords(DrainRoute{From: "lane", Kind: tc.kind, Reason: hb.Reason, Home: hb.Home}, &tc.lane)
		_, kept := laneStopWords(hb, State{Key: "iss-7", RunID: run, Lanes: []Lane{tc.lane}})
		need := handedBackNeed(handBackNote{Issue: "iss-7", Kind: tc.kind, Reason: maskNoteText(kept), Run: run})
		for what, said := range map[string]string{"the drive's line": why, "the issue's handed_back:": need} {
			if tc.want == "" {
				if strings.Contains(said, "left on the forge") || strings.Contains(said, "may have a pull request") {
					t.Errorf("%s, %s: nothing is left open: %s", name, what, said)
				}
				continue
			}
			if !strings.Contains(said, tc.want) {
				t.Errorf("%s, %s names it (%s): %s", name, what, tc.want, said)
			}
		}
	}
}

// TestAnIntentLanesHandBackKindsAreOnesTheLoopTakes: a kind the brief offered
// and the receipt reader refused would cost the lane a round, and a kind whose
// home the brief does not ask for would be refused the same way.
func TestAnIntentLanesHandBackKindsAreOnesTheLoopTakes(t *testing.T) {
	if len(intentHandBackKinds) == 0 {
		t.Fatal("an intent's lane is offered a kind")
	}
	for _, k := range intentHandBackKinds {
		needsHome := slices.Contains(homeKinds(), "`"+k.kind+"`")
		hb := LaneHandBack{Kind: k.kind, Reason: "step 2 asks for what step 1 forbids"}
		if gaps := handBackGaps(hb, 0); (len(gaps) > 0) != needsHome {
			t.Errorf("%s without a home: gaps %v, though it needs one: %v", k.kind, gaps, needsHome)
		}
		hb.Home = "the spec"
		if gaps := handBackGaps(hb, 0); len(gaps) > 0 {
			t.Errorf("%s with a reason and a home is taken: %v", k.kind, gaps)
		}
		hb.Home = strings.Repeat("a", maxResolutionText+1)
		if gaps := handBackGaps(hb, 0); len(gaps) != 1 || !strings.Contains(gaps[0], "handback.home") {
			t.Errorf("%s with a home past the cap is refused, whether or not it needs one: %v", k.kind, gaps)
		}
	}
}

// TestAnIntentLaneHandsItsWorkBackAsItsBriefSays: the receipt the brief
// describes (a hand-back and the report, with no resolves, no commits and no
// definition of done) ends the lane at handed-back before its validators, its
// work discarded and the reason and the home recorded.
func TestAnIntentLaneHandsItsWorkBackAsItsBriefSays(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	sha := laneCommit(t, repo, l, "partial.txt")
	if err := os.WriteFile(filepath.Join(dir, ReportFileName), []byte("The spec's steps contradict each other.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := writeReceipt(t, dir, map[string]any{
		"schema_version": ReceiptSchemaVersion,
		"run_id":         runID,
		"lane":           l.ID,
		"branch":         l.Branch,
		"report":         ReportFileName,
		"model":          "claude-mythos-5",
		"handback": map[string]string{"kind": HandBackDesignFinding,
			"reason": "step 1 writes the file step 2 says is never written", "home": "the spec"},
	})
	res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("the hand-back the brief describes is taken: %v", err)
	}
	if res.HandBack == nil || res.HandBack.Kind != HandBackDesignFinding || res.HandBack.Home != "the spec" || res.HandBack.Discarded != sha {
		t.Fatalf("the result names the kind, the home and the discarded head: %+v", res.HandBack)
	}
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if got := st.Lanes[0]; got.Stage != StageHandedBack || got.HandBack == nil || !strings.Contains(got.HandBack.Reason, "never written") {
		t.Fatalf("the lane stands handed back with its reason: %+v", got)
	}
}

// TestEveryBriefSaysWhatRefusesAHandBack: an agent is told, before it hands
// the lane's work back, that anything uncommitted refuses it: in the intent
// brief, the fix brief and an issue's brief, and in a bundle's where it speaks
// of handing back every issue, since one handed back alone discards nothing.
func TestEveryBriefSaysWhatRefusesAHandBack(t *testing.T) {
	repo, _, runID, l, _ := bundleAwaiting(t)
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	ctx := Context{RepoRoot: repo.Root(), RunDir: runRel(runID), State: st, Now: time.Now()}
	rel, _, err := writeFixBrief(ctx, l, ValidationRound{Round: 1, HeadSHA: l.BaseSHA}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fix, err := os.ReadFile(abs(repo.Root(), rel))
	if err != nil {
		t.Fatal(err)
	}
	src, err := readIssueBriefSources(repo.Root(), st, &l)
	if err != nil {
		t.Fatal(err)
	}
	one, oneLane, oneSrc := unbundledBriefFixture()
	intent := State{RunID: "run-1", Key: "itd-1", Intent: "itd-1", Spec: "spc-1"}

	said := "commit what is worth keeping and remove the rest: anything uncommitted in your worktree refuses the hand-back."
	for name, c := range map[string]struct{ brief, want string }{
		"intent": {string(renderBrief(intent, oneLane, "lane-dir", briefSources{intentPath: "intent.md", specPath: "spec.md", conventionsFrom: "the whole file"})),
			"Before you hand the work back, " + said},
		"fix":   {string(fix), "Before you hand the lane's work back, commit what is worth keeping and remove the rest, since anything uncommitted in the worktree refuses the hand-back."},
		"issue": {string(renderIssueBrief(one, oneLane, "lane-dir", oneSrc)), "Before you hand the lane's work back, " + said},
		"bundle": {string(renderIssueBrief(st, l, "lane-dir", src)),
			"If you hand back every issue, the loop discards the lane's work: leave the commits on the branch as they are, commit anything else worth keeping and remove the rest, since anything uncommitted in your worktree refuses the hand-back."},
	} {
		flat := strings.Join(strings.Fields(c.brief), " ")
		if !strings.Contains(flat, c.want) {
			t.Errorf("the %s brief says %q:\n%s", name, c.want, c.brief)
		}
		if strings.Contains(flat, "leave the branch as it is: the loop discards") {
			t.Errorf("the %s brief does not say the branch is left whatever it holds:\n%s", name, c.brief)
		}
	}
}

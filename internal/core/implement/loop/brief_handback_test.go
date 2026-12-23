package loop

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
		"contradicts itself",
		"the code at your base",
		"a decision in force",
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

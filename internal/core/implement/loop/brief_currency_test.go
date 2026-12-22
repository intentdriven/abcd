package loop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/decisions"
)

// The later decisions these tests put beside briefRepo's two quoted ones: one
// that names the first and not the intent, so the brief does not quote it, and
// one that names the first and the intent, so the brief quotes it too.
const (
	unquotedLater = "dcn-2610020000000001"
	quotedLater   = "dcn-2610030000000001"
)

// TestABriefNamesTheLaterDecisionsThatNameAQuotedOne
// (iss-2612222313424910): under each decision a brief quotes, it names every
// later decision whose text names that one, whether or not the later one names
// the lane's intent, and says where to read it. A decision no later one names
// carries no such line, and neither an earlier decision naming it nor a longer
// id that starts with its own counts. Watched failing before the brief looked.
func TestABriefNamesTheLaterDecisionsThatNameAQuotedOne(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	for id, text := range map[string]string{
		unquotedLater:          "Two lanes per step after all; this replaces dcn-2609230000000001.",
		quotedLater:            "The lane count is a setting (itd-10), as dcn-2609230000000001 and dcn-2610020000000001 left open.",
		"dcn-2609010000000001": "Written before dcn-2609230000000001 and naming it as planned.",
		"dcn-2610040000000001": "About dcn-26092400000000019 alone.",
	} {
		date := "20" + id[4:6] + "-" + id[6:8] + "-" + id[8:10]
		repo.Write(decisions.RelDir+"/"+id+"-later.md", decisionRecord(id, "later", date, text))
	}
	repo.Commit("later decisions")
	brief := firstLaneBrief(t, repo, "itd-10")

	first := "- dcn-2609230000000001: 2026-09-23 — The run holds one lane per step (itd-10).\n" +
		"  Later decisions name dcn-2609230000000001, and one may have changed it: " +
		unquotedLater + " (`" + decisions.RelDir + "/" + unquotedLater + "-later.md`), " + quotedLater + " (quoted here).\n"
	second := "- dcn-2609240000000001: 2026-09-24 — spc-1's steps land in order,\n  as the second line says.\n- " + quotedLater
	for _, want := range []string{first, second, laterDecisionsRule} {
		if !strings.Contains(brief, want) {
			t.Errorf("the brief must carry %q:\n%s", want, brief)
		}
	}
	for _, not := range []string{"dcn-2609010000000001", "dcn-2610040000000001", "Two lanes per step after all"} {
		if strings.Contains(brief, not) {
			t.Errorf("the brief must not carry %q:\n%s", not, brief)
		}
	}
}

// TestABriefNamesALaterDecisionItCannotRead (iss-2612222313424910): a file in
// the folder that names a quoted decision but that the record reader refuses is
// named with the reason, never dropped, because it may be the one that changed
// it.
func TestABriefNamesALaterDecisionItCannotRead(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	bad := decisions.RelDir + "/dcn-2610020000000001-misdated-later.md"
	repo.Write(bad, decisionRecord("dcn-2610020000000001", "misdated-later", "2026-01-01", "This replaces dcn-2609230000000001."))
	repo.Commit("a later decision the reader refuses")
	brief := firstLaneBrief(t, repo, "itd-10")
	want := "  `" + bad + "` names dcn-2609230000000001 but is not read as a record: "
	if !strings.Contains(brief, want) {
		t.Fatalf("the brief must carry %q:\n%s", want, brief)
	}
}

// TestABriefNamesAnUnreadFileHoldingAQuotedID (iss-2612222313424910): a file in
// the folder past the reader's cap that holds a quoted decision's id is named
// with the reason, and the brief does not claim to know which decision it
// names.
func TestABriefNamesAnUnreadFileHoldingAQuotedID(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	big := decisions.RelDir + "/dcn-2610020000000001-big.md"
	repo.Write(big, decisionRecord("dcn-2610020000000001", "big", "2026-10-02",
		"This replaces dcn-2609230000000001. "+strings.Repeat("x", maxRecordBytes)))
	repo.Commit("a later decision past the cap")
	brief := firstLaneBrief(t, repo, "itd-10")
	want := "- `" + big + "` holds the id of a decision quoted here but could not be read: "
	if !strings.Contains(brief, want) || strings.Contains(brief, "Later decisions name") {
		t.Fatalf("the brief must carry %q and name no later decision:\n%s", want, brief)
	}
}

// TestABriefSaysAQuotedDecisionWasWithdrawn (iss-2612222313424910): a decision
// a review answered keep is withdrawn, and the brief says so under it; one a
// review accepted carries no such line.
func TestABriefSaysAQuotedDecisionWasWithdrawn(t *testing.T) {
	reviewed := func(id, slug, verdict, text string) string {
		return strings.Replace(decisionRecord(id, slug, "2026-10-01", text), "\n---\n2026",
			"\nreviewed_by: \"Alice\"\nreviewed_at: \"2026-10-02T09:00:00Z\"\nverdict: "+verdict+"\n---\n2026", 1)
	}
	repo := briefRepo(t, agentsMarked)
	repo.Write(decisions.RelDir+"/dcn-2610010000000001-kept.md", reviewed("dcn-2610010000000001", "kept", decisions.VerdictKept, "Drop the lane cap (itd-10)."))
	repo.Write(decisions.RelDir+"/dcn-2610010000000002-accepted.md", reviewed("dcn-2610010000000002", "accepted", decisions.VerdictAccepted, "Name the lane (itd-10)."))
	repo.Commit("two reviewed decisions")
	brief := firstLaneBrief(t, repo, "itd-10")
	want := "- dcn-2610010000000001: 2026-10-01 — Drop the lane cap (itd-10).\n  " + withdrawnLine + "\n"
	if !strings.Contains(brief, want) || strings.Count(brief, withdrawnLine) != 1 {
		t.Fatalf("the brief must carry %q, once:\n%s", want, brief)
	}
}

// TestABriefGivesACitedADRsStatus (iss-2612222313424910): a cited ADR is listed
// with the status its record carries at the lane's base and, where the record
// names one, the record that replaced it.
func TestABriefGivesACitedADRsStatus(t *testing.T) {
	line := "- adr-27 — The autonomous run is a seam (`" + adrRel + "`): "
	for name, tc := range map[string]struct{ fields, want string }{
		"accepted":   {"status: accepted\nsuperseded_by: null\n", "accepted\n"},
		"superseded": {"status: superseded\nsuperseded_by: adr-31\n", "superseded, by adr-31\n"},
		"none":       {"", "its record gives no status\n"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := briefRepo(t, agentsMarked)
			repo.Write(adrRel, "---\nid: adr-27\n"+tc.fields+"---\n# The autonomous run is a seam\n")
			repo.Write("status-case.txt", name+"\n")
			repo.Commit("the ADR's status")
			if brief := firstLaneBrief(t, repo, "itd-10"); !strings.Contains(brief, line+tc.want) {
				t.Fatalf("the brief must carry %q:\n%s", line+tc.want, brief)
			}
		})
	}
}

// TestAnIssueBriefNamesTheLaterDecisions (iss-2612222313424910): an issue
// lane's brief marks the decisions it quotes the same way.
func TestAnIssueBriefNamesTheLaterDecisions(t *testing.T) {
	repo := issueRepo(t)
	repo.Write(decisions.RelDir+"/dcn-2610010000000001-guard-the-renderer.md",
		decisionRecord("dcn-2610010000000001", "guard-the-renderer", "2026-10-01", "Guard the renderer first ("+eligibleIssue+")."))
	repo.Write(decisions.RelDir+"/"+unquotedLater+"-later.md",
		decisionRecord(unquotedLater, "later", "2026-10-02", "Leave the renderer as it is; this replaces dcn-2610010000000001."))
	repo.Commit("a decision and a later one")
	brief := firstLaneBrief(t, repo, eligibleIssue)
	want := "  Later decisions name dcn-2610010000000001, and one may have changed it: " + unquotedLater +
		" (`" + decisions.RelDir + "/" + unquotedLater + "-later.md`).\n"
	if !strings.Contains(brief, want) || !strings.Contains(brief, laterDecisionsRule) {
		t.Fatalf("the issue brief must carry %q and the rule:\n%s", want, brief)
	}
}

// TestTheBuildChapterSaysABriefMarksItsDecisions holds the build chapter to
// what the brief prints of a quoted decision's standing.
func TestTheBuildChapterSaysABriefMarksItsDecisions(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", ".abcd", "development", "brief", "04-surfaces", "34-build.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(data)), " ")
	for _, want := range []string{"every later decision whose text names it", "a decision a review withdrew is marked withdrawn"} {
		if !strings.Contains(text, want) {
			t.Errorf("the build chapter does not say %q", want)
		}
	}
}

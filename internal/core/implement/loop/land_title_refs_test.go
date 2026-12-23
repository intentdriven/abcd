package loop

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/issuemention"
)

// A lane's pull request is titled with a conventional prefix, no scope and no
// record id, and its body declares every issue the title or body names, so
// RS004 and the title rule pass the text the landing wrote with no edit by
// hand (iss-2610080546203039).

// TestALanesPullRequestTitleTakesAPrefixAndNoRecordID: an issue lane's, an
// intent lane's and a bundle's title each take the prefix of their record's
// kind and name no record, and the body declares each issue the step's title
// names.
func TestALanesPullRequestTitleTakesAPrefixAndNoRecordID(t *testing.T) {
	const other = "iss-2609261536147903"
	issueSt, issueLane := unbundledLandingFixture()
	issueLane.StepTitle = "The renderer panics on an empty list (" + eligibleIssue + "), as " + other + " found"

	intentSt := State{RunID: "run-2", Intent: "itd-2609201916151817", Spec: "spc-2610142146250176",
		Admitted: &Admitted{Kind: "build", Record: "spc-2610142146250176"}}
	intentLane := Lane{ID: "lane-1", SpecStep: 1, StepTitle: "emits no Cloudflare files (resolves iss-2610142036270003)",
		Branch: "build/run-2-lane-1", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)}

	bundleSt, bundleLane := bundleLanding()

	for _, c := range []struct {
		name  string
		st    State
		lane  Lane
		title string
	}{
		{"issue", issueSt, issueLane, "fix: The renderer panics on an empty list, as found"},
		{"intent", intentSt, intentLane, "feat: emits no Cloudflare files"},
		{"bundle", bundleSt, bundleLane, "fix: 2 issues in docs"},
	} {
		t.Run(c.name, func(t *testing.T) {
			title := prTitle(c.st, c.lane)
			if title != c.title {
				t.Errorf("the title takes a prefix with no scope and names no record:\n got %q\nwant %q", title, c.title)
			}
			body := prBody(c.st, c.lane, []string{"Assisted-by: Claude:claude-mythos-5"})
			if undeclared := issuemention.Undeclared(title, body); len(undeclared) > 0 {
				t.Errorf("the title and body declare every issue they name; undeclared %v:\n%s\n%s", undeclared, title, body)
			}
		})
	}

	// The issue the step's title names is declared once, on its own line.
	body := prBody(issueSt, issueLane, nil)
	if strings.Count(body, "\nRefs: "+other+"\n") != 1 || strings.Contains(body, "Refs: "+eligibleIssue) {
		t.Errorf("the body refs the other issue once and the resolved one not at all:\n%s", body)
	}
}

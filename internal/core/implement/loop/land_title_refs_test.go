package loop

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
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
		{"issue", issueSt, issueLane, "fix: The renderer panics on an empty list, as an issue found"},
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

	// A title of ids alone falls back to words of the landing's own.
	issueLane.StepTitle = "iss-1 and iss-2"
	if got := prTitle(issueSt, issueLane); got != "fix: the lane's change" {
		t.Errorf("a title of ids alone falls back: %q", got)
	}
}

// TestATitleKeepsItsSentenceWhenItsRecordIDsGo: an id the sentence leans on
// becomes its family's noun, a bracket or parenthesis that only points at
// records goes whole, and one that says more keeps what it says.
func TestATitleKeepsItsSentenceWhenItsRecordIDsGo(t *testing.T) {
	for in, want := range map[string]string{
		"Regression from iss-12: the walk loops":     "Regression from an issue: the walk loops",
		"Follow-up to iss-12":                        "Follow-up to an issue",
		"Crash on empty list [iss-12]":               "Crash on empty list",
		"Crash on empty list (see iss-12, iss-13)":   "Crash on empty list",
		"panics (on an empty list, see iss-12)":      "panics (on an empty list, see an issue)",
		"The remedy of itd-5 also asked for a check": "The remedy of an intent also asked for a check",
		"cites adr-15 as binding":                    "cites a decision as binding",
		"the runner of spc-3 drives the agent":       "the runner of a spec drives the agent",
		"iss-12's parser breaks on a tab":            "an issue's parser breaks on a tab",
		"iss-1 and iss-2":                            "",
		"iss-12.":                                    "",
		"A plain title names nothing":                "A plain title names nothing",
		// An id that is part of a slug or a path goes with its token.
		"list the spc-83-operator-surfaces members as planned": "list the spec members as planned",
		"drafts/itd-10-purge-uninstall.md lags the code":       "an intent lags the code",
		"run-1-2 stalls at the push":                           "a run stalls at the push",
		// Distinct records stay apart, and one named again is "that".
		"adr-29 and adr-25 still narrate adr-6 in prose, but adr-6 is in no store": "a decision and another decision still narrate a third decision in prose, but that decision is in no store",
		"the iss-12 fix breaks the iss-13 parser":                                  "the issue fix breaks the other issue parser",
		// A bracket nested in another is judged with it.
		"Crash on empty list (see [iss-12])": "Crash on empty list",
		"panics (on a list, see [iss-12])":   "panics (on a list, see an issue)",
	} {
		if got := withoutRecordIDs(in); got != want {
			t.Errorf("withoutRecordIDs(%q):\n got %q\nwant %q", in, got, want)
		}
	}
}

// TestATitleWithoutSpacesIsCutAtItsCapAndNotInsideAnID: a title written
// without spaces keeps its length at the cap, a single early space does not
// pull the cut back to it, and an id the cap falls in still goes whole.
func TestATitleWithoutSpacesIsCutAtItsCapAndNotInsideAnID(t *testing.T) {
	const full = "iss-2611290852012305"
	cjk := strings.Repeat("修", 110) + full + strings.Repeat("正", 10)
	got := issueStepTitle(capture.DrainVerdict{ID: "iss-1", Title: cjk})
	for _, id := range issuemention.Mentioned(got) {
		if id != full {
			t.Errorf("a title without spaces ends in part of an id (%s):\n%s", id, got)
		}
	}
	if got != strings.Repeat("修", 110)+"…" {
		t.Errorf("a title without spaces is cut before the id it would split: %q", got)
	}
	long := "Fix: " + strings.Repeat("x", 130)
	if got := issueStepTitle(capture.DrainVerdict{ID: "iss-1", Title: long}); len([]rune(got)) != maxIssueTitle+1 {
		t.Errorf("one early space does not pull the cut back to it: %q", got)
	}
}

// TestAnIssueTitleIsNotCutInsideARecordID: the lane's step title, cut at its
// cap, never ends in part of a record id, which the landing would otherwise
// quote and declare as an issue that does not exist.
func TestAnIssueTitleIsNotCutInsideARecordID(t *testing.T) {
	const full = "iss-2611290852012305"
	title := strings.Repeat("word ", 19) + "the same failure " + full + " fixed on main, and more words after it"
	if i := strings.Index(title, full); i >= maxIssueTitle || i+len(full) <= maxIssueTitle {
		t.Fatalf("premise: the cap falls inside the id (at %d, cap %d)", i, maxIssueTitle)
	}
	got := issueStepTitle(capture.DrainVerdict{ID: "iss-2611301120141268", Title: title})
	for _, id := range issuemention.Mentioned(got) {
		if id != full {
			t.Errorf("the step title ends in part of an id (%s):\n%s", id, got)
		}
	}
	if !strings.HasSuffix(got, "…") || len([]rune(got)) > maxIssueTitle+1 {
		t.Errorf("the step title is still cut within its cap: %q", got)
	}
}

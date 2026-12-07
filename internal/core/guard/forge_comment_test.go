package guard

import (
	"strings"
	"testing"
)

// An HTML comment in a pull request's body is hidden on the rendered page and
// read whole by every gate, so the guard warns of it before gh posts the body
// (iss-2612052215175468): a note for the lander naming an issue id is how an
// RS004 refusal reached a public pull request.

func TestForgeCommentWarnsOfAnHTMLCommentInAPullRequestBody(t *testing.T) {
	_, reg := forgeRepo(t, forgeOptedIn)
	for _, cmd := range []string{
		`gh pr create --title fix --body "Summary\n\n<!-- for the lander -->` + disclosed + `"`,
		`gh pr edit 3 --body "Summary <!-- hidden -->` + disclosed + `"`,
	} {
		cmd = strings.ReplaceAll(cmd, `\n`, "\n")
		t.Run(cmd, func(t *testing.T) {
			d := forgeCheck(t, reg, cmd)
			if d.Verdict != VerdictWarn || !contains(d.Matches, forgeCommentEntryID) {
				t.Fatalf("Check = %q via %q (matches %v), want warn via %q: %s", d.Verdict, d.EntryID, d.Matches, forgeCommentEntryID, d.Message)
			}
		})
	}
}

func TestForgeCommentPassesABodyWithoutOne(t *testing.T) {
	_, reg := forgeRepo(t, forgeOptedIn)
	for _, cmd := range []string{
		`gh pr create --title fix --body "Summary` + disclosed + `"`,
		// A comment shown in a fenced block is an example the page renders.
		"gh pr create --title fix --body \"Summary\n\n```\n<!-- an example -->\n```" + disclosed + "\"",
		// Only a pull request's body: a comment on one is not held to it.
		`gh pr comment 3 --body "a note <!-- hidden -->"`,
	} {
		t.Run(cmd, func(t *testing.T) {
			if d := forgeCheck(t, reg, cmd); contains(d.Matches, forgeCommentEntryID) {
				t.Fatalf("Check = %q via %q, want no comment verdict: %s", d.Verdict, d.EntryID, d.Message)
			}
		})
	}
}

func TestForgeCommentIdIsReserved(t *testing.T) {
	if !contains(reservedEntryIDs, forgeCommentEntryID) {
		t.Errorf("reservedEntryIDs does not list %q", forgeCommentEntryID)
	}
}

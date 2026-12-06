package cli

import (
	"bytes"
	"strings"
	"testing"
)

// A pull-request body is held to RS004 as CI's issue-resolution gate holds it,
// and an HTML comment in one is warned of, since the gates read what the
// rendered page hides (iss-2612052215175468).

func TestLintOutboundRefusesAnUndeclaredMentionInAPullRequestBody(t *testing.T) {
	body := "Summary of the change.\n\n<!-- for the lander: iss-12 is next -->\n\nAssisted-by: Claude:claude-opus-5-5\n"
	var stdout, stderr bytes.Buffer
	code := runOutbound(t, body, &stdout, &stderr, "lint", "outbound", "--label", "pr-body")
	if code != 1 {
		t.Fatalf("want exit 1, got %d\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"line 3", "iss-12", "Refs: iss-12", "HTML comment"} {
		if !strings.Contains(out, want) {
			t.Errorf("the verdict does not say %q:\n%s", want, out)
		}
	}
}

func TestLintOutboundOnlyWarnsOfAnHTMLCommentInAPullRequestBody(t *testing.T) {
	body := "Summary.\n\n<!-- a note -->\n\nRefs: iss-12\n\nAssisted-by: Claude:claude-opus-5-5\n"
	var stdout, stderr bytes.Buffer
	code := runOutbound(t, body, &stdout, &stderr, "lint", "outbound", "--label", "pr-body")
	if code != 0 {
		t.Fatalf("want exit 0 for a warning alone, got %d\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
	if out := stdout.String(); !strings.Contains(out, "HTML comment") || !strings.Contains(out, "line 3") {
		t.Errorf("the verdict does not warn of the comment on line 3:\n%s", out)
	}
}

// A commit message is not a pull-request body: the commit-msg hook holds it to
// RS004 through the gate's own message form, so this door leaves it be.
func TestLintOutboundLeavesACommitMessagesMentionsToTheHook(t *testing.T) {
	msg := "fix: the walk\n\nTouches iss-12.\n\nAssisted-by: Claude:claude-opus-5-5\n"
	var stdout, stderr bytes.Buffer
	if code := runOutbound(t, msg, &stdout, &stderr, "lint", "outbound", "--label", "commit-message"); code != 0 {
		t.Fatalf("want exit 0, got %d\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
}

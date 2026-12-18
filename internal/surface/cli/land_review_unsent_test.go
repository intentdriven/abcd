package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// The review's own material, as the provider's request carried it: every text
// part of every content, joined.
func sentText(t *testing.T, f *reviewFake) string {
	t.Helper()
	var req struct {
		Contents []struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"contents"`
	}
	if err := json.Unmarshal([]byte(f.received()), &req); err != nil {
		t.Fatalf("the request is not JSON: %v", err)
	}
	var b strings.Builder
	for _, c := range req.Contents {
		for _, p := range c.Parts {
			b.WriteString(p.Text)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// A touched file whose text the model was not given is a review of less than
// the change: a file git is told not to diff, holding a byte that is not
// UTF-8, is refused by name, nothing sent and nothing written.
func TestLandReviewRefusesATouchedFileItCannotSendAsText(t *testing.T) {
	dir, _ := landWorld(t)
	writeRel(t, dir, ".gitattributes", "x.sh -diff\n")
	writeRel(t, dir, "x.sh", "echo ok\xff\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a script")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || !strings.Contains(stderr, "x.sh") || !strings.Contains(stderr, "nothing was sent") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if f.calls.Load() != 0 {
		t.Fatalf("%d requests reached the provider", f.calls.Load())
	}
	noReturns(t, dir)
}

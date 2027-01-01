package loop

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
)

// A drain writes a hand-back onto the open issue through the redactor, so what
// it reports having written says that words were replaced.
func TestAHandBackWriteSaysItReplacedWords(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	const path = "/Users/alice/bin/prove.sh"
	for _, write := range []struct {
		name string
		do   func(issue string) (string, error)
	}{
		{"decision_needed", func(issue string) (string, error) {
			return markDecisionNeeded(repo, issue, "finding", "Keep "+path+" or drop it?", nil)
		}},
		{"handed_back", func(issue string) (string, error) {
			return markHandedBack(repo, issue, "finding", "someone must run "+path)
		}},
	} {
		filed, err := capture.Capture(capture.CaptureRequest{RepoRoot: repo, Text: "The " + write.name + " page misses a flag",
			Severity: capture.SeverityMinor, Category: "bug", Source: "manual-test", FoundDuring: "unit-test",
			Remedy: "add the flag", Slug: "misses-" + strings.ReplaceAll(write.name, "_", "-")})
		if err != nil {
			t.Fatal(err)
		}
		wrote, err := write.do(filed.ID)
		if err != nil {
			t.Fatalf("%s: %v", write.name, err)
		}
		if !strings.Contains(wrote, "span(s) redacted") {
			t.Errorf("%s: what was written does not say words were replaced: %q", write.name, wrote)
		}
		if strings.Contains(wrote, "alice") {
			t.Errorf("%s: what was written says what was replaced: %q", write.name, wrote)
		}
	}
}
